package lakeingest

import (
	"archive/zip"
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ExtractColumns are the only Data Extract columns ever read, by their header
// in the county's file: the parcel, its style, the year's pre-Board roll
// (blue_*), the final values the build checks GIS against, the last two
// sales with the county's qualified-sale flag, and the year's living area,
// stories and year built (the backtest compares each year on that year's
// records, res_char_year). The file's other 228 columns (among them taxpayer
// and situs names and addresses, legal descriptions, document numbers and tax
// bills) are skipped cell by cell and never stored.
var ExtractColumns = []string{
	"PIN", "ASMT_YEAR", "card", "style_desc",
	"blue_bldg", "blue_land", "blue_totl",
	"assess_bldg_assyr", "assess_land_assyr", "assess_total_assyr", "assess_bldg_taxyr", "assess_land_taxyr", "assess_total_taxyr",
	"sale_amt1", "sale_date1", "qual_sale1", "sale_amt2", "sale_date2", "qual_sale2",
	"liv_sq_ft", "stories", "improve_year_built",
}

// ImportExtract reads the county-wide Data Extract workbook (LAKE_COUNTY.xlsx,
// downloaded by hand from the county's Data Extract page) into
// raw_lake_extract, ExtractColumns only. Each file is one assessment year
// (ASMT_YEAR): importing it replaces that year's rows and keeps other years',
// so the 2023 and 2024 extracts can sit beside 2025's for the backtest. Run
// "db lake-build" after it.
func ImportExtract(ctx context.Context, db *sql.DB, path string, log func(string, ...any)) (int, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return 0, fmt.Errorf("%s: not an .xlsx workbook: %w", path, err)
	}
	defer func() { _ = z.Close() }() // read-only: nothing to flush
	open := func(name string) (io.ReadCloser, error) {
		for _, f := range z.File {
			if f.Name == name {
				return f.Open()
			}
		}
		return nil, fmt.Errorf("%s: no %s in the workbook", path, name)
	}
	ss, err := open("xl/sharedStrings.xml")
	if err != nil {
		return 0, err
	}
	strs, err := sharedStrings(ss)
	ss.Close()
	if err != nil {
		return 0, err
	}
	sheet, err := open("xl/worksheets/sheet1.xml")
	if err != nil {
		return 0, err
	}
	defer sheet.Close()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	cols := make([]string, len(ExtractColumns))
	for i, c := range ExtractColumns {
		cols[i] = `"` + strings.ToLower(c) + `"`
	}
	// A table from an older column list gets the newer columns (empty for the
	// years it holds), so their extracts stay; one that isn't a prefix of
	// today's list can't take the new rows and starts over.
	ok, err := addExtractColumns(ctx, tx)
	if err != nil {
		return 0, err
	}
	if !ok {
		log("%s: the stored extract's columns aren't the ones we read; replacing it", Extract)
		if _, err := tx.ExecContext(ctx, `DROP TABLE raw_lake_extract`); err != nil {
			return 0, err
		}
	}
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS raw_lake_extract (`+strings.Join(cols, ", ")+`);
		DROP TABLE IF EXISTS temp.new_extract; CREATE TEMP TABLE new_extract (`+strings.Join(cols, ", ")+`)`); err != nil {
		return 0, err
	}
	stmt, err := tx.Prepare(`INSERT INTO temp.new_extract VALUES (` + strings.TrimSuffix(strings.Repeat("?,", len(cols)), ",") + `)`) //nolint:sqlclosecheck // closed by the defer below; the linter loses it in the row callback
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	var keep map[int]int // sheet column → ExtractColumns index, from the header row
	n := 0
	args := make([]any, len(cols))
	err = rows(sheet, strs, func(cells map[int]string) error {
		if keep == nil {
			keep = map[int]int{}
			for col, h := range cells {
				for i, want := range ExtractColumns {
					if strings.EqualFold(strings.TrimSpace(h), want) {
						keep[col] = i
					}
				}
			}
			if len(keep) != len(ExtractColumns) {
				return fmt.Errorf("%s: found %d of the %d columns we read; has the county changed the file?", path, len(keep), len(ExtractColumns))
			}
			return nil
		}
		for i := range args {
			args[i] = nil
		}
		for col, v := range cells {
			if i, ok := keep[col]; ok && v != "" {
				args[i] = v
			}
		}
		n++
		if n%50000 == 0 {
			log("%s: %d rows", Extract, n)
		}
		_, err := stmt.ExecContext(ctx, args...)
		return err
	}, func(col int) bool { return keep == nil || hasKey(keep, col) })
	if err != nil {
		return n, err
	}
	if n == 0 {
		return 0, fmt.Errorf("%s: no rows", path)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM raw_lake_extract WHERE asmt_year IN (SELECT DISTINCT asmt_year FROM temp.new_extract)`)
	if err != nil {
		return 0, err
	}
	replaced, _ := res.RowsAffected()
	if _, err := tx.ExecContext(ctx, `INSERT INTO raw_lake_extract SELECT * FROM temp.new_extract; DROP TABLE temp.new_extract`); err != nil {
		return 0, err
	}
	log("%s: %d rows, %d columns kept (%d rows of the same year replaced)", Extract, n, len(cols), replaced)
	return n, tx.Commit()
}

func hasKey(m map[int]int, k int) bool { _, ok := m[k]; return ok }

// execer is a *sql.DB or *sql.Tx.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// addExtractColumns brings a stored raw_lake_extract from an older
// ExtractColumns (a prefix of today's) up to today's by adding the missing
// columns. It reports false when the stored columns aren't such a prefix;
// true when they now match, or there is no table.
func addExtractColumns(ctx context.Context, db execer) (bool, error) {
	have, err := extractColumnsStored(ctx, db)
	if err != nil {
		return false, err
	}
	if len(have) == 0 {
		return true, nil
	}
	if len(have) > len(ExtractColumns) {
		return false, nil
	}
	for i, n := range have {
		if !strings.EqualFold(n, ExtractColumns[i]) {
			return false, nil
		}
	}
	for _, c := range ExtractColumns[len(have):] {
		if _, err := db.ExecContext(ctx, `ALTER TABLE raw_lake_extract ADD COLUMN "`+strings.ToLower(c)+`"`); err != nil {
			return false, err
		}
	}
	return true, nil
}

// extractColumnsStored lists raw_lake_extract's columns in order; none when
// there is no table.
func extractColumnsStored(ctx context.Context, db execer) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT name FROM pragma_table_info('raw_lake_extract') ORDER BY cid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var have []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		have = append(have, n)
	}
	return have, rows.Err()
}

// sharedStrings reads the workbook's string table. Cells refer to it by
// index; only the kept columns' strings are ever written anywhere.
func sharedStrings(r io.Reader) ([]string, error) {
	d := xml.NewDecoder(r)
	var out []string
	var cur strings.Builder
	in, inT := false, false
	for {
		tok, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("shared strings: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "si":
				in = true
				cur.Reset()
			case "t":
				inT = in
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "si":
				out = append(out, cur.String())
				in = false
			case "t":
				inT = false
			}
		case xml.CharData:
			if inT {
				cur.Write(t)
			}
		}
	}
}

// rows streams the sheet's rows to emit as column index → text, reading only
// the cells want accepts.
func rows(r io.Reader, strs []string, emit func(map[int]string) error, want func(col int) bool) error {
	d := xml.NewDecoder(r)
	cells := map[int]string{}
	col, typ := -1, ""
	var val strings.Builder
	inV := false
	for {
		tok, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("sheet: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				clear(cells)
			case "c":
				col, typ = -1, ""
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "r":
						col = column(a.Value)
					case "t":
						typ = a.Value
					}
				}
				if col >= 0 && !want(col) {
					col = -1
				}
				val.Reset()
			case "v", "t":
				inV = col >= 0
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v", "t":
				inV = false
			case "c":
				if col >= 0 {
					v := val.String()
					if typ == "s" {
						i, err := strconv.Atoi(v)
						if err != nil || i < 0 || i >= len(strs) {
							return fmt.Errorf("sheet: bad shared string %q", v)
						}
						v = strs[i]
					}
					cells[col] = strings.TrimSpace(v)
				}
				col = -1
			case "row":
				if err := emit(cells); err != nil {
					return err
				}
			}
		case xml.CharData:
			if inV {
				val.Write(t)
			}
		}
	}
}

// column is a cell reference's column, from 0: "A1" is 0, "AB12" is 27.
func column(ref string) int {
	n := 0
	for _, r := range ref {
		if r < 'A' || r > 'Z' {
			break
		}
		n = n*26 + int(r-'A'+1)
	}
	return n - 1
}

package lakeingest

import (
	"archive/zip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/store"
)

// writeXLSX writes a minimal workbook: header and rows as shared strings or
// numbers (a cell starting with "#" is a number).
func writeXLSX(t *testing.T, header []string, rows [][]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x.xlsx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	var strs []string
	idx := map[string]int{}
	cell := func(r, c int, v string) string {
		ref := string(rune('A'+c%26)) + fmt.Sprint(r)
		if c >= 26 {
			ref = string(rune('A'+c/26-1)) + ref
		}
		if n, ok := strings.CutPrefix(v, "#"); ok {
			return fmt.Sprintf(`<c r="%s"><v>%s</v></c>`, ref, n)
		}
		i, ok := idx[v]
		if !ok {
			i = len(strs)
			idx[v] = i
			strs = append(strs, v)
		}
		return fmt.Sprintf(`<c r="%s" t="s"><v>%d</v></c>`, ref, i)
	}
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for r, row := range append([][]string{header}, rows...) {
		fmt.Fprintf(&sheet, `<row r="%d">`, r+1)
		for c, v := range row {
			if v != "" {
				sheet.WriteString(cell(r+1, c, v))
			}
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData></worksheet>`)
	var ss strings.Builder
	ss.WriteString(`<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	for _, s := range strs {
		fmt.Fprintf(&ss, `<si><t>%s</t></si>`, s)
	}
	ss.WriteString(`</sst>`)
	for name, body := range map[string]string{"xl/sharedStrings.xml": ss.String(), "xl/worksheets/sheet1.xml": sheet.String()} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// The import keeps the allow-listed columns only: a name, a mailing address
// and a legal description in the file never reach the database.
func TestImportExtractKeepsOnlyAllowedColumns(t *testing.T) {
	header := append([]string{"taxpayer_name", "taxpayer_addr_line_1", "legdesc1"}, ExtractColumns...)
	row := []string{"JANE Q PUBLIC", "1 SECRET LN", "LOT 7 BLOCK 2"}
	for _, c := range ExtractColumns {
		switch c {
		case "PIN":
			row = append(row, "01-02-345-678")
		case "style_desc", "qual_sale1", "qual_sale2":
			row = append(row, "RANCH")
		default:
			row = append(row, "#123")
		}
	}
	path := writeXLSX(t, header, [][]string{row})
	db, err := store.Open(filepath.Join(t.TempDir(), "lake.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	n, err := ImportExtract(context.Background(), db, path, func(string, ...any) {})
	if err != nil || n != 1 {
		t.Fatalf("ImportExtract = %d, %v", n, err)
	}
	cols, err := db.Query(`SELECT name FROM pragma_table_info('raw_lake_extract')`)
	if err != nil {
		t.Fatal(err)
	}
	defer cols.Close()
	var got []string
	for cols.Next() {
		var c string
		if err := cols.Scan(&c); err != nil {
			t.Fatal(err)
		}
		got = append(got, c)
	}
	if err := cols.Err(); err != nil {
		t.Fatal(err)
	}
	if want := strings.ToLower(strings.Join(ExtractColumns, ",")); strings.Join(got, ",") != want {
		t.Errorf("columns %v, want %s", got, want)
	}
	var dump string
	if err := db.QueryRow(`SELECT group_concat(pin || '|' || style_desc || '|' || blue_totl) FROM raw_lake_extract`).Scan(&dump); err != nil {
		t.Fatal(err)
	}
	if dump != "01-02-345-678|RANCH|123" {
		t.Errorf("row %q", dump)
	}
	for _, secret := range []string{"JANE", "SECRET", "LOT 7"} {
		var hits int
		if err := db.QueryRow(`SELECT COUNT(*) FROM raw_lake_extract WHERE ` + strings.Join(func() []string {
			var or []string
			for _, c := range got {
				or = append(or, `"`+c+`" LIKE '%`+secret+`%'`)
			}
			return or
		}(), " OR ")).Scan(&hits); err != nil {
			t.Fatal(err)
		}
		if hits > 0 {
			t.Errorf("%q was stored", secret)
		}
	}
}

// A file missing one of the columns we read is refused, not loaded empty.
func TestImportExtractRefusesChangedFile(t *testing.T) {
	path := writeXLSX(t, ExtractColumns[1:], [][]string{{"#2025"}})
	db, err := store.Open(filepath.Join(t.TempDir(), "lake.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := ImportExtract(context.Background(), db, path, func(string, ...any) {}); err == nil ||
		!strings.Contains(err.Error(), "has the county changed the file") {
		t.Errorf("err = %v, want the changed-file error", err)
	}
}

func TestColumn(t *testing.T) {
	for ref, want := range map[string]int{"A1": 0, "Z9": 25, "AA1": 26, "AB12": 27, "IN100": 247} {
		if got := column(ref); got != want {
			t.Errorf("column(%q) = %d, want %d", ref, got, want)
		}
	}
}

// Each import replaces its own year and keeps the others, so the backtest's
// earlier extracts can sit beside the current one.
func TestImportExtractKeepsOtherYears(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "lake.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	file := func(year, pin string) string {
		row := make([]string, len(ExtractColumns))
		for i, c := range ExtractColumns {
			switch c {
			case "PIN":
				row[i] = pin
			case "ASMT_YEAR":
				row[i] = "#" + year
			}
		}
		return writeXLSX(t, ExtractColumns, [][]string{row})
	}
	quiet := func(string, ...any) {}
	// The 2024 extract was imported when the column list was shorter (before
	// liv_sq_ft, stories and improve_year_built): it must survive the newer
	// imports, not be dropped with the old table.
	old := make([]string, 19)
	for i, c := range ExtractColumns[:19] {
		old[i] = `"` + strings.ToLower(c) + `"`
	}
	if _, err := db.Exec(`CREATE TABLE raw_lake_extract (` + strings.Join(old, ", ") + `);
		INSERT INTO raw_lake_extract (pin, asmt_year) VALUES ('0101000001', '2024')`); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{file("2025", "0101000002"), file("2025", "0101000003")} {
		if _, err := ImportExtract(context.Background(), db, f, quiet); err != nil {
			t.Fatal(err)
		}
	}
	var got string
	if err := db.QueryRow(`SELECT group_concat(asmt_year || ':' || pin, ' ') FROM (SELECT * FROM raw_lake_extract ORDER BY asmt_year, pin)`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "2024:0101000001 2025:0101000003"; got != want {
		t.Errorf("rows %q, want %q", got, want)
	}
}

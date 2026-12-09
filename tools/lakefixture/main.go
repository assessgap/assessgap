// Command lakefixture rebuilds Lake County's test fixture (testdata/lake/fixture)
// from a full lake.db: the raw rows of every PIN in the named GIS
// neighborhoods, sorted, with only the columns the build reads.
//
//	go run ./tools/lakefixture -src data-lake/lake.db -out testdata/lake/fixture -nbhd 9457100,1504250
//
// The raw tables hold no names or mailing addresses: the fetch never asks for
// them and the extract import never keeps them. The docket rows keep no names
// either; this tool copies only the fixture PINs' lines.
package main

import (
	"database/sql"
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/assessgap/assessgap/internal/store"
)

func main() {
	src := flag.String("src", "", "a full lake.db (opened read-only)")
	out := flag.String("out", "testdata/lake/fixture", "fixture directory")
	nbhds := flag.String("nbhd", "", "comma-separated GIS neighborhood numbers")
	roll := flag.String("roll-year", "", "roll year to record in lake_meta (default: the source's)")
	flag.Parse()
	if *src == "" || *nbhds == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*src, *out, strings.Split(*nbhds, ","), *roll); err != nil {
		fmt.Fprintln(os.Stderr, "lakefixture:", err)
		os.Exit(1)
	}
}

func run(src, out string, nbhds []string, roll string) error {
	db, err := store.OpenReadOnly(src)
	if err != nil {
		return err
	}
	defer db.Close()
	ph := strings.TrimSuffix(strings.Repeat("?,", len(nbhds)), ",")
	args := make([]any, len(nbhds))
	for i, n := range nbhds {
		args[i] = strings.TrimSpace(n)
	}
	pins := `SELECT replace(pin, '-', '') FROM raw_lake_gis WHERE trim(nghbr_num) IN (` + ph + `)`
	tables := []struct{ name, query string }{
		{"lake_gis", `SELECT * FROM raw_lake_gis WHERE replace(pin, '-', '') IN (` + pins + `)`},
		{"lake_meta", `SELECT roll_year, fetched, requests FROM raw_lake_meta`},
		{"lake_extract", `SELECT * FROM raw_lake_extract WHERE replace(pin, '-', '') IN (` + pins + `)`},
		{"lake_docket", `SELECT * FROM raw_lake_docket WHERE replace(pin, '-', '') IN (` + pins + `)`},
	}
	for _, t := range tables {
		qargs := args
		if t.name == "lake_meta" {
			qargs = nil
		}
		n, err := dump(db, t.query, qargs, filepath.Join(out, t.name, "page-0000.csv"), roll)
		if err != nil {
			if strings.Contains(err.Error(), "no such table") {
				fmt.Fprintf(os.Stderr, "%s: not in the source, skipped\n", t.name)
				continue
			}
			return fmt.Errorf("%s: %w", t.name, err)
		}
		fmt.Fprintf(os.Stderr, "%s: %d rows\n", t.name, n)
	}
	return nil
}

// dump writes the query's rows, sorted by every column, as one CSV page.
func dump(db *sql.DB, q string, args []any, path, roll string) (int, error) {
	rows, err := db.Query(q, args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return 0, err
	}
	var recs [][]string
	for rows.Next() {
		vals := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return 0, err
		}
		rec := make([]string, len(cols))
		for i, v := range vals {
			rec[i] = v.String
			if cols[i] == "roll_year" && roll != "" {
				rec[i] = roll
			}
		}
		recs = append(recs, rec)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	sort.Slice(recs, func(i, j int) bool { return strings.Join(recs[i], "\x00") < strings.Join(recs[j], "\x00") })
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	w := csv.NewWriter(f)
	if err := w.Write(cols); err != nil {
		f.Close()
		return 0, err
	}
	if err := w.WriteAll(recs); err != nil {
		f.Close()
		return 0, err
	}
	return len(recs), f.Close()
}

package comps

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/core/fixture"
	"github.com/assessgap/assessgap/core/ingest"
	"github.com/assessgap/assessgap/core/lakeingest"
	"github.com/assessgap/assessgap/core/store"
)

// TestTables holds Tables to the engine's queries both ways, on each county's
// fixture: every home's report from a database holding only Tables equals its
// report from the whole database (no table is missing from the list), and
// leaving out any one of them changes or fails some report (none is listed
// for nothing).
func TestTables(t *testing.T) {
	for _, c := range []struct {
		name string
		path func(testing.TB) string
		sc   Scheme
		want []string
	}{
		{"cook", fixture.Path, Cook, []string{"assessment", "res_char", "parcel", "sale", "nbhd_bor_stats", "exemption", "tax_rate", "tax_year", "data_source"}},
		{"lake", fixture.LakePath, Lake, []string{"assessment", "res_char", "parcel", "sale"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			tables := Tables(c.sc)
			if !slices.Equal(tables, c.want) {
				t.Fatalf("Tables = %v, want %v", tables, c.want)
			}
			full, err := store.OpenReadOnly(c.path(t))
			if err != nil {
				t.Fatal(err)
			}
			defer full.Close()
			pins := allPINs(t, full)
			want := reports(t, full, c.sc, pins, nil)
			if got := reports(t, only(t, c.path(t), tables), c.sc, pins, nil); !reflect.DeepEqual(got, want) {
				t.Errorf("reports from Tables alone differ from the whole database's: a table the engine reads is missing from Tables")
			}
			for i, gone := range tables {
				rest := slices.Delete(slices.Clone(tables), i, i+1)
				if got := reports(t, only(t, c.path(t), rest), c.sc, pins, want); reflect.DeepEqual(got, want) {
					t.Errorf("no report changes without %s: Tables lists it for nothing", gone)
				}
			}
		})
	}
}

// TestTablesBuilt: each county's build makes every table its comparison
// reads, so validating a new database covers the comparison's (db validate
// fails on any built table missing or empty, db lake-validate on one
// missing).
func TestTablesBuilt(t *testing.T) {
	for _, c := range []struct {
		sc    Scheme
		built []string
	}{{Cook, ingest.Tables}, {Lake, lakeingest.Tables}} {
		for _, tb := range Tables(c.sc) {
			if !slices.Contains(c.built, tb) {
				t.Errorf("the comparison reads %s, which the build (%v) doesn't make", tb, c.built)
			}
		}
	}
}

// reports are the reports of pins, an error's text in place of a report.
// Given want, it stops at the first report that differs from want's.
func reports(t *testing.T, db *sql.DB, sc Scheme, pins []string, want []any) []any {
	t.Helper()
	e := NewFor(db, sc)
	e.CachePools = true
	var out []any
	for i, pin := range pins {
		r, err := e.Report(context.Background(), pin, 0)
		var got any = r
		if err != nil {
			got = err.Error()
		}
		out = append(out, got)
		if len(want) > 0 && !reflect.DeepEqual(got, want[i]) {
			break
		}
	}
	return out
}

// only copies tables of the database at path, with their indexes, into a new
// database and opens it read-only.
func only(t *testing.T, path string, tables []string) *sql.DB {
	t.Helper()
	out := filepath.Join(t.TempDir(), "only.db")
	db, err := store.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`ATTACH DATABASE ? AS src`, "file:"+path+"?mode=ro"); err != nil {
		t.Fatal(err)
	}
	stmts, err := schema(db, tables)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	for _, tb := range tables {
		if _, err := db.Exec(fmt.Sprintf(`INSERT INTO main.%s SELECT * FROM src.%s`, tb, tb)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`DETACH DATABASE src`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	ro, err := store.OpenReadOnly(out)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ro.Close() })
	return ro
}

// schema is the CREATE statements of tables in the attached src database,
// tables first, then their indexes.
func schema(db *sql.DB, tables []string) ([]string, error) {
	rows, err := db.Query(`SELECT sql FROM src.sqlite_master WHERE type IN ('table', 'index') AND sql IS NOT NULL
		AND tbl_name IN ('` + strings.Join(tables, "','") + `') ORDER BY type = 'index'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stmts []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
	}
	return stmts, rows.Err()
}

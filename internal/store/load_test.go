package store

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestLoadRawPagesByName: each page's columns are matched to the table's by
// header name, not position. A later page (or a live-mode part) in another
// column order must not land mailed values in the certified column; a column
// a page lacks, an empty field and a short row are NULL.
func TestLoadRawPagesByName(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"page-00000.csv": "pin,mailed,certified\n1,100,110\n2,,220\n",
		"page-00001.csv": "Certified,PIN\n330,3\n4\n", // other order and case; no mailed; a short row
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	db, err := Open(filepath.Join(t.TempDir(), "raw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	n, err := LoadRaw(db, "x", dir, t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(`SELECT COALESCE(pin, 'NULL'), COALESCE(mailed, 'NULL'), COALESCE(certified, 'NULL') FROM raw_x ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got [][3]string
	for rows.Next() {
		var r [3]string
		if err := rows.Scan(&r[0], &r[1], &r[2]); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := [][3]string{
		{"1", "100", "110"},
		{"2", "NULL", "220"},
		{"3", "NULL", "330"},
		{"NULL", "NULL", "4"}, // the short row's one field is Certified
	}
	if n != 4 || !reflect.DeepEqual(got, want) {
		t.Errorf("LoadRaw = %d rows %v, want 4 rows %v (pin, mailed, certified)", n, got, want)
	}
}

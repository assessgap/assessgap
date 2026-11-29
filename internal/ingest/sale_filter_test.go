package ingest_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/assessgap/assessgap/internal/ingest"
	"github.com/assessgap/assessgap/internal/store"
)

// TestBuildSaleNullFlags covers what the fixture can't: a sale whose filter
// flags are empty (NULL) counts as passing them, so the price check alone
// keeps a $0 transfer off the report's list of recorded sales.
func TestBuildSaleNullFlags(t *testing.T) {
	tests := []struct {
		price string
		kept  int
	}{
		{"250000", 1},
		{"0", 0},
	}
	for _, tt := range tests {
		dir := t.TempDir()
		sale := map[string]string{"pin": "13331030130000", "year": "2025", "sale_date": "2025-06-02T00:00:00.000",
			"sale_price": tt.price, "doc_no": "2515312345", "deed_type": "Warranty", "class": "203", "nbhd": "71280"}
		var row []string
		for _, c := range ingest.Columns["sales"] {
			row = append(row, sale[c]) // is_multisale and the sale_filter_* flags stay empty
		}
		writeRaw(t, dir, map[string][]string{"sales": row})
		db, err := store.Open(filepath.Join(dir, "cook.db"))
		if err != nil {
			t.Fatal(err)
		}
		quiet := func(string, ...any) {}
		if err := ingest.Load(db, ingest.Datasets, dir, quiet); err != nil {
			t.Fatal(err)
		}
		if err := ingest.Build(context.Background(), db, quiet); err != nil {
			t.Fatal(err)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sale`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		db.Close()
		if n != tt.kept {
			t.Errorf("$%s sale with empty filter flags: %d kept, want %d", tt.price, n, tt.kept)
		}
	}
}

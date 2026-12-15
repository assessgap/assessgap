package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/assessgap/assessgap/core"
)

// TestStampBuild: a database without a record says so; each build gets a new
// ID, the assessment table's years and this binary's core, and reads back as
// written.
func TestStampBuild(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE assessment (pin TEXT, year INTEGER);
		INSERT INTO assessment VALUES ('1', 2023), ('1', 2025), ('2', 2024)`); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadBuildInfo(ctx, db); !errors.Is(err, ErrNoBuildInfo) {
		t.Fatalf("before a build: err = %v, want ErrNoBuildInfo", err)
	}
	before := time.Now().Add(-time.Second)
	first, err := StampBuild(ctx, db, "il/test")
	if err != nil {
		t.Fatal(err)
	}
	second, err := StampBuild(ctx, db, "il/test")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == "" || first.ID == second.ID {
		t.Errorf("build IDs %q and %q: want two different ones", first.ID, second.ID)
	}
	got, err := ReadBuildInfo(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if got != second {
		t.Errorf("read back %+v, want the latest build %+v", got, second)
	}
	if got.County != "il/test" || got.FirstYear != 2023 || got.LastYear != 2025 {
		t.Errorf("county and years %s %d–%d, want il/test 2023–2025", got.County, got.FirstYear, got.LastYear)
	}
	if got.Core != core.Version() || got.Core.Tree == "" {
		t.Errorf("core %+v, want this binary's %+v", got.Core, core.Version())
	}
	if got.BuiltAt.Before(before) || got.BuiltAt.After(time.Now()) || got.BuiltAt.Location() != time.UTC {
		t.Errorf("built at %v: want now, in UTC", got.BuiltAt)
	}
}

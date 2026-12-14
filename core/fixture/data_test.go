package fixture

import (
	"context"
	"database/sql"
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/assessgap/assessgap/core/store"
)

func TestMain(m *testing.M) { os.Exit(Main(m)) }

// TestBuildRecords: the fixture databases carry build records whose
// build-dependent values are fixed and whose years are the fixture's.
func TestBuildRecords(t *testing.T) {
	for _, c := range []struct {
		db   func(testing.TB) *sql.DB
		want store.BuildInfo
	}{
		{Open, store.BuildInfo{ID: "fixture-cook", County: "il/cook", FirstYear: 2022, LastYear: 2026, BuiltAt: BuiltAt, Core: Core}},
		{OpenLake, store.BuildInfo{ID: "fixture-lake", County: "il/lake", FirstYear: 2024, LastYear: 2026, BuiltAt: BuiltAt, Core: Core}},
	} {
		got, err := store.ReadBuildInfo(context.Background(), c.db(t))
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.want.ID, got, c.want)
		}
	}
}

// TestCommittedFixture checks two promises testdata/README.md makes about the
// committed CSVs, which a rebuild by tools/fixture could quietly break: no
// attorney or agent names (agent_name is replaced with AGENT), and rows
// sorted by every column, so the same source gives byte-identical files.
func TestCommittedFixture(t *testing.T) {
	pages, err := filepath.Glob(filepath.Join(Dir, "*", "page-*.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) == 0 {
		t.Fatalf("no CSV pages under %s", Dir)
	}
	for _, page := range pages {
		name := filepath.Base(filepath.Dir(page))
		f, err := os.Open(page)
		if err != nil {
			t.Fatal(err)
		}
		recs, err := csv.NewReader(f).ReadAll()
		f.Close()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(recs) == 0 {
			t.Errorf("%s: no header", name)
			continue
		}
		if agent := slices.Index(recs[0], "agent_name"); agent >= 0 {
			for i, r := range recs[1:] {
				if v := r[agent]; v != "" && v != "AGENT" {
					t.Errorf("%s row %d: agent_name is %q, want \"\" or AGENT (tools/fixture's scrub)", name, i+2, v)
				}
			}
		}
		for i := 2; i < len(recs); i++ {
			if slices.Compare(recs[i-1], recs[i]) > 0 {
				t.Errorf("%s: row %d sorts before row %d; tools/fixture writes rows sorted by every column", name, i+1, i)
				break
			}
		}
	}
}

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
)

// rule1126 is the honest baseline of the 2026-12-02 run. If the engine's
// defaults move, keep rule1126 as it is (the run's logs and holdout refer to
// it) and pin the old defaults here instead.
func TestRule1126IsTheShippedRule(t *testing.T) {
	if !reflect.DeepEqual(rule1126, comps.DefaultParams()) {
		t.Fatalf("rule1126 differs from comps.DefaultParams():\n%+v\n%+v", rule1126, comps.DefaultParams())
	}
}

// The 2025-records table must be the build's own statements with only the
// year cap added, so a change to build.sql can't leave a stale copy behind.
func TestResCharStatements(t *testing.T) {
	stmts, err := resCharStatements(2025)
	if err != nil {
		t.Fatal(err)
	}
	if len(stmts) != 2 || !strings.Contains(stmts[0], "CREATE TEMP TABLE res_char (") {
		t.Fatalf("want CREATE TEMP TABLE then INSERT, got %d statements", len(stmts))
	}
	if !strings.Contains(stmts[1], "FROM raw_res_chars WHERE CAST(year AS REAL) >= 2025 AND CAST(year AS REAL) <= 2025 GROUP BY pin") ||
		!strings.Contains(stmts[1], "SUM(CAST(char_bldg_sf AS REAL))") {
		t.Fatalf("insert lacks the cap or the build's multi-card sum:\n%s", stmts[1])
	}
}

func TestSaleWindow(t *testing.T) {
	from, until := saleWindow(2025)
	if from != "2022-01-01" || until != "2025-01-01" {
		t.Fatalf("window %s..%s", from, until)
	}
	for _, c := range []struct {
		date string
		want int
	}{
		{"2022-01-01", 0}, {"2022-03-31", 0}, {"2022-04-01", 1}, {"2024-12-31", 11},
		{"2025-01-01", -1}, {"2021-12-31", -1}, {"2024-13-01", -1}, {"2024-1-01", -1},
	} {
		if got := saleQuarter(c.date, 2025); got != c.want {
			t.Errorf("saleQuarter(%s) = %d, want %d", c.date, got, c.want)
		}
	}
}

func TestReadFinalistsRejects(t *testing.T) {
	ok := `{"name":"F1","type":"a","why":"x","trial":{"name":"t","base":"1126","records":2025,"stat":"pctile_gap"}}`
	for _, c := range []struct{ name, body string }{
		{"unknown field", `[{"name":"F1","type":"a","why":"x","trail":{}}]`},
		{"records not 2025", `[{"name":"F1","type":"a","why":"x","trial":{"name":"t","base":"1126","stat":"pctile_gap"}}]`},
		{"misspelled param", `[{"name":"F1","type":"a","why":"x","trial":{"name":"t","base":"1126","records":2025,"stat":"pctile_gap","params":{"WMile":2}}}]`},
		{"type b without grouping", `[{"name":"F1","type":"b","why":"x","trial":{"name":"t","base":"1126","records":2025,"stat":"pctile_gap"}}]`},
		{"model as type a", `[{"name":"F1","type":"a","why":"x","model":"rank"}]`},
		{"unknown model", `[{"name":"F1","type":"measurement","why":"x","model":"rank+nope"}]`},
		{"duplicate names", "[" + ok + "," + ok + "]"},
		{"four finalists", "[" + strings.Repeat(ok+",", 3) + ok + "]"},
	} {
		p := filepath.Join(t.TempDir(), "f.json")
		if err := os.WriteFile(p, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readFinalists(p); err == nil {
			t.Errorf("%s: accepted", c.name)
		}
	}
	p := filepath.Join(t.TempDir(), "f.json")
	if err := os.WriteFile(p, []byte("["+ok+"]"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readFinalists(p); err != nil {
		t.Fatalf("valid file rejected: %v", err)
	}
}

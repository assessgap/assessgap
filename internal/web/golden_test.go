package web

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/golden"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// viewCases are the report shapes whose page data is goldened, in
// testdata/golden/web/<name>.txt. Names match internal/golden.Cases.
var viewCases = map[string]bool{
	"well-above-mailed": true, "slightly-above": true, "in-line": true, "below-none-lower": true,
	"too-few-comps": true, "check-no-full-baths": true, "sales-with-deed-types": true, "unsupported-condo": true,
	"just-above-1-percent": true, // the smallest gap the page states a difference for
}

// TestGoldenReportView compares the report page's formatted figures with
// testdata/golden/web. The filing window (which depends on today's date) and
// the chart geometry are left out; the chart's labels are kept.
func TestGoldenReportView(t *testing.T) {
	e := comps.New(fixture.Open(t))
	found := 0
	for _, c := range golden.Cases {
		if viewCases[c.Name] {
			found++
		}
	}
	if found != len(viewCases) {
		t.Fatalf("%d of %d viewCases are not in golden.Cases (renamed?)", len(viewCases)-found, len(viewCases))
	}
	for _, c := range golden.Cases {
		if !viewCases[c.Name] {
			continue
		}
		t.Run(c.Name, func(t *testing.T) {
			r, err := e.Report(context.Background(), c.Args[0], 0)
			if err != nil {
				t.Fatal(err)
			}
			v := toView(i18n.En, r, "")
			type labels struct{ Subject, Median string }
			proj := struct {
				views.ReportData
				Window, Chart, ChartNarrow struct{}
				ChartLabels                labels
			}{ReportData: v, ChartLabels: labels{v.Chart.SubjectLbl, v.Chart.MedLbl}}
			b, err := json.Marshal(proj)
			if err != nil {
				t.Fatal(err)
			}
			got, err := golden.Flatten(b)
			if err != nil {
				t.Fatal(err)
			}
			header := "Report page data (web.toView) for PIN " + c.Args[0] +
				"\nRegenerate deliberately: go test ./internal/golden ./internal/web -run Golden -update"
			golden.CheckFields(t, "web/"+c.Name+".txt", c.Name+" ("+c.Args[0]+")", header, got)
		})
	}
}

// townshipGoldens are the township pages goldened by TestGoldenTownships,
// as testdata/golden/web/township-<slug>-<on>.txt, with the township index on
// townshipIndexOn.
var townshipGoldens = []struct{ township, slug, on string }{
	{"Oak Park", "oak-park", "2026-08-20"},   // open; in the fixture
	{"Worth", "worth", "2026-09-15"},         // dates not posted; in the fixture
	{"Jefferson", "jefferson", "2026-09-15"}, // dates not posted; in the fixture
	{"Hyde Park", "hyde-park", "2026-09-15"}, // opening soon; no data in the fixture
}

const townshipIndexOn = "2026-09-15"

// assessorGoldens are the township pages' Assessor stage (views.TownshipData's
// Assessor), goldened on their own so the Board-only township goldens above
// stay as they were. Each is a different state and triad.
var assessorGoldens = []struct{ township, slug, on string }{
	{"Bloom", "bloom", "2026-12-06"},         // open; south and west, next 2029 (derived)
	{"Jefferson", "jefferson", "2026-12-06"}, // closed; City, 2027 stated
	{"Evanston", "evanston", "2026-03-01"},   // opening soon; north, next 2028 (derived)
}

// assessorOutcomeGoldens are the fixture's townships whose Assessor appeal
// outcomes (loadAssessorOutcomes, assessorOutcomesView) are goldened. The
// fixture's small counts exercise the n < 10 suppression.
var assessorOutcomeGoldens = []struct{ township, slug string }{
	{"Jefferson", "jefferson"}, {"Oak Park", "oak-park"}, {"Worth", "worth"},
}

// TestGoldenWebNoOrphans: every file in testdata/golden/web belongs to a
// case above. A file left behind when a case is removed would look like
// coverage and never be compared again.
func TestGoldenWebNoOrphans(t *testing.T) {
	want := map[string]bool{"townships-index-" + townshipIndexOn + ".txt": true, "methodology.txt": true}
	for name := range viewCases {
		want[name+".txt"] = true
	}
	for _, c := range townshipGoldens {
		want["township-"+c.slug+"-"+c.on+".txt"] = true
	}
	for _, c := range assessorGoldens {
		want["township-assessor-"+c.slug+"-"+c.on+".txt"] = true
	}
	for _, c := range assessorOutcomeGoldens {
		want["township-assessor-outcomes-"+c.slug+".txt"] = true
	}
	files, err := os.ReadDir(filepath.Join(golden.Dir, "web"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !want[f.Name()] {
			t.Errorf("testdata/golden/web/%s has no case; delete it with git rm or restore its case", f.Name())
		}
	}
}

// TestGoldenTownships compares the township pages' data on fixed dates with
// testdata/golden/web/township*.txt: the filing window (from internal/bor)
// and the figures aggregated from the fixture's neighborhoods. Dates are
// noon in Chicago.
func TestGoldenTownships(t *testing.T) {
	db := fixture.Open(t)
	facts, err := loadTownshipFacts(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	outcomes, err := loadAssessorOutcomes(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	day := func(s string) time.Time {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}
		return d.Add(18 * time.Hour) // noon in Chicago (UTC−6 in winter, −5 in summer: still that day)
	}
	header := "Township page data (web.townshipView, web.townshipIndex) on a fixed date" +
		"\nRegenerate deliberately: go test ./internal/golden ./internal/web -run Golden -update"
	check := func(name string, v any) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		got, err := golden.Flatten(b)
		if err != nil {
			t.Fatal(err)
		}
		golden.CheckFields(t, "web/"+name+".txt", name, header, got)
	}
	for _, c := range townshipGoldens {
		v := townshipView(i18n.En, c.township, facts[c.township], day(c.on), compiledDates)
		check("township-"+v.Slug+"-"+c.on, v)
	}
	for _, c := range assessorGoldens {
		check("township-assessor-"+c.slug+"-"+c.on, assessorView(i18n.En, c.township, day(c.on), compiledDates))
	}
	for _, c := range assessorOutcomeGoldens {
		check("township-assessor-outcomes-"+c.slug, assessorOutcomesView(i18n.En, c.township, outcomes[c.township]))
	}
	// All is bor.Townships in order, not data: left out, like the report's Window.
	check("townships-index-"+townshipIndexOn, struct {
		views.TownshipIndex
		All struct{}
	}{TownshipIndex: townshipIndex(i18n.En, day(townshipIndexOn), compiledDates)})
}

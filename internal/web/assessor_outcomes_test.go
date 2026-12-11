package web

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// TestAssessorOutcomesFailSafe: on a database without ccao_appeal the load
// fails, and the township page has no outcomes section at all (no zeros).
func TestAssessorOutcomesFailSafe(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`CREATE TABLE parcel (pin TEXT, township_name TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := loadAssessorOutcomes(context.Background(), db); err == nil {
		t.Fatal("loadAssessorOutcomes without ccao_appeal: no error")
	}
	if v := assessorOutcomesView(i18n.En, "Worth", nil); v != nil {
		t.Errorf("no years: view %+v, want nil", v)
	}
	var b strings.Builder
	if err := views.Township(views.Site{}, views.TownshipData{Name: "Worth", Slug: "worth"}).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "Assessor appeal outcomes") {
		t.Error("the page shows an outcomes section with no outcomes")
	}
}

// TestAssessorOutcomesSuppression: a year under 10 decided appeals shows no
// figures; an average needs 10 reductions; a year still being decided shows
// none.
func TestAssessorOutcomesSuppression(t *testing.T) {
	v := assessorOutcomesView(i18n.En, "Jefferson", []assessorYear{
		{year: 2026, appeals: 500, decided: 60},                           // in progress
		{year: 2025, appeals: 9, decided: 9, reduced: 5, cutSum: 0.5},     // under 10 appeals
		{year: 2024, appeals: 40, decided: 40, reduced: 9, cutSum: 0.9},   // under 10 reductions
		{year: 2023, appeals: 100, decided: 99, reduced: 25, cutSum: 2.5}, // 99% decided: shown
	})
	got := make([]string, len(v.Years))
	for i, y := range v.Years {
		got[i] = strings.Join([]string{y.Year, y.Appeals, y.Reduced, y.AvgCut, y.Note}, "|")
	}
	want := []string{
		"2026||||Decisions not all in yet",
		"2025||||Fewer than 10 appeals",
		"2024|40|22%||", // 22.5%, rounded as format.Pct rounds
		"2023|99|25%|10%|",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !v.Years[2].Reassessment || v.Years[1].Reassessment {
		t.Error("2024 is the City's reassessment year; 2025 isn't")
	}
}

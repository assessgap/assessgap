package web

import (
	"testing"

	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// TestCityFacts pins the Chicago guide's calculated figures: only the City's
// townships, the homes the check covers, and Assessor appeals from 2024 (the
// City's last reassessment year), not other years; none until the Assessor
// outcomes load, and no section when no City township is in the data.
func TestCityFacts(t *testing.T) {
	s := &Server{towns: map[string]townshipFacts{
		"Jefferson": {found: true, homes: 1200},
		"Lake View": {found: true, homes: 300},
		"Worth":     {found: true, homes: 999}, // a suburb
	}}
	got := s.cityFacts(i18n.En)
	if got == nil || got.HasAppeals || got.Homes != "1,500" || got.TotalLabel != "These 2" || len(got.Rows) != 2 || got.Rows[0] != (views.CityRow{Name: "Jefferson", Slug: "jefferson", Homes: "1,200"}) {
		t.Fatalf("before the outcomes load: %+v", got)
	}
	s.ccao.Store(&map[string][]assessorYear{
		"Jefferson": {{year: 2023, appeals: 7}, {year: 2024, appeals: 40}},
		"Lake View": {{year: 2023, appeals: 2}}, // none in 2024: blank, not 0
		"Worth":     {{year: 2024, appeals: 500}},
	})
	got = s.cityFacts(i18n.En)
	if !got.HasAppeals || got.Year != "2024" || got.Appeals != "40" || got.Rows[0].Appeals != "40" || got.Rows[1].Appeals != "" {
		t.Errorf("with outcomes: %+v", got)
	}
	if (&Server{towns: map[string]townshipFacts{"Worth": {found: true}}}).cityFacts(i18n.En) != nil {
		t.Error("no City township: want no figures")
	}
}

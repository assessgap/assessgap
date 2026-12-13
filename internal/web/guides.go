package web

import (
	"fmt"
	"github.com/assessgap/assessgap/internal/county"
	"net/http"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"

	"github.com/assessgap/assessgap/internal/web/views"
)

// guidePaths are the guides' URLs, for the sitemap.
func guidePaths() []string {
	ps := []string{county.Cook.Path("/guides")}
	for _, g := range views.Guides {
		ps = append(ps, county.Cook.Path("/guides/")+g.Slug)
	}
	return ps
}

// cityFacts are the Chicago guide's figures: the homes the check covers in
// each City township (townshipFacts) and their Assessor appeals in the City's
// last reassessment year (the Assessor outcomes, once loaded). nil when the
// parcel data has none of the City's townships. Counts are in language l.
func (s *Server) cityFacts(l i18n.Lang) *views.CityFacts {
	num := func(n int) string { return i18n.Num(l, float64(n)) }
	year := assessor.City.Stated[0]
	c := &views.CityFacts{Year: fmt.Sprint(year)}
	m := s.ccao.Load()
	c.HasAppeals = m != nil
	homes, appeals := 0, 0
	for _, t := range bor.Townships {
		f := s.towns[t]
		if assessor.TriadOf(t) != &assessor.City || !f.found {
			continue
		}
		row := views.CityRow{Name: t, Slug: townshipSlug(t), Homes: num(f.homes)}
		homes += f.homes
		if m != nil {
			// A township with no entry for the year shows a blank, not a
			// confident 0.
			for _, y := range (*m)[t] {
				if y.year == year {
					row.Appeals = num(y.appeals)
					appeals += y.appeals
				}
			}
		}
		c.Rows = append(c.Rows, row)
	}
	if len(c.Rows) == 0 {
		return nil
	}
	c.Homes, c.Appeals = num(homes), num(appeals)
	// The total names what it adds up: all 8 only when all 8 are here.
	c.TotalLabel = i18n.T(l, "guides.city.total_these", i18n.A("n", len(c.Rows)))
	if len(c.Rows) == 8 {
		c.TotalLabel = i18n.T(l, "guides.city.total_all")
	}
	return c
}

func (s *Server) handleGuides(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, views.GuidesIndex(s.site, views.GuidesIn(i18n.From(r.Context()))))
}

func (s *Server) handleGuide(w http.ResponseWriter, r *http.Request) {
	l := i18n.From(r.Context())
	for _, g := range views.GuidesIn(l) {
		if g.Slug == r.PathValue("slug") {
			var gd views.GuideData
			if d := s.board.Load(); d != nil && g.Outcome {
				gd.Outcome = d.outcome(l)
			}
			if g.Slug == views.ChicagoSlug {
				gd.City = s.cityFacts(l)
			}
			s.render(w, r, views.GuidePage(s.site, g, gd))
			return
		}
	}
	s.notFound(w, r)
}

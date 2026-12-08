package web

import (
	"fmt"
	"net/http"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/dustin/go-humanize"

	"github.com/assessgap/assessgap/internal/web/views"
)

// guidePaths are the guides' URLs, for the sitemap.
func guidePaths() []string {
	ps := []string{"/guides"}
	for _, g := range views.Guides {
		ps = append(ps, "/guides/"+g.Slug)
	}
	return ps
}

// cityFacts are the Chicago guide's figures: the homes the check covers in
// each City township (townshipFacts) and their Assessor appeals in the City's
// last reassessment year (the Assessor outcomes, once loaded). nil when the
// parcel data has none of the City's townships.
func (s *Server) cityFacts() *views.CityFacts {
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
		row := views.CityRow{Name: t, Slug: townshipSlug(t), Homes: humanize.Comma(int64(f.homes))}
		homes += f.homes
		if m != nil {
			// A township with no entry for the year shows a blank, not a
			// confident 0.
			for _, y := range (*m)[t] {
				if y.year == year {
					row.Appeals = humanize.Comma(int64(y.appeals))
					appeals += y.appeals
				}
			}
		}
		c.Rows = append(c.Rows, row)
	}
	if len(c.Rows) == 0 {
		return nil
	}
	c.Homes, c.Appeals = humanize.Comma(int64(homes)), humanize.Comma(int64(appeals))
	// The total names what it adds up: all 8 only when all 8 are here.
	c.TotalLabel = fmt.Sprintf("These %d", len(c.Rows))
	if len(c.Rows) == 8 {
		c.TotalLabel = "All 8"
	}
	return c
}

func (s *Server) handleGuides(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, views.GuidesIndex(s.site, views.Guides))
}

func (s *Server) handleGuide(w http.ResponseWriter, r *http.Request) {
	for _, g := range views.Guides {
		if g.Slug == r.PathValue("slug") {
			var gd views.GuideData
			if d := s.board.Load(); d != nil && g.Outcome {
				gd.Outcome = d.outcome
			}
			if g.Slug == views.ChicagoSlug {
				gd.City = s.cityFacts()
			}
			s.render(w, r, views.GuidePage(s.site, g, gd))
			return
		}
	}
	s.notFound(w, r)
}

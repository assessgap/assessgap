package web

import (
	"net/http"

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

func (s *Server) handleGuides(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, views.GuidesIndex(s.site, views.Guides))
}

func (s *Server) handleGuide(w http.ResponseWriter, r *http.Request) {
	for _, g := range views.Guides {
		if g.Slug == r.PathValue("slug") {
			s.render(w, r, views.GuidePage(s.site, g))
			return
		}
	}
	s.notFound(w, r)
}

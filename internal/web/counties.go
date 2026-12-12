package web

import (
	"net/http"

	"github.com/assessgap/assessgap/internal/county"
)

// servedCounty is one county this server serves: its profile (name, PIN
// format, URL prefix) and its adapter's routes, which it adds under its
// prefix. Every county's pages are routed the same way
// (docs/dev/county-urls.md); what pages each county has is its adapter's.
type servedCounty struct {
	*county.Profile
	routes func(mux *http.ServeMux, heavy *busy)
}

// counties are the counties this server serves, in county.Counties' order:
// Cook always, Lake once EnableLake has its database.
func (s *Server) counties() []servedCounty {
	out := []servedCounty{{Profile: &county.Cook, routes: s.cookRoutes}}
	if s.lake != nil {
		out = append(out, servedCounty{Profile: &county.Lake, routes: s.lakeRoutes})
	}
	return out
}

// cookRoutes are Cook County's pages: the guided check and its report and
// PDF, the townships and neighborhoods, the deadlines, the guides and /data.
func (s *Server) cookRoutes(mux *http.ServeMux, heavy *busy) {
	c := county.Cook.Path
	// Cook has no landing page of its own: the site's home is its front
	// door. Temporary, so a Cook page can take the URL later.
	mux.HandleFunc("GET "+c(""), func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusFound)
	})
	mux.HandleFunc("GET "+c("/townships"), s.handleTownships)
	mux.HandleFunc("GET "+c("/deadlines"), s.handleDeadlines)
	mux.HandleFunc("GET "+c("/townships/{slug}"), s.handleTownship)
	mux.HandleFunc("GET "+c("/townships/{slug}/{nbhd}"), s.handleNbhd)
	mux.HandleFunc("GET "+c("/data"), s.handleData)
	mux.HandleFunc("GET "+c("/data/{file}"), s.handleDataCSV)
	mux.HandleFunc("GET "+c("/guides"), s.handleGuides)
	mux.HandleFunc("GET "+c("/guides/{slug}"), s.handleGuide)
	// The guided check, one screen per step, then the full report.
	mux.HandleFunc("GET "+c("/check/{pin}"), heavy.limit(s.handleStand))
	mux.HandleFunc("GET "+c("/check/{pin}/checks"), heavy.limit(s.handleChecks))
	mux.HandleFunc("GET "+c("/check/{pin}/packet"), heavy.limit(s.handlePacket))
	mux.HandleFunc("GET "+c("/check/{pin}/file"), heavy.limit(s.handleFile))
	mux.HandleFunc("GET "+c("/check/{pin}/after"), heavy.limit(s.handleAfter))
	mux.HandleFunc("GET "+c("/check/{pin}/details"), heavy.limit(s.handleDetails))
	mux.HandleFunc("GET "+c("/check/{pin}/report.pdf"), heavy.limit(s.handleReportPDF))
}

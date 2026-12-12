package web

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/assessgap/assessgap/internal/county"
)

// canonical gives each page one URL (#73): a GET or HEAD for a path that
// moved under its county's prefix (docs/dev/county-urls.md), for a path with
// a trailing slash, or for a check with the PIN written with dashes as on a
// tax bill, is redirected (301) to the plain form in one hop, query kept.
// "/" is left alone, and so is any path that would become protocol-relative
// ("//host"), which would send the visitor off the site.
func (s *Server) canonical(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		p := s.canonicalPath(r.URL.Path)
		if p == r.URL.Path || !plainPath.MatchString(p) || strings.HasPrefix(p, "//") {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.RawQuery != "" {
			p += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, p, http.StatusMovedPermanently)
	})
}

// plainPath is a path made only of characters the site's own URLs use. Any
// other path is left to 404: a backslash, a tab or an escaped "?" or "#" in
// a Location header could send a browser off the site or to another page.
var plainPath = regexp.MustCompile(`^/[A-Za-z0-9._~-]+(/[A-Za-z0-9._~-]+)*$`)

// movedToCook are the first path segments of Cook's pages before every
// county moved under its prefix on 2026-12-12: "/townships/worth" is now
// "/il/cook/townships/worth". Old links in sent emails, shared reports and
// search engines keep working through the 301.
var movedToCook = []string{"/check", "/townships", "/deadlines", "/data", "/guides"}

// movedFromLake is Lake's old prefix. It redirects only while Lake is
// served; with Lake off, /lake stays the site's 404 and says nothing of Lake.
const movedFromLake = "/lake"

// canonicalPath is p's one URL: moved to its county's prefix, without
// trailing slashes, and with a dashed PIN after a county's /check/ written
// as its digits. A dashed segment that isn't that county's PIN stays.
func (s *Server) canonicalPath(p string) string {
	if p != "/" {
		p = strings.TrimRight(p, "/")
	}
	p = s.moved(p)
	// Only the counties this server serves: with Lake off, a dashed Lake PIN
	// is as unknown as any other path, so nothing shows Lake is there.
	for _, c := range s.counties() {
		rest, ok := strings.CutPrefix(p, c.Path("/check/"))
		if !ok {
			continue
		}
		pin, tail, _ := strings.Cut(rest, "/")
		if plain := strings.ReplaceAll(pin, "-", ""); plain != pin && c.PIN.Valid(plain) {
			p = c.Path("/check/") + plain
			if tail != "" {
				p += "/" + tail
			}
		}
	}
	return p
}

// moved is p's path after the move under county prefixes, or p.
func (s *Server) moved(p string) string {
	for _, old := range movedToCook {
		if p == old || strings.HasPrefix(p, old+"/") {
			return county.Cook.Path(p)
		}
	}
	if s.lake != nil && (p == movedFromLake || strings.HasPrefix(p, movedFromLake+"/")) {
		return county.Lake.Path(strings.TrimPrefix(p, movedFromLake))
	}
	return p
}

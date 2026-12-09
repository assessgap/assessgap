package web

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/assessgap/assessgap/internal/county"
)

// canonical gives each page one URL (#73): a GET or HEAD for a path with a
// trailing slash, or for /check/ with the PIN written with dashes as on a tax
// bill, is redirected (301) to the plain form, query kept. "/" is left alone,
// and so is any path that would become protocol-relative ("//host"), which
// would send the visitor off the site.
func canonical(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		p := canonicalPath(r.URL.Path)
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

// canonicalPath is p without trailing slashes, and with a dashed PIN after
// /check/ written as its 14 digits. A dashed segment that isn't a PIN stays.
func canonicalPath(p string) string {
	if p != "/" {
		p = strings.TrimRight(p, "/")
	}
	if rest, ok := strings.CutPrefix(p, "/check/"); ok {
		pin, tail, _ := strings.Cut(rest, "/")
		if plain := strings.ReplaceAll(pin, "-", ""); plain != pin && county.Cook.PIN.Valid(plain) {
			p = "/check/" + plain
			if tail != "" {
				p += "/" + tail
			}
		}
	}
	return p
}

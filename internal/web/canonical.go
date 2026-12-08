package web

import (
	"net/http"
	"strings"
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
		if p == r.URL.Path || p == "" || strings.HasPrefix(p, "//") {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.RawQuery != "" {
			p += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, p, http.StatusMovedPermanently)
	})
}

// canonicalPath is p without trailing slashes, and with a dashed PIN after
// /check/ written as its 14 digits. A dashed segment that isn't a PIN stays.
func canonicalPath(p string) string {
	if p != "/" {
		p = strings.TrimRight(p, "/")
	}
	if rest, ok := strings.CutPrefix(p, "/check/"); ok {
		pin, tail, _ := strings.Cut(rest, "/")
		if plain := strings.ReplaceAll(pin, "-", ""); plain != pin && pinRe.MatchString(plain) {
			p = "/check/" + plain
			if tail != "" {
				p += "/" + tail
			}
		}
	}
	return p
}

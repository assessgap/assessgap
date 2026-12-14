package web

import (
	"net/http"
	"slices"

	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// Languages other than English live under a prefix ("/es/…"), each only when
// the server enables it (docs/design/i18n.md). With none enabled, nothing
// here changes a response: "/es/…" is an unknown path, a 404.

// EnableLangs turns on the given languages besides English (from the
// server's -langs switch, already checked against i18n.Ready).
func (s *Server) EnableLangs(ls []i18n.Lang) {
	s.langs = slices.DeleteFunc(slices.Clone(ls), func(l i18n.Lang) bool { return l == i18n.En })
}

// language takes an enabled language's prefix off the path, puts the
// language in the request's context, and passes the plain path on, so every
// handler and middleware inside sees the English path. A redirect a handler
// writes ("/il/cook/check/…") gets the prefix back on its way out. "/es/" goes to
// "/es", the one URL of the Spanish home page.
func (s *Server) language(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l, p := i18n.Split(r.URL.Path, s.langs)
		if l == i18n.En {
			// An email sent while a language was on links under its prefix
			// (internal/mail); after it is turned off, those links still
			// confirm and unsubscribe, in English. Nothing else under the
			// prefix is served.
			if off, rest := i18n.Split(r.URL.Path, i18n.All[1:]); off != i18n.En && (rest == "/confirm" || rest == "/unsubscribe") {
				r2 := r.Clone(r.Context())
				r2.URL.Path, r2.URL.RawPath = rest, ""
				r = r2
			}
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/"+string(l)+"/" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			to := "/" + string(l)
			if r.URL.RawQuery != "" {
				to += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, to, http.StatusMovedPermanently)
			return
		}
		r2 := r.Clone(i18n.With(r.Context(), l))
		r2.URL.Path, r2.URL.RawPath = p, ""
		next.ServeHTTP(&langWriter{ResponseWriter: w, lang: l}, r2)
	})
}

// langWriter puts the language back on a redirect's site path.
type langWriter struct {
	http.ResponseWriter
	lang i18n.Lang
}

func (w *langWriter) WriteHeader(code int) {
	h := w.Header()
	if loc := h.Get("Location"); loc != "" {
		h.Set("Location", i18n.Path(w.lang, loc))
	}
	w.ResponseWriter.WriteHeader(code)
}

// langShare adds the languages to a request's Share: the links to the page
// in each other language and, on an indexed page, its alternates and its
// own canonical URL in the page's language.
func (s *Server) langShare(r *http.Request, sh views.Share, indexed bool) views.Share {
	if len(s.langs) == 0 {
		return sh
	}
	l := i18n.From(r.Context())
	sh.Langs = s.langs
	sh.PathQuery = r.URL.Path
	if r.URL.RawQuery != "" {
		sh.PathQuery += "?" + r.URL.RawQuery
	}
	if indexed {
		sh.URL = sh.Origin + i18n.Path(l, r.URL.Path)
		sh.Canonical = sh.URL
		for _, alt := range append([]i18n.Lang{i18n.En}, s.langs...) {
			sh.Alternates = append(sh.Alternates, views.Alternate{Lang: string(alt), URL: sh.Origin + i18n.Path(alt, r.URL.Path)})
		}
		sh.Alternates = append(sh.Alternates, views.Alternate{Lang: "x-default", URL: sh.Origin + r.URL.Path})
	}
	return sh
}

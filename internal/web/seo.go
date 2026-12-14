package web

import (
	"fmt"
	"github.com/assessgap/assessgap/internal/county"
	"net/http"
	"slices"
	"strings"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// IndexNowKey is the maintainer's IndexNow key. It's public by design: the
// site serves it at IndexNowKeyPath, which proves to the engines that
// whoever submits URLs with it controls the host (assessgap indexnow).
const (
	IndexNowKey     = "71f79f7dcca64ed3958e614f1b2aea00"
	IndexNowKeyPath = "/" + IndexNowKey + ".txt"
)

// handleIndexNowKey serves the key file: the key and nothing else.
func handleIndexNowKey(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(IndexNowKey))
}

// indexedPaths are the pages listed in the sitemap. Report pages (/check/{pin})
// stay out: there are over a million, generated on demand, and near-identical.
var indexedPaths = func() []string {
	ps := []string{"/", "/how-it-works", "/methodology", "/about", "/terms", "/privacy", county.Cook.Path("/townships"), county.Cook.Path("/deadlines"), county.Cook.Path("/data")}
	for _, t := range bor.Townships {
		ps = append(ps, townshipPath(t))
	}
	return append(ps, guidePaths()...)
}()

// share is the request's link-preview and canonical-URL data. Only indexed
// pages get their own preview. Every other page (reports, and 404s, which echo
// whatever path was typed, PINs included) gets a generic preview pointing at
// the home page, so no address or PIN ends up in a third party's preview cache.
func (s *Server) share(r *http.Request) views.Share {
	o := origin(r)
	sh := views.Share{Origin: o, URL: o + "/", Image: o + s.ogImage, Private: true, Path: r.URL.Path,
		MultiCounty: len(s.searched()) > 1}
	indexed := slices.Contains(indexedPaths, r.URL.Path) || s.isNbhdPage(r.URL.Path)
	if indexed {
		sh.URL, sh.Private = o+r.URL.Path, false
		sh.Canonical = sh.URL
	}
	return s.langShare(r, sh, indexed)
}

// origin is the public scheme and host for absolute URLs, taken from the request
// (Caddy passes the Host through). Local hosts get http.
func origin(r *http.Request) string {
	host := r.Host
	if strings.HasPrefix(host, "localhost") || strings.HasPrefix(host, "127.") || strings.HasSuffix(strings.Split(host, ":")[0], ".local") {
		return "http://" + host
	}
	return "https://" + host
}

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if s.site.Dev {
		fmt.Fprint(w, "User-agent: *\nDisallow: /\n")
		return
	}
	var langs strings.Builder
	for _, l := range s.langs {
		for _, p := range []string{"/search", "/notify", "/confirm", "/unsubscribe"} {
			fmt.Fprintf(&langs, "Disallow: %s\n", i18n.Path(l, p))
		}
	}
	fmt.Fprintf(w, "User-agent: *\nDisallow: /search\nDisallow: /notify\nDisallow: /confirm\nDisallow: /unsubscribe\n%s\nSitemap: %s/sitemap.xml\n", langs.String(), origin(r))
}

// datedPage reports whether page p shows the filing calendars (/deadlines
// and the township and neighborhood pages), so its sitemap entry gets their
// check date as lastmod.
func datedPage(p string) bool {
	return p == county.Cook.Path("/deadlines") || p == county.Cook.Path("/townships") || strings.HasPrefix(p, county.Cook.Path("/townships/"))
}

// scheduleLastmod is the latest day the Assessor's or the Board's dates were
// checked: when those pages last changed for a reason a search engine cares about.
func scheduleLastmod() string { return max(assessor.ScheduleAsOf, bor.ScheduleAsOf) }

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	o := origin(r)
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	langs := append([]i18n.Lang{i18n.En}, s.langs...)
	if len(s.langs) == 0 {
		b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	} else {
		b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">` + "\n")
	}
	// Each enabled language's pages follow the English ones, and each URL
	// lists every language's version and x-default (English), as the pages'
	// own <link rel="alternate"> do. With none on, the sitemap is as it
	// always was.
	for _, l := range langs {
		for _, p := range append(slices.Clone(indexedPaths), s.nbhdPaths()...) {
			fmt.Fprintf(&b, "  <url><loc>%s%s</loc>", o, i18n.Path(l, p))
			if datedPage(p) {
				fmt.Fprintf(&b, "<lastmod>%s</lastmod>", scheduleLastmod())
			}
			if len(s.langs) > 0 {
				for _, alt := range langs {
					fmt.Fprintf(&b, `<xhtml:link rel="alternate" hreflang="%s" href="%s%s"/>`, alt, o, i18n.Path(alt, p))
				}
				fmt.Fprintf(&b, `<xhtml:link rel="alternate" hreflang="x-default" href="%s%s"/>`, o, p)
			}
			b.WriteString("</url>\n")
		}
	}
	b.WriteString("</urlset>\n")
	w.Write([]byte(b.String()))
}

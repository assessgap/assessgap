// Package i18n is the website's languages: the message catalog, each
// language's plural rule and number and date formats, and the one function
// that puts a language in a URL (docs/design/i18n.md).
//
// It is a leaf: it imports nothing from this module. English is the
// default and lives at the site's plain URLs; another language lives under
// its prefix ("/es/…") and only when the server enables it. The evidence
// report PDF, the CLI and the emails stay English and don't use it.
package i18n

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Lang is a language the site can be read in: its BCP 47 tag, which is
// also its URL prefix.
type Lang string

const (
	En Lang = "en"
	Es Lang = "es"
	Pl Lang = "pl"
)

// All are the languages the site knows, English first. A language is
// served only if it is also in Ready and the server enables it.
var All = []Lang{En, Es, Pl}

// Ready are the languages whose catalog is complete and reviewed: the ones
// a server may enable. A test fails if any of them lacks a key English has.
var Ready = []Lang{Es, Pl}

// Name is the language's name in itself, for the language links.
func (l Lang) Name() string {
	switch l {
	case Es:
		return "Español"
	case Pl:
		return "Polski"
	}
	return "English"
}

// Code is the language's tag in capitals ("ES"), for the phone header's
// compact language links.
func (l Lang) Code() string { return strings.ToUpper(string(l)) }

// ParseList reads a comma-separated list of languages ("es,pl") for the
// server's switch. English is always on and may be listed; anything not in
// Ready is an error.
func ParseList(s string) ([]Lang, error) {
	var out []Lang
	for _, f := range strings.Split(s, ",") {
		l := Lang(strings.ToLower(strings.TrimSpace(f)))
		switch {
		case l == "" || l == En || slices.Contains(out, l):
			continue
		case !slices.Contains(All, l):
			return nil, fmt.Errorf("unknown language %q (known: es, pl)", l)
		case !slices.Contains(Ready, l):
			return nil, fmt.Errorf("language %q isn't ready: its catalog isn't complete and reviewed", l)
		}
		out = append(out, l)
	}
	return out, nil
}

type langKey struct{}

// With returns ctx carrying the request's language.
func With(ctx context.Context, l Lang) context.Context {
	return context.WithValue(ctx, langKey{}, l)
}

// From is the language ctx carries, or English.
func From(ctx context.Context) Lang {
	if l, ok := ctx.Value(langKey{}).(Lang); ok && l != "" {
		return l
	}
	return En
}

// unprefixed are paths that are the same file in every language, so a link
// to them never gets a language prefix: static files, the CSV downloads,
// the evidence report PDF, calendar files and the files crawlers read. A
// county's files keep its prefix ("/il/cook/data/….csv"); only a language's
// is left off.
func unprefixed(p string) bool {
	switch {
	case strings.HasPrefix(p, "/static/"),
		strings.HasSuffix(p, ".csv"),
		strings.HasSuffix(p, "/report.pdf"),
		strings.HasSuffix(p, ".ics"):
		return true
	case strings.Count(p, "/") == 1 && (strings.HasSuffix(p, ".txt") || strings.HasSuffix(p, ".xml")):
		return true // robots.txt, sitemap.xml, the IndexNow key
	}
	return false
}

// Path is the site path p (an English path: "/il/cook/townships/worth", with
// any query or fragment) as read in language l: "/es/il/cook/townships/worth".
// It is the only place that knows how a language sits in a URL: outermost,
// before the county's prefix (county.Profile.Path builds that). English,
// external URLs, fragments, mailto: and files that are the same in every
// language come back unchanged, and so does a path that already has a
// language prefix, so a URL built in a handler and re-prefixed on its way
// out (the language middleware does that to redirects) gets one prefix.
func Path(l Lang, p string) string {
	if l == En || l == "" || !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
		return p
	}
	path, _, _ := strings.Cut(p, "?")
	path, _, _ = strings.Cut(path, "#")
	if unprefixed(path) || hasPrefix(path) {
		return p
	}
	if path == "/" {
		return "/" + string(l) + p[1:]
	}
	return "/" + string(l) + p
}

// hasPrefix reports whether path already starts with a language's prefix.
func hasPrefix(path string) bool {
	for _, l := range All[1:] {
		if path == "/"+string(l) || strings.HasPrefix(path, "/"+string(l)+"/") {
			return true
		}
	}
	return false
}

// Split takes a language prefix off path p when it names one of the enabled
// languages: "/es/townships" is Es and "/townships"; "/es" alone is Es and
// "/". Any other path is English and comes back unchanged, so with a
// language off its prefix is an unknown path (a 404).
func Split(p string, enabled []Lang) (Lang, string) {
	for _, l := range enabled {
		pre := "/" + string(l)
		if p == pre {
			return l, "/"
		}
		if rest, ok := strings.CutPrefix(p, pre+"/"); ok {
			return l, "/" + rest
		}
	}
	return En, p
}

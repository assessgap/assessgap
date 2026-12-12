package views

import (
	"context"
	"encoding/json"
	"github.com/assessgap/assessgap/internal/county"
	"strings"

	"github.com/assessgap/assessgap/internal/i18n"
)

// navLink is one of the header's site links. Label and Short are catalog
// keys; Short, when set, is the label in the desktop bar below lg, where
// Label would wrap.
type navLink struct{ Href, Label, Short, Section string }

var navLinks = []navLink{
	{"/#check", "frame.nav.check", "", "check"},
	// One label everywhere (#76), but at 640 px it wraps onto two lines in
	// the desktop bar, so up to lg the bar says "Townships".
	{county.Cook.Path("/townships"), "frame.nav.townships", "frame.nav.townships_short", "townships"},
	{"/how-it-works", "frame.nav.how", "", "how"},
}

// lakeNavLinks are Lake County's header links (LakeLayout): its check and
// its townships. Lake has no guides of its own yet.
var lakeNavLinks = []navLink{
	{county.Lake.Path("#check"), "frame.nav.lake_check", "", "check"},
	{county.Lake.Path("/townships"), "frame.nav.lake_townships", "", "lake-townships"},
}

// navCurrent is the header link's aria-current on path: "page" on the page
// itself, "true" elsewhere in its section (a township), else "". "Check my
// home" is the site's main action, not a section, so it is never current:
// it had aria-current with no visible state (#69). A 404 passes path "".
func navCurrent(section, path string) string {
	switch section {
	case "townships":
		if path == county.Cook.Path("/townships") {
			return "page"
		}
		if strings.HasPrefix(path, county.Cook.Path("/townships/")) {
			return "true"
		}
	case "how":
		if path == "/how-it-works" {
			return "page"
		}
		if path == "/methodology" { // the detail behind How it works
			return "true"
		}
	case "lake-townships":
		if path == county.Lake.Path("/townships") {
			return "page"
		}
		if strings.HasPrefix(path, county.Lake.Path("/townships/")) {
			return "true"
		}
	}
	return ""
}

// Crumb is one breadcrumb. The last one is the current page.
type Crumb struct{ Name, Path string }

// breadcrumbJSON is schema.org BreadcrumbList JSON-LD with the same names
// and order as the visible breadcrumbs. json.Marshal escapes <, > and &, so
// the result is safe inside <script>.
func breadcrumbJSON(ctx context.Context, cs []Crumb) string {
	o, l := shareFrom(ctx).Origin, lang(ctx)
	type item struct {
		Type     string `json:"@type"`
		Position int    `json:"position"`
		Name     string `json:"name"`
		Item     string `json:"item"`
	}
	items := make([]item, len(cs))
	for i, c := range cs {
		items[i] = item{"ListItem", i + 1, crumbName(ctx, c.Name), o + i18n.Path(l, c.Path)}
	}
	b, err := json.Marshal(struct {
		Context string `json:"@context"`
		Type    string `json:"@type"`
		Items   []item `json:"itemListElement"`
	}{"https://schema.org", "BreadcrumbList", items})
	if err != nil {
		return ""
	}
	return `<script type="application/ld+json">` + string(b) + `</script>`
}

// crumbNames are the breadcrumb words the site's sections share, whatever
// page builds the crumbs: each is said in the page's language. Any other
// crumb is data (an address, a township) or comes in the page's language.
var crumbNames = map[string]string{
	"Home":      "frame.crumb.home",
	"Townships": "frame.crumb.townships",
}

// crumbName is a breadcrumb's name in the page's language.
func crumbName(ctx context.Context, name string) string {
	if k, ok := crumbNames[name]; ok {
		return T(ctx, k)
	}
	return name
}

// TownshipCrumbs are the breadcrumbs of a township's page.
func TownshipCrumbs(name, slug string) []Crumb {
	return []Crumb{{"Home", "/"}, {"Townships", county.Cook.Path("/townships")}, {name, county.Cook.Path("/townships/") + slug}}
}

// external says a link leaves the site, so it opens in a new tab (newTab).
func external(href string) bool {
	return strings.HasPrefix(href, "https://") || strings.HasPrefix(href, "http://")
}

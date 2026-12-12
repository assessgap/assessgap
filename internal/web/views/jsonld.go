package views

import (
	"context"
	"encoding/json"
	"github.com/assessgap/assessgap/internal/county"
	"time"

	"github.com/assessgap/assessgap/internal/i18n"
)

// Structured data for search and answer engines (growth plan §5 item 8):
// who publishes the site, on the home and About pages, and each guide as an
// Article dated by its visible "checked" date. json.Marshal escapes <, > and
// &, so the results are safe inside <script>.

type ldOrg struct {
	Type   string   `json:"@type"`
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Logo   string   `json:"logo,omitempty"`
	Email  string   `json:"email,omitempty"`
	SameAs []string `json:"sameAs,omitempty"`
}

func publisher(o string) ldOrg {
	return ldOrg{Type: "Organization", Name: "AssessGap LLC", URL: o + "/", Logo: o + "/static/favicon.svg",
		Email: "support@assessgap.com", SameAs: []string{"https://github.com/assessgap/assessgap"}}
}

func ldScript(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return `<script type="application/ld+json">` + string(b) + `</script>`
}

// siteJSON is Organization and WebSite JSON-LD, for the home and About pages.
func siteJSON(ctx context.Context) string {
	o := shareFrom(ctx).Origin
	org := publisher(o)
	type site struct {
		Type        string `json:"@type"`
		Name        string `json:"name"`
		URL         string `json:"url"`
		Description string `json:"description"`
		Language    string `json:"inLanguage"`
		Publisher   ldOrg  `json:"publisher"`
	}
	return ldScript(struct {
		Context string `json:"@context"`
		Graph   []any  `json:"@graph"`
	}{"https://schema.org", []any{org, site{"WebSite", "AssessGap", o + HrefString(ctx, "/"),
		T(ctx, "guides.ld.site_desc"), ldLanguage(ctx), org}}})
}

// ldLanguage is the page's language as schema.org's inLanguage writes it.
func ldLanguage(ctx context.Context) string {
	switch l := lang(ctx); l {
	case i18n.En:
		return "en-US"
	case i18n.Es:
		return "es-US"
	default:
		return string(l)
	}
}

// articleJSON is Article JSON-LD for a guide. dateModified is the guide's
// visible "checked" date (CheckedOn, or Checked read as an English date);
// with no date there's no dateModified.
func articleJSON(ctx context.Context, g Guide) string {
	o := shareFrom(ctx).Origin
	modified := ""
	if !g.CheckedOn.IsZero() {
		modified = g.CheckedOn.Format(time.DateOnly)
	} else if t, err := time.Parse("January 2, 2006", g.Checked); err == nil {
		modified = t.Format(time.DateOnly)
	}
	u := o + HrefString(ctx, county.Cook.Path("/guides/")+g.Slug)
	return ldScript(struct {
		Context     string `json:"@context"`
		Type        string `json:"@type"`
		Headline    string `json:"headline"`
		Description string `json:"description"`
		URL         string `json:"url"`
		Page        string `json:"mainEntityOfPage"`
		Modified    string `json:"dateModified,omitempty"`
		Author      ldOrg  `json:"author"`
		Publisher   ldOrg  `json:"publisher"`
		Language    string `json:"inLanguage"`
	}{"https://schema.org", "Article", g.H1, g.Desc, u, u, modified,
		publisher(o), publisher(o), ldLanguage(ctx)})
}

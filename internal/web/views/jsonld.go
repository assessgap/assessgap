package views

import (
	"context"
	"encoding/json"
	"time"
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
	}{"https://schema.org", []any{org, site{"WebSite", "AssessGap", o + "/",
		"A free check of how a Cook County home's assessment compares with similar homes, with the Board of Review's appeal dates and steps.",
		"en-US", org}}})
}

// articleJSON is Article JSON-LD for a guide. dateModified is the guide's
// visible "checked" date; with no parsable date there's no dateModified.
func articleJSON(ctx context.Context, g Guide) string {
	o := shareFrom(ctx).Origin
	modified := ""
	if t, err := time.Parse("January 2, 2006", g.Checked); err == nil {
		modified = t.Format(time.DateOnly)
	}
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
	}{"https://schema.org", "Article", g.H1, g.Desc, o + "/guides/" + g.Slug, o + "/guides/" + g.Slug, modified,
		publisher(o), publisher(o), "en-US"})
}

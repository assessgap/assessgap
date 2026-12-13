package views

import (
	"context"
	"encoding/json"
	"time"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/i18n"
)

// Guide is one guide page (/guides/<slug>): a real question homeowners
// search, answered first, then the steps. Every filing fact in a guide comes
// from docs/bor-filing-facts.md and cites the official page it came from.
type Guide struct {
	Slug  string
	Title string // the tab's title and the search result's, written for the query
	H1    string
	Desc  string // meta description
	Crumb string // the breadcrumb's and the index's short name
	Short string // one line on the index
	// Answer is the first screen: the question's answer in two or three
	// short sentences.
	Answer string
	Body   templ.Component
	// FAQ, when set, renders as a list of questions and as FAQPage data:
	// only on pages that really are questions and answers.
	FAQ     []QA
	Sources []Source
	// Checked is when the facts were checked against the sources (from
	// docs/bor-filing-facts.md), as the page writes dates; CheckedOn is the
	// same date.
	Checked   string
	CheckedOn time.Time
	// Outcome: the page shows the latest year's self-filed Board result,
	// with its caveat and a link to /data (growth plan §5 item 4).
	Outcome bool
}

// GuideData is what a guide shows from the county data, filled per request:
// "" or nil for none (a guide without it, or while the data loads).
type GuideData struct {
	Outcome string     // the latest year's self-filed Board result (Guide.Outcome)
	City    *CityFacts // the Chicago guide's calculated figures
}

// ChicagoSlug is the Chicago 2027 guide's slug.
const ChicagoSlug = "chicago-2027-reassessment"

// CityFacts are the Chicago guide's calculated figures, per City township.
type CityFacts struct {
	Year           string // the City's last reassessment year, "2024"
	Homes, Appeals string // the totals of Rows
	TotalLabel     string // "All 8", or "These N" when the data lacks some
	HasAppeals     bool   // the Assessor outcomes are loaded
	Rows           []CityRow
}

// CityRow is one City township's figures.
type CityRow struct {
	Name, Slug, Homes, Appeals string
}

// QA is one question and its plain-text answer. See, when set, is the
// fragment of the section on the page that has the details ("#both"),
// and SeeTitle that section's heading: the answer ends with a link to it.
type QA struct{ Q, A, See, SeeTitle string }

// Source is an official page a guide's facts come from.
type Source struct{ Name, URL string }

// GuideCrumbs are a guide's breadcrumbs.
func GuideCrumbs(ctx context.Context, g Guide) []Crumb {
	return append(guidesCrumbs(ctx), Crumb{g.Crumb, county.Cook.Path("/guides/") + g.Slug})
}

// guidesCrumbs are the guide index's breadcrumbs.
func guidesCrumbs(ctx context.Context) []Crumb {
	return []Crumb{{"Home", "/"}, {T(ctx, "guides.crumb.guides"), county.Cook.Path("/guides")}}
}

// faqJSON is schema.org FAQPage JSON-LD with the same questions and answers
// as the page shows. json.Marshal escapes <, > and &, so the result is safe
// inside <script>.
func faqJSON(ctx context.Context, qs []QA) string {
	type answer struct {
		Type string `json:"@type"`
		Text string `json:"text"`
	}
	type question struct {
		Type   string `json:"@type"`
		Name   string `json:"name"`
		Answer answer `json:"acceptedAnswer"`
	}
	items := make([]question, len(qs))
	for i, q := range qs {
		items[i] = question{"Question", q.Q, answer{"Answer", faqText(ctx, q)}}
	}
	b, err := json.Marshal(struct {
		Context string     `json:"@context"`
		Type    string     `json:"@type"`
		Items   []question `json:"mainEntity"`
	}{"https://schema.org", "FAQPage", items})
	if err != nil {
		return ""
	}
	return `<script type="application/ld+json">` + string(b) + `</script>`
}

// faqText is an answer as the page reads it, in plain text: with its "See
// <section>." when it points to one.
func faqText(ctx context.Context, q QA) string {
	if q.See == "" {
		return q.A
	}
	return q.A + " " + T(ctx, "guides.faq.see", i18n.A("section", q.SeeTitle))
}

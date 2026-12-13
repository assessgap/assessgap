package views

import (
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
)

// guideDef is a guide apart from its words, which are in the catalog under
// "guides.<slug>.…" (the slug's "-" written "_"): title, h1, desc, crumb,
// short and answer; faq.<n>.q and faq.<n>.a for each question; source.<n>
// for each source's name, in the order of sources.
type guideDef struct {
	slug    string
	outcome bool
	body    func() templ.Component
	faqs    int // how many questions the guide answers
	// faqSee are the sections the answers point to, by question (an id
	// of the body's ProseSection; "" for none): a fact the body states
	// is said once (docs/writing.md rule 2), and the answer links to it.
	faqSee  []string
	sources []string // the official pages' URLs
	checked time.Time
}

// guideDefs are the guide pages, in the index's order. Their facts come from
// docs/bor-filing-facts.md (sections 1 to 10), checked on the dates there.
var guideDefs = []guideDef{
	{
		slug:    "appeal-on-your-own",
		outcome: true,
		body:    guideOnYourOwnBody,
		sources: []string{
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-01/How%20to%20File%20an%20Appeal%2060db.pdf",
			"https://www.cookcountyboardofreview.com/board-review-official-rules",
			"https://www.cookcountyboardofreview.com/about/frequently-asked-questions",
			"https://www.cookcountyboardofreview.com/how-present-case",
			"https://www.cookcountyboardofreview.com/how-present-case-based-lack-uniformity",
			"https://www.cookcountyboardofreview.com/dates-and-deadlines",
			"https://www.cookcountyboardofreview.com/residential-hearings",
			"https://apps.cookcountyil.gov/BORDecisionSearch/",
			"https://www.cookcountyassessoril.gov/online-appeals",
			"https://ptab.illinois.gov/getStarted.html",
		},
		checked: time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC),
	},
	{
		slug: "appeal-forms",
		body: guideFormsBody,
		sources: []string{
			"https://www.cookcountyboardofreview.com/forms",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-07/2026%20Complaint%20form.pdf",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-01/How%20to%20File%20an%20Appeal%2060db.pdf",
			"https://www.cookcountyboardofreview.com/board-review-official-rules",
			"https://www.cookcountyboardofreview.com/residential-appeals",
			"https://www.cookcountyboardofreview.com/how-present-case",
			"https://www.cookcountyboardofreview.com/about/frequently-asked-questions",
			"https://www.cookcountyboardofreview.com/residential-hearings",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-08/2026TOWNSHIPOPEN-CLOSE.pdf",
			"https://ptab.illinois.gov/getStarted.html",
			"https://ptab.illinois.gov/filing.html",
		},
		checked: time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC),
	},
	{
		slug: "written-statement",
		body: guideStatementBody,
		sources: []string{
			"https://www.cookcountyboardofreview.com/board-review-official-rules",
			"https://www.cookcountyboardofreview.com/forms",
			"https://www.cookcountyboardofreview.com/about/frequently-asked-questions",
			"https://www.cookcountyboardofreview.com/how-present-case-based-lack-uniformity",
			"https://www.cookcountyboardofreview.com/how-present-case",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-01/How%20to%20File%20an%20Appeal%2060db.pdf",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-08/2026TOWNSHIPOPEN-CLOSE.pdf",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-07/2026%20Attorney%20Presentation%20%20Audio%20Slide%20Show%20%28c%29%20%282%29.pdf",
		},
		checked: time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC),
	},
	{
		slug: "evidence",
		body: guideEvidenceBody,
		sources: []string{
			"https://www.cookcountyboardofreview.com/board-review-official-rules",
			"https://www.cookcountyboardofreview.com/how-present-case",
			"https://www.cookcountyboardofreview.com/how-present-case-based-lack-uniformity",
			"https://www.cookcountyboardofreview.com/about/frequently-asked-questions",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-01/How%20to%20File%20an%20Appeal%2060db.pdf",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-08/2026TOWNSHIPOPEN-CLOSE.pdf",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-07/2026%20Attorney%20Presentation%20%20Audio%20Slide%20Show%20%28c%29%20%282%29.pdf",
		},
		checked: time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC),
	},
	{
		slug:    "board-of-review-vs-assessor",
		outcome: true,
		body:    guideBORvsAssessorBody,
		faqs:    4,
		faqSee:  []string{"both", "both", "past-years", "order"},
		sources: []string{
			"https://www.cookcountyboardofreview.com/about/frequently-asked-questions",
			"https://www.cookcountyboardofreview.com/dates-and-deadlines",
			"https://www.cookcountyboardofreview.com/how-present-case",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-01/How%20to%20File%20an%20Appeal%2060db.pdf",
			"https://www.cookcountyboardofreview.com/board-review-official-rules",
			"https://www.cookcountyassessoril.gov/assessment-calendar-and-deadlines",
			"https://www.cookcountyassessoril.gov/online-appeals",
			"https://www.cookcountyassessoril.gov/certificates-error",
			"https://ptab.illinois.gov/getStarted.html",
		},
		checked: time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC),
	},
	{
		slug: ChicagoSlug,
		body: guideChicagoBody,
		faqs: 3,
		sources: []string{
			"https://www.cookcountyassessoril.gov/cook-county-property-tax-system",
			"https://www.cookcountyassessoril.gov/cook-county-township-assessors",
			"https://www.cookcountyassessoril.gov/assessment-calendar-and-deadlines",
			"https://www.cookcountyassessoril.gov/appeals",
			"https://www.cookcountyassessoril.gov/residential-appeals",
			"https://www.cookcountyboardofreview.com/about/frequently-asked-questions",
		},
		checked: time.Date(2026, time.December, 8, 0, 0, 0, 0, time.UTC),
	},
	{
		slug:   "after-you-file",
		body:   guideAfterBody,
		faqs:   4,
		faqSee: []string{"timeline"},
		sources: []string{
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-01/How%20to%20File%20an%20Appeal%2060db.pdf",
			"https://www.cookcountyboardofreview.com/residential-hearings",
			"https://www.cookcountyboardofreview.com/about/frequently-asked-questions",
			"https://www.cookcountyboardofreview.com/board-review-official-rules",
			"https://www.cookcountyboardofreview.com/how-present-case",
			"https://apps.cookcountyil.gov/BORDecisionSearch/",
			bor.ReReviewDatesURL,
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2025-06/ResultsDates_25.pdf",
			"https://www.cookcountyboardofreview.com/sites/g/files/ywwepo261/files/document/file/2026-08/2026TOWNSHIPOPEN-CLOSE.pdf",
			"https://ptab.illinois.gov/getStarted.html",
			"https://ptab.illinois.gov/filing.html",
			"https://www.cookcountyboardofreview.com/what-we-do/property-tax-appeal-board",
		},
		checked: time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC),
	},
	{
		slug: "missing-exemption",
		body: guideExemptionBody,
		sources: []string{
			"https://www.cookcountyassessoril.gov/certificates-error",
			"https://www.cookcountyboardofreview.com/about/frequently-asked-questions",
			"https://apps.cookcountyil.gov/BORDecisionSearch/",
		},
		checked: time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC),
	},
}

// Guides are the guide pages in English, in the index's order.
var Guides = GuidesIn(i18n.En)

// GuidesIn are the guide pages in language l, in the index's order.
func GuidesIn(l i18n.Lang) []Guide {
	out := make([]Guide, len(guideDefs))
	for i, d := range guideDefs {
		out[i] = d.in(l)
	}
	return out
}

// in is the guide with its words in language l.
func (d guideDef) in(l i18n.Lang) Guide {
	k := "guides." + strings.ReplaceAll(d.slug, "-", "_") + "."
	t := func(key string, args ...i18n.Arg) string { return i18n.T(l, k+key, args...) }
	g := Guide{Slug: d.slug, Outcome: d.outcome, Body: d.body(),
		Title: t("title"), H1: t("h1"), Desc: t("desc"), Crumb: t("crumb"), Short: t("short"), Answer: t("answer"),
		Checked: i18n.LongDate(l, d.checked), CheckedOn: d.checked}
	for i := 1; i <= d.faqs; i++ {
		n := "faq." + strconv.Itoa(i)
		q := QA{Q: t(n + ".q"), A: t(n+".a", i18n.A("days", bor.ReReviewDays))}
		if i <= len(d.faqSee) && d.faqSee[i-1] != "" {
			id := d.faqSee[i-1]
			q.See = "#" + id
			q.SeeTitle = i18n.T(l, "guide."+strings.ReplaceAll(d.slug, "-", "_")+"."+strings.ReplaceAll(id, "-", "_")+".title")
		}
		g.FAQ = append(g.FAQ, q)
	}
	for i, u := range d.sources {
		g.Sources = append(g.Sources, Source{t("source." + strconv.Itoa(i+1)), u})
	}
	return g
}

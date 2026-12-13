// Package views holds the site's templ components. Components take plain,
// pre-formatted data; package web does the formatting.
package views

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/internal/i18n"
)

// emailAttrs are the signup form's email field, marked invalid with errMsg.
// email is the address typed before an error, shown again so it can be
// corrected rather than retyped (#182).
func emailAttrs(errMsg, email string) templ.Attributes {
	a := templ.Attributes{"id": "email", "name": "email", "type": "email", "required": true,
		"autocomplete": "email", "placeholder": "you@example.com"}
	if email != "" {
		a["value"] = email
	}
	if errMsg != "" {
		a["aria-invalid"] = "true"
		a["aria-describedby"] = "email-error"
		a["autofocus"] = true
	}
	return a
}

// The email lists, as internal/signup names them (views can't import it).
const (
	reasonTownship = "township-opens"
	reasonCondo    = "condo-support"
	reasonLake     = "lake-township-opens"
)

// notifyAsk is a one-list form's label. remind is the township whose
// closing reminder the township list still sends, or "".
func notifyAsk(ctx context.Context, reason, remind string) string {
	switch {
	case reason == reasonTownship && remind != "":
		return T(ctx, "notify.ask.township_remind", i18n.A("township", remind))
	case reason == reasonTownship:
		return T(ctx, "notify.ask.township")
	case reason == reasonLake:
		return T(ctx, "notify.ask.lake")
	}
	return T(ctx, "notify.ask.other")
}

// notifyChoice is one list's checkbox in a form that offers two; remind as
// for notifyAsk.
func notifyChoice(ctx context.Context, reason, remind string) string {
	switch {
	case reason == reasonTownship && remind != "":
		return T(ctx, "notify.choice.township_remind", i18n.A("township", remind))
	case reason == reasonTownship:
		return T(ctx, "notify.choice.township")
	case reason == reasonCondo:
		return T(ctx, "notify.choice.condo")
	}
	return T(ctx, "notify.choice.other")
}

// notifySends says what each list sends, so nobody wonders which list they
// joined (#88).
func notifySends(ctx context.Context, reasons []string) string {
	s := T(ctx, "notify.sends.first")
	for _, r := range reasons {
		key := "notify.sends.other_of_two"
		switch {
		case r == reasonLake:
			key = "notify.sends.lake"
		case r == reasonTownship && len(reasons) == 1:
			key = "notify.sends.township"
		case r == reasonTownship:
			key = "notify.sends.township_of_two"
		case len(reasons) == 1:
			key = "notify.sends.other"
		case r == reasonCondo:
			key = "notify.sends.condo_of_two"
		}
		s += " " + T(ctx, key)
	}
	return s + " " + T(ctx, "notify.sends.last")
}

// NotifyChooseOne is the key of the two-list form's error when no list is
// ticked; it is about the boxes, not the address.
const NotifyChooseOne = "notify.error.choose_one"

// emailError is errMsg when it is about the address. The others (no list
// ticked, no township for the home) aren't, so the address isn't marked
// wrong and focus goes to the message (#182).
func emailError(ctx context.Context, errMsg string) string {
	if errMsg != T(ctx, "notify.error.address") {
		return ""
	}
	return errMsg
}

// notifyLabel names a NotifyCard by its heading, when it has one.
func notifyLabel(ctx context.Context, title string) templ.Attributes {
	if title == "" {
		// No heading to point at; the section still needs a name (#79).
		return templ.Attributes{"aria-label": T(ctx, "notify.region")}
	}
	return templ.Attributes{"aria-labelledby": "notify-h"}
}

// Site is shared by every page.
type Site struct {
	Dev          bool
	CSS          string // stylesheet URL with cache-busting hash
	Favicon      string // favicon URL, hashed the same way (/static is cached forever)
	ProSeWinRate float64
	ProSeAppeals int
	FirstYear    int
	LastYear     int
	// Lake is Lake County's official pages for its frame (LakeLayout); zero
	// while Lake is off.
	Lake LakeSources
}

// LakeSources are the Lake County Board of Review pages Lake's footer links:
// its filing dates and its rules, and the rules' year.
type LakeSources struct {
	DatesURL, RulesURL string
	RulesYear          int
}

func (s Site) WinRate() string { return fmt.Sprintf("%.0f%%", 100*s.ProSeWinRate) }

func (s Site) Years() string { return fmt.Sprintf("%d–%d", s.FirstYear, s.LastYear) }

// SearchFor is what the address search leads to: the home's check (the
// default everywhere) or, on the townships page, the home's township.
type SearchFor int

const (
	// ForHome sends a result to the home's guided check.
	ForHome SearchFor = iota
	// ForTownship sends a result to its township's page.
	ForTownship
)

// SearchParam is the query parameter that carries ForTownship through /search,
// with or without JavaScript ("find=township").
const SearchParam, SearchTownship = "find", "township"

// searchFieldAttrs are the search box's input attributes for the given mode.
// The elements a search box's typing fills (searchForm's target). Not
// "results": a guide's section has that id, and htmx fills the first match.
const (
	DropdownResults = "search-results"
	PageResults     = "page-results"
)

// searchMiss is what a search for f with no match says: a hint under 3
// characters, empty included (on /search only; the dropdown stays shut), a
// PIN's words for digits, else the address's.
func searchMiss(ctx context.Context, q string, f SearchFor, inPage bool) string {
	if utf8.RuneCountInString(q) < 3 {
		if inPage {
			return T(ctx, searchKey(ctx, f, "search.miss.short"))
		}
		return ""
	}
	// Every address starts with its house number, so a query that doesn't
	// is told to (#179).
	if t := strings.TrimLeft(q, " -#"); t == "" || t[0] < '0' || t[0] > '9' {
		return withQuery(T(ctx, searchKey(ctx, f, "search.miss.no_number"), typed), q)
	}
	digits := 0
	for _, r := range q {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == '-' || r == ' ':
		default:
			return withQuery(T(ctx, searchKey(ctx, f, "search.miss.address"), typed), q)
		}
	}
	switch digits {
	case 14: // 10 digits never get here: /search answers them first (ShortPIN)
		return withQuery(T(ctx, "search.miss.pin", typed), q)
	}
	return withQuery(TN(ctx, searchKey(ctx, f, "search.miss.digits"), digits, typed), q)
}

// typed holds the {q} slot of a search miss for withQuery: T decodes
// entities in what it returns, and what the reader typed must come back as
// typed.
var typed = i18n.A("q", "\x00")

// withQuery puts the reader's search text q into a miss T has worded.
func withQuery(s, q string) string { return strings.ReplaceAll(s, "\x00", q) }

func searchFieldAttrs(ctx context.Context, q string, autofocus bool, f SearchFor, target string) templ.Attributes {
	a := templ.Attributes{
		"id":               "q",
		"name":             "q",
		"type":             "search",
		"value":            q,
		"autocomplete":     "off",
		"autofocus":        autofocus,
		"placeholder":      T(ctx, "search.placeholder"),
		"aria-describedby": "q-help",
		"aria-controls":    target,
		"hx-get":           HrefString(ctx, "/search"),
		"hx-trigger":       "input changed delay:200ms, search",
		"hx-target":        "#" + target,
		"hx-sync":          "this:replace",
	}
	if f == ForTownship {
		// htmx sends only the input's own value on a GET; take the form's
		// hidden mode field along, as a plain submit does.
		a["hx-include"] = "closest form"
	}
	return a
}

// Match is a search result.
type Match struct {
	URL                        string // the home's check: /il/cook/check/{pin}, /il/lake/check/{pin}
	PIN, PINFmt, Address, City string
	County                     string   // "Lake County", when the search covers more than one county; else ""
	Unit                       string   // "Unit 203" in the reader's language; "" when not known
	Facts                      []string // its type, then size and bedrooms or year built ("Condo", "850 sq ft", "2 bedrooms")
	Township, TownshipURL      string   // "" when the parcel's township isn't known
}

// matchPlace is a result's city, and its county when the search covers
// more than one: "Barrington, Lake County". The same street address can be
// in two counties, so the county is what tells those rows apart, for
// everyone: it is in the row's text, so in the option's accessible name.
func matchPlace(ctx context.Context, m Match) string {
	switch {
	case m.County == "":
		return m.City
	case m.City == "":
		return m.County
	}
	return T(ctx, "search.in_county", i18n.A("city", m.City), i18n.A("county", m.County))
}

// Street is the result's street with its unit: "424 S Austin Blvd, Unit 1N".
func (m Match) Street() string {
	if m.Unit == "" {
		return m.Address
	}
	return m.Address + ", " + m.Unit
}

// ReportData is everything the report page shows.
type ReportData struct {
	BackTo                         string // the guided-check screen to return to
	FromFlow                       bool   // the reader came from a guided-check screen
	PIN, PINFmt, Address, Location string
	Year                           int
	Unsupported                    string
	// UnsupportedNamesType: Unsupported names the property's type ("We
	// can't check condos yet"), so it is the card's heading (#108).
	UnsupportedNamesType bool `json:"-"`
	// TaxExempt: the county lists the property as tax-exempt (class EX).
	// Its card heads with the engine's sentence and says the steps are for
	// taxable homes, with no "yet" and no way to filing steps (#192).
	TaxExempt bool `json:"-"`
	IsCondo   bool
	HasReport bool // an evidence report is offered (packet.Available)

	Verdict  string // strong | possible | weak
	Window   Window
	Headline string // step 1's sentence (#58)
	// HeadlineGap is the part of Headline drawn in the gap color ("45%
	// higher"); "" when the home isn't above similar homes.
	HeadlineGap string
	// GroupRate is step 1's past-appeal rate for homes in the same spot, the
	// only rate the page quotes (#83).
	GroupRate string
	Badge     string
	Reasons   []string
	// ReasonKeys are each reason's engine key (comps.Phrase), which
	// moreReasons picks by in any language.
	ReasonKeys []string `json:"-"`
	// TooFew: too few similar homes to compare.
	TooFew     bool `json:"-"`
	StageLabel string
	Mailed     bool

	SubjectBldgAVPerSF, MedianBldgAVPerSF string
	NumComps                              int
	SearchDesc                            string
	SubjectAV, UniformityAV               string
	SubjectBldgAV, SubjectLandAV          string
	Reduction                             string // "" when there is none
	Subject                               HomeRow
	Closest                               []HomeRow // the evidence report's homes (packet.Closest)
	ClosestLower                          string    // "2 of 3 assessed lower per sq ft than yours"
	Comps                                 []HomeRow
	OnFile                                []OnFileRow // the please-verify messages are on their rows
	Verify                                int         // how many rows ask the owner to verify
	Corrections                           []Correction
	CorrectionsChecked                    string // "November 30, 2026"
	Sales                                 []SaleRow
	Chart, ChartNarrow                    Chart
	Exemptions                            *Exemptions // nil without PTAXSIM data: the section isn't shown
	Disclaimer                            string
}

// OnFileRow is one row of "What the Assessor has on file".
type OnFileRow struct {
	Label    string
	Recorded string   // "Not on record" when missing
	Typical  string   // "–" when there are too few peers
	Compared string   // "20 of 30 similar homes"
	Verify   []string // please-verify messages for this row
}

// Correction is one published route in "How to correct a record".
type Correction struct {
	Name, Text, URL, LinkText string
}

// Exemptions is the "Exemptions on your tax bills" section.
type Exemptions struct {
	Years                 string // "2022–2025"
	Rows                  []ExemptionRow
	Missing               int // rows on record without a homeowner exemption
	Source                string
	CoEURL, ExemptionsURL string
	Note                  string // why the other exemptions aren't shown
	Others                []OtherExemption
	NoBill                bool // a year in the data has no bill for this PIN
	NotMain               bool // the homeowner said it wasn't their main home those years
	NotMainLine           bool // ...and there are several, so it's said once under the list
}

// ExemptionRow is one tax year. State is "on" (on the bill), "off" (bill on
// record, no homeowner exemption), "answered" (off, and the homeowner said it
// wasn't their main home that January 1) or "none" (no bill on record).
type ExemptionRow struct {
	Year, State, Label string
	Note, TaxNote      string
}

type OtherExemption struct{ Name, Who string }

// HomeRow is one line of the evidence grid. Characteristics are plain words;
// "" means not on record.
type HomeRow struct {
	Address, PIN, PINFmt                string
	Away, Class, Stories, Construction  string
	SqFt, YearBuilt, Beds, Baths        string
	Basement, Air, Fireplaces, Garage   string
	LandSqFt, BldgAV, LandAV, AV, PerSF string
	Differences                         string // the closest homes only
	InReport                            bool   // one of the evidence report's homes
}

type SaleRow struct{ Date, Price string }

// ChartLayout sizes a strip chart in viewBox units.
type ChartLayout struct {
	W, H, Left, Right, Base, Top float64
	DotR, RowGap, Font           float64
	Ticks                        int
}

func (l ChartLayout) ViewBox() string { return fmt.Sprintf("0 0 %.0f %.0f", l.W, l.H) }

// Chart is a strip plot of building AV per square foot.
type Chart struct {
	L                  ChartLayout
	Dots               []Dot
	SubjectX, MedianX  float64
	Ticks              []Tick
	SubjectLbl, MedLbl string
	MedAnchor          string // text-anchor for the median label
	MedLblX, MedLblY   float64

	// The gap: a bracket from the median to the home, drawn only when the
	// report states a gap.
	Gap     bool
	GapLbl  string // "+19% · $3.06 per sq ft"
	GapLblX float64
}

type Dot struct {
	X, Y     float64
	InReport bool // one of the evidence report's homes, drawn filled
	Title    string
}

type Tick struct {
	X     float64
	Label string
}

func px(v float64) string { return fmt.Sprintf("%.1f", v) }

// AppealsShort renders the self-filed appeal count, e.g. "82k".
func (s Site) AppealsShort() string {
	if s.ProSeAppeals < 1000 {
		return fmt.Sprint(s.ProSeAppeals)
	}
	return fmt.Sprintf("%dk", s.ProSeAppeals/1000)
}

// winRate is WinRate in the page's language.
func (s Site) winRate(ctx context.Context) string { return i18n.Pct(lang(ctx), s.ProSeWinRate) }

// appealsShort is AppealsShort in the page's language.
func (s Site) appealsShort(ctx context.Context) string {
	if s.ProSeAppeals < 1000 {
		return i18n.Num(lang(ctx), float64(s.ProSeAppeals))
	}
	return T(ctx, "home.stat.thousands", i18n.A("n", s.ProSeAppeals/1000))
}

// tooFew: a report with too few similar homes to compare has no chart, and
// its reasons are its whole result.
func tooFew(r ReportData) bool { return r.TooFew }

// moreReasons are the report's reasons that the result card doesn't already
// state. The card gives the value at the median rate when there is one (the
// engine's "Assessed at the median rate" reason, comps.decide), and otherwise
// the building's rate against the median (its first reason); the rest (a
// widened search, a thin match, past appeals) are left for the detail. The
// page quotes GroupRate, in step 1's words, instead of the engine's past
// rate. Reasons are told apart by their keys, the same in every language.
func moreReasons(r ReportData) []string {
	if tooFew(r) || len(r.Reasons) == 0 {
		return nil
	}
	start := 0
	if r.Reduction == "" {
		start = 1
	}
	var out []string
	for i := start; i < len(r.Reasons); i++ {
		if k := r.ReasonKeys[i]; k != "engine.reason.median_rate" && k != "engine.reason.past_rate" {
			out = append(out, r.Reasons[i])
		}
	}
	return out
}

// PastResults is the one caveat that follows a past-appeal rate, once per
// screen, on every page (#59; docs/writing.md).
const PastResults = "Past results for people who chose to appeal, not a prediction for any one home."

// Window is the township's Board of Review filing window.
type Window struct {
	State    string // open | upcoming | closed | unscheduled
	Text     string
	LinkText string
	LinkURL  string

	TownshipName, TownshipURL string // the township's page on this site, "" if unknown
}

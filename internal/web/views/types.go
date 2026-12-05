// Package views holds the site's templ components. Components take plain,
// pre-formatted data; package web does the formatting.
package views

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"
)

// emailAttrs are the signup form's email field, marked invalid with errMsg.
func emailAttrs(errMsg string) templ.Attributes {
	a := templ.Attributes{"id": "email", "name": "email", "type": "email", "required": true,
		"autocomplete": "email", "placeholder": "you@example.com"}
	if errMsg != "" {
		a["aria-invalid"] = "true"
		a["aria-describedby"] = "email-error"
	}
	return a
}

// notifyLabel names a NotifyCard by its heading, when it has one.
func notifyLabel(title string) templ.Attributes {
	if title == "" {
		return nil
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
func searchFieldAttrs(q string, autofocus bool, f SearchFor) templ.Attributes {
	a := templ.Attributes{
		"id":               "q",
		"name":             "q",
		"type":             "search",
		"value":            q,
		"autocomplete":     "off",
		"autofocus":        autofocus,
		"placeholder":      "e.g. 1234 W Main St",
		"aria-describedby": "q-help",
		"aria-controls":    "results",
		"hx-get":           "/search",
		"hx-trigger":       "input changed delay:200ms, search",
		"hx-target":        "#results",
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
	PIN, PINFmt, Address, City, Kind string
	Township, TownshipURL            string // "" when the parcel's township isn't known
}

// ReportData is everything the report page shows.
type ReportData struct {
	BackTo                         string // the guided-check screen to return to
	FromFlow                       bool   // the reader came from a guided-check screen
	PIN, PINFmt, Address, Location string
	Year                           int
	Unsupported                    string
	IsCondo                        bool

	Verdict    string // strong | possible | weak
	Window     Window
	Headline   string
	Badge      string
	Reasons    []string
	StageLabel string
	Mailed     bool

	SubjectBldgAVPerSF, MedianBldgAVPerSF string
	GapLabel                              string // "12% above" / "4% below"
	NumComps                              int
	SearchDesc                            string
	SubjectAV, UniformityAV               string
	SubjectBldgAV, SubjectLandAV          string
	Reduction                             string // "" when there is none
	Subject                               HomeRow
	Evidence                              []HomeRow
	Comps                                 []HomeRow
	OnFile                                []OnFileRow // the please-verify messages are on their rows
	Verify                                int         // how many rows ask the owner to verify
	Corrections                           []Correction
	CorrectionsChecked                    string // "November 30, 2026"
	Sales                                 []SaleRow
	ProSe, Attorney                       *NbhdRow
	SmallSample                           bool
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
}

// ExemptionRow is one tax year. State is "on" (on the bill), "off" (bill on
// record, no homeowner exemption) or "none" (no bill on record).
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
	Differences                         string // evidence comps only
	Evidence                            bool
}

type NbhdRow struct {
	WinRate, AvgCut, Years string
	Appeals                int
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
	Evidence bool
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

// TooFewBadge is the badge of a report with too few similar homes to
// compare: it has no chart, and its reasons are its whole result.
const TooFewBadge = "Too few similar homes"

func tooFew(r ReportData) bool { return r.Badge == TooFewBadge }

// moreReasons are the report's reasons that the result card doesn't already
// state. The card gives the value at the median rate when there is one (the
// engine's "Assessed at the median rate" reason, comps.decide), and otherwise
// the building's rate against the median (its first reason); the rest (a
// widened search, a thin match, past appeals) are left for the detail.
func moreReasons(r ReportData) []string {
	if tooFew(r) || len(r.Reasons) == 0 {
		return nil
	}
	rs := r.Reasons
	if r.Reduction == "" {
		rs = rs[1:]
	}
	var out []string
	for _, s := range rs {
		if !strings.HasPrefix(s, "Assessed at the median rate") && !isRate(s) {
			out = append(out, s)
		}
	}
	return out
}

// rateReasons are the reasons that quote a past reduction rate, which the
// page shows under past appeals. Each carries its own caveat (comps.decide).
func rateReasons(r ReportData) []string {
	var out []string
	for _, s := range r.Reasons {
		if isRate(s) {
			out = append(out, s)
		}
	}
	return out
}

func isRate(s string) bool { return strings.Contains(s, "got a reduction") }

// Window is the township's Board of Review filing window.
type Window struct {
	State    string // open | upcoming | closed | unscheduled
	Text     string
	LinkText string
	LinkURL  string

	TownshipName, TownshipURL string // the township's page on this site, "" if unknown
}

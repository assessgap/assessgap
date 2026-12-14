// Package county holds each county's profile: what differs between counties
// in data shape and procedure, above the comparison engine. The engine's half
// is comps.Scheme; the state's half is core/illinois.
// docs/design/multi-county.md explains the split and what is generalized.
package county

import (
	"strings"

	"github.com/assessgap/assessgap/core/comps"
	"github.com/assessgap/assessgap/core/illinois"
)

// Profile is one county.
type Profile struct {
	// ID names the county in code, data paths and URLs: "cook", "lake".
	ID string
	// State is its state's postal code in URLs: "il".
	State string
	// Name is how pages name it: "Cook County".
	Name string
	// Prefix is its pages' URL prefix, the state then the county: "/il/cook".
	// Every county's pages live under one, the same way (docs/dev/county-urls.md).
	Prefix string
	PIN    PINFormat
	Scheme comps.Scheme
	// Stages are the assessment stages a value passes through, in order.
	Stages []Stage
	// Bodies are where an owner can ask for a lower assessment, in order.
	Bodies []Body
	// Calendar says where the filing dates come from.
	Calendar string
}

// Stage is one published assessed value.
type Stage struct {
	Name string // how pages name it
	By   string // who sets it
}

// Body is one place to ask for a lower assessment.
type Body struct {
	Name   string
	Formal bool // a filed appeal with a decision, not an informal review
	URL    string
}

// PINFormat is how a county writes its parcel numbers.
type PINFormat struct {
	// Groups are the digits in each dash-separated group: Cook's
	// 13-28-100-027-0000 is 2, 2, 3, 3, 4.
	Groups []int
	// ShortSuffix, if set, completes a PIN typed without its last group:
	// Cook's 10-digit PIN is the parcel without a unit, "…0000". Only the
	// CLI reads it so: the website answers 10 digits as "not a full Cook
	// County PIN" (they may be Lake County's), web.Server.shortPIN.
	ShortSuffix string
}

// Path is the site path of the county's page p, which starts with "/" or
// "#", or is "" for the county's own landing page: Cook's Path("/townships")
// is "/il/cook/townships". Every URL of a county page is built with it.
func (p *Profile) Path(page string) string { return p.Prefix + page }

// Key is the county's prefix without the slash, "il/cook": its name in a
// database's build record (store.BuildInfo) and in the site's /version.
func (p *Profile) Key() string { return strings.TrimPrefix(p.Prefix, "/") }

// Counties are the counties the site knows, in the order pages list them.
// Which of them a server serves, and to whom, is the server's to decide
// (web's registry).
var Counties = []*Profile{&Cook, &Lake}

// IsCheckPath reports whether path is a home's check in any county:
// "/il/cook/check/…", "/il/lake/check/…". Those pages name a home, so the
// site keeps them out of search engines and out of htmx's history.
func IsCheckPath(path string) bool {
	for _, c := range Counties {
		if path == c.Path("/check") || strings.HasPrefix(path, c.Path("/check/")) {
			return true
		}
	}
	return false
}

// Digits is how many digits a full PIN has.
func (f PINFormat) Digits() int {
	n := 0
	for _, g := range f.Groups {
		n += g
	}
	return n
}

// Valid reports whether p is a full PIN in this format, digits only.
func (f PINFormat) Valid(p string) bool {
	if len(p) != f.Digits() {
		return false
	}
	for _, r := range p {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Parse recognizes a PIN typed with or without dashes or spaces.
func (f PINFormat) Parse(q string) (string, bool) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(q) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == ' ':
		default:
			return "", false
		}
	}
	d := b.String()
	if f.ShortSuffix != "" && len(d)+len(f.ShortSuffix) == f.Digits() {
		d += f.ShortSuffix
	}
	return d, f.Valid(d)
}

// Format writes a full PIN with dashes, and anything else as is.
func (f PINFormat) Format(p string) string {
	if !f.Valid(p) {
		return p
	}
	parts := make([]string, 0, len(f.Groups))
	for _, g := range f.Groups {
		parts = append(parts, p[:g])
		p = p[g:]
	}
	return strings.Join(parts, "-")
}

// Cook is Cook County as the site has always served it.
var Cook = Profile{
	ID:     "cook",
	State:  "il",
	Name:   "Cook County",
	Prefix: "/il/cook",
	PIN:    PINFormat{Groups: []int{2, 2, 3, 3, 4}, ShortSuffix: "0000"},
	Scheme: comps.Cook,
	Stages: []Stage{
		{"Mailed", "the Cook County Assessor"},
		{"Certified", "the Cook County Assessor, after its appeals"},
		{"Board final", "the Cook County Board of Review"},
	},
	Bodies: []Body{
		{"Cook County Assessor's Office", true, "https://www.cookcountyassessoril.gov/"},
		{"Cook County Board of Review", true, "https://www.cookcountyboardofreview.com/"},
		{"Illinois Property Tax Appeal Board", true, illinois.PTABURL},
	},
	Calendar: "core/bor (the Board's posted township groups) and core/assessor",
}

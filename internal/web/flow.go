package web

import (
	"github.com/assessgap/assessgap/internal/county"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/mail"
	"github.com/assessgap/assessgap/internal/packet"
	"github.com/assessgap/assessgap/internal/signup"
	"github.com/assessgap/assessgap/internal/web/views"
)

// The guided check walks a homeowner from the result to a filed appeal, one
// short screen at a time. Every screen is the published procedure plus facts
// about the home, never a verdict: a home above similar homes gets the path
// to a packet and the filing steps; any other home gets the checks that can
// lower a bill whatever the comparison says, and the filing steps only if
// they choose to look.

// answers are the guided check's yes/no answers, carried in the URL from
// screen to screen. Nothing is stored, and the request log records the path
// without the query.
type answers struct {
	rec   string   // the recorded details look right: "yes", "no" or "" (not asked)
	wrong []string // which details don't, as packet.RecordDetails keys
	home  string   // lived here on January 1 of a year whose bill shows no homeowner exemption
}

func parseAnswers(q url.Values) answers {
	var a answers
	yesNo := func(v string) string {
		if v == "yes" || v == "no" {
			return v
		}
		return ""
	}
	a.rec, a.home = yesNo(q.Get("rec")), yesNo(q.Get("home"))
	if a.rec == "no" {
		for _, d := range packet.RecordDetails {
			if slices.Contains(q["wrong"], d.Key) {
				a.wrong = append(a.wrong, d.Key)
			}
		}
	}
	return a
}

// query is the answers as a query string, "" for none.
func (a answers) query() string {
	v := url.Values{}
	if a.rec != "" {
		v.Set("rec", a.rec)
	}
	for _, w := range a.wrong {
		v.Add("wrong", w)
	}
	if a.home != "" {
		v.Set("home", a.home)
	}
	if len(v) == 0 {
		return ""
	}
	return "?" + v.Encode()
}

func (a answers) owner() packet.Owner {
	return packet.Owner{RecordWrong: a.rec == "no", Mismatched: a.wrong, LivedHere: a.home == "yes"}
}

// What kind of path a home gets.
const (
	pathAbove       = iota // the two upper tiers: the full path to filing
	pathOther              // in line, below, too few, or above without enough homes assessed lower
	pathUnsupported        // condos, 2–6 flats and other properties we can't compare
)

// Screens, by the last segment of their path ("" is /check/{pin}).
const (
	screenStand  = ""
	screenChecks = "checks"
	screenPacket = "packet"
	screenFile   = "file"
	screenAfter  = "after"
)

// screenLabels are each screen's catalog key.
var screenLabels = map[string]string{
	screenStand: "flow.screen.stand", screenChecks: "flow.screen.checks", screenPacket: "flow.screen.packet",
	screenFile: "flow.screen.file", screenAfter: "flow.screen.after",
}

type flow struct {
	l       i18n.Lang // the page's language
	r       *comps.Report
	unit    string // the unit the build stored for the home (storedUnit)
	st      bor.Status
	a       answers
	path    int
	report  bool     // the home has an evidence report (packet.Available)
	missing []string // tax years whose bill shows no homeowner exemption
	// assessor states the township's Assessor window while it's open.
	assessor string
	// evidenceDue: the township's evidence deadline is posted and hasn't
	// passed, so the screens can state it, even a few days after it closed.
	evidenceDue bool
	// exempt: the county lists the property as tax-exempt (class EX). Its
	// check is step 1 alone: no filing steps, no signup for a property type
	// we'll never check (#192).
	exempt bool
}

func newFlow(l i18n.Lang, r *comps.Report, now time.Time, a answers) flow {
	town := ""
	if t, ok := bor.LookupTownship(r.Township); ok {
		town = t
	}
	f := flow{l: l, r: r, st: bor.StatusOf(town, now), a: a, missing: packet.MissingYears(r.Exemptions), report: packet.Available(r)}
	if town != "" {
		f.assessor = assessorSentence(l, town, now)
	}
	if f.st.State != bor.Unscheduled {
		f.evidenceDue = bor.EvidenceAhead(f.st.Group, now)
	}
	switch {
	case r.Unsupported != "" || r.Subject == nil || r.Stats == nil:
		f.path = pathUnsupported
		f.exempt = r.Class == "EX"
	case r.Verdict != comps.Weak && !r.Stats.TooFewToCompare():
		f.path = pathAbove
	default:
		f.path = pathOther
	}
	return f
}

// t is the catalog message key in the flow's language.
func (f flow) t(key string, args ...i18n.Arg) string { return i18n.T(f.l, key, args...) }

// tn is t's plural form for count n, with n as its {n} slot.
func (f flow) tn(key string, n int, args ...i18n.Arg) string {
	return i18n.TN(f.l, key, n, args...)
}

// screens are the numbered screens of this home's path. File and After are
// on the path only for a home with an evidence report; the others reach them
// from "If you decide to appeal".
func (f flow) screens() []string {
	switch {
	case f.exempt:
		return []string{screenStand}
	case f.path == pathAbove:
		return []string{screenStand, screenChecks, screenPacket, screenFile, screenAfter}
	case f.hasChecks():
		return []string{screenStand, screenChecks, screenPacket}
	default:
		return []string{screenStand, screenPacket}
	}
}

// answered: every question the checks asked has an answer.
func (f flow) answered() bool {
	return (f.path == pathUnsupported || f.a.rec != "") && (len(f.missing) == 0 || f.a.home != "")
}

// hasChecks: there's a question to ask. A supported home always has its
// record to confirm; any home may have a bill without the exemption.
func (f flow) hasChecks() bool { return f.path != pathUnsupported || len(f.missing) > 0 }

// url is a screen's path with the answers: an English path, which the
// shared link components (and the redirect) put in the page's language.
func (f flow) url(screen string) string {
	p := county.Cook.Path("/check/") + f.r.PIN
	if screen != "" {
		p += "/" + screen
	}
	return p + f.a.query()
}

// flowName is how the guided check names a home: its address (homeAddress,
// with unit the stored one), or "PIN 13-…" when there's none.
func flowName(l i18n.Lang, r *comps.Report, unit string) string {
	if n := homeAddress(l, r.Address, cookUnits(r.Class), unit); n != "" {
		return n
	}
	return i18n.T(l, "flow.name_pin", i18n.A("pin", format.PIN(r.PIN)))
}

// noReportWhy is why a home has no evidence report, in step 1's words.
func noReportWhy(l i18n.Lang, r *comps.Report) string {
	if r.Unsupported != "" {
		return phraseText(l, r.UnsupportedPhrase)
	}
	return tooFewSentence(l)
}

// label is a screen's name: the packet screen is "What you can do" off the
// full path.
func (f flow) label(screen string) string {
	if f.path != pathAbove && screen == screenPacket {
		return f.t("flow.screen.packet_other")
	}
	return f.t(screenLabels[screen])
}

func (f flow) head(screen, back string) views.FlowHead {
	h := views.FlowHead{PIN: f.r.PIN, Name: flowName(f.l, f.r, f.unit), Back: back,
		Details: county.Cook.Path("/check/") + f.r.PIN + "/details?from=" + url.QueryEscape(f.url(screen)), Label: f.label(screen)}
	ss := f.screens()
	if len(ss) == 1 {
		return h // one screen: no "Step 1 of 1" and no step bar
	}
	if i := slices.Index(ss, screen); i >= 0 {
		h.Step, h.Total = i+1, len(ss)
	} else if screen == screenFile || screen == screenAfter {
		// Off the numbered path, reached from "If you decide to appeal": say
		// so in place of a step count, rather than nothing after "Step 3 of
		// 3" (#56).
		h.Optional = f.t("flow.optional")
	}
	for _, sc := range ss {
		h.Steps = append(h.Steps, f.label(sc))
	}
	return h
}

// next is the screen after this one on the path.
func (f flow) next(screen string) string {
	ss := f.screens()
	if i := slices.Index(ss, screen); i >= 0 && i+1 < len(ss) {
		return f.url(ss[i+1])
	}
	return ""
}

// back is the screen before this one: on the path, or for File and After
// off it, the screen that links to them.
func (f flow) back(screen string) string {
	ss := f.screens()
	if i := slices.Index(ss, screen); i > 0 {
		return f.url(ss[i-1])
	}
	switch screen {
	case screenFile:
		return f.url(screenPacket)
	case screenAfter:
		return f.url(screenFile)
	}
	return ""
}

func (f flow) stand() views.Stand {
	r := f.r
	v := views.Stand{FlowHead: f.head(screenStand, "/"), Status: f.status(), Assessor: f.assessor}
	v.BackText = f.t("flow.stand.back") // its Back leaves the check (#63)
	v.Next = f.next(screenStand)
	v.NextText = f.t("flow.stand.next")
	switch {
	case f.exempt:
		// Facts only: what the county lists, and that the steps here are for
		// taxable homes. No filing path, no window or signup, no word on
		// exemptions themselves (#192). One way onward, so no Back beside it.
		v.Pre = phraseText(f.l, r.UnsupportedPhrase)
		v.Detail = f.t("flow.stand.exempt_detail")
		v.Status, v.Assessor = views.FlowStatus{}, ""
		v.Back, v.BackText = "", ""
		v.Next, v.NextText = "/", f.t("flow.another")
		return v
	case f.path == pathUnsupported:
		v.Pre = phraseText(f.l, r.UnsupportedPhrase)
		// Only promises we keep (launch gate 2): no word on when condos come,
		// and what the check does for them today.
		if r.Class == "299" && r.Exemptions != nil {
			v.Detail = f.t("flow.stand.condo_detail")
		}
		v.NextText = f.t("flow.stand.next_unsupported")
		return v
	}
	st := r.Stats
	if st.TooFewToCompare() {
		v.Pre = tooFewSentence(f.l)
		if len(r.Reasons) > 0 {
			v.Detail = reasonText(f.l, r, 0)
		}
		return v
	}
	v.Pre, v.Gap, v.Post = headlineParts(f.l, st)
	v.Fact = badge(f.l, r) + "."
	// The gap color marks only a gap above similar homes, as on the report.
	gap := !comps.InLine(st.PctAboveMedian) && st.PctAboveMedian > 0
	v.HasChart = true
	v.Chart = newChart(f.l, *r.Subject, r.Comps, nil, st.MedianBldgAVPerSF, st.PctAboveMedian, gap, narrowChart)
	v.Rate = groupRate(f.l, st)
	return v
}

// status is the township's Board of Review window on step 1 (launch gate 1):
// open with the last day to file, opening dates, not posted, or closed, from
// bor alone. A window that isn't open gets the one email form, on File it
// (#88). Empty when the township isn't one of the 38.
func (f flow) status() views.FlowStatus {
	s := views.FlowStatus{Text: windowSentence(f.l, f.st), State: f.st.State.Slug()}
	switch {
	case s.Text == "":
		return s
	// Pre-registering is said only on File it, beside the portal's link (#163):
	// here it had no link and read as a step required now.
	case f.st.State == bor.Unscheduled, f.st.State == bor.Upcoming:
		s.LinkText = f.t("flow.status.email_opens")
	case f.st.State == bor.Closed:
		s.LinkText = f.t("flow.status.email_opens_again")
	}
	if s.LinkText != "" {
		s.LinkURL = f.url(screenFile)
	}
	return s
}

// detailNames are the record question's checkbox labels, by
// packet.RecordDetails key (sqft, year, beds, baths): catalog keys
// "flow.checks.detail.<key>". fixDetail names one in the middle of a sentence:
// "flow.fix.detail.<key>".

// flaggedNames are the engine's please-verify fields that the record
// question covers, in its words: catalog keys.
var flaggedNames = map[string]string{"bldg_sf": "flow.checks.flagged.size", "beds": "flow.checks.flagged.beds", "fbath": "flow.checks.flagged.baths"}

func (f flow) checks() views.Checks {
	v := views.Checks{FlowHead: f.head(screenChecks, f.back(screenChecks)), Action: county.Cook.Path("/check/") + f.r.PIN + "/" + screenPacket}
	if f.path != pathUnsupported {
		h := *f.r.Subject
		v.Record = f.t("flow.checks.record", i18n.A("sqft", i18n.Num(f.l, h.BldgSF)), i18n.A("year", f.yearText(h.YearBuilt)),
			i18n.A("rooms", windowList(f.l, append([]string{f.tn("flow.checks.bedrooms", h.Beds)}, f.bathsText(h)...))))
		v.RecordYes, v.RecordNo = f.a.rec == "yes", f.a.rec == "no"
		for _, d := range packet.RecordDetails {
			v.Details = append(v.Details, views.CheckDetail{Key: d.Key, Name: f.t("flow.checks.detail." + d.Key), Value: f.detailValue(d.Key, h),
				Checked: slices.Contains(f.a.wrong, d.Key)})
		}
		for _, fl := range f.r.Flags {
			if n, ok := flaggedNames[fl.Field]; ok {
				v.Flagged = f.t("flow.checks.flagged", i18n.A("detail", f.t(n)))
				if fl.Field == "fbath" && h.FullBaths == 0 {
					v.Flagged = f.t("flow.checks.flagged_no_full_bath")
				}
				break
			}
		}
	}
	if len(f.missing) > 0 {
		v.ExemptLead = f.tn("flow.checks.exempt_lead", len(f.missing), i18n.A("years", windowList(f.l, f.missing)))
		switch len(f.missing) {
		case 1:
			v.ExemptQ = f.t("flow.checks.exempt_q.one")
		case 2:
			v.ExemptQ = f.t("flow.checks.exempt_q.two")
		default:
			v.ExemptQ = f.t("flow.checks.exempt_q.many")
		}
		v.HomeYes, v.HomeNo = f.a.home == "yes", f.a.home == "no"
	} else {
		v.ExemptOK = exemptOK(f.l, f.r.Exemptions)
	}
	// Round 1: a 71-year-old asked why the senior exemption wasn't mentioned.
	// No surface shows those (comps.ExemptionsNote); point to where they are.
	if f.r.Exemptions != nil {
		v.OthersURL = comps.ExemptionsURL
	}
	return v
}

// exemptOK says every bill on record has the homeowner exemption; "" when
// there's no bill on record or the data isn't loaded.
func exemptOK(l i18n.Lang, x *comps.Exemptions) string {
	if x == nil {
		return ""
	}
	for _, y := range x.Years {
		if y.OnRecord {
			return i18n.T(l, "flow.checks.exempt_ok", i18n.A("first", x.FirstYear), i18n.A("last", x.LastYear))
		}
	}
	return ""
}

// detailValue is packet.RecordDetails' value for key in the flow's
// language: "1,080 sq ft", "1925", "3", "1 full, 1 half".
func (f flow) detailValue(key string, h comps.Home) string {
	switch key {
	case "sqft":
		return f.t("flow.checks.value.sqft", i18n.A("sqft", i18n.Num(f.l, h.BldgSF)))
	case "year":
		if h.YearBuilt <= 0 {
			return f.t("flow.checks.value.year_unknown")
		}
		return strconv.Itoa(h.YearBuilt)
	case "beds":
		return strconv.Itoa(h.Beds)
	case "baths":
		if h.HalfBaths == 0 {
			return f.t("flow.checks.value.baths_full", i18n.A("full", h.FullBaths))
		}
		return f.t("flow.checks.value.baths", i18n.A("full", h.FullBaths), i18n.A("half", h.HalfBaths))
	}
	return ""
}

func (f flow) yearText(y int) string {
	if y <= 0 {
		return f.t("flow.checks.year_unknown")
	}
	return strconv.Itoa(y)
}

// bathsText is the bathrooms as a homeowner counts them: "2 full bathrooms",
// "1 half bathroom", not "2.5 bathrooms" (#60).
func (f flow) bathsText(h comps.Home) []string {
	full := f.t("flow.checks.no_full_bath")
	if h.FullBaths > 0 {
		full = f.tn("flow.checks.full_baths", h.FullBaths)
	}
	if h.HalfBaths > 0 {
		return []string{full, f.tn("flow.checks.half_baths", h.HalfBaths)}
	}
	return []string{full}
}

// fixes are the checklist items the answers call for: the published route
// for each "no".
func (f flow) fixes() []views.Todo {
	var out []views.Todo
	if f.a.rec == "no" && f.path != pathUnsupported {
		// The Assessor's route, any time of year, then the Board's while the
		// township is open, each as its page words it (bor.CorrectionRoutes).
		what, verb := f.t("flow.fix.record.details"), "flow.fix.record.text_many"
		var named []string
		for _, k := range f.a.wrong {
			named = append(named, f.t("flow.fix.detail."+k))
		}
		if len(named) > 0 {
			what = windowList(f.l, named)
		}
		// One detail named in the singular: size or year built.
		if len(f.a.wrong) == 1 && (f.a.wrong[0] == "sqft" || f.a.wrong[0] == "year") {
			verb = "flow.fix.record.text_one"
		}
		w := i18n.A("what", what)
		out = append(out, views.Todo{Title: f.t("flow.fix.record.title", w),
			Text:     f.t(verb, w) + " " + f.t("flow.route.assessor.text"),
			Notes:    sizeOnly(f.a.wrong, f.t("flow.route.board.text")),
			LinkText: f.t("flow.route.assessor.link"), LinkURL: bor.CorrectionRoutes[0].URL, External: true})
	}
	if f.a.home == "yes" && len(f.missing) > 0 {
		out = append(out, views.Todo{Title: f.t("flow.fix.exempt.title"),
			Text:  f.exemptText(),
			Notes: f.taxNotes(), LinkText: f.t("flow.fix.exempt.link"), LinkURL: f.r.Exemptions.URL, External: true})
	}
	return out
}

// sizeOnly keeps the Board's route, whose evidence is for square footage,
// for an answer that names the size or names nothing.
func sizeOnly(wrong []string, text string) []string {
	if len(wrong) == 0 || slices.Contains(wrong, "sqft") {
		return []string{text}
	}
	return nil
}

// exemptText is the Certificate of Error item. One answer covers every year
// without the exemption, so it says the route is for the years they lived
// here, not all of them (round 1: a "yes" read as a claim for every year).
func (f flow) exemptText() string {
	if len(f.missing) == 1 {
		return f.t("flow.fix.exempt.text_one", i18n.A("year", f.missing[0]))
	}
	return f.t("flow.fix.exempt.text_many", i18n.A("years", windowList(f.l, f.missing)))
}

// taxNotes are the engine's sentences on what the usual exemption came to in
// tax, for each year without one: the full report's words.
func (f flow) taxNotes() []string {
	var out []string
	for _, y := range f.r.Exemptions.Years {
		if y.OnRecord && !y.Homeowner && y.TaxNote != "" {
			out = append(out, phraseText(f.l, y.TaxNotePhrase))
		}
	}
	return out
}

func (f flow) packet() views.Packet {
	r := f.r
	v := views.Packet{FlowHead: f.head(screenPacket, f.back(screenPacket)), Next: f.next(screenPacket)}
	fixes := f.fixes()
	if slices.Contains(f.a.wrong, "sqft") && f.path != pathUnsupported {
		v.Note = f.t("flow.packet.size_note", i18n.A("sqft", i18n.Num(f.l, r.Subject.BldgSF)))
	}
	if f.path == pathAbove {
		v.Above = true
		// A list of what goes with the appeal, not a checklist: the site can't
		// know a photo was taken, and ticks that save and gate nothing read as
		// a task the site is waiting on (2026-12-04 flow-ux round 1). The PDF
		// is the one item the site can hand over, so it's the one action.
		v.Intro = f.t("flow.packet.intro") + " " + f.whenToUpload()
		v.Todos = []views.Todo{f.reportTodo(),
			{Title: f.t("flow.packet.photo.title"),
				Text: f.t("flow.packet.photo.text")},
			{Title: f.t("flow.packet.statement.title"),
				Text:     f.t("flow.packet.statement.text"),
				LinkText: f.t("flow.packet.statement.link"), LinkURL: county.Cook.Path("/guides/written-statement")},
		}
		if text := f.purchase(); text != "" {
			// The intro names everything the list asks for.
			v.Intro = f.t("flow.packet.intro_purchase") + " " + f.whenToUpload()
			v.Todos = append(v.Todos, views.Todo{Title: f.t("flow.packet.purchase.title"), Text: text,
				LinkText: f.t("flow.packet.purchase.link"), LinkURL: bor.RulesURL, External: true})
		}
		// Round 2: a missed exemption in the same list read as a fourth
		// appeal task. It's a separate filing with the Assessor.
		v.Also = fixes
		v.NextText = f.t("flow.packet.next")
		return v
	}
	v.Intro = f.recap()
	v.Todos = fixes
	if len(fixes) == 0 {
		switch {
		case f.report && f.answered():
			v.Nothing = f.t("flow.packet.nothing")
		case len(f.missing) == 0:
			// A home we can't compare, or checks left unanswered: state only
			// what the bills show, never "nothing to fix" under "we can't
			// check" or "too few to compare" (#108).
			v.Nothing = exemptOK(f.l, r.Exemptions)
		}
	}
	v.Window = windowSentence(f.l, f.st)
	v.Assessor = f.assessor
	v.FileURL, v.FileLink = f.url(screenFile), f.t("flow.packet.file_link")
	if f.path == pathUnsupported {
		// Rule 1 (bor-filing-facts §3); comparables optional (§5). The email
		// signup is on How to file, one form for both lists (#88).
		v.FileText = f.t("flow.packet.file_text_unsupported")
		// The one email form is there now, so the link says so (persona read).
		v.FileLink = f.t("flow.packet.file_link_email")
		return v
	}
	v.FileText = f.t("flow.packet.file_text")
	if f.report {
		// Offered beside the filing steps, not as a step of its own: for a
		// home in line or below, the report is there if they choose to appeal (#57).
		v.Report = f.reportTodo()
	}
	return v
}

// reportTodo is the evidence report, offered to every home with one
// (packet.Available).
func (f flow) reportTodo() views.Todo {
	t := views.Todo{Title: f.t("flow.report.title"),
		Text: f.t("flow.report.text", i18n.A("closest", closest(f.l, len(packet.Closest(f.r)))),
			i18n.A("lower", f.closestLower())),
		LinkText: f.t("flow.report.link"), LinkURL: county.Cook.Path("/check/") + f.r.PIN + "/report.pdf" + f.a.query(), Download: true}
	if f.a.rec == "no" || (f.a.home == "yes" && len(f.missing) > 0) {
		t.Text += " " + f.t("flow.report.answers")
	}
	return t
}

// purchase is Board Rule 18 for a home with a recorded sale in its window,
// measured from the lien date of the tax year the Board's session hears,
// never from today: "" for any other home, which the guides cover (#183).
// The evidence report's steps page doesn't repeat it: with the exemption
// step it already fills the page.
func (f flow) purchase() string {
	sale, ok := recentPurchase(f.r.Sales, bor.SessionYear)
	if !ok {
		return ""
	}
	return f.t("flow.packet.purchase.text", i18n.A("date", i18n.LongDate(f.l, sale)),
		i18n.A("lien", i18n.LongDate(f.l, bor.LienDate(bor.SessionYear))))
}

// recentPurchase is the newest recorded sale in Board Rule 18's window for
// tax year year (bor.Rule18), and whether there is one. A sale whose date
// doesn't parse counts as none: the window is never guessed. Recorded sales
// leave some transfers out (build.sql's filters), so no sale here doesn't
// mean no purchase.
func recentPurchase(sales []comps.Sale, year int) (time.Time, bool) {
	var newest time.Time
	for _, s := range sales {
		t, err := time.Parse(time.DateOnly, s.Date)
		if err == nil && bor.Rule18(t, year) && t.After(newest) {
			newest = t
		}
	}
	return newest, !newest.IsZero()
}

// whenToUpload is when the photo and statement go in, by the township's
// window: after filing while it's open, otherwise the window itself.
func (f flow) whenToUpload() string {
	switch {
	case f.st.State == bor.Open && f.st.Group != nil:
		return f.t("flow.packet.upload_open", i18n.A("date", i18n.LongDate(f.l, f.st.Group.EvidenceDue)))
	case f.st.State == bor.Upcoming && f.st.Group != nil:
		return f.t("flow.packet.upload_upcoming", i18n.A("open", i18n.LongDate(f.l, f.st.Group.Open)),
			i18n.A("evidence", i18n.LongDate(f.l, f.st.Group.EvidenceDue)))
	}
	if w := windowSentence(f.l, f.st); w != "" {
		return w
	}
	return f.t("flow.packet.upload_later")
}

// recap is step 1's sentence, repeated where a short path ends.
func (f flow) recap() string {
	s := f.stand()
	return strings.TrimSpace(s.Pre + s.Gap + s.Post)
}

// closestLower says how many of the evidence report's homes are assessed
// lower per sq ft, so a home below its neighbors isn't left to guess that its
// report's homes are assessed higher (2026-12-07 persona read, #57).
func (f flow) closestLower() string { return closestLower(f.l, f.r) }

// closestLower is the flow's sentence part for any report: the packet step,
// File it and the details page say it the same way (#140).
func closestLower(l i18n.Lang, r *comps.Report) string {
	cs := packet.Closest(r)
	n := 0
	for _, c := range cs {
		if c.BldgAVPerSF < r.Subject.BldgAVPerSF {
			n++
		}
	}
	// "0 of 3 assessed lower" read as a puzzle to a home below its neighbors
	// (2026-12-08 persona read): say none or all outright.
	switch {
	case n == 0:
		return i18n.T(l, "flow.closest_lower.none")
	case n == len(cs) && n > 1:
		return i18n.T(l, "flow.closest_lower.all", i18n.A("n", n))
	}
	return i18n.T(l, "flow.closest_lower.some", i18n.A("n", n), i18n.A("total", len(cs)))
}

// closest is the evidence report's list: the most similar homes, lower and
// higher alike, not all of the similar homes (round 1: "27 of 30 lower" next
// to "6 homes" read as a mismatch).
func closest(l i18n.Lang, n int) string {
	return i18n.TN(l, "flow.closest", n)
}

func (f flow) file() views.File {
	st := f.st
	v := views.File{FlowHead: f.head(screenFile, f.back(screenFile)), Window: windowSentence(f.l, st), Assessor: f.assessor, Open: st.State == bor.Open,
		PINFmt: format.PIN(f.r.PIN), CopyPIN: f.r.PIN, HasEvidence: f.report,
		PortalText: f.t("flow.file.portal"), PortalURL: bor.PortalURL, Next: f.url(screenAfter), NextText: f.t("flow.file.next")}
	if v.Window == "" {
		v.Window = f.t("flow.file.window_unknown")
	}
	evidence := f.t("flow.file.evidence_deadline")
	byDate := func(t time.Time) string { return f.t("flow.file.evidence_by", i18n.A("date", i18n.LongDate(f.l, t))) }
	// Until the Board posts the township's dates there is no deadline to
	// state, so the upload step says where it will be posted (#141).
	posted := false
	dates := false // the township's dates by email
	switch st.State {
	case bor.Open:
		v.StepsLead = f.t("flow.file.lead_open")
		v.PortalText = f.t("flow.file.portal_open")
		evidence = byDate(st.Group.EvidenceDue)
		posted = true
		v.Due = f.t("flow.file.due_open", i18n.A("evidence", evidence))
		dates = true // its dates by email, and a reminder before it closes
	case bor.Upcoming:
		v.StepsLead = f.t("flow.file.lead_opens")
		dates = true
		evidence = byDate(st.Group.EvidenceDue)
		posted = true
		v.Due = f.t("flow.file.due", i18n.A("evidence", evidence))
	case bor.Closed:
		v.StepsLead = f.t("flow.file.lead_opens_again")
		v.Wait = f.t("flow.file.wait_closed")
		dates = true
		if f.evidenceDue {
			// Closed days ago: appeals filed in time still upload until then.
			evidence = byDate(st.Group.EvidenceDue)
			posted = true
			v.Due = f.t("flow.file.due_closed", i18n.A("evidence", evidence))
		}
	default:
		v.StepsLead = f.t("flow.file.lead_opens")
		// The Board's FAQ words (bor-filing-facts §1, §6): it opens a township
		// "after the Assessor has assessed each property in the township", and
		// "you can pre-register before your township opens" (#163).
		v.Wait = f.t("flow.file.wait_not_posted")
		v.PortalText = f.t("flow.file.portal_preregister")
		dates = st.Township != ""
	}
	// One form for every list this home can join (#88): its township's dates,
	// and for a property we can't check yet, when we can.
	if dates {
		v.NotifyReasons = append(v.NotifyReasons, signup.TownshipOpens)
		// Its dates are on this screen already: while the "7 days left" email
		// is still to come, the form names that instead (#206).
		v.NotifyRemind = notifyRemind(st)
	}
	if f.path == pathUnsupported {
		v.NotifyReasons = append(v.NotifyReasons, propertyReason(f.r.Class))
	}
	comparables := f.t("flow.file.comparables")
	var pins []string
	// Rule 14: a brief with a color photo of the front, from the last 12
	// months. Homes off the full path haven't seen the packet screen that
	// says so, so they get the whole description (#57 review).
	upload := "flow.file.upload_full"
	if f.path == pathAbove {
		upload = "flow.file.upload_short"
	}
	if v.HasEvidence {
		comparables = f.t("flow.file.comparables_report", i18n.A("lower", f.closestLower()))
		for _, c := range packet.Closest(f.r) {
			pins = append(pins, format.PIN(c.PIN))
		}
		upload += "_report"
	}
	// The Board's "How to File an Appeal Online", in order (bor-filing-facts §2, §5, §7).
	v.Steps = []views.FileStep{
		{Text: f.t("flow.file.step.choose"), Value: f.t("flow.file.step.choose_value"), After: f.t("flow.file.step.choose_after")},
		{Text: f.t("flow.file.step.type"), Value: f.t("flow.file.step.type_value"), After: f.t("flow.file.step.type_after")},
		{Text: f.t("flow.file.step.pin"), Value: v.PINFmt, Copy: true},
		{Text: f.t("flow.file.step.attorney"), Value: f.t("flow.file.step.attorney_value")},
		{Text: f.t("flow.file.step.appellant"), Value: f.t("flow.file.step.appellant_value"), After: f.t("flow.file.step.appellant_after")},
		{Text: f.t("flow.file.step.comparables"), Value: f.t("flow.file.step.comparables_value"), After: comparables, PINs: pins},
		{Text: f.t("flow.file.step.submit"), After: f.t("flow.file.step.submit_after")},
		{Text: f.t(upload, i18n.A("evidence", evidence)), After: f.condoPhoto(), LinkText: f.t("flow.file.step.upload_link"), LinkURL: county.Cook.Path("/guides/written-statement")},
	}
	if text := f.purchase(); text != "" && f.path != pathAbove {
		// Off the full path there is no list of what to bring, so Rule 18
		// goes with the upload; on it, the packet's list says it.
		up := &v.Steps[len(v.Steps)-1]
		up.After = strings.TrimSpace(up.After + " " + text)
	}
	if !posted {
		// bor-filing-facts §5: each group's deadline is in the Board's dates.
		up := &v.Steps[len(v.Steps)-1]
		up.After = strings.TrimSpace(up.After + " " + f.t("flow.file.step.upload_posts"))
		if dates {
			// The dates email has it too (internal/mail: "Evidence due").
			up.After += " " + f.t("flow.file.step.upload_email")
		}
		up.DatesText, up.DatesURL = f.t("flow.file.step.dates_link"), bor.DatesURL
	}
	return v
}

// notifyRemind is the township whose closing reminder a signup made now
// would still get (mail.Reminds), for the form's label; "" otherwise.
func notifyRemind(st bor.Status) string {
	if mail.Reminds(st) {
		return st.Township
	}
	return ""
}

// propertyReason is the signup reason for hearing when a property type we
// can't check yet is supported.
func propertyReason(class string) string {
	if class == "299" {
		return signup.CondoSupport
	}
	return signup.Unsupported
}

// condoPhoto is bor.CondoPhoto for a condo (class 299), "" otherwise (#81).
func (f flow) condoPhoto() string {
	if f.r.Class != "299" {
		return ""
	}
	return f.t("flow.bor.condo_photo")
}

func (f flow) after() views.After {
	v := views.After{FlowHead: f.head(screenAfter, f.back(screenAfter))}
	var remind []views.Todo
	if f.evidenceDue {
		remind = append(remind, views.Todo{Title: f.t("flow.after.upload.title"), Text: f.t("flow.after.upload.text",
			i18n.A("date", i18n.LongDate(f.l, f.st.Group.EvidenceDue)))})
	}
	if f.a.home == "yes" && len(f.missing) > 0 {
		remind = append(remind, views.Todo{Title: f.t("flow.after.exempt.title"), Text: f.t("flow.after.exempt.text"),
			LinkText: f.t("flow.fix.exempt.link"), LinkURL: f.r.Exemptions.URL, External: true})
	}
	weeks := i18n.A("weeks", bor.DecisionWeeks)
	decides := f.t("flow.after.decides", weeks)
	if f.st.Group != nil && (f.st.State == bor.Open || f.st.State == bor.Upcoming) {
		decides = f.t("flow.after.decides_on", weeks, i18n.A("township", f.st.Township),
			i18n.A("date", i18n.LongDate(f.l, f.st.Group.Close)))
	}
	if s := decisionSentence(f.l, f.st); s != "" {
		decides = s
	}
	v.Lines = []views.Todo{
		{Title: f.t("flow.after.decision.title"), Text: decides + " " + f.t("flow.after.decision.mail"),
			LinkText: f.t("flow.after.decision.link"), LinkURL: bor.DecisionsURL, External: true},
		{Title: f.t("flow.after.bill.title"), Text: f.t("flow.bor.tax_bill")},
		{Title: f.t("flow.after.rereview.title"), Text: f.t("flow.bor.rereview", i18n.A("days", bor.ReReviewDays)) + " " +
			f.t("flow.after.rereview.ptab", i18n.A("days", bor.PTABDays)),
			LinkText: f.t("flow.after.rereview.link"), LinkURL: bor.ReReviewDatesURL, External: true},
	}
	v.Lines = append(v.Lines, remind...)
	return v
}

// ---- handlers

// loadFlow builds the guided check for the request's PIN and answers, in the
// request's language. On failure it has written the response.
func (s *Server) loadFlow(w http.ResponseWriter, r *http.Request, screen string) (flow, bool) {
	rep, unit := s.loadReport(w, r)
	if rep == nil {
		return flow{}, false
	}
	f := newFlow(i18n.From(r.Context()), rep, time.Now(), parseAnswers(r.URL.Query()))
	f.unit = unit
	if f.exempt && screen != screenStand {
		// A tax-exempt property has step 1 alone (#192).
		http.Redirect(w, r, f.url(screenStand), http.StatusSeeOther)
		return flow{}, false
	}
	return f, true
}

func (s *Server) handleStand(w http.ResponseWriter, r *http.Request) {
	if f, ok := s.loadFlow(w, r, screenStand); ok {
		s.render(w, r, views.StandPage(s.site, f.stand()))
	}
}

func (s *Server) handleChecks(w http.ResponseWriter, r *http.Request) {
	f, ok := s.loadFlow(w, r, screenChecks)
	if !ok {
		return
	}
	if !f.hasChecks() {
		http.Redirect(w, r, f.url(screenPacket), http.StatusSeeOther)
		return
	}
	s.render(w, r, views.ChecksPage(s.site, f.checks()))
}

func (s *Server) handlePacket(w http.ResponseWriter, r *http.Request) {
	if f, ok := s.loadFlow(w, r, screenPacket); ok {
		s.render(w, r, views.PacketPage(s.site, f.packet()))
	}
}

func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	if f, ok := s.loadFlow(w, r, screenFile); ok {
		s.render(w, r, views.FilePage(s.site, f.file()))
	}
}

func (s *Server) handleAfter(w http.ResponseWriter, r *http.Request) {
	if f, ok := s.loadFlow(w, r, screenAfter); ok {
		s.render(w, r, views.AfterPage(s.site, f.after()))
	}
}

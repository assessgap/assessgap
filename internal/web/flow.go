package web

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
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

var screenLabels = map[string]string{
	screenStand: "Where you stand", screenChecks: "Quick checks", screenPacket: "Your evidence",
	screenFile: "File it", screenAfter: "After you file",
}

type flow struct {
	r       *comps.Report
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
}

func newFlow(r *comps.Report, now time.Time, a answers) flow {
	town := ""
	if t, ok := bor.LookupTownship(r.Township); ok {
		town = t
	}
	f := flow{r: r, st: bor.StatusOf(town, now), a: a, missing: packet.MissingYears(r.Exemptions), report: packet.Available(r)}
	if town != "" {
		f.assessor = assessorSentence(town, now)
	}
	if g := f.st.Group; g != nil && f.st.State != bor.Unscheduled {
		f.evidenceDue = bor.InChicago(now).Format(time.DateOnly) <= g.EvidenceDue.Format(time.DateOnly)
	}
	switch {
	case r.Unsupported != "" || r.Subject == nil || r.Stats == nil:
		f.path = pathUnsupported
	case r.Verdict != comps.Weak && !r.Stats.TooFewToCompare():
		f.path = pathAbove
	default:
		f.path = pathOther
	}
	return f
}

// screens are the numbered screens of this home's path. File and After are
// on the path only for a home with an evidence report; the others reach them
// from "If you decide to appeal".
func (f flow) screens() []string {
	switch {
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

// url is a screen's path with the answers.
func (f flow) url(screen string) string {
	p := "/check/" + f.r.PIN
	if screen != "" {
		p += "/" + screen
	}
	return p + f.a.query()
}

// flowName is how the guided check names a home: its address, or "PIN 13-…"
// when there's none.
func flowName(r *comps.Report) string {
	if n := format.TitleCase(r.Address); n != "" {
		return n
	}
	return "PIN " + format.PIN(r.PIN)
}

// noReportWhy is why a home has no evidence report, in step 1's words.
func noReportWhy(r *comps.Report) string {
	if r.Unsupported != "" {
		return r.Unsupported
	}
	return tooFewSentence
}

func (f flow) head(screen, back string) views.FlowHead {
	h := views.FlowHead{PIN: f.r.PIN, Name: flowName(f.r), Back: back,
		Details: "/check/" + f.r.PIN + "/details?from=" + url.QueryEscape(f.url(screen)), Label: screenLabels[screen]}
	if f.path != pathAbove && screen == screenPacket {
		h.Label = "What you can do"
	}
	ss := f.screens()
	if i := slices.Index(ss, screen); i >= 0 {
		h.Step, h.Total = i+1, len(ss)
	} else if screen == screenFile || screen == screenAfter {
		// Off the numbered path, reached from "If you decide to appeal": say
		// so in place of a step count, rather than nothing after "Step 3 of
		// 3" (#56).
		h.Optional = "If you decide to appeal"
	}
	for _, sc := range ss {
		l := screenLabels[sc]
		if f.path != pathAbove && sc == screenPacket {
			l = "What you can do"
		}
		h.Steps = append(h.Steps, l)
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
	v.BackText = "Check another home" // its Back leaves the check (#63)
	v.Next = f.next(screenStand)
	v.NextText = "Next: a few quick checks"
	switch f.path {
	case pathUnsupported:
		v.Pre = r.Unsupported
		// Only promises we keep (launch gate 2): no word on when condos come,
		// and what the check does for them today.
		if r.Class == "299" && r.Exemptions != nil {
			v.Detail = "We can still show whether this home's tax bills have the homeowner exemption."
		}
		v.NextText = "See what you can still do"
		return v
	}
	st := r.Stats
	if st.TooFewToCompare() {
		v.Pre = tooFewSentence
		if len(r.Reasons) > 0 {
			v.Detail = r.Reasons[0]
		}
		return v
	}
	v.Pre, v.Gap, v.Post = headlineParts(st)
	v.Fact = badge(r) + "."
	// The gap color marks only a gap above similar homes, as on the report.
	gap := !comps.InLine(st.PctAboveMedian) && st.PctAboveMedian > 0
	v.HasChart = true
	v.Chart = newChart(*r.Subject, r.Comps, nil, st.MedianBldgAVPerSF, st.PctAboveMedian, gap, narrowChart)
	v.Rate = groupRate(st)
	return v
}

// status is the township's Board of Review window on step 1 (launch gate 1):
// open with the last day to file, opening dates, not posted, or closed, from
// bor alone. A window that isn't open gets the one email form, on File it
// (#88). Empty when the township isn't one of the 38.
func (f flow) status() views.FlowStatus {
	s := views.FlowStatus{Text: windowSentence(f.st), State: f.st.State.Slug()}
	switch {
	case s.Text == "":
		return s
	// Pre-registering is said only on File it, beside the portal's link (#163):
	// here it had no link and read as a step required now.
	case f.st.State == bor.Unscheduled, f.st.State == bor.Upcoming:
		s.LinkText = "Get an email when it opens"
	case f.st.State == bor.Closed:
		s.LinkText = "Get an email when it opens again"
	}
	if s.LinkText != "" {
		s.LinkURL = f.url(screenFile)
	}
	return s
}

// detailNames are the record question's checkbox labels.
var detailNames = map[string]string{"sqft": "Size", "year": "Year built", "beds": "Bedrooms", "baths": "Bathrooms"}

// flaggedNames are the engine's please-verify fields that the record
// question covers, in its words.
var flaggedNames = map[string]string{"bldg_sf": "size", "beds": "number of bedrooms", "fbath": "number of bathrooms"}

func (f flow) checks() views.Checks {
	v := views.Checks{FlowHead: f.head(screenChecks, f.back(screenChecks)), Action: "/check/" + f.r.PIN + "/" + screenPacket}
	if f.path != pathUnsupported {
		h := *f.r.Subject
		v.Record = fmt.Sprintf("We have your home as %s sq ft, built in %s, with %s.", format.Num(h.BldgSF),
			yearText(h.YearBuilt), format.List(append([]string{plural(h.Beds, "bedroom", "bedrooms")}, bathsText(h)...), "and"))
		v.RecordYes, v.RecordNo = f.a.rec == "yes", f.a.rec == "no"
		for _, d := range packet.RecordDetails {
			v.Details = append(v.Details, views.CheckDetail{Key: d.Key, Name: detailNames[d.Key], Value: d.Value(h),
				Checked: slices.Contains(f.a.wrong, d.Key)})
		}
		for _, fl := range f.r.Flags {
			if n, ok := flaggedNames[fl.Field]; ok {
				v.Flagged = "The " + n + " on record stands out from similar homes, so it's worth a second look."
				if fl.Field == "fbath" && h.FullBaths == 0 {
					v.Flagged = "The record shows no full bathroom, which stands out from similar homes, so it's worth a second look."
				}
				break
			}
		}
	}
	if len(f.missing) > 0 {
		v.ExemptLead = fmt.Sprintf("Your %s %s no homeowner exemption.", format.List(f.missing, "and"), billsShow(len(f.missing)))
		switch len(f.missing) {
		case 1:
			v.ExemptQ = "Did you live here as your main home on January 1 of that year?"
		case 2:
			v.ExemptQ = "Did you live here as your main home on January 1 of either year?"
		default:
			v.ExemptQ = "Did you live here as your main home on January 1 of any of those years?"
		}
		v.HomeYes, v.HomeNo = f.a.home == "yes", f.a.home == "no"
	} else {
		v.ExemptOK = exemptOK(f.r.Exemptions)
	}
	// Round 1: a 71-year-old asked why the senior exemption wasn't mentioned.
	// No surface shows those (comps.ExemptionsNote); point to where they are.
	if f.r.Exemptions != nil {
		v.OthersURL = comps.ExemptionsURL
	}
	return v
}

func billsShow(n int) string {
	if n == 1 {
		return "tax bill shows"
	}
	return "tax bills show"
}

// exemptOK says every bill on record has the homeowner exemption; "" when
// there's no bill on record or the data isn't loaded.
func exemptOK(x *comps.Exemptions) string {
	if x == nil {
		return ""
	}
	for _, y := range x.Years {
		if y.OnRecord {
			return fmt.Sprintf("Every tax bill we have for %d–%d shows the homeowner exemption.", x.FirstYear, x.LastYear)
		}
	}
	return ""
}

func yearText(y int) string {
	if y <= 0 {
		return "an unknown year"
	}
	return fmt.Sprint(y)
}

// bathsText is the bathrooms as a homeowner counts them: "2 full bathrooms",
// "1 half bathroom", not "2.5 bathrooms" (#60).
func bathsText(h comps.Home) []string {
	full := "no full bathroom"
	if h.FullBaths > 0 {
		full = plural(h.FullBaths, "full bathroom", "full bathrooms")
	}
	if h.HalfBaths > 0 {
		return []string{full, plural(h.HalfBaths, "half bathroom", "half bathrooms")}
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
		c, b := bor.CorrectionRoutes[0], bor.CorrectionRoutes[1]
		what, verb := "details", "don't match"
		var named []string
		for _, k := range f.a.wrong {
			named = append(named, strings.ToLower(detailNames[k]))
		}
		if len(named) > 0 {
			what = format.List(named, "and")
		}
		if len(named) == 1 && !strings.HasSuffix(named[0], "s") {
			verb = "doesn't match"
		}
		out = append(out, views.Todo{Title: "Ask the Assessor to fix the " + what + " on record",
			Text:     "You told us the " + what + " on record " + verb + " your home. " + c.Text,
			Notes:    sizeOnly(f.a.wrong, b.Text),
			LinkText: c.LinkText, LinkURL: c.URL, External: true})
	}
	if f.a.home == "yes" && len(f.missing) > 0 {
		out = append(out, views.Todo{Title: "Ask for the missing exemption",
			Text:  f.exemptText(),
			Notes: f.taxNotes(), LinkText: "The Assessor's Certificate of Error page", LinkURL: f.r.Exemptions.URL, External: true})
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
		return fmt.Sprintf("The Assessor's Certificate of Error covers a missing homeowner exemption on your %s tax bill. "+
			"Applications can be denied.", f.missing[0])
	}
	return fmt.Sprintf("The Assessor's Certificate of Error covers a missing homeowner exemption on the bill for each year "+
		"you lived here as your main home on January 1. Your %s tax bills show none. Applications can be denied.",
		format.List(f.missing, "and"))
}

// taxNotes are the engine's sentences on what the usual exemption came to in
// tax, for each year without one: the full report's words.
func (f flow) taxNotes() []string {
	var out []string
	for _, y := range f.r.Exemptions.Years {
		if y.OnRecord && !y.Homeowner && y.TaxNote != "" {
			out = append(out, y.TaxNote)
		}
	}
	return out
}

func (f flow) packet() views.Packet {
	r := f.r
	v := views.Packet{FlowHead: f.head(screenPacket, f.back(screenPacket)), Next: f.next(screenPacket)}
	fixes := f.fixes()
	if slices.Contains(f.a.wrong, "sqft") && f.path != pathUnsupported {
		v.Note = fmt.Sprintf("Step 1 compared your home using the size on record, %s sq ft. The comparison is per "+
			"square foot, so a smaller size would put your home higher and a larger one lower, and the similar homes "+
			"could change too.", format.Num(r.Subject.BldgSF))
	}
	if f.path == pathAbove {
		v.Above = true
		// A list of what goes with the appeal, not a checklist: the site can't
		// know a photo was taken, and ticks that save and gate nothing read as
		// a task the site is waiting on (2026-12-04 flow-ux round 1). The PDF
		// is the one item the site can hand over, so it's the one action.
		v.Intro = "The Board requires a photo and a short statement. Your evidence report is ready to add to them. " +
			f.whenToUpload()
		v.Todos = []views.Todo{f.reportTodo(),
			{Title: "A photo of the front of your home",
				Text: "In color, taken in the last 12 months, with the date it was taken written under it. It goes in your statement."},
			{Title: "A short written statement",
				Text:     "The Board calls this a brief and requires one, with the photo in it. It has no form for it and sets no length.",
				LinkText: "What goes in it, with a template", LinkURL: "/guides/written-statement"},
		}
		// Round 2: a missed exemption in the same list read as a fourth
		// appeal task. It's a separate filing with the Assessor.
		v.Also = fixes
		v.NextText = "Next: how to file"
		return v
	}
	v.Intro = f.recap()
	v.Todos = fixes
	if len(fixes) == 0 {
		switch {
		case f.report && f.answered():
			v.Nothing = "Nothing to fix from these checks."
		case len(f.missing) == 0:
			// A home we can't compare, or checks left unanswered: state only
			// what the bills show, never "nothing to fix" under "we can't
			// check" or "too few to compare" (#108).
			v.Nothing = exemptOK(r.Exemptions)
		}
	}
	v.Window = windowSentence(f.st)
	v.Assessor = f.assessor
	v.FileURL, v.FileLink = f.url(screenFile), "How to file"
	if f.path == pathUnsupported {
		// Rule 1 (bor-filing-facts §3); comparables optional (§5). The email
		// signup is on How to file, one form for both lists (#88).
		v.FileText = "You can appeal to the Board of Review for a home in your own name. You don't need a list of " +
			"other homes: the Board's analysts pull their own for every appeal."
		// The one email form is there now, so the link says so (persona read).
		v.FileLink = "How to file, and email updates"
		return v
	}
	v.FileText = "You don't need a list of other homes to appeal. The Board's analysts pull their own for every appeal."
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
	t := views.Todo{Title: "Your evidence report",
		Text: fmt.Sprintf("A PDF setting your home beside its %s (%s), with the Board's filing steps.",
			closest(len(packet.Closest(f.r))), f.closestLower()),
		LinkText: "Download the PDF", LinkURL: "/check/" + f.r.PIN + "/report.pdf" + f.a.query(), Download: true}
	if f.a.rec == "no" || (f.a.home == "yes" && len(f.missing) > 0) {
		t.Text += " It includes what you told us."
	}
	return t
}

// whenToUpload is when the photo and statement go in, by the township's
// window: after filing while it's open, otherwise the window itself.
func (f flow) whenToUpload() string {
	switch {
	case f.st.State == bor.Open && f.st.Group != nil:
		return "You can file now and upload them later, by " + format.LongDate(f.st.Group.EvidenceDue) + "."
	case f.st.State == bor.Upcoming && f.st.Group != nil:
		return "You can file once the township opens on " + format.LongDate(f.st.Group.Open) +
			" and upload them by " + format.LongDate(f.st.Group.EvidenceDue) + "."
	}
	if w := windowSentence(f.st); w != "" {
		return w
	}
	return "You can file first and upload them later."
}

// recap is step 1's sentence, repeated where a short path ends.
func (f flow) recap() string {
	s := f.stand()
	return strings.TrimSpace(s.Pre + s.Gap + s.Post)
}

// closestLower says how many of the evidence report's homes are assessed
// lower per sq ft, so a home below its neighbors isn't left to guess that its
// report's homes are assessed higher (2026-12-07 persona read, #57).
func (f flow) closestLower() string { return closestLower(f.r) }

// closestLower is the flow's sentence part for any report: the packet step,
// File it and the details page say it the same way (#140).
func closestLower(r *comps.Report) string {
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
		return "none of them assessed lower per sq ft than yours"
	case n == len(cs) && n > 1:
		return fmt.Sprintf("all %d assessed lower per sq ft than yours", n)
	}
	return fmt.Sprintf("%d of %d assessed lower per sq ft than yours", n, len(cs))
}

// closest is the evidence report's list: the most similar homes, lower and
// higher alike, not all of the similar homes (round 1: "27 of 30 lower" next
// to "6 homes" read as a mismatch).
func closest(n int) string {
	if n == 1 {
		return "most similar home"
	}
	return fmt.Sprintf("%d most similar homes", n)
}

func (f flow) file() views.File {
	st := f.st
	v := views.File{FlowHead: f.head(screenFile, f.back(screenFile)), Window: windowSentence(st), Assessor: f.assessor, Open: st.State == bor.Open,
		PINFmt: format.PIN(f.r.PIN), CopyPIN: f.r.PIN, HasEvidence: f.report,
		PortalText: "The Board's portal", PortalURL: bor.PortalURL, Next: f.url(screenAfter), NextText: "What happens after you file"}
	if v.Window == "" {
		v.Window = "Check your township's dates on the Board of Review's website."
	}
	evidence := "by your township's evidence deadline"
	// Until the Board posts the township's dates there is no deadline to
	// state, so the upload step says where it will be posted (#141).
	posted := false
	dates := false // the township's dates by email
	switch st.State {
	case bor.Open:
		v.StepsLead = "On the Board's portal"
		v.PortalText = "Open the Board's portal"
		evidence = "by " + format.LongDate(st.Group.EvidenceDue)
		posted = true
		v.Due = "Evidence is due " + evidence + ". You can file now and upload the statement and photo later."
		dates = true // its dates by email, and a reminder before it closes
	case bor.Upcoming:
		v.StepsLead = "When it opens, on the Board's portal"
		dates = true
		evidence = "by " + format.LongDate(st.Group.EvidenceDue)
		posted = true
		v.Due = "Evidence is due " + evidence + "."
	case bor.Closed:
		v.StepsLead = "When it opens again, on the Board's portal"
		v.Wait = "The Board opens each township once a session, and doesn't set the dates in advance."
		dates = true
		if f.evidenceDue {
			// Closed days ago: appeals filed in time still upload until then.
			evidence = "by " + format.LongDate(st.Group.EvidenceDue)
			posted = true
			v.Due = "If you filed before it closed, evidence is due " + evidence + "."
		}
	default:
		v.StepsLead = "When it opens, on the Board's portal"
		// The Board's FAQ words (bor-filing-facts §1, §6): it opens a township
		// "after the Assessor has assessed each property in the township", and
		// "you can pre-register before your township opens" (#163).
		v.Wait = "The Board opens each township for at least 30 days once the Assessor has assessed every property in it. " +
			"You file the appeal then. Pre-registering is optional: you can do it on the Board's portal now with the " +
			"township, your name, the address and the PIN."
		v.PortalText = "Pre-register on the Board's portal"
		dates = st.Township != ""
	}
	// One form for every list this home can join (#88): its township's dates,
	// and for a property we can't check yet, when we can.
	if dates {
		v.NotifyReasons = append(v.NotifyReasons, signup.TownshipOpens)
	}
	if f.path == pathUnsupported {
		v.NotifyReasons = append(v.NotifyReasons, propertyReason(f.r.Class))
	}
	comparables := "The Board's analysts pull their own for every appeal."
	var pins []string
	// Rule 14: a brief with a color photo of the front, from the last 12
	// months. Homes off the full path haven't seen the packet screen that
	// says so, so they get the whole description (#57 review).
	upload := "Upload your evidence " + evidence + ": a short written statement (the Board calls it a brief) with a color " +
		"photo of the front of your home from the last 12 months"
	if f.path == pathAbove {
		upload = "Upload your statement with the photo " + evidence
	}
	if v.HasEvidence {
		comparables = "The Board's analysts pull their own either way. If you enter some, these are the homes in your evidence report (" +
			f.closestLower() + "):"
		for _, c := range packet.Closest(f.r) {
			pins = append(pins, format.PIN(c.PIN))
		}
		upload += ", and the evidence report if you want to use it"
	}
	upload += ". The Board doesn't accept late evidence."
	// The Board's "How to File an Appeal Online", in order (bor-filing-facts §2, §5, §7).
	v.Steps = []views.FileStep{
		{Text: "Choose", Value: "Submit an Appeal", After: "Then sign in, make an account, or continue as a guest. Guests get the decision by mail only."},
		{Text: "Type of appeal:", Value: bor.AppealType, After: "The Board's name for an appeal of an assessment."},
		{Text: "PIN:", Value: v.PINFmt, Copy: true},
		{Text: "Are you a Board of Review attorney?", Value: "No"},
		{Text: "Appellant type:", Value: "Owner", After: "It also asks the year you bought the home, and whether you want a hearing. " +
			"A hearing is optional and by phone, and the Board says skipping it isn't held against you."},
		{Text: "Comparable properties:", Value: "Optional", After: comparables, PINs: pins},
		{Text: "Review it, add your initials, tick the confirmation box and submit.", After: "Write down your complaint number."},
		{Text: upload, After: condoPhoto(f.r.Class), LinkText: "What goes in the statement, with a template", LinkURL: "/guides/written-statement"},
	}
	if !posted {
		// bor-filing-facts §5: each group's deadline is in the Board's dates.
		up := &v.Steps[len(v.Steps)-1]
		up.After = strings.TrimSpace(up.After + " The Board posts each township's evidence deadline with its filing dates.")
		if dates {
			// The dates email has it too (internal/mail: "Evidence due").
			up.After += " Our email with your township's dates includes it."
		}
		up.DatesText, up.DatesURL = "The Board's dates by township", bor.DatesURL
	}
	return v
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
func condoPhoto(class string) string {
	if class != "299" {
		return ""
	}
	return bor.CondoPhoto
}

func (f flow) after() views.After {
	v := views.After{FlowHead: f.head(screenAfter, f.back(screenAfter))}
	var remind []views.Todo
	if f.evidenceDue {
		remind = append(remind, views.Todo{Title: "Upload your evidence", Text: "Upload your statement and photo by " +
			format.LongDate(f.st.Group.EvidenceDue) + " if you haven't yet. The Board doesn't accept late evidence."})
	}
	if f.a.home == "yes" && len(f.missing) > 0 {
		remind = append(remind, views.Todo{Title: "The missing exemption", Text: "Separately from the appeal, the missing homeowner exemption is a " +
			"Certificate of Error with the Assessor.", LinkText: "The Assessor's Certificate of Error page",
			LinkURL: f.r.Exemptions.URL, External: true})
	}
	when := "after your township closes"
	if f.st.Group != nil && (f.st.State == bor.Open || f.st.State == bor.Upcoming) {
		when = fmt.Sprintf("after %s Township closes on %s", f.st.Township, format.LongDate(f.st.Group.Close))
	}
	decides := fmt.Sprintf("The Board decides %s weeks %s.", bor.DecisionWeeks, when)
	if s := decisionSentence(f.st); s != "" {
		decides = s
	}
	v.Lines = []views.Todo{
		{Title: "The decision", Text: decides + " It mails the decision, and emails it too if you filed with an account.",
			LinkText: "Check the status", LinkURL: bor.DecisionsURL, External: true},
		{Title: "Your tax bill", Text: bor.TaxBill},
		{Title: "Re-review or the state board", Text: bor.ReReview + fmt.Sprintf(" Or you can appeal to the state Property Tax Appeal "+
			"Board within %d days of the Board's written decision.", bor.PTABDays),
			LinkText: "The Board's posted re-review dates by township (PDF)", LinkURL: bor.ReReviewDatesURL, External: true},
	}
	v.Lines = append(v.Lines, remind...)
	return v
}

// ---- handlers

// loadFlow builds the guided check for the request's PIN and answers. On
// failure it has written the response.
func (s *Server) loadFlow(w http.ResponseWriter, r *http.Request) (flow, bool) {
	rep := s.loadReport(w, r)
	if rep == nil {
		return flow{}, false
	}
	return newFlow(rep, time.Now(), parseAnswers(r.URL.Query())), true
}

func (s *Server) handleStand(w http.ResponseWriter, r *http.Request) {
	if f, ok := s.loadFlow(w, r); ok {
		s.render(w, r, views.StandPage(s.site, f.stand()))
	}
}

func (s *Server) handleChecks(w http.ResponseWriter, r *http.Request) {
	f, ok := s.loadFlow(w, r)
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
	if f, ok := s.loadFlow(w, r); ok {
		s.render(w, r, views.PacketPage(s.site, f.packet()))
	}
}

func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	if f, ok := s.loadFlow(w, r); ok {
		s.render(w, r, views.FilePage(s.site, f.file()))
	}
}

func (s *Server) handleAfter(w http.ResponseWriter, r *http.Request) {
	if f, ok := s.loadFlow(w, r); ok {
		s.render(w, r, views.AfterPage(s.site, f.after()))
	}
}

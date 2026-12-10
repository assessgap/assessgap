package web

import (
	"fmt"
	"time"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/web/views"
)

// The filing window as the website words it. bor decides the state; the CLI
// (cli/format.go) and the PDF (packet's windowStep) word it their own way.

// window describes the township's filing window for the report banner.
func window(township string, now time.Time) views.Window {
	if township == "" {
		return views.Window{}
	}
	st := bor.StatusOf(township, now)
	day := func(t time.Time) string { return t.Format("January 2") }
	t := township + " Township"
	w := views.Window{State: st.State.Slug()}
	switch st.State {
	case bor.Open:
		w.Text = fmt.Sprintf("%s is open for Board of Review appeals. File by %s (%s).", t, day(st.Group.Close), format.DaysLeft(st.DaysLeft))
		w.LinkText, w.LinkURL = "Go to the Board's filing portal", bor.PortalURL
	case bor.Upcoming:
		w.Text = fmt.Sprintf("%s opens for Board of Review appeals on %s and closes on %s.", t, day(st.Group.Open), day(st.Group.Close))
		w.LinkText, w.LinkURL = "Board of Review dates", bor.DatesURL
	case bor.Closed:
		w.Text = fmt.Sprintf("%s's %d Board of Review window closed on %s. Leave your email below and we'll tell you when the next one opens.", t, bor.SessionYear, day(st.Group.Close))
		w.LinkText, w.LinkURL = "Board of Review dates", bor.DatesURL
	default:
		w.Text = fmt.Sprintf("The Board of Review hasn't posted %s's dates yet. You can pre-register with the Board now, or leave your email below and we'll tell you when it opens.", t)
		w.LinkText, w.LinkURL = "Pre-register with the Board", bor.PortalURL
	}
	return w
}

// assessorView formats a township's Assessor stage for its page.
func assessorView(township string, now time.Time, checked scheduleDates) views.TownshipAssessor {
	st := assessor.StatusOf(township, now)
	v := views.TownshipAssessor{State: st.State.Slug(), AsOf: longISODate(checked.assessor)}
	if w := st.Window; w != nil {
		v.Year, v.Open, v.LastFile = fmt.Sprint(w.Year), format.LongDate(w.Open), format.LongDate(w.LastFile)
	}
	if st.State == assessor.Open {
		v.DaysLeft = format.DaysLeft(st.DaysLeft)
	}
	if tr := assessor.TriadOf(township); tr != nil {
		v.Triad = tr.Name
		v.Reassessed = fmt.Sprintf("%d and %d", tr.Stated[0], tr.Stated[1])
		v.Next, v.NextDerived = fmt.Sprint(tr.Next), tr.Derived
		v.NextPosted = st.Window != nil && st.Window.Year == tr.Next
		v.ReassessmentYear = st.Window != nil && tr.Reassessed(st.Window.Year)
	}
	return v
}

// assessorSentence states an open Assessor window for the guided check, or
// "" when the township's Assessor window isn't open.
func assessorSentence(township string, now time.Time) string {
	st := assessor.StatusOf(township, now)
	if st.State != assessor.Open {
		return ""
	}
	return fmt.Sprintf("%s Township is open for appeals at the Cook County Assessor, a separate office from the Board of Review, until %s (%s).",
		township, day(st.Window.LastFile), format.DaysLeft(st.DaysLeft))
}

// longISODate renders "2026-12-06" as "December 6, 2026".
func longISODate(s string) string { return format.LongISODate(s) }

// titleDate is a date in a page title, where space is short: "Dec 30, 2026".
func titleDate(t time.Time) string { return t.Format("Jan 2, 2006") }

// townshipMeta is a township page's title, description and first sentence:
// the place, the window's state and its date, so a search result or a link
// preview answers "when is the deadline" by itself (growth plan §5 item 2).
// The title keeps "(Cook County)", or "(Cook Co.)", wherever either fits in
// views.MaxTitle: West Chicago and North Chicago are also cities in other
// counties, and Michigan has its own Niles, Hanover and Rich townships. The
// description and the first sentence always say "Cook County". While only the Assessor
// is taking appeals, its last day leads, so "the Board hasn't posted dates"
// never reads as "you can't appeal now". From bor and assessor alone: no
// date is ever guessed, and no day count, since engines keep a copy.
func townshipMeta(name string, now time.Time, checked scheduleDates) (title, desc, lead string) {
	st := bor.StatusOf(name, now)
	t := name + " Township"
	title, desc, lead = boardMeta(t, st, longISODate(checked.bor))
	if a := assessor.StatusOf(name, now); a.State == assessor.Open && st.State != bor.Open {
		last := a.Window.LastFile
		title = views.FitTitle(
			fmt.Sprintf("%s (Cook County) Assessor appeal deadline: %s", t, titleDate(last)),
			fmt.Sprintf("%s (Cook Co.) Assessor appeal deadline: %s", t, titleDate(last)),
			fmt.Sprintf("%s (Cook Co.) Assessor appeals due %s", t, titleDate(last)),
			fmt.Sprintf("%s (Cook Co.) Assessor deadline %s", t, titleDate(last)),
			fmt.Sprintf("%s Twp (Cook Co.) Assessor deadline %s", name, titleDate(last)),
			fmt.Sprintf("%s Assessor appeal deadline: %s", t, titleDate(last)),
			fmt.Sprintf("%s Assessor appeals due %s", t, titleDate(last)))
		lead = fmt.Sprintf("%s, Cook County, is open for appeals at the Cook County Assessor until %s. ", t, day(last)) + lead
		open := fmt.Sprintf("%s, Cook County, is open for appeals at the Assessor until %s.", t, day(last))
		board := fmt.Sprintf(" The Board of Review hasn't posted its %d dates yet.", bor.SessionYear)
		switch st.State {
		case bor.Upcoming:
			board = fmt.Sprintf(" Board of Review appeals open %s.", day(st.Group.Open))
		case bor.Closed:
			board = fmt.Sprintf(" The Board of Review's %d window closed on %s.", bor.SessionYear, day(st.Group.Close))
		}
		desc = open + board
	}
	return title, views.FitDesc(desc, " Past appeal outcomes, and how to file on your own.", " Past appeal outcomes."), lead
}

// boardMeta is the title, the start of the description and the first
// sentence for the Board's window alone, for township t ("Lake Township");
// checked is when the Board's schedule was last checked ("December 2, 2026").
func boardMeta(t string, st bor.Status, checked string) (title, desc, lead string) {
	switch g := st.Group; st.State {
	case bor.Open:
		lead = fmt.Sprintf("%s, Cook County, is open for Board of Review appeals until %s. Evidence is due %s.", t, day(g.Close), day(g.EvidenceDue))
		return views.FitTitle(
			fmt.Sprintf("%s (Cook County) appeal deadline: %s", t, titleDate(g.Close)),
			fmt.Sprintf("%s (Cook Co.) appeal deadline: %s", t, titleDate(g.Close)),
			fmt.Sprintf("%s (Cook Co.) appeals due %s", t, titleDate(g.Close)),
			fmt.Sprintf("%s appeal deadline: %s", t, titleDate(g.Close))), lead, lead
	case bor.Upcoming:
		// The opening day drops its year when the window opens and closes in one.
		opens := titleDate(g.Open)
		if g.Open.Year() == g.Close.Year() {
			opens = g.Open.Format("Jan 2")
		}
		lead = fmt.Sprintf("%s, Cook County, opens for Board of Review appeals on %s. The last day to file is %s.", t, day(g.Open), day(g.Close))
		return views.FitTitle(
			fmt.Sprintf("%s (Cook County) appeals open %s, deadline %s", t, opens, titleDate(g.Close)),
			fmt.Sprintf("%s (Cook Co.) appeals open %s, deadline %s", t, opens, titleDate(g.Close)),
			fmt.Sprintf("%s (Cook Co.) appeals: %s to %s", t, opens, titleDate(g.Close)),
			fmt.Sprintf("%s (Cook Co.) appeals open %s", t, titleDate(g.Open)),
			fmt.Sprintf("%s appeals open %s, deadline %s", t, opens, titleDate(g.Close)),
			fmt.Sprintf("%s appeals: %s to %s", t, opens, titleDate(g.Close))), lead, lead
	case bor.Closed:
		lead = fmt.Sprintf("%s, Cook County: the Board of Review's %d appeal window closed on %s.", t, bor.SessionYear, day(g.Close))
		return views.FitTitle(
			fmt.Sprintf("%s (Cook County) appeals closed %s", t, titleDate(g.Close)),
			fmt.Sprintf("%s (Cook Co.) appeals closed %s", t, titleDate(g.Close)),
			fmt.Sprintf("%s (Cook Co.) appeals ended %s", t, titleDate(g.Close)),
			fmt.Sprintf("%s appeals closed %s", t, titleDate(g.Close))), lead, lead
	}
	desc = fmt.Sprintf("The Cook County Board of Review hasn't posted %s's %d appeal dates yet (checked %s).", t, bor.SessionYear, checked)
	return views.FitTitle(
			fmt.Sprintf("%s (Cook County) appeal dates not posted yet", t),
			fmt.Sprintf("%s (Cook Co.) appeal dates not posted yet", t),
			fmt.Sprintf("%s (Cook Co.) appeal dates not posted", t),
			fmt.Sprintf("%s appeal dates not posted yet", t)),
		views.FitDesc(desc, " You can pre-register with the Board now."),
		desc + " You can pre-register with the Board now."
}

// townshipsDesc is /townships' description: townshipsLead, short enough for
// a search result, with every open township counted instead of named.
func townshipsDesc(now time.Time) string {
	var open int
	var next, opens time.Time
	for _, t := range bor.Townships {
		st := bor.StatusOf(t, now)
		switch st.State {
		case bor.Open:
			open++
			if next.IsZero() || st.Group.Close.Before(next) {
				next = st.Group.Close
			}
		case bor.Upcoming:
			if opens.IsZero() || st.Group.Open.Before(opens) {
				opens = st.Group.Open
			}
		}
	}
	asOf := day(bor.InChicago(now))
	all := " Board of Review appeal dates for all 38 townships."
	if open == 0 {
		s := fmt.Sprintf("As of %s, no Cook County township is open for Board of Review appeals.", asOf)
		if !opens.IsZero() {
			s += fmt.Sprintf(" The next opens on %s.", day(opens))
		}
		return views.FitDesc(s, all)
	}
	return views.FitDesc(fmt.Sprintf("As of %s, %s open for Cook County Board of Review appeals. The next last day to file is %s.",
		asOf, plural(open, "township is", "townships are"), day(next)), all)
}

// townshipsLead is /townships' first sentence: which townships are open at
// the Board and the next last day to file, or, with none open, how many
// haven't had dates posted.
func townshipsLead(now time.Time) string {
	var open []string
	var next, opens time.Time
	unposted := 0
	for _, t := range bor.Townships {
		st := bor.StatusOf(t, now)
		switch st.State {
		case bor.Open:
			open = append(open, t)
			if next.IsZero() || st.Group.Close.Before(next) {
				next = st.Group.Close
			}
		case bor.Upcoming:
			if opens.IsZero() || st.Group.Open.Before(opens) {
				opens = st.Group.Open
			}
		case bor.Unscheduled:
			unposted++
		}
	}
	// Dated, not "today": search engines and answer engines keep a copy.
	asOf := day(bor.InChicago(now))
	if len(open) == 0 {
		s := fmt.Sprintf("As of %s, no Cook County township is open for Board of Review appeals.", asOf)
		if !opens.IsZero() {
			s += fmt.Sprintf(" The next opens on %s.", day(opens))
		}
		if unposted > 0 {
			s += fmt.Sprintf(" The Board hasn't posted dates for %d of the 38 yet.", unposted)
		}
		return s
	}
	return fmt.Sprintf("As of %s, open for Cook County Board of Review appeals: %s. The next last day to file is %s.",
		asOf, format.List(open, "and"), day(next))
}

// townshipWindow formats bor.StatusOf for the township pages.
func townshipWindow(township string, now time.Time) views.TownshipWindow {
	st := bor.StatusOf(township, now)
	w := views.TownshipWindow{State: st.State.Slug()}
	if g := st.Group; g != nil {
		w.Group, w.Open, w.Close, w.EvidenceDue = g.Name, format.LongDate(g.Open), format.LongDate(g.Close), format.LongDate(g.EvidenceDue)
	}
	switch st.State {
	case bor.Open:
		w.Label = "Open now"
		w.DaysLeft = format.DaysLeft(st.DaysLeft)
	case bor.Upcoming:
		w.Label = "Opening soon"
	case bor.Closed:
		w.Label = fmt.Sprintf("Closed for the %d session", bor.SessionYear)
		if dec, ok := bor.DecisionOf(township); ok {
			w.Decision, w.ReReviewClose = format.LongDate(dec.Date), format.LongDate(dec.ReReviewClose)
		}
	default:
		w.Label = "Dates not posted yet"
	}
	return w
}

// decisionSentence is step 5's line on when the Board decides: its posted
// decision and re-review closing dates once the township has them, or that
// they aren't posted (growth plan §5 item 5). "" while the window hasn't
// closed, where the usual 8–16 weeks is all there is to say.
func decisionSentence(st bor.Status) string {
	if st.State != bor.Closed {
		return ""
	}
	t := st.Township + " Township"
	if dec, ok := bor.DecisionOf(st.Township); ok {
		// The session is named: a reader here now files in a later one.
		return fmt.Sprintf("For the %d session, the Board posted %s as %s's decision date and %s as its re-review closing date.",
			bor.SessionYear, day(dec.Date), t, day(dec.ReReviewClose))
	}
	return fmt.Sprintf("The Board hasn't posted a decision date for %s's %d session yet. It decides %s weeks after a township closes.",
		t, bor.SessionYear, bor.DecisionWeeks)
}

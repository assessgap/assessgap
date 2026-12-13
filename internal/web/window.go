package web

import (
	"fmt"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// The filing window as the website words it, in the page's language. bor
// decides the state; the CLI (cli/format.go) and the PDF (packet's
// windowStep) word it their own way, in English.

// window describes the township's filing window for the report banner.
func window(l i18n.Lang, township string, now time.Time) views.Window {
	if township == "" {
		return views.Window{}
	}
	st := bor.StatusOf(township, now)
	day := func(t time.Time) string { return i18n.MonthDay(l, t) }
	tw := i18n.A("township", township)
	w := views.Window{State: st.State.Slug()}
	switch st.State {
	case bor.Open:
		w.Text = i18n.T(l, "window.banner.open", tw, i18n.A("date", day(st.Group.Close)), i18n.A("days_left", windowDaysLeft(l, st.DaysLeft)))
		w.LinkText, w.LinkURL = i18n.T(l, "window.banner.portal_link"), bor.PortalURL
	case bor.Upcoming:
		w.Text = i18n.T(l, "window.banner.upcoming", tw, i18n.A("open", day(st.Group.Open)), i18n.A("close", day(st.Group.Close)))
		w.LinkText, w.LinkURL = i18n.T(l, "window.banner.dates_link"), bor.DatesURL
	case bor.Closed:
		w.Text = i18n.T(l, "window.banner.closed", tw, i18n.A("year", bor.SessionYear), i18n.A("date", day(st.Group.Close)))
		if s := closedEvidence(l, st, now); s != "" {
			w.Text += " " + s
		}
		w.LinkText, w.LinkURL = i18n.T(l, "window.banner.dates_link"), bor.DatesURL
	default:
		w.Text = i18n.T(l, "window.banner.not_posted", tw)
		w.LinkText, w.LinkURL = i18n.T(l, "window.banner.preregister_link"), bor.PortalURL
	}
	return w
}

// closedEvidence is the evidence deadline after a close, while it's ahead:
// "If you filed before it closed, evidence is due by December 18, 2026."
// (#187), or "".
func closedEvidence(l i18n.Lang, st bor.Status, now time.Time) string {
	if st.State != bor.Closed || !bor.EvidenceAhead(st.Group, now) {
		return ""
	}
	by := i18n.T(l, "flow.file.evidence_by", i18n.A("date", i18n.LongDate(l, st.Group.EvidenceDue)))
	return i18n.T(l, "flow.file.due_closed", i18n.A("evidence", by))
}

// windowDaysLeft is format.DaysLeft in l: "last day", "12 days left".
func windowDaysLeft(l i18n.Lang, n int) string {
	return i18n.TN(l, "window.days_left", n)
}

// assessorView formats a township's Assessor stage for its page.
func assessorView(l i18n.Lang, township string, now time.Time, checked scheduleDates) views.TownshipAssessor {
	st := assessor.StatusOf(township, now)
	v := views.TownshipAssessor{State: st.State.Slug(), AsOf: longISODateIn(l, checked.assessor)}
	if w := st.Window; w != nil {
		v.Year, v.Open, v.LastFile = fmt.Sprint(w.Year), i18n.LongDate(l, w.Open), i18n.LongDate(l, w.LastFile)
	}
	if st.State == assessor.Open {
		v.DaysLeft = windowDaysLeft(l, st.DaysLeft)
	}
	if tr := assessor.TriadOf(township); tr != nil {
		v.Triad = tr.Name
		v.Reassessed = i18n.T(l, "window.assessor.reassessed", i18n.A("first", tr.Stated[0]), i18n.A("second", tr.Stated[1]))
		v.Next, v.NextDerived = fmt.Sprint(tr.Next), tr.Derived
		v.NextPosted = st.Window != nil && st.Window.Year == tr.Next
		v.ReassessmentYear = st.Window != nil && tr.Reassessed(st.Window.Year)
	}
	return v
}

// assessorSentence states an open Assessor window for the guided check, or
// "" when the township's Assessor window isn't open.
func assessorSentence(l i18n.Lang, township string, now time.Time) string {
	st := assessor.StatusOf(township, now)
	if st.State != assessor.Open {
		return ""
	}
	return i18n.T(l, "window.assessor.open", i18n.A("township", township),
		i18n.A("date", i18n.LongDate(l, st.Window.LastFile)), i18n.A("days_left", windowDaysLeft(l, st.DaysLeft)))
}

// longISODate renders "2026-12-06" as "December 6, 2026".
func longISODate(s string) string { return longISODateIn(i18n.En, s) }

// longISODateIn is longISODate in l; anything but an ISO date comes back
// as is.
func longISODateIn(l i18n.Lang, s string) string {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return s
	}
	return i18n.LongDate(l, t)
}

// titleDate is a date in a page title, where space is short: "Dec 30, 2026".
func titleDate(l i18n.Lang, t time.Time) string { return i18n.ShortDate(l, t) }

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
func townshipMeta(l i18n.Lang, name string, now time.Time, checked scheduleDates) (title, desc, lead string) {
	st := bor.StatusOf(name, now)
	title, desc, lead = boardMeta(l, name, st, longISODateIn(l, checked.bor))
	if s := closedEvidence(l, st, now); s != "" {
		// The lead only: the description stays the window's dates (#187).
		lead += " " + s
	}
	if a := assessor.StatusOf(name, now); a.State == assessor.Open && st.State != bor.Open {
		last := a.Window.LastFile
		tw, dl := i18n.A("township", name), i18n.A("date", titleDate(l, last))
		t := func(key string) string { return i18n.T(l, key, tw, dl) }
		title = views.FitTitle(
			t("window.meta.assessor.title1"),
			t("window.meta.assessor.title2"),
			t("window.meta.assessor.title3"),
			t("window.meta.assessor.title4"),
			t("window.meta.assessor.title5"),
			t("window.meta.assessor.title6"),
			t("window.meta.assessor.title7"))
		day := i18n.A("date", i18n.LongDate(l, last))
		lead = i18n.T(l, "window.meta.assessor.lead", tw, day) + " " + lead
		open := i18n.T(l, "window.meta.assessor.desc", tw, day)
		board := " " + i18n.T(l, "window.meta.assessor.board_not_posted", i18n.A("year", bor.SessionYear))
		switch st.State {
		case bor.Upcoming:
			board = " " + i18n.T(l, "window.meta.assessor.board_upcoming", i18n.A("date", i18n.LongDate(l, st.Group.Open)))
		case bor.Closed:
			board = " " + i18n.T(l, "window.meta.assessor.board_closed", i18n.A("year", bor.SessionYear), i18n.A("date", i18n.LongDate(l, st.Group.Close)))
		}
		desc = open + board
	}
	return title, views.FitDesc(desc, " "+i18n.T(l, "window.meta.desc_more_long"), " "+i18n.T(l, "window.meta.desc_more_short")), lead
}

// boardMeta is the title, the start of the description and the first
// sentence for the Board's window alone, for the township name ("Lake");
// checked is when the Board's schedule was last checked ("December 2, 2026").
func boardMeta(l i18n.Lang, name string, st bor.Status, checked string) (title, desc, lead string) {
	tw := i18n.A("township", name)
	day := func(t time.Time) string { return i18n.LongDate(l, t) }
	switch g := st.Group; st.State {
	case bor.Open:
		lead = i18n.T(l, "window.meta.open.lead", tw, i18n.A("close", day(g.Close)), i18n.A("evidence", day(g.EvidenceDue)))
		dl := i18n.A("date", titleDate(l, g.Close))
		return views.FitTitle(
			i18n.T(l, "window.meta.open.title1", tw, dl),
			i18n.T(l, "window.meta.open.title2", tw, dl),
			i18n.T(l, "window.meta.open.title3", tw, dl),
			i18n.T(l, "window.meta.open.title4", tw, dl)), lead, lead
	case bor.Upcoming:
		// The opening day drops its year when the window opens and closes in one.
		opens := titleDate(l, g.Open)
		if g.Open.Year() == g.Close.Year() {
			opens = i18n.ShortMonthDay(l, g.Open)
		}
		lead = i18n.T(l, "window.meta.upcoming.lead", tw, i18n.A("open", day(g.Open)), i18n.A("close", day(g.Close)))
		op, cl, op1 := i18n.A("open", opens), i18n.A("close", titleDate(l, g.Close)), i18n.A("open", titleDate(l, g.Open))
		return views.FitTitle(
			i18n.T(l, "window.meta.upcoming.title1", tw, op, cl),
			i18n.T(l, "window.meta.upcoming.title2", tw, op, cl),
			i18n.T(l, "window.meta.upcoming.title3", tw, op, cl),
			i18n.T(l, "window.meta.upcoming.title4", tw, op1),
			i18n.T(l, "window.meta.upcoming.title5", tw, op, cl),
			i18n.T(l, "window.meta.upcoming.title6", tw, op, cl)), lead, lead
	case bor.Closed:
		lead = i18n.T(l, "window.meta.closed.lead", tw, i18n.A("year", bor.SessionYear), i18n.A("date", day(g.Close)))
		dl := i18n.A("date", titleDate(l, g.Close))
		return views.FitTitle(
			i18n.T(l, "window.meta.closed.title1", tw, dl),
			i18n.T(l, "window.meta.closed.title2", tw, dl),
			i18n.T(l, "window.meta.closed.title3", tw, dl),
			i18n.T(l, "window.meta.closed.title4", tw, dl)), lead, lead
	}
	desc = i18n.T(l, "window.meta.not_posted.desc", tw, i18n.A("year", bor.SessionYear), i18n.A("checked", checked))
	pre := " " + i18n.T(l, "window.meta.not_posted.preregister")
	return views.FitTitle(
			i18n.T(l, "window.meta.not_posted.title1", tw),
			i18n.T(l, "window.meta.not_posted.title2", tw),
			i18n.T(l, "window.meta.not_posted.title3", tw),
			i18n.T(l, "window.meta.not_posted.title4", tw)),
		views.FitDesc(desc, pre),
		desc + pre
}

// townshipsDesc is /townships' description: townshipsLead, short enough for
// a search result, with every open township counted instead of named.
func townshipsDesc(l i18n.Lang, now time.Time) string {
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
	asOf := i18n.A("date", i18n.LongDate(l, bor.InChicago(now)))
	all := " " + i18n.T(l, "window.townships.all")
	if open == 0 {
		s := i18n.T(l, "window.townships.none_open", asOf)
		if !opens.IsZero() {
			s += " " + i18n.T(l, "window.townships.next_opens", i18n.A("date", i18n.LongDate(l, opens)))
		}
		return views.FitDesc(s, all)
	}
	return views.FitDesc(i18n.TN(l, "window.townships.open_count", open, asOf,
		i18n.A("next", i18n.LongDate(l, next))), all)
}

// townshipsLead is /townships' first sentence: which townships are open at
// the Board and the next last day to file, or, with none open, how many
// haven't had dates posted.
func townshipsLead(l i18n.Lang, now time.Time) string {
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
	asOf := i18n.A("date", i18n.LongDate(l, bor.InChicago(now)))
	if len(open) == 0 {
		s := i18n.T(l, "window.townships.none_open", asOf)
		if !opens.IsZero() {
			s += " " + i18n.T(l, "window.townships.next_opens", i18n.A("date", i18n.LongDate(l, opens)))
		}
		if unposted > 0 {
			s += " " + i18n.T(l, "window.townships.unposted", i18n.A("n", unposted))
		}
		return s
	}
	return i18n.T(l, "window.townships.open_list", asOf, i18n.A("townships", windowList(l, open)),
		i18n.A("next", i18n.LongDate(l, next)))
}

// windowList is format.List(items, "and") in l: "a, b and c".
func windowList(l i18n.Lang, items []string) string {
	n := len(items)
	if n < 2 {
		return strings.Join(items, "")
	}
	s := items[0]
	for _, it := range items[1 : n-1] {
		s = i18n.T(l, "window.list.comma", i18n.A("list", s), i18n.A("item", it))
	}
	return i18n.T(l, "window.list.and", i18n.A("list", s), i18n.A("item", items[n-1]))
}

// townshipWindow formats bor.StatusOf for the township pages.
//
//nolint:unparam // English until the township pages pass their language (the townships area's i18n layer).
func townshipWindow(l i18n.Lang, township string, now time.Time) views.TownshipWindow {
	st := bor.StatusOf(township, now)
	w := views.TownshipWindow{State: st.State.Slug()}
	if g := st.Group; g != nil {
		w.Group, w.Open, w.Close, w.EvidenceDue = g.Name, i18n.LongDate(l, g.Open), i18n.LongDate(l, g.Close), i18n.LongDate(l, g.EvidenceDue)
	}
	switch st.State {
	case bor.Open:
		w.Label = i18n.T(l, "window.label.open")
		w.DaysLeft = windowDaysLeft(l, st.DaysLeft)
	case bor.Upcoming:
		w.Label = i18n.T(l, "window.label.upcoming")
	case bor.Closed:
		w.Label = i18n.T(l, "window.label.closed", i18n.A("year", bor.SessionYear))
		w.EvidenceAhead = bor.EvidenceAhead(st.Group, now)
		if dec, ok := bor.DecisionOf(township); ok {
			w.Decision, w.ReReviewClose = i18n.LongDate(l, dec.Date), i18n.LongDate(l, dec.ReReviewClose)
		}
	default:
		w.Label = i18n.T(l, "window.label.not_posted")
	}
	return w
}

// decisionSentence is step 5's line on when the Board decides: its posted
// decision and re-review closing dates once the township has them, or that
// they aren't posted (growth plan §5 item 5). "" while the window hasn't
// closed, where the usual 8–16 weeks is all there is to say.
func decisionSentence(l i18n.Lang, st bor.Status) string {
	if st.State != bor.Closed {
		return ""
	}
	tw := i18n.A("township", st.Township)
	if dec, ok := bor.DecisionOf(st.Township); ok {
		// The session is named: a reader here now files in a later one.
		return i18n.T(l, "window.decision.posted", i18n.A("year", bor.SessionYear), tw,
			i18n.A("decision", i18n.LongDate(l, dec.Date)), i18n.A("rereview", i18n.LongDate(l, dec.ReReviewClose)))
	}
	return i18n.T(l, "window.decision.not_posted", tw, i18n.A("year", bor.SessionYear), i18n.A("weeks", bor.DecisionWeeks))
}

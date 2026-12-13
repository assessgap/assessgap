package web

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// deadline is one posted window or deadline, from the hand-checked constants
// in assessor and bor only. The /deadlines page and the calendar files are
// both built from deadlines(), so they can't disagree.
type deadline struct {
	office     string // "assessor" or "bor"
	kind       string // "window" or "evidence"
	group      string // the Board's group, "" for the Assessor
	year       int
	townships  []string
	start, end time.Time // inclusive Chicago dates; equal for a one-day deadline
	reopened   bool
	filed      [2]time.Time // evidence: the filing window it belongs to
	source     string
	checked    string // the constant, "2026-12-06"; pages show scheduleDates.of(office)
}

// deadlines is every posted Assessor window and Board of Review window and
// evidence deadline.
func deadlines() []deadline {
	var ds []deadline
	for _, w := range assessor.Windows {
		ds = append(ds, deadline{office: "assessor", kind: "window", year: w.Year, townships: []string{w.Township},
			start: w.Open, end: w.LastFile, source: assessor.CalendarURL, checked: assessor.ScheduleAsOf})
	}
	for _, g := range bor.Schedule {
		ts := slices.Clone(g.Townships)
		slices.Sort(ts)
		base := deadline{office: "bor", group: g.Name, year: bor.SessionYear, townships: ts, reopened: g.Reopened,
			source: bor.DatesURL, checked: bor.ScheduleAsOf}
		w, e := base, base
		w.kind, w.start, w.end = "window", g.Open, g.Close
		e.kind, e.start, e.end, e.filed = "evidence", g.EvidenceDue, g.EvidenceDue, [2]time.Time{g.Open, g.Close}
		ds = append(ds, w, e)
	}
	return ds
}

// deadlineState is a deadline's state on now's Chicago date: "open" (today
// is in it), "upcoming" or "past".
func deadlineState(d deadline, now time.Time) string {
	today := assessor.Today(now)
	switch {
	case today.Before(d.start):
		return "upcoming"
	case !today.After(d.end):
		return "open"
	}
	return "past"
}

// what names a deadline: "Assessor appeal window", "Board of Review filing
// window, group 4", "Board of Review evidence deadline, group 4".
func (d deadline) what() string {
	switch {
	case d.office == "assessor":
		return "Assessor appeal window"
	case d.kind == "evidence":
		return "Board of Review evidence deadline, group " + d.group
	}
	return "Board of Review filing window, group " + d.group
}

// whatIn is what() for the page, in language l.
func (d deadline) whatIn(l i18n.Lang) string {
	switch {
	case d.office == "assessor":
		return i18n.T(l, "deadlines.what.assessor")
	case d.kind == "evidence":
		return i18n.T(l, "deadlines.what.evidence", i18n.A("group", d.group))
	}
	return i18n.T(l, "deadlines.what.bor", i18n.A("group", d.group))
}

// dateRange is "November 3 – December 17, 2026", or one date.
func dateRange(a, b time.Time) string { return dateRangeIn(i18n.En, a, b) }

// dateRangeIn is dateRange in language l.
func dateRangeIn(l i18n.Lang, a, b time.Time) string {
	if a.Equal(b) {
		return i18n.LongDate(l, a)
	}
	if a.Year() == b.Year() {
		return i18n.MonthDay(l, a) + " – " + i18n.LongDate(l, b)
	}
	return i18n.LongDate(l, a) + " – " + i18n.LongDate(l, b)
}

// deadlinesPage sorts the deadlines for /deadlines: what's open or coming,
// soonest first, then the past (most recent first).
func deadlinesPage(l i18n.Lang, now time.Time, checked scheduleDates) views.DeadlinesData {
	today := assessor.Today(now)
	var v views.DeadlinesData
	var current, past []deadline
	for _, d := range deadlines() {
		if deadlineState(d, now) == "past" {
			past = append(past, d)
		} else {
			current = append(current, d)
		}
	}
	// Open and coming up, by the next date that matters: the last day of an
	// open window, the first day of a coming one, the day of a deadline.
	next := func(d deadline) time.Time {
		if deadlineState(d, now) == "upcoming" && d.kind == "window" {
			return d.start
		}
		return d.end
	}
	slices.SortStableFunc(current, func(a, b deadline) int { return next(a).Compare(next(b)) })
	slices.SortStableFunc(past, func(a, b deadline) int { return b.end.Compare(a.end) })
	days := func(key string, n int) string { return i18n.TN(l, key, n) }
	row := func(d deadline, state string) views.DeadlineRow {
		r := views.DeadlineRow{State: state, What: d.whatIn(l), Dates: dateRangeIn(l, d.start, d.end),
			Office: d.office, Reopened: d.reopened, Source: d.source, Checked: longISODateIn(l, checked.of(d.office))}
		for _, t := range d.townships {
			r.Townships = append(r.Townships, views.TownshipLink{Name: t, Slug: townshipSlug(t)})
		}
		// An open window's days left count today, as on the township pages,
		// in the guided check and in the emails' timing (bor.Status.DaysLeft),
		// so one window never shows two counts (#188). A deadline or an opening
		// is "in" so many days from today, which its own words say.
		left := calendarDays(today, d.end)
		switch {
		case state == "upcoming" && d.kind == "window":
			r.Status = days("deadlines.status.opens_in", calendarDays(today, d.start))
		case state == "past":
			r.Status = i18n.T(l, "deadlines.status.past")
		case d.kind == "evidence" && left == 0:
			r.Status = i18n.T(l, "deadlines.status.due_today")
		case d.kind == "evidence" && left == 1:
			r.Status = i18n.T(l, "deadlines.status.due_tomorrow")
		case d.kind == "evidence":
			r.Status = days("deadlines.status.due_in", left)
		default:
			r.Status = i18n.T(l, "deadlines.status.open", i18n.A("days_left", windowDaysLeft(l, left+1)))
		}
		return r
	}
	for _, d := range current {
		v.Current = append(v.Current, row(d, deadlineState(d, now)))
	}
	for _, d := range past {
		v.Past = append(v.Past, row(d, "past"))
	}
	for _, t := range bor.Townships {
		if bor.StatusOf(t, now).State == bor.Unscheduled {
			v.BORNotPosted = append(v.BORNotPosted, views.TownshipLink{Name: t, Slug: townshipSlug(t)})
		}
	}
	v.Calendars = townshipLinks()
	v.AssessorAsOf, v.BORAsOf = longISODateIn(l, checked.assessor), longISODateIn(l, checked.bor)
	v.NextAssessorYear = fmt.Sprint(latestAssessorYear() + 1)
	v.CityYear = fmt.Sprint(assessor.City.Next)
	return v
}

// latestAssessorYear is the latest year with a posted Assessor window.
func latestAssessorYear() int {
	y := 0
	for _, w := range assessor.Windows {
		y = max(y, w.Year)
	}
	return y
}

// calendarDays counts the dates from a to b (both Chicago midnights),
// comparing in UTC so a daylight-saving change doesn't lose a day.
func calendarDays(a, b time.Time) int {
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	return int(day(b).Sub(day(a)).Hours() / 24)
}

func (s *Server) handleDeadlines(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	s.render(w, r, views.Deadlines(s.site, deadlinesPage(i18n.From(r.Context()), now, s.checked.dates(now))))
}

// icsPath is a township's calendar file: "/il/cook/townships/bloom.ics".
func icsPath(name string) string { return townshipPath(name) + ".ics" }

// trimICS splits "bloom.ics" into "bloom", true.
func trimICS(seg string) (string, bool) {
	return strings.CutSuffix(seg, ".ics")
}

// hasUpcoming reports whether township t has a posted date on or after
// today, so the page doesn't offer an all-past calendar file as a reminder.
func hasUpcoming(t string, now time.Time) bool {
	today := assessor.Today(now)
	for _, d := range deadlines() {
		if slices.Contains(d.townships, t) && !d.end.Before(today) {
			return true
		}
	}
	return false
}

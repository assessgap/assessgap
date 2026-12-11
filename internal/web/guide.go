package web

import (
	"fmt"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
)

// The report's numbered next steps (2026-12-03) became the guided check
// (flow.go), which says each step on its own screen. What both use is here.

// windowSentence states the township's window with its dates, in l.
func windowSentence(l i18n.Lang, st bor.Status) string {
	if st.Township == "" {
		return ""
	}
	tw := i18n.A("township", st.Township)
	switch st.State {
	case bor.Open:
		return i18n.T(l, "flow.window.open", tw, i18n.A("date", i18n.LongDate(l, st.Group.Close)), i18n.A("days_left", windowDaysLeft(l, st.DaysLeft)))
	case bor.Upcoming:
		return i18n.T(l, "flow.window.upcoming", tw, i18n.A("open", i18n.LongDate(l, st.Group.Open)), i18n.A("close", i18n.LongDate(l, st.Group.Close)))
	case bor.Closed:
		return i18n.T(l, "flow.window.closed", tw, i18n.A("year", bor.SessionYear), i18n.A("date", i18n.LongDate(l, st.Group.Close)))
	}
	return i18n.T(l, "flow.window.not_posted", tw)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

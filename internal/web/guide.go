package web

import (
	"fmt"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/format"
)

// The report's numbered next steps (2026-12-03) became the guided check
// (flow.go), which says each step on its own screen. What both use is here.

// windowSentence states the township's window with its dates.
func windowSentence(st bor.Status) string {
	if st.Township == "" {
		return ""
	}
	t := st.Township + " Township"
	switch st.State {
	case bor.Open:
		return fmt.Sprintf("%s is open for Board of Review appeals until %s (%s).", t, day(st.Group.Close), format.DaysLeft(st.DaysLeft))
	case bor.Upcoming:
		return fmt.Sprintf("%s opens for Board of Review appeals on %s and closes on %s.", t, day(st.Group.Open), day(st.Group.Close))
	case bor.Closed:
		return fmt.Sprintf("%s's %d Board of Review window closed on %s.", t, bor.SessionYear, day(st.Group.Close))
	}
	return fmt.Sprintf("The Board of Review hasn't posted %s's dates yet.", t)
}

// day is a date with its year, as the site writes dates: "December 30, 2026"
// (#74; the evidence date beside it always had the year).
func day(t time.Time) string { return format.LongDate(t) }

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

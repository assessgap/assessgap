package web

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// A township's calendar file (RFC 5545): its posted Assessor and Board of
// Review dates from deadlines(), as all-day events. Each event says the dates
// and the source, and nothing else. UIDs are built from the year, the office,
// the event and the township, so a re-downloaded file updates the same
// events instead of adding copies.

// icsEvent is one all-day event.
type icsEvent struct {
	uid, summary, description, url string
	day                            time.Time // a Chicago date
	stamp                          time.Time // when its source was checked
}

// townshipEvents are township t's events: for a window, the first and last
// day; for an evidence deadline, the day. The description says when the
// source was last checked; DTSTAMP stays on the constant, which moves only
// when the dates do, like the sitemap's lastmod.
func townshipEvents(t string, checked scheduleDates) []icsEvent {
	slug := townshipSlug(t)
	var evs []icsEvent
	for _, d := range deadlines() {
		if !slices.Contains(d.townships, t) {
			continue
		}
		stamp, err := time.Parse("2006-01-02", d.checked)
		if err != nil {
			continue
		}
		office := "Cook County Assessor"
		if d.office == "bor" {
			office = "Cook County Board of Review"
		}
		dates := dateRange(d.start, d.end)
		if d.kind == "evidence" {
			dates += ", for appeals filed in the Board's " + dateRange(d.filed[0], d.filed[1]) + " window"
		}
		desc := fmt.Sprintf("%s, %s Township: %s. Source: %s, checked %s.",
			d.what(), t, dates, d.source, longISODate(checked.of(d.office)))
		if d.reopened {
			desc = "Reopened. " + desc
		}
		ev := func(key, summary string, day time.Time) icsEvent {
			return icsEvent{uid: fmt.Sprintf("%d-%s-%s-%s@assessgap.com", d.year, d.office, key, slug),
				summary: summary, description: desc, url: d.source, day: day, stamp: stamp}
		}
		switch d.kind {
		case "evidence":
			evs = append(evs, ev("evidence", office+": evidence deadline, "+t+" Township", d.end))
		default:
			evs = append(evs,
				ev("opens", office+": appeals open, "+t+" Township", d.start),
				ev("closes", office+": last day to file, "+t+" Township", d.end))
		}
	}
	slices.SortStableFunc(evs, func(a, b icsEvent) int { return a.day.Compare(b.day) })
	return evs
}

// townshipICS is township t's calendar file.
func townshipICS(t string, checked scheduleDates) []byte {
	var b strings.Builder
	line := func(s string) { b.WriteString(foldICS(s)) }
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//AssessGap//Cook County appeal dates//EN")
	line("CALSCALE:GREGORIAN")
	line("METHOD:PUBLISH")
	line("X-WR-CALNAME:" + escapeICS(t+" Township appeal dates"))
	line("X-WR-TIMEZONE:America/Chicago")
	for _, e := range townshipEvents(t, checked) {
		line("BEGIN:VEVENT")
		line("UID:" + e.uid)
		line("DTSTAMP:" + e.stamp.Format("20060102") + "T000000Z")
		// All-day: the Chicago date, and DTEND the next day (exclusive).
		line("DTSTART;VALUE=DATE:" + e.day.Format("20060102"))
		line("DTEND;VALUE=DATE:" + e.day.AddDate(0, 0, 1).Format("20060102"))
		line("SUMMARY:" + escapeICS(e.summary))
		line("DESCRIPTION:" + escapeICS(e.description))
		line("URL:" + e.url)
		line("TRANSP:TRANSPARENT")
		line("END:VEVENT")
	}
	line("END:VCALENDAR")
	return []byte(b.String())
}

// escapeICS escapes a TEXT value (RFC 5545 §3.3.11).
func escapeICS(s string) string {
	return strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\n", `\n`).Replace(s)
}

// foldICS ends a content line with CRLF, folding it so no line is over 75
// octets (RFC 5545 §3.1), without splitting a UTF-8 character.
func foldICS(s string) string {
	var b strings.Builder
	limit := 75
	for len(s) > limit {
		cut := limit
		for cut > 0 && !utf8Start(s[cut]) {
			cut--
		}
		b.WriteString(s[:cut] + "\r\n ")
		s = s[cut:]
		limit = 74 // the leading space counts
	}
	b.WriteString(s + "\r\n")
	return b.String()
}

// utf8Start reports whether c begins a UTF-8 character.
func utf8Start(c byte) bool { return c&0xC0 != 0x80 }

// handleTownshipICS serves /townships/<slug>.ics.
func (s *Server) handleTownshipICS(w http.ResponseWriter, r *http.Request, seg string) {
	name, canonical, ok := resolveTownship(seg)
	if !ok {
		s.notFound(w, r)
		return
	}
	if !canonical {
		http.Redirect(w, r, (&url.URL{Path: icsPath(name)}).String(), http.StatusMovedPermanently)
		return
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+townshipSlug(name)+`-appeal-dates.ics"`)
	w.Write(townshipICS(name, s.checked.dates(time.Now())))
}

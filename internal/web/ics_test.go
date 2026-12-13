package web

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TestTownshipICS checks the calendar files built from the constants: valid
// RFC 5545 framing, stable UIDs, and all-day events on the right Chicago
// dates. Hyde Park has a 2026 Assessor window (August 26 – October 8) and is
// in the Board's group 4 (November 9 – December 8, evidence December 18).
// Worth's group 5 evidence deadline, January 9, 2027, crosses the year.
// Update with assessor.Windows and bor.Schedule.
func TestTownshipICS(t *testing.T) {
	tests := []struct {
		township string
		want     [][3]string // UID, DTSTART, DTEND
	}{
		{"Hyde Park", [][3]string{
			{"2026-assessor-opens-hyde-park@assessgap.com", "20260826", "20260827"},
			{"2026-assessor-closes-hyde-park@assessgap.com", "20261008", "20261009"},
			{"2026-bor-opens-hyde-park@assessgap.com", "20261109", "20261110"},
			{"2026-bor-closes-hyde-park@assessgap.com", "20261208", "20261209"},
			{"2026-bor-evidence-hyde-park@assessgap.com", "20261218", "20261219"},
		}},
		{"Worth", [][3]string{
			{"2026-assessor-opens-worth@assessgap.com", "20260901", "20260902"},
			{"2026-assessor-closes-worth@assessgap.com", "20261015", "20261016"},
			{"2026-bor-opens-worth@assessgap.com", "20261201", "20261202"},
			{"2026-bor-closes-worth@assessgap.com", "20261230", "20261231"},
			{"2026-bor-evidence-worth@assessgap.com", "20270109", "20270110"},
		}},
		// No Board dates posted: the Assessor's window only.
		{"Bloom", [][3]string{
			{"2026-assessor-opens-bloom@assessgap.com", "20261103", "20261104"},
			{"2026-assessor-closes-bloom@assessgap.com", "20261217", "20261218"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.township, func(t *testing.T) {
			raw := string(townshipICS(tt.township, compiledDates))
			if !strings.HasSuffix(raw, "\r\n") || strings.Contains(strings.ReplaceAll(raw, "\r\n", ""), "\n") {
				t.Fatal("lines must end in CRLF, with no bare LF")
			}
			for _, l := range strings.Split(strings.TrimSuffix(raw, "\r\n"), "\r\n") {
				if len(l) > 75 {
					t.Errorf("line over 75 octets: %q", l)
				}
			}
			// Unfold, then read each event's properties.
			lines := strings.Split(strings.ReplaceAll(strings.TrimSuffix(raw, "\r\n"), "\r\n ", ""), "\r\n")
			if lines[0] != "BEGIN:VCALENDAR" || lines[len(lines)-1] != "END:VCALENDAR" || !strings.Contains(raw, "\r\nVERSION:2.0\r\n") {
				t.Fatalf("not a VCALENDAR:\n%s", raw)
			}
			var got [][3]string
			var ev map[string]string
			for _, l := range lines {
				switch {
				case l == "BEGIN:VEVENT":
					ev = map[string]string{}
				case l == "END:VEVENT":
					for _, k := range []string{"UID", "DTSTAMP", "SUMMARY", "DESCRIPTION", "URL"} {
						if ev[k] == "" {
							t.Errorf("event %s has no %s", ev["UID"], k)
						}
					}
					if !strings.Contains(ev["DESCRIPTION"], "Source: https://") || !strings.Contains(ev["DESCRIPTION"], "checked ") {
						t.Errorf("event %s: description lacks the source: %s", ev["UID"], ev["DESCRIPTION"])
					}
					got = append(got, [3]string{ev["UID"], ev["DTSTART;VALUE=DATE"], ev["DTEND;VALUE=DATE"]})
					ev = nil
				case ev != nil:
					k, v, _ := strings.Cut(l, ":")
					ev[k] = v
				}
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d events %v; want %v", len(got), got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("event %d = %v; want %v", i, got[i], tt.want[i])
				}
			}
			if string(townshipICS(tt.township, compiledDates)) != raw {
				t.Error("a second build differs: the file must be the same until the constants change")
			}
		})
	}
}

func TestFoldICS(t *testing.T) {
	long := "DESCRIPTION:" + strings.Repeat("é", 60) // 2-octet characters across the fold
	got := foldICS(long)
	parts := strings.Split(strings.TrimSuffix(got, "\r\n"), "\r\n ")
	if len(parts) < 2 || strings.Join(parts, "") != long {
		t.Fatalf("fold lost or split text: %q", got)
	}
	for i, p := range parts {
		if !utf8.ValidString(p) || i == 0 && len(p) > 75 || i > 0 && len(p) > 74 {
			t.Errorf("fold part %d splits a character or is too long: %q", i, p)
		}
	}
}

// TestTownshipICSRoute serves the file and redirects a variant spelling.
func TestTownshipICSRoute(t *testing.T) {
	ts := newTestServer(t)
	for _, path := range []string{"/il/cook/townships/bloom.ics", "/il/cook/townships/Lake_View.ics"} {
		status, h, body := get(t, ts.URL+path)
		if status != 200 || !strings.HasPrefix(h.Get("Content-Type"), "text/calendar") || !strings.HasPrefix(string(body), "BEGIN:VCALENDAR") {
			t.Errorf("%s: %d %s", path, status, h.Get("Content-Type"))
		}
	}
	if status, _, _ := get(t, ts.URL+"/il/cook/townships/springfield.ics"); status != 404 {
		t.Errorf("unknown township: %d, want 404", status)
	}
}

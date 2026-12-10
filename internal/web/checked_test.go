package web

import (
	"bytes"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/assessor"
)

// june is a Chicago wall-clock time in June 2027, after both constants.
func june(d, h int) time.Time {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		panic(err)
	}
	return time.Date(2027, time.June, d, h, 0, 0, 0, loc)
}

// writeChecked writes content to dir's schedule-checked file with modification time mod.
func writeChecked(t *testing.T, dir, content string, mod time.Time) {
	t.Helper()
	p := filepath.Join(dir, ScheduleCheckedFile)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
}

// TestScheduleCheckedDates: the file's date shows only when it's a valid date
// no later than today in Chicago, and only where it's later than a constant.
// The dates are in mid-2027, well after both constants.
func TestScheduleCheckedDates(t *testing.T) {
	june1 := june(1, 21) // 02:00 UTC on June 2
	later := scheduleDates{bor: "2027-06-01", assessor: "2027-06-01"}
	tests := []struct {
		name    string
		content *string // nil: no file
		dir     bool    // a directory where the file should be: unreadable
		want    scheduleDates
	}{
		{"no file", nil, false, compiledDates},
		{"later wins", ptr("2027-06-01\n"), false, later},
		{"surrounding space", ptr("  2027-06-01 \r\n"), false, later},
		{"earlier than the constants", ptr("2026-01-01"), false, compiledDates},
		{"tomorrow in Chicago, today in UTC", ptr("2027-06-02"), false, compiledDates},
		{"empty", ptr(""), false, compiledDates},
		{"not ISO", ptr("06/01/2027"), false, compiledDates},
		{"not a day", ptr("2027-02-30"), false, compiledDates},
		{"unpadded", ptr("2027-6-1"), false, compiledDates},
		{"two dates", ptr("2027-06-01\n2027-05-01"), false, compiledDates},
		{"date then junk", ptr("2027-06-01" + strings.Repeat(" ", 60) + "x"), false, compiledDates},
		{"unreadable", nil, true, compiledDates},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			switch {
			case tt.content != nil:
				writeChecked(t, dir, *tt.content, june1)
			case tt.dir:
				if err := os.Mkdir(filepath.Join(dir, ScheduleCheckedFile), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			c := newScheduleCheck(filepath.Join(dir, ScheduleCheckedFile), slog.New(slog.NewTextHandler(io.Discard, nil)))
			if got := c.dates(june1); got != tt.want {
				t.Errorf("dates = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestScheduleCheckedLaterOfEach: each office takes the later of its own
// constant and the file, so a date between the two constants moves one only.
func TestScheduleCheckedLaterOfEach(t *testing.T) {
	lo, hi := min(compiledDates.bor, compiledDates.assessor), max(compiledDates.bor, compiledDates.assessor)
	mid, _ := time.Parse(time.DateOnly, lo)
	between := mid.AddDate(0, 0, 1).Format(time.DateOnly)
	if between >= hi {
		t.Skip("the constants are a day or less apart")
	}
	dir := t.TempDir()
	writeChecked(t, dir, between, time.Now())
	got := newScheduleCheck(filepath.Join(dir, ScheduleCheckedFile), slog.New(slog.NewTextHandler(io.Discard, nil))).dates(june(1, 12))
	for _, d := range []struct{ name, got, constant string }{{"bor", got.bor, compiledDates.bor}, {"assessor", got.assessor, compiledDates.assessor}} {
		if want := max(d.constant, between); d.got != want {
			t.Errorf("%s = %s, want %s", d.name, d.got, want)
		}
	}
}

// TestScheduleCheckedReread: the file is looked at most once a minute, and
// re-read when its modification time changes; a deleted file means the
// constants again.
func TestScheduleCheckedReread(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ScheduleCheckedFile)
	now := june(10, 12)
	writeChecked(t, dir, "2027-06-01", now.Add(-time.Hour))
	c := newScheduleCheck(path, slog.New(slog.NewTextHandler(io.Discard, nil)))
	steps := []struct {
		after  time.Duration
		change func()
		want   string // the bor date
	}{
		{0, nil, "2027-06-01"},
		{10 * time.Second, func() { writeChecked(t, dir, "2027-06-02", now) }, "2027-06-01"}, // within the minute
		{61 * time.Second, nil, "2027-06-02"},
		// Same size, new modification time.
		{62 * time.Second, func() { writeChecked(t, dir, "2027-06-03", now.Add(time.Second)) }, "2027-06-02"},
		{122 * time.Second, nil, "2027-06-03"},
		{123 * time.Second, func() {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}, "2027-06-03"},
		{183 * time.Second, nil, compiledDates.bor},
	}
	for i, s := range steps {
		if s.change != nil {
			s.change()
		}
		if got := c.dates(now.Add(s.after)).bor; got != s.want {
			t.Errorf("step %d (+%s): bor = %s, want %s", i, s.after, got, s.want)
		}
	}
}

// TestScheduleCheckedLogsOncePerChange: a bad file is logged when it
// appears or changes, not on every look.
func TestScheduleCheckedLogsOncePerChange(t *testing.T) {
	dir := t.TempDir()
	var logs bytes.Buffer
	c := newScheduleCheck(filepath.Join(dir, ScheduleCheckedFile), slog.New(slog.NewTextHandler(&logs, nil)))
	now := june(10, 12)
	look := func(minutes int) { c.dates(now.Add(time.Duration(minutes) * time.Minute)) }

	writeChecked(t, dir, "junk", now)
	look(0)
	look(2)
	look(4)
	if n := strings.Count(logs.String(), "\n"); n != 1 {
		t.Fatalf("a malformed file logged %d times, want 1:\n%s", n, logs.String())
	}
	writeChecked(t, dir, "2027-07-01", now.Add(time.Second)) // in the future
	look(6)
	look(8)
	if n := strings.Count(logs.String(), "\n"); n != 2 {
		t.Fatalf("after a future date: %d lines, want 2:\n%s", n, logs.String())
	}
	if err := os.Remove(filepath.Join(dir, ScheduleCheckedFile)); err != nil {
		t.Fatal(err)
	}
	look(10)
	if n := strings.Count(logs.String(), "\n"); n != 2 {
		t.Errorf("a missing file logged: %d lines, want 2:\n%s", n, logs.String())
	}
}

// TestScheduleCheckedPages: with the file in place, every surface that says
// when the schedules were checked says its date. Today is the only date
// that is always valid and never earlier than the constants.
func TestScheduleCheckedPages(t *testing.T) {
	site, _ := newSite(t, true)
	dir := t.TempDir()
	today := assessor.Today(time.Now()).Format(time.DateOnly)
	writeChecked(t, dir, today, time.Now())
	site.WatchScheduleChecked(dir) // before serving, as serve does
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)
	want := "checked " + longISODate(today)

	for _, path := range []string{"/townships", "/townships/worth", "/townships/jefferson", "/deadlines", "/townships/worth.ics"} {
		status, _, body := get(t, ts.URL+path)
		if status != 200 {
			t.Fatalf("%s: status %d", path, status)
		}
		// Unfold and unescape calendar lines.
		b := strings.NewReplacer("\r\n ", "", `\,`, ",").Replace(string(body))
		if !strings.Contains(b, want) {
			t.Errorf("%s doesn't say %q", path, want)
		}
		for _, constant := range []string{compiledDates.bor, compiledDates.assessor} {
			if constant != today && strings.Contains(b, "checked "+longISODate(constant)) {
				t.Errorf("%s still says checked %s", path, longISODate(constant))
			}
		}
	}
	// The sitemap's lastmod stays on the constants.
	_, _, body := get(t, ts.URL+"/sitemap.xml")
	if lm := "<lastmod>" + max(compiledDates.bor, compiledDates.assessor) + "</lastmod>"; !strings.Contains(string(body), lm) {
		t.Errorf("sitemap lacks %s", lm)
	}
}

func ptr(s string) *string { return &s }

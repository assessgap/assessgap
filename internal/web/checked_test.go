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

// The tests' dates count from half a year after the later constant, so a
// calendar PR that moves the constants doesn't break them.

// at is a Chicago wall-clock time, hour h, n days after that base.
func at(n, h int) time.Time {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		panic(err)
	}
	base, err := time.Parse(time.DateOnly, max(compiledDates.bor, compiledDates.assessor))
	if err != nil {
		panic(err)
	}
	base = base.AddDate(0, 0, 183+n)
	return time.Date(base.Year(), base.Month(), base.Day(), h, 0, 0, 0, loc)
}

// iso is at's date as the file holds it, "2027-06-01".
func iso(n int) string { return at(n, 12).Format(time.DateOnly) }

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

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
func TestScheduleCheckedDates(t *testing.T) {
	now := at(0, 21) // 9 pm in Chicago is the next day in UTC
	later := scheduleDates{bor: iso(0), assessor: iso(0)}
	tests := []struct {
		name    string
		content *string // nil: no file
		dir     bool    // a directory where the file should be: unreadable
		want    scheduleDates
	}{
		{"no file", nil, false, compiledDates},
		{"later wins", ptr(iso(0) + "\n"), false, later},
		{"surrounding space", ptr("  " + iso(0) + " \r\n"), false, later},
		{"earlier than the constants", ptr("2026-01-01"), false, compiledDates},
		{"tomorrow in Chicago, today in UTC", ptr(iso(1)), false, compiledDates},
		{"empty", ptr(""), false, compiledDates},
		{"not ISO", ptr(now.Format("01/02/2006")), false, compiledDates},
		{"not a day", ptr("2027-02-30"), false, compiledDates},
		{"unpadded", ptr("2027-6-1"), false, compiledDates},
		{"two dates", ptr(iso(0) + "\n" + iso(-1)), false, compiledDates},
		{"date then junk", ptr(iso(0) + strings.Repeat(" ", 60) + "x"), false, compiledDates},
		{"unreadable", nil, true, compiledDates},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			switch {
			case tt.content != nil:
				writeChecked(t, dir, *tt.content, now)
			case tt.dir:
				if err := os.Mkdir(filepath.Join(dir, ScheduleCheckedFile), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			c := newScheduleCheck(filepath.Join(dir, ScheduleCheckedFile), quietLog())
			if got := c.dates(now); got != tt.want {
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
	got := newScheduleCheck(filepath.Join(dir, ScheduleCheckedFile), quietLog()).dates(at(0, 12))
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
	now := at(9, 12)
	writeChecked(t, dir, iso(0), now.Add(-time.Hour))
	c := newScheduleCheck(path, quietLog())
	steps := []struct {
		after  time.Duration
		change func()
		want   string // the bor date
	}{
		{0, nil, iso(0)},
		{10 * time.Second, func() { writeChecked(t, dir, iso(1), now) }, iso(0)}, // within the minute
		{61 * time.Second, nil, iso(1)},
		// Same size, new modification time.
		{62 * time.Second, func() { writeChecked(t, dir, iso(2), now.Add(time.Second)) }, iso(1)},
		{122 * time.Second, nil, iso(2)},
		{123 * time.Second, func() {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}, iso(2)},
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

// TestScheduleCheckedPermissionFix: a file the site couldn't read is tried
// again, since a chmod changes neither its modification time nor its size.
func TestScheduleCheckedPermissionFix(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads any file")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, ScheduleCheckedFile)
	now := at(9, 12)
	writeChecked(t, dir, iso(0), now)
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	c := newScheduleCheck(path, quietLog())
	if got := c.dates(now).bor; got != compiledDates.bor {
		t.Fatalf("unreadable: bor = %s, want %s", got, compiledDates.bor)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := c.dates(now.Add(time.Minute)).bor; got != iso(0) {
		t.Errorf("after chmod: bor = %s, want %s", got, iso(0))
	}
}

// TestScheduleCheckedLogsOncePerChange: a bad file is logged when it
// appears or changes, not on every look.
func TestScheduleCheckedLogsOncePerChange(t *testing.T) {
	dir := t.TempDir()
	var logs bytes.Buffer
	c := newScheduleCheck(filepath.Join(dir, ScheduleCheckedFile), slog.New(slog.NewTextHandler(&logs, nil)))
	now := at(9, 12)
	look := func(minutes int) { c.dates(now.Add(time.Duration(minutes) * time.Minute)) }
	lines := func(want int, what string) {
		t.Helper()
		if n := strings.Count(logs.String(), "\n"); n != want {
			t.Fatalf("%s: %d log lines, want %d:\n%s", what, n, want, logs.String())
		}
	}

	writeChecked(t, dir, "junk", now)
	look(0)
	look(2)
	look(4)
	lines(1, "a malformed file")
	writeChecked(t, dir, "more junk", now.Add(time.Second)) // the same problem, a new version
	look(6)
	look(8)
	lines(2, "a second malformed version")
	writeChecked(t, dir, iso(30), now.Add(2*time.Second)) // in the future
	look(10)
	look(12)
	lines(3, "a future date")
	if err := os.Remove(filepath.Join(dir, ScheduleCheckedFile)); err != nil {
		t.Fatal(err)
	}
	look(14)
	lines(3, "a missing file")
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

	for _, path := range []string{"/il/cook/townships", "/il/cook/townships/worth", "/il/cook/townships/jefferson", "/il/cook/deadlines", "/il/cook/townships/worth.ics"} {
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

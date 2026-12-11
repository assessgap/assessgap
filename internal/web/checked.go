package web

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
)

// The pages say when the Board's and the Assessor's schedules were last
// checked. The constants only move when a calendar PR changes dates, but the
// ops side re-verifies both sources daily; after a check that finds nothing
// to change it writes that day to ScheduleCheckedFile, next to the app
// database, so the pages don't read as stale. The file only ever moves the
// date later, and never past today. Sitemap lastmod stays on the constants:
// it means the content changed, not that it was re-checked.

// ScheduleCheckedFile is the file's name, in the app database's directory.
// Its content is one date, "2026-12-10".
const ScheduleCheckedFile = "schedule-checked"

// scheduleDates are the days each office's posted schedule was last
// verified, as ISO dates ("2026-12-06").
type scheduleDates struct{ bor, assessor string }

// compiledDates are the constants, used when no later check is on file.
var compiledDates = scheduleDates{bor: bor.ScheduleAsOf, assessor: assessor.ScheduleAsOf}

// of is office's date: "bor" or "assessor", as in deadline.office.
func (d scheduleDates) of(office string) string {
	if office == "bor" {
		return d.bor
	}
	return d.assessor
}

// scheduleStatEvery is how often the file is looked at, at most.
const scheduleStatEvery = time.Minute

// scheduleCheck reads ScheduleCheckedFile. A nil *scheduleCheck gives the
// constants. It never fails a request: a file it can't use is ignored, and
// logged once per change.
type scheduleCheck struct {
	path string
	log  *slog.Logger

	mu       sync.Mutex
	statted  time.Time // when the file was last looked at; zero before the first look
	read     bool      // whether mod and size are of the version last read
	mod      time.Time // that version's modification time and size
	size     int64
	date     string // the file's date if well-formed, else ""
	problem  string // the last problem logged (its key), so a repeat isn't
	toldLate bool   // whether this version's future date was logged
}

func newScheduleCheck(path string, log *slog.Logger) *scheduleCheck {
	return &scheduleCheck{path: path, log: log}
}

// dates are the dates to show at now: for each office, the later of its
// constant and the file's date, unless that date is after today in Chicago.
func (c *scheduleCheck) dates(now time.Time) scheduleDates {
	if c == nil {
		return compiledDates
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.statted.IsZero() || now.Sub(c.statted) >= scheduleStatEvery || now.Before(c.statted) {
		c.statted = now
		c.refresh()
	}
	d := compiledDates
	if c.date == "" {
		return d
	}
	if today := assessor.Today(now).Format(time.DateOnly); c.date > today {
		if !c.toldLate {
			c.toldLate = true
			c.log.Warn("schedule-checked date is after today; showing the compiled dates", "path", c.path, "date", c.date, "today", today)
		}
		return d
	}
	d.bor, d.assessor = max(d.bor, c.date), max(d.assessor, c.date)
	return d
}

// refresh re-reads the file if its modification time or size changed.
func (c *scheduleCheck) refresh() {
	fi, err := os.Stat(c.path)
	if errors.Is(err, fs.ErrNotExist) {
		c.forget()
		c.problem = "" // a file that comes back with the same problem is a change
		return
	}
	if err != nil {
		c.forget()
		c.report("schedule-checked file unreadable; showing the compiled dates", err.Error(), err.Error())
		return
	}
	if c.read && c.mod.Equal(fi.ModTime()) && c.size == fi.Size() {
		return
	}
	c.forget()
	date, err := readScheduleDate(c.path)
	if err != nil {
		// Not marked read, so the next look retries: a chown or chmod that
		// makes it readable changes neither its modification time nor its
		// size. The key logs each version's problem once.
		c.report("schedule-checked file ignored; showing the compiled dates", err.Error(),
			fmt.Sprintf("%s|%d|%s", fi.ModTime(), fi.Size(), err))
		return
	}
	c.read, c.mod, c.size = true, fi.ModTime(), fi.Size()
	c.date, c.problem = date, ""
}

func (c *scheduleCheck) forget() {
	c.read, c.mod, c.size, c.date, c.toldLate = false, time.Time{}, 0, "", false
}

// report logs a problem unless key is the one logged last.
func (c *scheduleCheck) report(msg, problem, key string) {
	if key == c.problem {
		return
	}
	c.problem = key
	c.log.Warn(msg, "path", c.path, "err", problem)
}

var errScheduleFormat = errors.New("want one date, YYYY-MM-DD")

// readScheduleDate reads one ISO date, allowing surrounding whitespace.
func readScheduleDate(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 65))
	if err != nil {
		return "", err
	}
	if len(b) > 64 {
		return "", errScheduleFormat
	}
	s := string(bytes.TrimSpace(b))
	t, err := time.Parse(time.DateOnly, s)
	if err != nil || t.Format(time.DateOnly) != s {
		return "", errScheduleFormat
	}
	return s, nil
}

// WatchScheduleChecked shows the date in ScheduleCheckedFile in appDir (the
// app database's directory) as the schedules' "checked" date when it's later.
func (s *Server) WatchScheduleChecked(appDir string) {
	s.checked = newScheduleCheck(filepath.Join(appDir, ScheduleCheckedFile), s.Log)
}

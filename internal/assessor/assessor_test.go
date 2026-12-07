package assessor

import (
	"fmt"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
)

// TestStatusOf uses Bloom's 2026 window (November 3 – December 17, 2026) and
// Rich's (October 21 – December 4). Update the dates with Windows.
func TestStatusOf(t *testing.T) {
	at := func(s string) time.Time { return d(s).Add(15 * time.Hour) } // 3 pm in Chicago
	tests := []struct {
		name string
		town string
		now  time.Time
		want State
		days int
	}{
		{"first day", "Bloom", at("2026-11-03"), Open, 45},
		{"mid-window", "Bloom", at("2026-12-06"), Open, 12},
		{"last day, any case", "bloom", at("2026-12-17"), Open, 1},
		// 03:00 UTC on Dec 18 is still 9 pm on Dec 17 in Chicago.
		{"UTC instant on the last evening", "Bloom", time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC), Open, 1},
		{"day after", "Bloom", at("2026-12-18"), Closed, 0},
		{"day before notices", "Bloom", at("2026-11-02"), Upcoming, 0},
		{"closed two days ago", "Rich", at("2026-12-06"), Closed, 0},
		{"not a township", "Springfield", at("2026-12-06"), NotPosted, 0},
	}
	for _, tt := range tests {
		got := StatusOf(tt.town, tt.now)
		if got.State != tt.want || got.DaysLeft != tt.days {
			t.Errorf("%s: StatusOf(%q, %s) = %s, %d days left; want %s, %d", tt.name, tt.town, tt.now, got.State.Slug(), got.DaysLeft, tt.want.Slug(), tt.days)
		}
		if (got.Window == nil) != (tt.want == NotPosted) {
			t.Errorf("%s: window %v with state %s", tt.name, got.Window, got.State.Slug())
		}
	}
}

// TestStatusOfLatestYear: once a 2027 window is posted, it is the one shown,
// whatever order Windows lists them in.
func TestStatusOfLatestYear(t *testing.T) {
	saved := Windows
	t.Cleanup(func() { Windows = saved })
	Windows = []Window{
		{"Jefferson", 2027, d("2027-03-01"), d("2027-04-14")},
		{"Jefferson", 2026, d("2026-09-29"), d("2026-11-12")},
	}
	got := StatusOf("Jefferson", d("2027-01-15"))
	if got.Window == nil || got.Window.Year != 2027 || got.State != Upcoming {
		t.Errorf("StatusOf = %+v; want the 2027 window, upcoming", got)
	}
}

// TestTriads: every township has a triad (a missing one would show no
// reassessment year), and the city's eight are reassessed in 2027.
func TestTriads(t *testing.T) {
	counts := map[*Triad]int{}
	for _, n := range bor.Townships {
		tr := TriadOf(n)
		if tr == nil {
			t.Errorf("%s has no triad", n)
			continue
		}
		counts[tr]++
	}
	if counts[&City] != 8 || counts[&North] != 13 || counts[&SouthWest] != 17 {
		t.Errorf("triad sizes city %d, north %d, south/west %d; want 8, 13, 17", counts[&City], counts[&North], counts[&SouthWest])
	}
	tests := []struct {
		township string
		year     int
		want     bool
	}{
		{"Jefferson", 2027, true}, {"Jefferson", 2024, true}, {"Jefferson", 2021, true}, {"Jefferson", 2026, false},
		{"Evanston", 2025, true}, {"Evanston", 2028, true}, {"Evanston", 2027, false},
		{"Bloom", 2026, true}, {"Bloom", 2023, true}, {"Bloom", 2027, false},
	}
	for _, tt := range tests {
		if got := TriadOf(tt.township).Reassessed(tt.year); got != tt.want {
			t.Errorf("%s reassessed in %d = %v; want %v", tt.township, tt.year, got, tt.want)
		}
	}
}

// TestWindowsValid checks the hand-edited windows: dates in order, each
// township once a year, every name spelled as in bor.Townships (StatusOf
// matches names, so "Lakeview" would silently read as not posted).
func TestWindowsValid(t *testing.T) {
	known := map[string]bool{}
	for _, n := range bor.Townships {
		known[n] = true
	}
	seen := map[string]bool{}
	for _, w := range Windows {
		if !w.LastFile.After(w.Open) {
			t.Errorf("%s %d: last file date %s not after %s", w.Township, w.Year, w.LastFile, w.Open)
		}
		if w.Open.Year() != w.Year && w.LastFile.Year() != w.Year {
			t.Errorf("%s %d: dates in another year", w.Township, w.Year)
		}
		k := fmt.Sprint(w.Township, "/", w.Year)
		if seen[k] {
			t.Errorf("%s listed twice for %d", w.Township, w.Year)
		}
		seen[k] = true
		if !known[w.Township] {
			t.Errorf("township %q is not spelled as in bor.Townships", w.Township)
		}
	}
}

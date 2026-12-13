// Package format writes the figures and names a homeowner reads the same way
// on every surface: the report page, the evidence report PDF and the CLI.
//
// It is a leaf: it imports no other package of this module, so the engine's
// thresholds (what counts as "about equal") are passed in by the caller. What
// a surface shows for an unknown value ("?", "–" or nothing) stays with that
// surface, and is passed in where a function needs one.
package format

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/dustin/go-humanize"
)

// Money is a dollar amount rounded to the dollar: "$12,345".
func Money(v float64) string { return "$" + humanize.Comma(int64(math.Round(v))) }

// Num is a count or area rounded to a whole number: "1,234".
func Num(v float64) string { return humanize.Comma(int64(math.Round(v))) }

// PerSF is a rate per square foot, to the cent: "$12.34".
func PerSF(v float64) string { return fmt.Sprintf("$%.2f", v) }

// Pct is a fraction as a whole percent: 0.123 is "12%".
func Pct(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }

// Gap is a rate's position against the median: "about equal to" when inLine,
// otherwise "12% above" or "12% below".
func Gap(g float64, inLine bool) string {
	switch {
	case inLine:
		return "about equal to"
	case g > 0:
		return Pct(g) + " above"
	}
	return Pct(-g) + " below"
}

// Baths is a bathroom count, with a half bath as ".5": "2" or "1.5".
func Baths(b float64) string {
	if b == math.Trunc(b) {
		return fmt.Sprintf("%.0f", b)
	}
	return fmt.Sprintf("%.1f", b)
}

// Miles is a distance from the subject: "<0.1 mi" or "0.4 mi", and unknown
// when the distance isn't known (negative).
func Miles(mi float64, unknown string) string {
	switch {
	case mi < 0:
		return unknown
	case mi < 0.1:
		return "<0.1 mi"
	}
	return fmt.Sprintf("%.1f mi", mi)
}

// LongDate is a date written out: "September 1, 2026".
func LongDate(t time.Time) string { return t.Format("January 2, 2006") }

// LongISODate writes out an ISO date ("2026-12-02" → "December 2, 2026"),
// for the checked-on constants; anything else is returned as is.
func LongISODate(s string) string {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return s
	}
	return LongDate(t)
}

// Month is a month and year, "May 2024", from an ISO date or "2024-05";
// anything else is returned as is.
func Month(s string) string {
	if len(s) < 7 {
		return s
	}
	t, err := time.Parse("2006-01", s[:7])
	if err != nil {
		return s
	}
	return t.Format("January 2006")
}

// DaysLeft is an open filing window's remaining days, counting today: "12
// days left", or "last day" when it closes today.
func DaysLeft(n int) string {
	if n == 1 {
		return "last day"
	}
	return fmt.Sprintf("%d days left", n)
}

// TitleCase renders "5555 W BELMONT AVE" as "5555 W Belmont Ave". Each part
// of a hyphenated word starts upper case ("Cal-Sag"), and so does a name
// after a one-letter prefix ("O'Brien", "O’Brien"); "St John's" keeps its
// lower-case "s". A word that starts with a digit is a number or a unit and
// stays as written ("2S", "1-A"), except an ordinal ("168th").
func TitleCase(s string) string {
	ws := strings.Fields(s)
	for i, w := range ws {
		if w[0] >= '0' && w[0] <= '9' {
			if isOrdinal(w) {
				ws[i] = strings.ToLower(w)
			}
			continue
		}
		w = strings.ToLower(w)
		if len(w) == 1 && strings.Contains("nsew", w) {
			ws[i] = strings.ToUpper(w)
			continue
		}
		parts := strings.Split(w, "-")
		for j, p := range parts {
			parts[j] = titleWord(p)
		}
		ws[i] = strings.Join(parts, "-")
	}
	return strings.Join(ws, " ")
}

// titleWord upper-cases p's first letter, and the letter after a one-letter
// prefix and an apostrophe.
func titleWord(p string) string {
	r := []rune(p)
	if len(r) > 2 && (r[1] == '\'' || r[1] == '’') {
		r[2] = unicode.ToUpper(r[2])
	}
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// isOrdinal reports whether w is a numbered street or floor ("119TH",
// "1ST"). It is address.isOrdinal's rule: format is a leaf (it imports
// nothing from this module), so it keeps its own copy.
func isOrdinal(w string) bool {
	n := strings.ToUpper(strings.TrimLeft(w, "0123456789"))
	return len(n) < len(w) && (n == "ST" || n == "ND" || n == "RD" || n == "TH")
}

// Address renders a county street address for reading: TitleCase, without
// the Assessor's trailing "HSE", which marks the house on a lot and isn't
// part of the address anyone writes ("12553 PARKSIDE AVE HSE" is "12553
// Parkside Ave"). It needs a house number and a street before it.
func Address(s string) string {
	ws := strings.Fields(s)
	if n := len(ws); n >= 3 && strings.EqualFold(ws[n-1], "HSE") {
		ws = ws[:n-1]
	}
	return TitleCase(strings.Join(ws, " "))
}

// PIN renders a 14-digit PIN as 13-28-100-027-0000, and anything else as is.
func PIN(p string) string {
	if len(p) != 14 {
		return p
	}
	return p[0:2] + "-" + p[2:4] + "-" + p[4:7] + "-" + p[7:10] + "-" + p[10:14]
}

// List joins items as "a", "a and b" or "a, b and c", with conj in place of
// "and" ("or" for a choice).
func List(items []string, conj string) string {
	if n := len(items); n > 1 {
		return strings.Join(items[:n-1], ", ") + " " + conj + " " + items[n-1]
	}
	return strings.Join(items, "")
}

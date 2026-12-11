package i18n

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Number formats follow CLDR. US Spanish (es-US) writes numbers as US
// English does ("1,234.56"); Polish groups thousands with a no-break space
// only from five digits ("1234", "12 345") and uses a decimal comma. Money
// is US dollars in every language: "$1,234" in English and Spanish,
// "1234 $" in Polish.

const nbsp = " "

// group writes the whole number n with l's thousands separator.
func group(l Lang, n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := groupDigits(l, fmt.Sprint(n))
	if neg {
		return "-" + s
	}
	return s
}

// groupDigits puts l's thousands separator into a string of digits.
func groupDigits(l Lang, s string) string {
	sep := ","
	if l == Pl {
		sep = nbsp
		if len(s) <= 4 {
			sep = ""
		}
	}
	if sep != "" {
		var b strings.Builder
		for i, c := range s {
			if i > 0 && (len(s)-i)%3 == 0 {
				b.WriteString(sep)
			}
			b.WriteRune(c)
		}
		s = b.String()
	}
	return s
}

// decimal writes v with places decimals in l's style. It rounds exactly as
// fmt's "%.2f" does (English's format.PerSF and the PDF), so a figure on a
// translated page never differs by a cent: 12.125 is "12.12" and "12,12".
func decimal(l Lang, v float64, places int) string {
	s := strconv.FormatFloat(v, 'f', places, 64)
	neg := strings.HasPrefix(s, "-")
	whole, frac, _ := strings.Cut(strings.TrimPrefix(s, "-"), ".")
	out := groupDigits(l, whole)
	if neg && strings.Trim(whole+frac, "0") != "" {
		out = "-" + out
	}
	if frac == "" {
		return out
	}
	sep := "."
	if l == Pl {
		sep = ","
	}
	return out + sep + frac
}

// Num is a count or area rounded to a whole number: "1,234", Polish "1234".
func Num(l Lang, v float64) string { return group(l, int64(math.Round(v))) }

// Money is a dollar amount rounded to the dollar: "$12,345", Polish
// "12 345 $".
func Money(l Lang, v float64) string { return dollars(l, Num(l, v)) }

// PerSF is a rate per square foot, to the cent: "$12.34", Polish "12,34 $".
// English and Spanish don't group it, as format.PerSF doesn't.
func PerSF(l Lang, v float64) string {
	if l == Pl {
		return dollars(l, decimal(l, v, 2))
	}
	return fmt.Sprintf("$%.2f", v)
}

// dollars puts the dollar sign where l writes it; in English exactly as
// format.Money does ("$-1,234" for a negative amount).
func dollars(l Lang, amount string) string {
	if l == Pl {
		return amount + nbsp + "$"
	}
	if neg, ok := strings.CutPrefix(amount, "-"); ok && l == Es {
		return "-$" + neg
	}
	return "$" + amount
}

// Pct is a fraction as a whole percent: 0.123 is "12%" (Spanish "12 %",
// with a no-break space, as CLDR writes es-US).
func Pct(l Lang, v float64) string {
	s := fmt.Sprintf("%.0f", 100*v)
	if l == Es {
		return s + nbsp + "%"
	}
	return s + "%"
}

// Decimal is v to places decimals: "1.5", Polish "1,5".
func Decimal(l Lang, v float64, places int) string { return decimal(l, v, places) }

var months = map[Lang][12]string{
	Es: {"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
	// Polish months in the genitive, as a date says them: "10 grudnia".
	Pl: {"stycznia", "lutego", "marca", "kwietnia", "maja", "czerwca", "lipca", "sierpnia", "września", "października", "listopada", "grudnia"},
}

// Polish names a month alone (with a year, "grudzień 2026") in the nominative.
var plMonthsAlone = [12]string{"styczeń", "luty", "marzec", "kwiecień", "maj", "czerwiec", "lipiec", "sierpień", "wrzesień", "październik", "listopad", "grudzień"}

var shortMonths = map[Lang][12]string{
	Es: {"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sept", "oct", "nov", "dic"},
	Pl: {"sty", "lut", "mar", "kwi", "maj", "cze", "lip", "sie", "wrz", "paź", "lis", "gru"},
}

// LongDate is a date written out: "September 1, 2026", "1 de septiembre de
// 2026", "1 września 2026".
func LongDate(l Lang, t time.Time) string {
	switch l {
	case Es:
		return fmt.Sprintf("%d de %s de %d", t.Day(), months[Es][t.Month()-1], t.Year())
	case Pl:
		return fmt.Sprintf("%d %s %d", t.Day(), months[Pl][t.Month()-1], t.Year())
	}
	return t.Format("January 2, 2006")
}

// MonthDay is a date without its year: "September 1", "1 de septiembre",
// "1 września".
func MonthDay(l Lang, t time.Time) string {
	switch l {
	case Es:
		return fmt.Sprintf("%d de %s", t.Day(), months[Es][t.Month()-1])
	case Pl:
		return fmt.Sprintf("%d %s", t.Day(), months[Pl][t.Month()-1])
	}
	return t.Format("January 2")
}

// ShortDate is a date where space is short (a page title): "Dec 30, 2026",
// "30 dic 2026", "30 gru 2026".
func ShortDate(l Lang, t time.Time) string {
	switch l {
	case Es, Pl:
		return fmt.Sprintf("%d %s %d", t.Day(), shortMonths[l][t.Month()-1], t.Year())
	}
	return t.Format("Jan 2, 2006")
}

// ShortMonthDay is ShortDate without the year: "Dec 30", "30 dic", "30 gru".
func ShortMonthDay(l Lang, t time.Time) string {
	switch l {
	case Es, Pl:
		return fmt.Sprintf("%d %s", t.Day(), shortMonths[l][t.Month()-1])
	}
	return t.Format("Jan 2")
}

// MonthYear is a month and year: "May 2024", "mayo de 2024", "maj 2024".
func MonthYear(l Lang, t time.Time) string {
	switch l {
	case Es:
		return fmt.Sprintf("%s de %d", months[Es][t.Month()-1], t.Year())
	case Pl:
		return fmt.Sprintf("%s %d", plMonthsAlone[t.Month()-1], t.Year())
	}
	return t.Format("January 2006")
}

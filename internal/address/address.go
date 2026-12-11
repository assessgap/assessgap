// Package address reads the unit out of a county street address: from the
// property address as the Assessor stores it, and, for the build only, from
// an owner's mailing address when that is the property's own address.
package address

import (
	"strings"
	"unicode"
)

// streetTypes are the USPS street types the Assessor's addresses end in. A
// token right after one, at the end of the address, is a unit ("420 W
// BURLINGTON AVE 203"). HWY is left out: "N HWY 41" ends in a route number.
var streetTypes = map[string]bool{
	"AVE": true, "ST": true, "RD": true, "DR": true, "BLVD": true, "LN": true, "CT": true, "PL": true,
	"PKWY": true, "TER": true, "CIR": true, "WAY": true, "TRL": true, "SQ": true, "PLZ": true,
	"XING": true, "PT": true, "ROW": true, "WALK": true, "LOOP": true, "PATH": true, "RUN": true, "CRES": true,
}

// longTypes are street types spelled out, as owners write their mailing
// address ("DRIVE" for the Assessor's "DR").
var longTypes = map[string]string{
	"AVENUE": "AVE", "AV": "AVE", "STREET": "ST", "ROAD": "RD", "DRIVE": "DR", "BOULEVARD": "BLVD",
	"LANE": "LN", "COURT": "CT", "PLACE": "PL", "PARKWAY": "PKWY", "TERRACE": "TER", "CIRCLE": "CIR",
	"TRAIL": "TRL", "SQUARE": "SQ", "PLAZA": "PLZ", "CROSSING": "XING", "POINT": "PT", "CRESCENT": "CRES",
}

var directions = map[string]string{"N": "N", "S": "S", "E": "E", "W": "W", "NORTH": "N", "SOUTH": "S", "EAST": "E", "WEST": "W"}

// unitWords introduce a unit ("UNIT 2", "APT 2", "#2").
var unitWords = map[string]bool{"UNIT": true, "APT": true, "APARTMENT": true, "STE": true, "SUITE": true, "#": true}

// maxUnit is the longest unit token taken as one ("1605", "P-377").
const maxUnit = 6

// Split cuts a property address into its street and its unit, "" when it has
// none: "420 W BURLINGTON AVE 203", "5555 W BELMONT AVE UNIT 2" and
// "100 MAIN ST #3" have units 203, 2 and 3. A bare last token counts only
// right after a street type and when it looks like a unit (isUnit), so
// "123 AVENUE O" and "1234 N HWY 41" have none. street keeps the case and
// spelling of addr.
func Split(addr string) (street, unit string) {
	words := strings.Fields(addr)
	if len(words) < 3 || !startsWithDigit(words[0]) {
		return strings.Join(words, " "), ""
	}
	for i := 2; i < len(words); i++ {
		w := strings.ToUpper(words[i])
		switch {
		case unitWords[w] && i == len(words)-2 && isUnit(strings.TrimPrefix(strings.ToUpper(words[i+1]), "#")):
			return strings.Join(words[:i], " "), strings.ToUpper(strings.TrimPrefix(words[i+1], "#"))
		case strings.HasPrefix(w, "#") && i == len(words)-1 && isUnit(w[1:]):
			return strings.Join(words[:i], " "), w[1:]
		}
	}
	last := strings.ToUpper(words[len(words)-1])
	if len(words) >= 4 && streetTypes[strings.TrimSuffix(strings.ToUpper(words[len(words)-2]), ".")] && isUnit(last) {
		return strings.Join(words[:len(words)-1], " "), last
	}
	return strings.Join(words, " "), ""
}

// isUnit reports whether t looks like a unit number: at most maxUnit letters,
// digits or hyphens, with a digit in it or a single letter that isn't a
// direction ("203", "2N", "G-2", "B"; not "REAR", "HSE" or "N"). A number
// alone has at most maxUnitDigits digits and isn't zero: "45873" after a
// street is a ZIP code typed into the address, not a unit.
func isUnit(t string) bool {
	if t == "" || len(t) > maxUnit || t[0] == '-' || t[len(t)-1] == '-' {
		return false
	}
	digits, letters := 0, 0
	for _, r := range t {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r >= 'A' && r <= 'Z':
			letters++
		case r == '-':
		default:
			return false
		}
	}
	if digits == len(t) {
		return digits <= maxUnitDigits && strings.Trim(t, "0") != ""
	}
	if digits > 0 {
		return !isOrdinal(t)
	}
	_, dir := directions[t]
	return letters == 1 && len(t) == 1 && !dir
}

// isOrdinal reports whether t is a floor or a numbered street ("1ST",
// "2ND", "119TH"), not a unit.
func isOrdinal(t string) bool {
	n := strings.TrimLeft(t, "0123456789")
	return len(n) < len(t) && (n == "ST" || n == "ND" || n == "RD" || n == "TH")
}

// Shape is a unit's pattern, digits as 9 and letters as A ("2B" is "9A",
// "1205" is "9999"), to compare it with a building's other units.
func Shape(unit string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9':
			return '9'
		case r >= 'A' && r <= 'Z':
			return 'A'
		}
		return r
	}, unit)
}

// HouseNumber is an address's first word, the house number ("1550").
func HouseNumber(addr string) string {
	if w := strings.Fields(addr); len(w) > 0 {
		return w[0]
	}
	return ""
}

// maxUnitDigits is the longest unit that is only a number ("4713").
const maxUnitDigits = 4

// MailUnit is the unit in an owner's mailing address when that address is the
// property's own street address plus a unit: the same house number and street
// (after normalize) and the same city, followed by one unit token ("APT 203",
// "#203" or a bare "203"). Anything else, a different street or city, two
// tokens after the street, a word that isn't a unit, gives "". It never
// guesses: an owner who lives elsewhere gives nothing.
//
// propAddr must have no unit of its own (Split); the caller keeps that one.
//
// The mailing address may leave out the street type ("420 W BURLINGTON 203"
// for "420 W BURLINGTON AVE") or run it into the unit ("AVE203"): the house
// number and street name must still match word for word.
func MailUnit(propAddr, propCity, mailAddr, mailCity string) string {
	if propAddr == "" || mailAddr == "" || normalCity(propCity) == "" || normalCity(propCity) != normalCity(mailCity) {
		return ""
	}
	street := normalize(propAddr)
	if len(street) < 2 || !startsWithDigit(street[0]) {
		return ""
	}
	mail := unglue(normalize(mailAddr))
	if u := unitAfter(street, mail); u != "" {
		return u
	}
	// Without the street type, the name must still be there: "420 AVE" alone
	// is no street.
	if n := len(street); n >= 3 && streetTypes[street[n-1]] {
		return unitAfter(street[:n-1], mail)
	}
	return ""
}

// unitAfter is the one unit token in mail after the words of street, if mail
// is street followed by a unit ("203", "UNIT 203", "# 203").
func unitAfter(street, mail []string) string {
	if len(mail) <= len(street) {
		return ""
	}
	for i, w := range street {
		if mail[i] != w {
			return ""
		}
	}
	rest := mail[len(street):]
	if len(rest) == 2 && unitWords[rest[0]] {
		rest = rest[1:]
	}
	if len(rest) != 1 || streetTypes[rest[0]] || !isUnit(rest[0]) {
		return ""
	}
	return rest[0]
}

// unglue splits a street type run into a unit number ("AVE203" is "AVE",
// "203").
func unglue(words []string) []string {
	out := make([]string, 0, len(words)+1)
	for _, w := range words {
		split := false
		for t := range streetTypes {
			if rest, ok := strings.CutPrefix(w, t); ok && rest != "" && rest[0] >= '0' && rest[0] <= '9' {
				out = append(out, t, rest)
				split = true
				break
			}
		}
		if !split {
			out = append(out, w)
		}
	}
	return out
}

// normalize puts an address into one spelling for comparison: upper case,
// no periods, "#" as its own word, "SAINT" as "ST", street types and the
// direction after the house number abbreviated.
func normalize(addr string) []string {
	addr = strings.ToUpper(addr)
	addr = strings.ReplaceAll(addr, "#", " # ")
	addr = strings.Map(func(r rune) rune {
		switch {
		case r == '.' || r == ',':
			return ' '
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '#' || r == ' ':
			return r
		}
		return ' '
	}, addr)
	words := strings.Fields(addr)
	for i, w := range words {
		switch {
		case w == "SAINT":
			words[i] = "ST"
		case i == 1 && directions[w] != "":
			words[i] = directions[w]
		case longTypes[w] != "":
			words[i] = longTypes[w]
		}
	}
	return words
}

// normalCity is a city name for comparison: upper case, single spaces.
func normalCity(c string) string { return strings.Join(strings.Fields(strings.ToUpper(c)), " ") }

func startsWithDigit(s string) bool { return s != "" && s[0] >= '0' && s[0] <= '9' }

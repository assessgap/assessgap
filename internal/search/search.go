// Package search finds Cook County parcels by PIN or street address. The
// website's search box and the assessgap CLI both use it.
package search

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"unicode"

	"github.com/assessgap/assessgap/internal/format"
)

// Match is one search result.
type Match struct {
	PIN     string
	Address string
	City    string
	Class   string
}

// Kind is a short, human label for the parcel's class.
func (m Match) Kind() string { return ClassKind(m.Class) }

// MaxMatches caps how many results Find returns.
const MaxMatches = 8

// Cook County addresses are stored upper-case with USPS abbreviations
// ("5555 W BELMONT AVE UNIT 2"). Map what people type onto that form.
var abbrev = map[string]string{
	"NORTH": "N", "SOUTH": "S", "EAST": "E", "WEST": "W",
	"STREET": "ST", "AVENUE": "AVE", "AV": "AVE", "ROAD": "RD", "DRIVE": "DR",
	"BOULEVARD": "BLVD", "LANE": "LN", "COURT": "CT", "PLACE": "PL",
	"PARKWAY": "PKWY", "TERRACE": "TER", "CIRCLE": "CIR", "HIGHWAY": "HWY",
	"APT": "UNIT", "APARTMENT": "UNIT", "STE": "UNIT", "SUITE": "UNIT",
}

var directions = map[string]bool{"N": true, "S": true, "E": true, "W": true}

// NormalizeQuery turns free text into an address prefix. The last token may be
// partial (the user is still typing), so it is only abbreviated when it is a
// complete word we know.
func NormalizeQuery(q string) string { return normalize(q, allWords) }

// How many leading words normalize may abbreviate NORTH, SOUTH, EAST and WEST
// in. They are also street names ("1921 W NORTH AVE", "3704 ARI WEST DR"),
// which the Assessor stores in full; a street direction comes right after the
// house number (word 2).
const (
	allWords      = int(^uint(0) >> 1)
	afterNumber   = 2
	noDirectionAt = 0
)

// normalize is NormalizeQuery, abbreviating direction words only among the
// first dirWords words.
func normalize(q string, dirWords int) string {
	return strings.Join(trimStateZIP(queryWords(q, dirWords)), " ")
}

// queryWords is normalize's words before trimStateZIP.
func queryWords(q string, dirWords int) []string {
	q = strings.ToUpper(q)
	q = strings.ReplaceAll(q, "#", " UNIT ")
	if i := strings.Index(q, ","); i >= 0 { // drop ", CHICAGO IL 60641"
		q = q[:i]
	}
	q = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '/' {
			return r
		}
		return ' '
	}, q)
	toks := strings.Fields(q)
	for i, t := range toks {
		if a, ok := abbrev[t]; ok && (i < dirWords || !directions[a]) {
			toks[i] = a
		}
	}
	return toks
}

// trimStateZIP drops a trailing ZIP code and state typed without a comma
// ("2329 N Lockwood Ave IL 60639"), as the comma cut does for ", IL 60639".
// What is left must still be a house number and a street word (hasStreet):
// in "1932 N Illinois" or "1932 N Il" (still typing) the word is the street,
// and dropping it would leave "1932 N", every home at that number. A number
// after UNIT stays too.
func trimStateZIP(toks []string) []string {
	for len(toks) > 2 && hasStreet(toks[:len(toks)-1]) {
		last := toks[len(toks)-1]
		if last != "IL" && last != "ILLINOIS" && (!isZIP(last) || toks[len(toks)-2] == "UNIT") {
			break
		}
		toks = toks[:len(toks)-1]
	}
	return toks
}

// isZIP reports whether t is a ZIP code, 60639 or 60639-1234.
func isZIP(t string) bool {
	if len(t) != 5 && (len(t) != 10 || t[5] != '-') {
		return false
	}
	for i, r := range t {
		if (r < '0' || r > '9') && i != 5 {
			return false
		}
	}
	return true
}

// ParsePIN recognizes a PIN typed with or without dashes or spaces. A 10-digit
// PIN is the parcel without its unit suffix, so it maps to "...0000". The
// website never gets here with 10 digits (they may be a Lake County PIN, so
// /search answers them first); the CLI does.
func ParsePIN(q string) (string, bool) {
	var digits strings.Builder
	for _, r := range strings.TrimSpace(q) {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r == '-' || r == ' ':
		default:
			return "", false
		}
	}
	switch d := digits.String(); len(d) {
	case 14:
		return d, true
	case 10:
		return d + "0000", true
	}
	return "", false
}

// FormatPIN renders a PIN for display, as format.PIN does: the inverse of
// ParsePIN, kept beside it for callers that round-trip a PIN.
func FormatPIN(p string) string { return format.PIN(p) }

const prefixSQL = `
SELECT pin, address, COALESCE(city, ''), COALESCE(class, '')
FROM parcel
WHERE address >= ? AND address < ? AND (? = '' OR city = ?)
ORDER BY address, pin
LIMIT ?`

const pinSQL = `
SELECT pin, COALESCE(address, ''), COALESCE(city, ''), COALESCE(class, '')
FROM parcel WHERE pin = ?`

// Find looks parcels up by PIN or address prefix. If an address without a
// street direction finds nothing ("5555 BELMONT"), it retries with each one.
// If that finds nothing either, it tries again with direction words as typed,
// for streets named North, West and so on ("1921 W North Ave").
func Find(ctx context.Context, db *sql.DB, q string) ([]Match, error) {
	if pin, ok := ParsePIN(q); ok {
		return query(ctx, db, pinSQL, pin)
	}
	n := NormalizeQuery(q)
	if len(n) < 3 {
		return nil, nil
	}
	tried := map[string]bool{}
	for _, p := range spellings(q) {
		if tried[p] {
			continue
		}
		tried[p] = true
		ms, err := findAddress(ctx, db, p, "")
		if err != nil || len(ms) > 0 {
			return ms, err
		}
	}
	return withCity(ctx, db, q)
}

// maxCityWords is the most words a city name has ("Elk Grove Village").
const maxCityWords = 3

// withCity finds an address typed with its city but no comma ("2329 N
// Lockwood Ave Chicago"): it drops up to maxCityWords last words and keeps
// only homes in a city of exactly those words. The city check is what makes
// this safe: a dropped word that was a unit or part of the street would
// otherwise widen the search to someone else's home.
func withCity(ctx context.Context, db *sql.DB, q string) ([]Match, error) {
	tried := map[string]bool{}
	for _, p := range spellings(q) {
		toks := strings.Fields(p)
		for k := 1; k <= maxCityWords && hasStreet(toks[:max(len(toks)-k, 0)]); k++ {
			street, city := strings.Join(toks[:len(toks)-k], " "), strings.Join(toks[len(toks)-k:], " ")
			if tried[street+"|"+city] {
				continue
			}
			tried[street+"|"+city] = true
			ms, err := findAddress(ctx, db, street, city)
			if err != nil || len(ms) > 0 {
				return ms, err
			}
		}
	}
	return nil, nil
}

// hasStreet reports whether toks are a house number and at least one word of
// a street name, not just a direction ("2329 N").
func hasStreet(toks []string) bool {
	if len(toks) < 2 || !startsWithDigit(toks[0]) {
		return false
	}
	for _, t := range toks[1:] {
		if !directions[t] {
			return true
		}
	}
	return false
}

func startsWithDigit(s string) bool { return s != "" && s[0] >= '0' && s[0] <= '9' }

// spellings are the address prefixes to try for q, the usual one first:
// "1921 W North Ave" is "1921 W N AVE", then "1921 W NORTH AVE"; "1921 North
// Ave" is also "1921 NORTH AVE", which the direction retry finds.
//
// Each comes first as typed, then without a trailing state or ZIP
// (trimStateZIP), so a street that is named like one is found before it is
// taken for one.
func spellings(q string) []string {
	var out []string
	for _, trim := range []bool{false, true} {
		for _, d := range []int{allWords, afterNumber, noDirectionAt} {
			w := queryWords(q, d)
			if trim {
				w = trimStateZIP(w)
			}
			if s := strings.Join(w, " "); !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// findAddress looks up a normalized address prefix, retrying with each street
// direction when the address has none. A city other than "" keeps only homes
// in that city.
func findAddress(ctx context.Context, db *sql.DB, n, city string) ([]Match, error) {
	ms, err := prefix(ctx, db, n, city)
	if err != nil || len(ms) > 0 {
		return ms, err
	}
	toks := strings.SplitN(n, " ", 2)
	if len(toks) < 2 || directions[strings.SplitN(toks[1], " ", 2)[0]] {
		return nil, nil
	}
	for _, d := range []string{"N", "S", "E", "W"} {
		more, err := prefix(ctx, db, toks[0]+" "+d+" "+toks[1], city)
		if err != nil {
			return nil, err
		}
		ms = append(ms, more...)
	}
	if len(ms) > MaxMatches {
		ms = ms[:MaxMatches]
	}
	return ms, nil
}

// suffixes are the street types Near ignores, so "Lockwood St" is near
// "Lockwood Ave".
var suffixes = map[string]bool{
	"ST": true, "AVE": true, "RD": true, "DR": true, "BLVD": true, "LN": true, "CT": true, "PL": true,
	"PKWY": true, "TER": true, "CIR": true, "HWY": true, "WAY": true, "TRL": true, "SQ": true,
}

// nearScan caps the addresses Near reads: every address with the typed house
// number (and direction), which in Cook County is a few hundred at most.
const nearScan = 2000

const nearSQL = `
SELECT pin, address, COALESCE(city, ''), COALESCE(class, '')
FROM parcel
WHERE address >= ? AND address < ?
ORDER BY address, pin
LIMIT ?`

// Near finds addresses close to q for when Find finds none: the same house
// number (and direction, if one was typed) on a street spelled a letter or two
// differently ("Lokwood"), or with another street type ("Lockwood St" for
// "Lockwood Ave"). They are guesses at someone's address, so a caller must
// show them for the reader to pick and never open one on its own.
func Near(ctx context.Context, db *sql.DB, q string) ([]Match, error) {
	if _, ok := ParsePIN(q); ok {
		return nil, nil
	}
	toks := strings.Fields(normalize(q, afterNumber))
	if len(toks) < 2 || !startsWithDigit(toks[0]) {
		return nil, nil
	}
	from := toks[0] + " "
	typed := toks[1:]
	if directions[typed[0]] && len(typed) > 1 {
		from += typed[0] + " "
		typed = typed[1:]
	}
	names := typedNames(typed)
	if len(names) == 0 {
		return nil, nil
	}
	rows, err := query(ctx, db, nearSQL, from, from+"\x7f", nearScan)
	if err != nil {
		return nil, err
	}
	type near struct {
		m    Match
		dist int
	}
	var found []near
	for _, m := range rows {
		street := streetName(strings.Fields(m.Address)[1:])
		best := -1
		for _, n := range names {
			if d := editDistance(n, street); d <= allowedEdits(n) && (best < 0 || d < best) {
				best = d
			}
		}
		if best >= 0 {
			found = append(found, near{m, best})
		}
	}
	// Closest spelling first; rows came in address order, which ties keep.
	slices.SortStableFunc(found, func(a, b near) int { return a.dist - b.dist })
	var out []Match
	for _, n := range found[:min(len(found), MaxMatches)] {
		out = append(out, n.m)
	}
	return out, nil
}

// typedNames are the street names the words after the house number (and
// direction) may hold: all of them, then without the last, and so on, since a
// city or a ZIP may follow the street ("Lokwood Ave Chicago"). Each is without
// its unit and street type.
func typedNames(words []string) []string {
	var out []string
	for i := len(words); i > 0; i-- {
		if n := streetName(words[:i]); len(n) >= 3 && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// streetName is an address's street name: the words after the house number,
// without a leading direction, the unit or the street type ("N LOCKWOOD AVE
// UNIT 2" is "LOCKWOOD").
func streetName(words []string) string {
	if len(words) > 1 && directions[words[0]] {
		words = words[1:]
	}
	if i := slices.Index(words, "UNIT"); i >= 0 {
		words = words[:i]
	}
	// A unit stored as a bare last word ("LOCKWOOD AVE 2", "AVE 1ST").
	for len(words) > 1 && startsWithDigit(words[len(words)-1]) {
		words = words[:len(words)-1]
	}
	if len(words) > 1 && suffixes[words[len(words)-1]] {
		words = words[:len(words)-1]
	}
	return strings.Join(words, " ")
}

// allowedEdits is how many letters a typed street name may be off by: one in
// a short name, two in a longer one.
func allowedEdits(name string) int {
	if len(name) <= 6 {
		return 1
	}
	return 2
}

// editDistance is the Levenshtein distance between a and b (ASCII).
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

// Exact returns the one match whose address is exactly the normalized query
// (so "5555 W Belmont Ave" picks the house over "... UNIT 2"), if there is one.
func Exact(q string, ms []Match) (Match, bool) {
	ps := spellings(q)
	var found []Match
	for _, m := range ms {
		if slices.Contains(ps, m.Address) {
			found = append(found, m)
		}
	}
	if len(found) == 1 {
		return found[0], true
	}
	return Match{}, false
}

func prefix(ctx context.Context, db *sql.DB, p, city string) ([]Match, error) {
	// Addresses are ASCII, so DEL (0x7f) sorts after every character we store.
	return query(ctx, db, prefixSQL, p, p+"\x7f", city, city, MaxMatches)
}

func query(ctx context.Context, db *sql.DB, q string, args ...any) ([]Match, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Match
	for rows.Next() {
		var m Match
		if err := rows.Scan(&m.PIN, &m.Address, &m.City, &m.Class); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ClassKind gives a plain-English label for an Assessor class.
func ClassKind(c string) string {
	switch {
	case c == "299":
		return "Condo"
	case c == "211" || c == "212":
		return "Multi-family"
	case c == "210" || c == "295":
		return "Townhome"
	case len(c) == 3 && c[0] == '2' && c != "200" && c != "201" && c != "241":
		return "Home"
	case c == "":
		return ""
	default:
		return "Other"
	}
}

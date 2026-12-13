package web

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/assessgap/assessgap/internal/address"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/search"
	"github.com/assessgap/assessgap/internal/web/views"
)

// maxQueryBytes caps the search text; no address is longer.
const maxQueryBytes = 120

// truncate cuts s to at most n bytes without splitting a UTF-8 character.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// matchFact is what a search result shows besides its address and PIN.
type matchFact struct {
	township        string // in bor.Townships' spelling; "" when not one of the 38
	unit            string // a condo's unit from its owner's mailing address (parcel.unit)
	parking, common bool   // a condo PIN the Assessor marks as a parking space or common area
	unitSF, bldgSF  float64
	beds, yrblt     int
}

// matchFacts reads each result's facts, by PIN: at most search.MaxMatches
// rows, each found by primary key. A database synced before parcel.unit or
// condo_char shipped gives no units or condo facts (searchData).
func (s *Server) matchFacts(ctx context.Context, pins []string) (map[string]matchFact, error) {
	out := map[string]matchFact{}
	if len(pins) == 0 {
		return out, nil
	}
	args := make([]any, len(pins))
	for i, p := range pins {
		args[i] = p
	}
	unit := "''"
	if s.search.parcelUnit {
		unit = "COALESCE(p.unit, '')"
	}
	condo, condoJoin := "0, 0, 0, 0", ""
	if s.search.condoChar {
		condo = "COALESCE(c.is_parking, 0), COALESCE(c.is_common, 0), COALESCE(c.unit_sf, 0), COALESCE(c.beds, 0)"
		condoJoin = "LEFT JOIN condo_char c ON c.pin = p.pin"
	}
	rows, err := s.Cook.QueryContext(ctx, `
		SELECT p.pin, COALESCE(p.township_name, ''), `+unit+`, `+condo+`,
		       COALESCE(r.bldg_sf, 0), COALESCE(r.yrblt, 0)
		FROM parcel p
		`+condoJoin+`
		LEFT JOIN res_char r ON r.pin = p.pin
		WHERE p.pin IN (?`+strings.Repeat(",?", len(pins)-1)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("search facts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var pin, town string
		var f matchFact
		if err := rows.Scan(&pin, &town, &f.unit, &f.parking, &f.common, &f.unitSF, &f.beds, &f.bldgSF, &f.yrblt); err != nil {
			return nil, err
		}
		if t, ok := bor.LookupTownship(town); ok {
			f.township = t
		}
		out[pin] = f
	}
	return out, rows.Err()
}

// searchData is which of search results' optional data the county database
// has: parcel.unit, which every build since the column was added has
// (ingest.Units fills it), and condo_char (OptionalServingTables).
type searchData struct{ parcelUnit, condoChar bool }

func loadSearchData(ctx context.Context, db *sql.DB) (searchData, error) {
	var d searchData
	err := db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) > 0 FROM pragma_table_info('parcel') WHERE name = 'unit'),
		(SELECT COUNT(*) > 0 FROM sqlite_master WHERE type = 'table' AND name = 'condo_char')`).Scan(&d.parcelUnit, &d.condoChar)
	if err != nil {
		return d, fmt.Errorf("search data: %w", err)
	}
	return d, nil
}

// matchView is a search result as the list shows it: the street and its
// unit (homeStreet), and the facts that tell it from its neighbors.
func matchView(l i18n.Lang, m search.Match, f matchFact) views.Match {
	street, unit := homeStreet(l, m.Address, cookUnits(m.Class), f.unit)
	v := views.Match{URL: county.Cook.Path("/check/") + m.PIN, PIN: m.PIN, PINFmt: format.PIN(m.PIN), Address: street,
		City: format.TitleCase(m.City), Facts: matchFactsText(l, m.Kind(), f), Unit: unit}
	if f.township != "" {
		v.Township, v.TownshipURL = f.township, townshipPath(f.township)
	}
	return v
}

// homeStreet is a home's street address as the site shows it (format.Address)
// and, for a home that is one of several in its building (units), its unit
// worded ("Unit 1"): the one its address ends in ("... AVE 1"), or else
// stored, the unit the build found in the owner's mailing address
// (parcel.unit). Any other home's address reads as the county writes it: a
// house's trailing "1" may mark a building on the lot, not a unit (#205).
func homeStreet(l i18n.Lang, addr string, units bool, stored string) (street, unit string) {
	if !units {
		return format.Address(addr), ""
	}
	s, u := address.Split(addr)
	if u == "" {
		u = stored
	}
	if u != "" {
		unit = i18n.T(l, "search.unit", i18n.A("unit", u))
	}
	return format.Address(s), unit
}

// homeAddress is homeStreet in one line, as a page names a home ("2106 N
// Laramie Ave, Unit 1"), the same as its search result.
func homeAddress(l i18n.Lang, addr string, units bool, stored string) string {
	street, unit := homeStreet(l, addr, units, stored)
	if unit != "" && street != "" {
		return street + ", " + unit
	}
	return street
}

// cookUnits reports whether a Cook home of class c is one of several in its
// building, by the Assessor's class definitions (search.ClassKind): a condo,
// a co-op, a 2-6 flat, a shop with apartments or an apartment building.
func cookUnits(c string) bool {
	switch search.ClassKind(c) {
	case search.KindCondo, search.KindCoop, search.KindFlat, search.KindMixedUse, search.KindApartments:
		return true
	}
	return false
}

// lakeUnits is cookUnits for Lake's house types: the ones comps.Lake can't
// check because the building holds more than one home.
func lakeUnits(c string) bool {
	return c == "CONDO" || c == "DUPLEX" || strings.Contains(c, "UNIT") || c == "MULTI DWELLINGS"
}

// storedUnit is the unit the build stored for a Cook home of a class with
// units (parcel.unit), "" when there is none or the database predates the
// column.
func (s *Server) storedUnit(ctx context.Context, r *comps.Report) (string, error) {
	if !s.search.parcelUnit || !cookUnits(r.Class) {
		return "", nil
	}
	var u sql.NullString
	err := s.Cook.QueryRowContext(ctx, `SELECT unit FROM parcel WHERE pin = ?`, r.PIN).Scan(&u)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("stored unit: %w", err)
	}
	return u.String, nil
}

// matchFactsText is a result's second line before its PIN: its type, then
// for a condo its unit's size and bedrooms, for a building its size and year
// built, as the Assessor records them; nothing that is missing or zero.
func matchFactsText(l i18n.Lang, kind string, f matchFact) []string {
	var out []string
	switch {
	case f.parking:
		out = append(out, i18n.T(l, "search.kind.parking"))
	case f.common:
		out = append(out, i18n.T(l, "search.kind.common"))
	case kind != "":
		out = append(out, kindLabel(l, kind))
	}
	sqft := func(v float64) {
		if v > 0 {
			out = append(out, i18n.T(l, "search.fact.sqft", i18n.A("sqft", i18n.Num(l, v))))
		}
	}
	if f.unitSF > 0 || f.beds > 0 {
		sqft(f.unitSF)
		if f.beds > 0 {
			out = append(out, i18n.TN(l, "search.fact.beds", f.beds))
		}
		return out
	}
	sqft(f.bldgSF)
	if f.yrblt > 0 {
		out = append(out, i18n.T(l, "search.fact.built", i18n.A("year", f.yrblt)))
	}
	return out
}

// shortPIN answers a 10-digit PIN: with Lake on and the PIN a Lake home, a
// link to its check, or from the townships search to its township's page.
func (s *Server) shortPIN(ctx context.Context, pin string, f views.SearchFor) (views.ShortPIN, error) {
	if s.lake == nil {
		return views.ShortPIN{}, nil
	}
	var addr, city, town, class sql.NullString
	err := s.lake.db.QueryRowContext(ctx, `SELECT address, city, township_name, class FROM parcel WHERE pin = ?`, pin).Scan(&addr, &city, &town, &class)
	if errors.Is(err, sql.ErrNoRows) {
		return views.ShortPIN{}, nil
	}
	if err != nil {
		return views.ShortPIN{}, err
	}
	l := i18n.From(ctx)
	if t, ok := county.LakeTownship(town.String); ok && f == views.ForTownship {
		return views.ShortPIN{Lake: &views.ShortPINLake{URL: county.Lake.Path("/townships/") + county.Slug(t),
			Label: i18n.T(l, "search.short_pin.lake_township", i18n.A("township", t))}}, nil
	}
	label := i18n.T(l, "search.short_pin.lake_pin", i18n.A("pin", county.Lake.PIN.Format(pin)))
	if a := homeAddress(l, addr.String, lakeUnits(class.String), ""); a != "" {
		label = a
		if c := format.TitleCase(city.String); c != "" {
			label += ", " + c
		}
	}
	return views.ShortPIN{Lake: &views.ShortPINLake{URL: county.Lake.Path("/check/") + pin,
		Label: i18n.T(l, "search.short_pin.lake_home", i18n.A("home", label))}}, nil
}

// kindKeys word search.ClassKind's property types for a search result.
var kindKeys = map[string]string{
	search.KindCondo:      "search.kind.condo",
	search.KindFlat:       "search.kind.flat",
	search.KindMixedUse:   "search.kind.mixed_use",
	search.KindTownhome:   "search.kind.townhome",
	search.KindHouse:      "search.kind.house",
	search.KindCoop:       "search.kind.coop",
	search.KindLand:       "search.kind.land",
	search.KindGarage:     "search.kind.garage",
	search.KindApartments: "search.kind.apartments",
	search.KindNonprofit:  "search.kind.nonprofit",
	search.KindCommercial: "search.kind.commercial",
	search.KindIndustrial: "search.kind.industrial",
	search.KindExempt:     "search.kind.exempt",
	search.KindRailroad:   "search.kind.railroad",
	search.KindOther:      "search.kind.other",
}

// kindLabel is a search result's property type in language l ("" stays "").
func kindLabel(l i18n.Lang, kind string) string {
	if k, ok := kindKeys[kind]; ok {
		return i18n.T(l, k)
	}
	return kind
}

// homeMatches are the results as the list shows them: Cook's, then with
// Lake public (multi) Lake's, merged into one list ranked the way Find and
// Near rank one county's (rank below). Each county gives at most
// search.MaxMatches, so the same address in both (Barrington and Palatine
// straddle the line) is a row in each. With more than one county each row
// names its county after its city.
func (s *Server) homeMatches(ctx context.Context, q string, cook, lake []search.Match, multi bool) ([]views.Match, error) {
	pins := make([]string, len(cook))
	for i, m := range cook {
		pins[i] = m.PIN
	}
	facts, err := s.matchFacts(ctx, pins)
	if err != nil {
		return nil, err
	}
	l := i18n.From(ctx)
	// rank orders the merged list: what was typed before the rest, closer
	// spellings (Near's guesses) before farther ones, then homes before
	// other property. Each county says what a home is: Cook by its
	// Assessor class (search.IsHome), Lake by whether its scheme compares
	// the class, as Lake's classes aren't Cook's.
	type row struct {
		v    views.Match
		rank [3]int
	}
	rank := func(m search.Match, home bool) [3]int {
		r := [3]int{1, m.Edits, 1}
		if search.Typed(q, m) {
			r[0] = 0
		}
		if home {
			r[2] = 0
		}
		return r
	}
	rows := make([]row, 0, len(cook)+len(lake))
	for _, m := range cook {
		rows = append(rows, row{matchView(l, m, facts[m.PIN]), rank(m, search.IsHome(m.Kind()))})
	}
	if len(lake) > 0 {
		vs, err := s.lakeMatches(ctx, lake)
		if err != nil {
			return nil, err
		}
		for i, m := range lake {
			rows = append(rows, row{vs[i], rank(m, county.Lake.Scheme.InScope(m.Class))})
		}
	}
	if multi {
		// Stable: each county's own order, and Cook's before Lake's,
		// among rows ranked the same.
		slices.SortStableFunc(rows, func(a, b row) int { return slices.Compare(a.rank[:], b.rank[:]) })
	}
	out := make([]views.Match, len(rows))
	for i, r := range rows {
		out[i] = r.v
		if multi {
			out[i].County = i18n.T(l, "search.county."+countyOf(r.v.URL))
		}
	}
	return out, nil
}

// countyOf is the ID of the county whose page url is.
func countyOf(url string) string {
	for _, c := range county.Counties {
		if strings.HasPrefix(url, c.Path("/")) {
			return c.ID
		}
	}
	return ""
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := truncate(strings.TrimSpace(r.URL.Query().Get("q")), maxQueryBytes)
	f := views.ForHome
	if r.URL.Query().Get(views.SearchParam) == views.SearchTownship {
		f = views.ForTownship
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	// A 10-digit PIN is never looked up as Cook's "…0000": it may be a Lake
	// County owner's PIN, and a stranger's Cook home could end in 0000.
	// With Lake public, the home search looks the 10 digits up in Lake.
	lake := f == views.ForHome && len(s.searched()) > 1
	pin, short := county.Lake.PIN.Parse(q)
	var lakeMs []search.Match
	if short && lake {
		var err error
		if lakeMs, err = s.lakeFind(ctx, q); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if short && len(lakeMs) == 0 {
		sp, err := s.shortPIN(ctx, pin, f)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if r.Header.Get("HX-Request") == "true" {
			s.render(w, r, views.ShortPINResults(sp, r.Header.Get("HX-Target") == views.PageResults))
			return
		}
		s.render(w, r, views.ShortPINPage(s.site, q, sp, f))
		return
	}
	var ms []search.Match
	if !short {
		var err error
		if ms, err = search.Find(ctx, s.Cook, q); err != nil {
			s.fail(w, r, err)
			return
		}
		if lake {
			if lakeMs, err = s.lakeFind(ctx, q); err != nil {
				s.fail(w, r, err)
				return
			}
		}
	}
	// No address starts with q: offer the closest spellings, as a list to
	// pick from (#179). They are guesses, so even one is never opened.
	near := false
	if len(ms)+len(lakeMs) == 0 {
		var err error
		if ms, err = search.Near(ctx, s.Cook, q); err != nil {
			s.fail(w, r, err)
			return
		}
		if lake {
			if lakeMs, err = search.Near(ctx, s.lake.db, q); err != nil {
				s.fail(w, r, err)
				return
			}
		}
		near = len(ms)+len(lakeMs) > 0
	}
	results, err := s.homeMatches(ctx, q, ms, lakeMs, lake)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		// htmx names the element it fills: /search's own list, or a dropdown.
		s.render(w, r, views.SearchResults(q, results, f, r.Header.Get("HX-Target") == views.PageResults, near))
		return
	}
	// A full-page submit of an exact match goes straight to the report, or
	// from the townships page to the home's township.
	if len(results) == 1 && !near {
		switch {
		case f == views.ForHome:
			http.Redirect(w, r, results[0].URL, http.StatusSeeOther)
			return
		case results[0].TownshipURL != "":
			http.Redirect(w, r, results[0].TownshipURL, http.StatusSeeOther)
			return
		}
	}
	s.render(w, r, views.SearchPage(s.site, q, results, f, near))
}

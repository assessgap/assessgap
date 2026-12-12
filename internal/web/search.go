package web

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/assessgap/assessgap/internal/address"
	"github.com/assessgap/assessgap/internal/bor"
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
// unit, from the property address ("... AVE 203") or else the unit the build
// found in the owner's mailing address, and the facts that tell it from its
// neighbors.
func matchView(l i18n.Lang, m search.Match, f matchFact) views.Match {
	street, unit := address.Split(m.Address)
	if unit == "" {
		unit = f.unit
	}
	v := views.Match{URL: county.Cook.Path("/check/") + m.PIN, PIN: m.PIN, PINFmt: format.PIN(m.PIN), Address: format.TitleCase(street),
		City: format.TitleCase(m.City), Facts: matchFactsText(l, m.Kind(), f)}
	if unit != "" {
		v.Unit = i18n.T(l, "search.unit", i18n.A("unit", unit))
	}
	if f.township != "" {
		v.Township, v.TownshipURL = f.township, townshipPath(f.township)
	}
	return v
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
	var addr, city, town sql.NullString
	err := s.lake.db.QueryRowContext(ctx, `SELECT address, city, township_name FROM parcel WHERE pin = ?`, pin).Scan(&addr, &city, &town)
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
	if a := format.TitleCase(addr.String); a != "" {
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
	if pin, ok := county.Lake.PIN.Parse(q); ok {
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
	ms, err := search.Find(ctx, s.Cook, q)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// No address starts with q: offer the closest spellings, as a list to
	// pick from (#179). They are guesses, so even one is never opened.
	near := false
	if len(ms) == 0 {
		if ms, err = search.Near(ctx, s.Cook, q); err != nil {
			s.fail(w, r, err)
			return
		}
		near = len(ms) > 0
	}
	pins := make([]string, len(ms))
	for i, m := range ms {
		pins[i] = m.PIN
	}
	facts, err := s.matchFacts(ctx, pins)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	l := i18n.From(r.Context())
	results := make([]views.Match, len(ms))
	for i, m := range ms {
		results[i] = matchView(l, m, facts[m.PIN])
	}
	if r.Header.Get("HX-Request") == "true" {
		// htmx names the element it fills: /search's own list, or a dropdown.
		s.render(w, r, views.SearchResults(q, results, f, r.Header.Get("HX-Target") == views.PageResults, near))
		return
	}
	// A full-page submit of an exact match goes straight to the report, or
	// from the townships page to the home's township.
	if len(ms) == 1 && !near {
		switch {
		case f == views.ForHome:
			http.Redirect(w, r, county.Cook.Path("/check/")+ms[0].PIN, http.StatusSeeOther)
			return
		case results[0].TownshipURL != "":
			http.Redirect(w, r, results[0].TownshipURL, http.StatusSeeOther)
			return
		}
	}
	s.render(w, r, views.SearchPage(s.site, q, results, f, near))
}

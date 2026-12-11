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

// townshipsOf maps each PIN to its township in bor.Townships' spelling, so a
// search result can say which township a home is in and link to its page.
// PINs whose township isn't one of the 38 are left out.
func (s *Server) townshipsOf(ctx context.Context, pins []string) (map[string]string, error) {
	out := map[string]string{}
	if len(pins) == 0 {
		return out, nil
	}
	args := make([]any, len(pins))
	for i, p := range pins {
		args[i] = p
	}
	rows, err := s.Cook.QueryContext(ctx, `SELECT pin, COALESCE(township_name, '') FROM parcel WHERE pin IN (?`+
		strings.Repeat(",?", len(pins)-1)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("search townships: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var pin, name string
		if err := rows.Scan(&pin, &name); err != nil {
			return nil, err
		}
		if t, ok := bor.LookupTownship(name); ok {
			out[pin] = t
		}
	}
	return out, rows.Err()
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
		return views.ShortPIN{Lake: &views.ShortPINLake{URL: "/lake/townships/" + county.Slug(t),
			Label: i18n.T(l, "search.short_pin.lake_township", i18n.A("township", t))}}, nil
	}
	label := i18n.T(l, "search.short_pin.lake_pin", i18n.A("pin", county.Lake.PIN.Format(pin)))
	if a := format.TitleCase(addr.String); a != "" {
		label = a
		if c := format.TitleCase(city.String); c != "" {
			label += ", " + c
		}
	}
	return views.ShortPIN{Lake: &views.ShortPINLake{URL: "/lake/check/" + pin,
		Label: i18n.T(l, "search.short_pin.lake_home", i18n.A("home", label))}}, nil
}

// kindKeys word search.ClassKind's property types for a search result.
var kindKeys = map[string]string{
	"Condo":        "search.kind.condo",
	"Multi-family": "search.kind.multi_family",
	"Townhome":     "search.kind.townhome",
	"Home":         "search.kind.home",
	"Other":        "search.kind.other",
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
	towns, err := s.townshipsOf(ctx, pins)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	results := make([]views.Match, len(ms))
	for i, m := range ms {
		results[i] = views.Match{PIN: m.PIN, Address: format.TitleCase(m.Address), City: format.TitleCase(m.City),
			Kind: kindLabel(i18n.From(r.Context()), m.Kind()), PINFmt: format.PIN(m.PIN)}
		if t, ok := towns[m.PIN]; ok {
			results[i].Township, results[i].TownshipURL = t, townshipPath(t)
		}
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
			http.Redirect(w, r, "/check/"+ms[0].PIN, http.StatusSeeOther)
			return
		case results[0].TownshipURL != "":
			http.Redirect(w, r, results[0].TownshipURL, http.StatusSeeOther)
			return
		}
	}
	s.render(w, r, views.SearchPage(s.site, q, results, f, near))
}

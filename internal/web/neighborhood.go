package web

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"github.com/assessgap/assessgap/internal/county"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// placeShare is the smallest share of a neighborhood's homes a municipality
// or ZIP code needs to be named on its page.
const placeShare = 0.10

// nbhdFacts is one Assessor neighborhood's page data, read once at startup.
type nbhdFacts struct {
	code     string // the Assessor's five-digit code: township (2) + neighborhood (3)
	township string // bor.Townships spelling
	homes    int    // in the classes AssessGap checks
	munis    []placeCount
	zips     []placeCount
	noMuni   int // homes with no municipality on the parcel record
	proSe    appealTotals
	attorney appealTotals
	hasProSe bool
	hasAtt   bool
}

type placeCount struct {
	name string
	n    int
}

// paged reports whether the neighborhood has enough self-filed appeals for a page.
func (f nbhdFacts) paged() bool {
	return f.township != "" && f.hasProSe && f.proSe.appeals >= views.MinNbhdProSe
}

// nbhdPath is a neighborhood page's URL: under its township, by its code.
func nbhdPath(f nbhdFacts) string { return townshipPath(f.township) + "/" + f.code }

// loadNbhdFacts reads every neighborhood's appeal statistics (nbhd_bor_stats,
// the same rows the report's "Your neighborhood" shows) and where its homes
// are: the municipality and ZIP code on each parcel record, for the classes
// AssessGap checks. Names come only from those records; nothing is inferred.
func loadNbhdFacts(ctx context.Context, db *sql.DB) (map[string]*nbhdFacts, error) {
	classes := comps.ScopeClasses()
	args := make([]any, len(classes))
	for i, c := range classes {
		args[i] = c
	}
	rows, err := db.QueryContext(ctx, `
		SELECT nbhd, COALESCE(township_name, ''), COALESCE(municipality, ''), COALESCE(zip, ''), COUNT(*)
		FROM parcel WHERE nbhd <> '' AND class IN (?`+strings.Repeat(",?", len(classes)-1)+`)
		GROUP BY 1, 2, 3, 4`, args...)
	if err != nil {
		return nil, fmt.Errorf("neighborhood places: %w", err)
	}
	defer rows.Close()
	out := map[string]*nbhdFacts{}
	munis := map[string]map[string]int{}
	zips := map[string]map[string]int{}
	towns := map[string]map[string]int{}
	for rows.Next() {
		var code, town, muni, zip string
		var n int
		if err := rows.Scan(&code, &town, &muni, &zip, &n); err != nil {
			return nil, err
		}
		f := out[code]
		if f == nil {
			f = &nbhdFacts{code: code}
			out[code] = f
			munis[code], zips[code], towns[code] = map[string]int{}, map[string]int{}, map[string]int{}
		}
		f.homes += n
		if m := muniName(muni); m != "" {
			munis[code][m] += n
		} else {
			f.noMuni += n
		}
		if len(zip) >= 5 {
			zips[code][zip[:5]] += n
		}
		if t, ok := bor.LookupTownship(town); ok {
			towns[code][t] += n
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for code, f := range out {
		f.munis, f.zips = topPlaces(munis[code], f.homes), topPlaces(zips[code], f.homes)
		best := 0
		for t, n := range towns[code] {
			if n > best || (n == best && t < f.township) {
				f.township, best = t, n
			}
		}
	}

	rows, err = db.QueryContext(ctx, `
		SELECT nbhd, pro_se, n_appeals, n_decrease, avg_cut_pct, first_year, last_year FROM nbhd_bor_stats`)
	if err != nil {
		return nil, fmt.Errorf("neighborhood appeals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		var proSe bool
		var n, reduced, first, last int
		var cut sql.NullFloat64
		if err := rows.Scan(&code, &proSe, &n, &reduced, &cut, &first, &last); err != nil {
			return nil, err
		}
		f := out[code]
		if f == nil {
			continue // no checked homes on record (the catch-all neighborhood)
		}
		t := appealTotals{appeals: n, reduced: reduced, first: first, last: last}
		if cut.Valid {
			t.cutWeighted, t.cutReduced = cut.Float64*float64(reduced), reduced
		}
		if proSe {
			f.proSe, f.hasProSe = t, true
		} else {
			f.attorney, f.hasAtt = t, true
		}
	}
	return out, rows.Err()
}

// muniName is a parcel record's municipality as people say it:
// "VILLAGE OF OAK LAWN" → "Oak Lawn". Blank stays blank.
func muniName(m string) string {
	m = strings.TrimSpace(m)
	for _, p := range []string{"CITY OF ", "VILLAGE OF ", "TOWN OF "} {
		m = strings.TrimPrefix(m, p)
	}
	return format.TitleCase(m)
}

// topPlaces are the places holding at least placeShare of homes, most first.
func topPlaces(counts map[string]int, homes int) []placeCount {
	var ps []placeCount
	for name, n := range counts {
		if homes > 0 && float64(n)/float64(homes) >= placeShare {
			ps = append(ps, placeCount{name, n})
		}
	}
	slices.SortFunc(ps, func(a, b placeCount) int {
		return cmp.Or(cmp.Compare(b.n, a.n), cmp.Compare(a.name, b.name))
	})
	return ps
}

// placeLabel names a neighborhood for its title: its municipalities, with its
// ZIP codes too where the municipality doesn't tell it apart: in Chicago (one
// city, many neighborhoods) and where a tenth or more of the homes have no
// municipality on record.
func placeLabel(l i18n.Lang, f nbhdFacts) string { return placeLabels(l, f)[0] }

// placeLabels are placeLabel and shorter names for the same place, for a
// title with less room: without the ZIP codes, then the first municipality's
// area ("Chicago 60625 area", "Arlington Heights area"). Each stays true of
// the neighborhood; the code in the title still tells it apart.
func placeLabels(l i18n.Lang, f nbhdFacts) []string {
	var names []string
	for _, m := range f.munis {
		names = append(names, m.name)
	}
	var zs []string
	for _, z := range f.zips {
		zs = append(zs, z.name)
	}
	zips := i18n.A("zips", strings.Join(zs, ", "))
	switch {
	case len(names) == 0 && len(zs) > 0:
		return []string{i18n.T(l, "nbhd.place.zip", zips), i18n.T(l, "nbhd.place.zip_area", i18n.A("zip", zs[0]))}
	case len(names) == 0:
		return []string{i18n.T(l, "nbhd.place.code", i18n.A("code", f.code))}
	}
	label := placeList(l, names)
	chicago := len(names) == 1 && names[0] == "Chicago"
	if len(zs) > 0 && chicago {
		return []string{i18n.T(l, "nbhd.place.with_zip", i18n.A("place", label), zips), i18n.T(l, "nbhd.place.chicago_area", i18n.A("zip", zs[0]))}
	}
	var out []string
	if len(zs) > 0 && float64(f.noMuni)/float64(f.homes) >= placeShare {
		out = append(out, i18n.T(l, "nbhd.place.with_zip", i18n.A("place", label), zips))
	}
	out = append(out, label)
	if len(names) > 1 {
		out = append(out, i18n.T(l, "nbhd.place.area", i18n.A("place", names[0])))
	}
	return out
}

// placeList joins place names as format.List does with "and", in l.
func placeList(l i18n.Lang, names []string) string {
	if n := len(names); n > 1 {
		return i18n.T(l, "nbhd.place.and", i18n.A("list", strings.Join(names[:n-1], ", ")), i18n.A("last", names[n-1]))
	}
	return strings.Join(names, "")
}

// nbhdMeta is a neighborhood page's title and description. The title leads
// with the place and keeps the code, the one thing no two pages share; the
// description carries the full place, the township and "Cook County".
func nbhdMeta(l i18n.Lang, f nbhdFacts, appeals, years string) (title, desc string) {
	// A shorter place name before a shorter topic: "property tax appeal" is
	// what people search.
	var titles []string
	for _, topic := range []string{"nbhd.title.long", "nbhd.title.short"} {
		for _, p := range placeLabels(l, f) {
			titles = append(titles, i18n.T(l, topic, i18n.A("place", p), i18n.A("code", f.code)))
		}
	}
	title = views.FitTitle(append(titles, i18n.T(l, "nbhd.title.code", i18n.A("code", f.code)))...)
	var descs []string
	for _, p := range placeLabels(l, f) {
		args := []i18n.Arg{i18n.A("place", p), i18n.A("township", f.township), i18n.A("code", f.code), i18n.A("appeals", appeals), i18n.A("years", years)}
		descs = append(descs, i18n.T(l, "nbhd.desc.long", args...), i18n.T(l, "nbhd.desc.short", args...))
	}
	return title, views.FirstDesc(descs...)
}

func nbhdView(l i18n.Lang, f nbhdFacts, now time.Time) views.NbhdData {
	v := views.NbhdData{
		Code: f.code, Place: placeLabel(l, f),
		Township: f.township, TownshipSlug: townshipSlug(f.township),
		Window:   townshipWindow(l, f.township, now),
		Homes:    i18n.Num(l, float64(f.homes)),
		ProSe:    appealsView(l, f.proSe, f.hasProSe),
		Attorney: appealsView(l, f.attorney, f.hasAtt),
	}
	if f.hasProSe {
		v.ProSeReduced = f.proSe.reduced
		v.Title, v.Desc = nbhdMeta(l, f, v.ProSe.Appeals, v.ProSe.Years)
	}
	row := func(name string, n int) views.PlaceRow {
		return views.PlaceRow{Name: name, Homes: i18n.Num(l, float64(n)), Share: i18n.Pct(l, float64(n)/float64(f.homes))}
	}
	for _, m := range f.munis {
		v.Munis = append(v.Munis, row(m.name, m.n))
	}
	if f.noMuni > 0 && float64(f.noMuni)/float64(f.homes) >= placeShare {
		v.NoMuni = row(i18n.T(l, "nbhd.table.no_muni"), f.noMuni)
	}
	for _, z := range f.zips {
		v.Zips = append(v.Zips, row(z.name, z.n))
	}
	return v
}

// nbhdLinks are a township's neighborhood pages, by code, for its page.
func (s *Server) nbhdLinks(l i18n.Lang, township string) []views.NbhdLink {
	var ls []views.NbhdLink
	for _, f := range s.nbhds {
		if f.township == township && f.paged() {
			ls = append(ls, views.NbhdLink{Code: f.code, Place: placeLabel(l, *f), Path: nbhdPath(*f),
				Appeals: i18n.Num(l, float64(f.proSe.appeals)), N: f.proSe.appeals})
		}
	}
	slices.SortFunc(ls, func(a, b views.NbhdLink) int { return cmp.Compare(a.Code, b.Code) })
	return ls
}

// isNbhdPage reports whether path is a neighborhood page, for its canonical URL.
func (s *Server) isNbhdPage(path string) bool {
	rest, ok := strings.CutPrefix(path, county.Cook.Path("/townships/"))
	if !ok {
		return false
	}
	_, code, ok := strings.Cut(rest, "/")
	f := s.nbhds[code]
	return ok && f != nil && f.paged() && nbhdPath(*f) == path
}

// nbhdPaths are the neighborhood pages, for the sitemap.
func (s *Server) nbhdPaths() []string {
	var ps []string
	for _, f := range s.nbhds {
		if f.paged() {
			ps = append(ps, nbhdPath(*f))
		}
	}
	slices.Sort(ps)
	return ps
}

func (s *Server) handleNbhd(w http.ResponseWriter, r *http.Request) {
	l := i18n.From(r.Context())
	name, canonical, ok := resolveTownship(r.PathValue("slug"))
	f := s.nbhds[r.PathValue("nbhd")]
	if !ok || f == nil || !f.paged() {
		s.notFound(w, r)
		return
	}
	if !canonical || f.township != name {
		http.Redirect(w, r, i18n.Path(l, (&url.URL{Path: nbhdPath(*f)}).String()), http.StatusMovedPermanently)
		return
	}
	s.render(w, r, views.Neighborhood(s.site, nbhdView(l, *f, time.Now())))
}

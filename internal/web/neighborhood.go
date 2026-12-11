package web

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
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
	"github.com/dustin/go-humanize"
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
func placeLabel(f nbhdFacts) string { return placeLabels(f)[0] }

// placeLabels are placeLabel and shorter names for the same place, for a
// title with less room: without the ZIP codes, then the first municipality's
// area ("Chicago 60625 area", "Arlington Heights area"). Each stays true of
// the neighborhood; the code in the title still tells it apart.
func placeLabels(f nbhdFacts) []string {
	var names []string
	for _, m := range f.munis {
		names = append(names, m.name)
	}
	var zs []string
	for _, z := range f.zips {
		zs = append(zs, z.name)
	}
	switch {
	case len(names) == 0 && len(zs) > 0:
		return []string{"ZIP " + strings.Join(zs, ", "), "ZIP " + zs[0] + " area"}
	case len(names) == 0:
		return []string{"Neighborhood " + f.code}
	}
	label := format.List(names, "and")
	chicago := len(names) == 1 && names[0] == "Chicago"
	if len(zs) > 0 && chicago {
		return []string{label + " (ZIP " + strings.Join(zs, ", ") + ")", "Chicago " + zs[0] + " area"}
	}
	var out []string
	if len(zs) > 0 && float64(f.noMuni)/float64(f.homes) >= placeShare {
		out = append(out, label+" (ZIP "+strings.Join(zs, ", ")+")")
	}
	out = append(out, label)
	if len(names) > 1 {
		out = append(out, names[0]+" area")
	}
	return out
}

// nbhdMeta is a neighborhood page's title and description. The title leads
// with the place and keeps the code, the one thing no two pages share; the
// description carries the full place, the township and "Cook County".
func nbhdMeta(f nbhdFacts, appeals, years string) (title, desc string) {
	// A shorter place name before a shorter topic: "property tax appeal" is
	// what people search.
	var titles []string
	for _, topic := range []string{" property tax appeals, neighborhood ", " tax appeals, neighborhood "} {
		for _, p := range placeLabels(f) {
			titles = append(titles, p+topic+f.code)
		}
	}
	title = views.FitTitle(append(titles, "Neighborhood "+f.code+" property tax appeals")...)
	var descs []string
	for _, p := range placeLabels(f) {
		where := fmt.Sprintf("%s, %s Township, Cook County, neighborhood %s: %s self-filed Board of Review appeals in %s",
			p, f.township, f.code, appeals, years)
		descs = append(descs, where+", and the share that were reduced.", where+".")
	}
	return title, views.FirstDesc(descs...)
}

func nbhdView(f nbhdFacts, now time.Time) views.NbhdData {
	v := views.NbhdData{
		Code: f.code, Place: placeLabel(f),
		Township: f.township, TownshipSlug: townshipSlug(f.township),
		Window:   townshipWindow(i18n.En, f.township, now),
		Homes:    humanize.Comma(int64(f.homes)),
		ProSe:    appealsView(f.proSe, f.hasProSe),
		Attorney: appealsView(f.attorney, f.hasAtt),
	}
	if f.hasProSe {
		v.ProSeReduced = f.proSe.reduced
		v.Title, v.Desc = nbhdMeta(f, v.ProSe.Appeals, v.ProSe.Years)
	}
	for _, m := range f.munis {
		v.Munis = append(v.Munis, views.PlaceRow{Name: m.name, Homes: humanize.Comma(int64(m.n)), Share: format.Pct(float64(m.n) / float64(f.homes))})
	}
	if f.noMuni > 0 && float64(f.noMuni)/float64(f.homes) >= placeShare {
		v.NoMuni = views.PlaceRow{Name: "No municipality on the record", Homes: humanize.Comma(int64(f.noMuni)), Share: format.Pct(float64(f.noMuni) / float64(f.homes))}
	}
	for _, z := range f.zips {
		v.Zips = append(v.Zips, views.PlaceRow{Name: z.name, Homes: humanize.Comma(int64(z.n)), Share: format.Pct(float64(z.n) / float64(f.homes))})
	}
	return v
}

// nbhdLinks are a township's neighborhood pages, by code, for its page.
func (s *Server) nbhdLinks(township string) []views.NbhdLink {
	var ls []views.NbhdLink
	for _, f := range s.nbhds {
		if f.township == township && f.paged() {
			ls = append(ls, views.NbhdLink{Code: f.code, Place: placeLabel(*f), Path: nbhdPath(*f), Appeals: humanize.Comma(int64(f.proSe.appeals))})
		}
	}
	slices.SortFunc(ls, func(a, b views.NbhdLink) int { return cmp.Compare(a.Code, b.Code) })
	return ls
}

// isNbhdPage reports whether path is a neighborhood page, for its canonical URL.
func (s *Server) isNbhdPage(path string) bool {
	rest, ok := strings.CutPrefix(path, "/townships/")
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
	name, canonical, ok := resolveTownship(r.PathValue("slug"))
	f := s.nbhds[r.PathValue("nbhd")]
	if !ok || f == nil || !f.paged() {
		s.notFound(w, r)
		return
	}
	if !canonical || f.township != name {
		http.Redirect(w, r, (&url.URL{Path: nbhdPath(*f)}).String(), http.StatusMovedPermanently)
		return
	}
	s.render(w, r, views.Neighborhood(s.site, nbhdView(*f, time.Now())))
}

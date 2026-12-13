package web

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// /data publishes the Board of Review appeal results the township and
// neighborhood pages already show, as tables and CSVs (growth plan §5 item
// 3): by year, class, township and neighborhood, self-filed against
// attorney-filed. Same rows and filter as nbhd_bor_stats, so its totals equal
// the home page's figure. Group counts only: no row describes one property,
// and no PTAB rates.

// dataFloor is the fewest appeals a row needs for its reductions and rate to
// be shown, the neighborhood pages' floor.
const dataFloor = 50

// The CSVs' paths, under /data/.
const (
	csvClasses   = "board-of-review-classes.csv"
	csvGroups    = "board-of-review-class-groups.csv"
	csvTownships = "board-of-review-townships.csv"
	csvNbhds     = "board-of-review-neighborhoods.csv"
)

// boardCount is one group's appeals and how many got a reduction.
type boardCount struct{ appeals, reduced int }

func (c *boardCount) add(o boardCount) { c.appeals += o.appeals; c.reduced += o.reduced }

// boardKey is a group's tax year and who filed.
type boardKey struct {
	year  int
	proSe bool
}

// boardData is /data's page and CSVs, built once from the database.
type boardData struct {
	page views.DataPage // in English; pageIn builds it in another language
	csv  map[string][]byte
	// self and selfYear are the latest year's self-filed appeals, for the
	// guides' one dated sentence (outcome).
	self     boardCount
	selfYear int
	// The totals the page is built from.
	county           map[boardKey]boardCount
	groups           map[string]map[boardKey]boardCount
	years            []int
	townships, nbhds int
}

// boardRow is one row of the aggregate query.
type boardRow struct {
	township, nbhd, class string
	key                   boardKey
	n                     boardCount
}

// loadBoardData reads the last three tax years of Board of Review residential
// appeals other than condos, grouped by township, neighborhood, year, class
// and filer (about 40,000 rows), and builds the page and CSVs from them.
func loadBoardData(ctx context.Context, db *sql.DB) (*boardData, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT p.township_name, p.nbhd, b.tax_year, b.class, b.pro_se = 1, COUNT(*), COALESCE(SUM(b.result = 'Decrease'), 0)
		FROM bor_appeal b JOIN parcel p ON p.pin = b.pin
		WHERE b.majorclass = 'Residential'
		  AND b.class NOT IN ('299', '399')
		  AND b.tax_year >= (SELECT MAX(tax_year) - 2 FROM bor_appeal)
		GROUP BY 1, 2, 3, 4, 5`)
	if err != nil {
		return nil, fmt.Errorf("board appeals: %w", err)
	}
	defer rows.Close()
	var all []boardRow
	for rows.Next() {
		var r boardRow
		var town, nbhd, class sql.NullString
		if err := rows.Scan(&town, &nbhd, &r.key.year, &class, &r.key.proSe, &r.n.appeals, &r.n.reduced); err != nil {
			return nil, err
		}
		r.township, r.nbhd, r.class = town.String, nbhd.String, class.String
		if canon, ok := bor.LookupTownship(r.township); ok {
			r.township = canon // the county's spelling may differ ("Lakeview")
		} else {
			r.township = ""
		}
		all = append(all, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return buildBoardData(all)
}

// buildBoardData rolls the rows up into the page's tables and the CSVs.
func buildBoardData(all []boardRow) (*boardData, error) {
	if len(all) == 0 {
		return nil, fmt.Errorf("board appeals: no rows")
	}
	county := map[boardKey]boardCount{}
	groups := map[string]map[boardKey]boardCount{}
	classes := map[string]map[boardKey]boardCount{}
	towns := map[string]map[boardKey]boardCount{}
	nbhds := map[[2]string]map[boardKey]boardCount{}
	put := func(m map[boardKey]boardCount, k boardKey, n boardCount) {
		c := m[k]
		c.add(n)
		m[k] = c
	}
	var years []int
	for _, r := range all {
		put(county, r.key, r.n)
		g := classGroupName(r.class)
		if groups[g] == nil {
			groups[g] = map[boardKey]boardCount{}
		}
		put(groups[g], r.key, r.n)
		if classes[r.class] == nil {
			classes[r.class] = map[boardKey]boardCount{}
		}
		put(classes[r.class], r.key, r.n)
		if r.township != "" {
			if towns[r.township] == nil {
				towns[r.township] = map[boardKey]boardCount{}
			}
			put(towns[r.township], r.key, r.n)
			if r.nbhd != "" {
				k := [2]string{r.township, r.nbhd}
				if nbhds[k] == nil {
					nbhds[k] = map[boardKey]boardCount{}
				}
				put(nbhds[k], r.key, r.n)
			}
		}
		if !slices.Contains(years, r.key.year) {
			years = append(years, r.key.year)
		}
	}
	slices.Sort(years)
	first, last := years[0], years[len(years)-1]
	span := fmt.Sprintf("%d–%d", first, last)

	d := &boardData{csv: map[string][]byte{}, county: county, groups: groups, years: years,
		townships: len(towns), nbhds: len(nbhds)}
	d.page = d.pageIn(i18n.En)
	d.selfYear = last
	for k, n := range county {
		if k.year == last && k.proSe {
			d.self.add(n)
		}
	}
	var err error
	// A class group sums its classes, small ones included, so the page's
	// group rates can't be rebuilt from the class file, whose small rows
	// leave their reductions blank (#209). The groups get their own file,
	// with the page's rows and the same floor.
	if d.csv[csvClasses], err = boardCSV(span, []string{"class"}, sortedKeys(classes, func(c string) []string { return []string{c} }),
		func(c string) map[boardKey]boardCount { return classes[c] }, years,
		"The class groups on the page add up every class in them, including rows whose reductions are blank here; "+csvGroups+" has the groups' own figures.", false); err != nil {
		return nil, err
	}
	var present []string
	for _, g := range classGroupOrder {
		if groups[g] != nil {
			present = append(present, g)
		}
	}
	if d.csv[csvGroups], err = boardCSV(span, []string{"class_group"}, present,
		func(g string) map[boardKey]boardCount { return groups[g] }, years, "", true); err != nil {
		return nil, err
	}
	if d.csv[csvTownships], err = boardCSV(span, []string{"township"}, sortedKeys(towns, func(t string) []string { return []string{t} }),
		func(t string) map[boardKey]boardCount { return towns[t] }, years, "", false); err != nil {
		return nil, err
	}
	if d.csv[csvNbhds], err = boardCSV(span, []string{"township", "neighborhood"}, sortedKeys(nbhds, func(k [2]string) []string { return k[:] }),
		func(k [2]string) map[boardKey]boardCount { return nbhds[k] }, years, "", false); err != nil {
		return nil, err
	}
	return d, nil
}

// pageIn is /data's page in language l, from the totals buildBoardData kept.
func (d *boardData) pageIn(l i18n.Lang) views.DataPage {
	first, last := d.years[0], d.years[len(d.years)-1]
	span := fmt.Sprintf("%d–%d", first, last)
	var total [2]boardCount // attorney, self
	for k, n := range d.county {
		total[b2i(k.proSe)].add(n)
	}
	p := views.DataPage{Ready: true, Years: span, First: fmt.Sprint(first), Last: fmt.Sprint(last),
		Classes: csvClasses, Groups: csvGroups, Townships: csvTownships, Nbhds: csvNbhds}
	// One fact, with its source, group and years; the attorney-filed rate
	// sits in the tables, beside the caveat that they don't compare.
	p.Lead = i18n.T(l, "data.lead", i18n.A("years", span), i18n.A("rate", rate(l, total[1])), i18n.A("appeals", i18n.Num(l, float64(total[1].appeals))))
	for _, y := range d.years {
		p.ByYear = append(p.ByYear, dataRow(l, fmt.Sprint(y), d.county, y))
		dy := views.DataYear{Year: fmt.Sprint(y)}
		for _, g := range classGroupOrder {
			if d.groups[g] != nil {
				dy.Rows = append(dy.Rows, dataRow(l, i18n.T(l, classGroupKeys[g]), d.groups[g], y))
			}
		}
		p.ByClass = append(p.ByClass, dy)
	}
	slices.Reverse(p.ByClass) // the latest year first
	p.TownshipCount, p.NbhdCount = d.townships, d.nbhds
	return p
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// rate is a group's reduction rate in language l, "" under the floor.
// outcome is the guides' one dated sentence in l: the latest year's
// self-filed rate, its group and year named (#83); "" below the floor.
func (d *boardData) outcome(l i18n.Lang) string {
	r := rate(l, d.self)
	if r == "" {
		return ""
	}
	return i18n.T(l, "data.outcome", i18n.A("year", d.selfYear), i18n.A("rate", r), i18n.A("appeals", i18n.Num(l, float64(d.self.appeals))))
}

func rate(l i18n.Lang, c boardCount) string {
	if c.appeals < dataFloor {
		return ""
	}
	return i18n.Pct(l, float64(c.reduced)/float64(c.appeals))
}

func dataCell(l i18n.Lang, c boardCount) views.DataCell {
	return views.DataCell{Appeals: i18n.Num(l, float64(c.appeals)), Reduced: rate(l, c)}
}

func dataRow(l i18n.Lang, label string, m map[boardKey]boardCount, year int) views.DataRow {
	return views.DataRow{Label: label, Self: dataCell(l, m[boardKey{year, true}]), Attorney: dataCell(l, m[boardKey{year, false}])}
}

// The page's class groups: the classes the check covers, 2–6 flats, and the
// rest of the residential classes other than condos. The names are the
// groups' keys; the page shows them in its language (classGroupKeys).
const (
	groupChecked = "Houses and townhomes (classes 202–210, 234, 278, 295)"
	groupFlats   = "2–6 flats (classes 211, 212)"
	groupOther   = "Other residential classes, not condos"
)

var classGroupOrder = []string{groupChecked, groupFlats, groupOther}

// classGroupKeys are the class groups' catalog keys.
var classGroupKeys = map[string]string{
	groupChecked: "data.group.checked",
	groupFlats:   "data.group.flats",
	groupOther:   "data.group.other",
}

func classGroupName(class string) string {
	switch {
	case comps.InScope(class):
		return groupChecked
	case class == "211" || class == "212":
		return groupFlats
	}
	return groupOther
}

// sortedKeys is a map's keys ordered by their CSV columns.
func sortedKeys[K comparable, V any](m map[K]V, cols func(K) []string) []K {
	ks := make([]K, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	slices.SortFunc(ks, func(a, b K) int { return slices.Compare(cols(a), cols(b)) })
	return ks
}

// boardCSV writes one CSV: a commented header with the source, the scope and
// the caveat (and note, if any), then a row per group, year and filer. Rows
// under the floor keep their appeal count and leave the reductions and rate
// blank. A group, year and filer with no appeals has no row, unless zeros
// asks for one, as the page's class-group table has ("0").
func boardCSV[K comparable](span string, cols []string, keys []K, counts func(K) map[boardKey]boardCount, years []int, note string, zeros bool) ([]byte, error) {
	var b bytes.Buffer
	for _, l := range []string{
		"AssessGap: Cook County Board of Review appeal results, tax years " + span + ". https://assessgap.com" + county.Cook.Path("/data"),
		"Source: Cook County open data, Board of Review appeals (" + views.BoardDatasetURL + "), residential classes other than condos (299 and 399), for properties in the Assessor's parcel data. filed_by is attorney unless the Board recorded the taxpayer as the filer.",
		views.PastResults + " " + views.DataCaveat,
		fmt.Sprintf("reduced and reduction_rate_pct are blank where a row has fewer than %d appeals: too few for a reliable rate. The floor is about reliability, not privacy; the county's open data lists every appeal.", dataFloor),
		note,
	} {
		if l == "" {
			continue
		}
		b.WriteString("# " + l + "\n")
	}
	w := csv.NewWriter(&b)
	if err := w.Write(append(slices.Clone(cols), "tax_year", "filed_by", "appeals", "reduced", "reduction_rate_pct")); err != nil {
		return nil, err
	}
	for _, k := range keys {
		m := counts(k)
		var key []string
		switch v := any(k).(type) {
		case string:
			key = []string{v}
		case [2]string:
			key = v[:]
		}
		for _, y := range years {
			for _, proSe := range []bool{true, false} {
				c, ok := m[boardKey{y, proSe}]
				if !ok && !zeros {
					continue
				}
				by := "attorney"
				if proSe {
					by = "self"
				}
				reduced, pct := "", ""
				if c.appeals >= dataFloor {
					reduced = strconv.Itoa(c.reduced)
					pct = strconv.FormatFloat(100*float64(c.reduced)/float64(c.appeals), 'f', 1, 64)
				}
				if err := w.Write(append(slices.Clone(key), strconv.Itoa(y), by, strconv.Itoa(c.appeals), reduced, pct)); err != nil {
					return nil, err
				}
			}
		}
	}
	w.Flush()
	return b.Bytes(), w.Error()
}

func (s *Server) handleData(w http.ResponseWriter, r *http.Request) {
	d := s.board.Load()
	if d == nil {
		// Still loading at startup, or the load failed: say so rather than
		// show an empty table.
		w.Header().Set("Retry-After", "10")
		w.WriteHeader(http.StatusServiceUnavailable)
		s.render(w, r, views.Data(s.site, views.DataPage{}))
		return
	}
	s.render(w, r, views.Data(s.site, d.pageIn(i18n.From(r.Context()))))
}

func (s *Server) handleDataCSV(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	d := s.board.Load()
	if d == nil {
		if strings.HasSuffix(name, ".csv") {
			w.Header().Set("Retry-After", "10")
			http.Error(w, "The appeal tables aren't loaded yet. Try again in a minute.", http.StatusServiceUnavailable)
			return
		}
		s.notFound(w, r)
		return
	}
	b, ok := d.csv[name]
	if !ok {
		s.notFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="assessgap-`+name+`"`)
	w.Write(b)
}

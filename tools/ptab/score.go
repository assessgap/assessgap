package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/store"
)

// The years the scorer splits on: candidates are chosen on the tuning
// years and checked once on the held-out year, the newest with enough
// decisions (2025's were few and early when collected).
var (
	tuneYears = []int{2022, 2023}
	testYear  = 2024
)

// homeSQL loads homes as the Property Tax Appeal Board saw them: the Board
// of Review's final value for the year (PTAB hears appeals from it), else
// the certified, else the mailed, with that stage's building/land split, and
// the year's characteristic records (2023's stand in for 2022, the first
// year the build keeps). The WHERE clause is appended.
const homeSQL = `
SELECT a.pin, a.class, COALESCE(a.nbhd, ''),
	COALESCE(a.board, a.certified, a.mailed),
	CASE WHEN a.board IS NOT NULL THEN a.board_bldg WHEN a.certified IS NOT NULL THEN a.certified_bldg ELSE a.mailed_bldg END,
	CASE WHEN a.board IS NOT NULL THEN a.board_land WHEN a.certified IS NOT NULL THEN a.certified_land ELSE a.mailed_land END,
	r.bldg_sf, r.land_sf, r.yrblt, r.rooms, r.beds, r.fbath, r.hbath,
	r.type_resd, r.ext_wall, r.bsmt, r.bsmt_fin, r.air, r.frpl, r.garage, r.num_cards,
	p.lat, p.lon
FROM assessment a
JOIN res_char_year r ON r.pin = a.pin AND r.year = MAX(a.year, 2023)
LEFT JOIN parcel p ON p.pin = a.pin
WHERE `

type homeRow struct {
	comps.Home
	nbhd string
}

func scanHomes(rows *sql.Rows) ([]homeRow, error) {
	defer rows.Close()
	var out []homeRow
	for rows.Next() {
		var h homeRow
		var av, bldgAV, landAV, bldg, land, lat, lon sql.NullFloat64
		var yrblt, rooms, beds, fb, hb, frpl, cards sql.NullInt64
		var typ, wall, bsmt, fin, air, garage sql.NullString
		if err := rows.Scan(&h.PIN, &h.Class, &h.nbhd, &av, &bldgAV, &landAV, &bldg, &land, &yrblt, &rooms, &beds, &fb, &hb,
			&typ, &wall, &bsmt, &fin, &air, &frpl, &garage, &cards, &lat, &lon); err != nil {
			return nil, err
		}
		h.AV, h.BldgAV, h.LandAV = av.Float64, bldgAV.Float64, landAV.Float64
		h.BldgSF, h.LandSF = bldg.Float64, land.Float64
		h.YearBuilt, h.Rooms, h.Beds = int(yrblt.Int64), int(rooms.Int64), int(beds.Int64)
		h.FullBaths, h.HalfBaths, h.NumCards = int(fb.Int64), int(hb.Int64), int(cards.Int64)
		h.TypeResd, h.ExtWall, h.Basement = typ.String, wall.String, bsmt.String
		h.BsmtFin, h.Air, h.Fireplaces, h.Garage = fin.String, air.String, int(frpl.Int64), garage.String
		if lat.Valid && lon.Valid && lat.Float64 != 0 && lon.Float64 != 0 {
			h.Lat, h.Lon = lat.Float64, lon.Float64
		}
		// The engine's rule (comps.scanHome): a split that adds up, building > 0.
		h.HasSplit = bldgAV.Valid && landAV.Valid && bldgAV.Float64 > 0 && math.Abs(bldgAV.Float64+landAV.Float64-h.AV) <= 1
		if h.BldgSF > 0 && h.HasSplit {
			h.BldgAVPerSF = h.BldgAV / h.BldgSF
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// rule is one candidate: how comps are chosen and how the subject is
// compared with them.
type rule struct {
	name   string
	params comps.Params
	trim   bool // drop Tukey outliers before comparing
}

func baseRule(name string) rule { return rule{name: name, params: comps.DefaultParams()} }

func candidates() []rule {
	shipped := baseRule("shipped")
	sf := func(name string, tol float64) rule {
		r := baseRule(name)
		r.params.Steps[0].SFTolerance, r.params.Steps[1].SFTolerance = tol, tol
		return r
	}
	w := func(name string, set func(*comps.Params)) rule {
		r := baseRule(name)
		set(&r.params)
		return r
	}
	tukey := baseRule("tukey")
	tukey.trim = true
	return []rule{
		shipped,
		sf("sf15", 0.15),
		sf("sf10", 0.10),
		w("w_bsmt", func(p *comps.Params) { p.WBasement = 0.5 }),
		w("w_air", func(p *comps.Params) { p.WAir = 0.5 }),
		w("w_garage", func(p *comps.Params) { p.WGarage = 0.5 }),
		w("w_all3", func(p *comps.Params) { p.WBasement, p.WAir, p.WGarage = 0.5, 0.5, 0.5 }),
		w("same_bsmt", func(p *comps.Params) { p.SameBasement = true }),
		tukey,
	}
}

// result is one case under one rule.
type result struct {
	n, lower     int
	gap, rank    float64
	flag         bool       // the report's evidence-report test: ≥1% above the median, 3+ lower
	rangeGap     [7]float64 // k = 3..6: subject ÷ highest of the k most similar − 1
	low6, high6  float64
	ourRates     []float64 // all comps' rates, to the cent
	closestRates []float64 // the 6 most similar
	matchedBest  int       // PTAB best-range ends found among our comps (0–2)
	matchedBest6 int       // … among the 6 most similar
	subjectRate  float64
}

type scoredCase struct {
	d        Decision
	won      bool
	joined   bool   // the subject is in our data as supported
	impOK    bool   // our improvement AV matches the decision's to $1
	why      string // why not joined
	byRule   map[string]result
	attorney bool
}

func cent(v float64) float64 { return math.Round(v*100) / 100 }

func evaluate(subject comps.Home, pool []comps.Home, r rule, d Decision) result {
	cs, _ := r.params.SelectComps(subject, pool)
	if r.trim {
		cs = tukeyTrim(cs)
	}
	st := comps.ComputeStats(subject, cs)
	out := result{n: len(cs), lower: st.CompsLower, gap: st.PctAboveMedian, rank: comps.RankScore(st), subjectRate: cent(subject.BldgAVPerSF)}
	out.flag = len(cs) >= 3 && comps.AboveMedian(st.PctAboveMedian) && st.CompsLower >= 3
	for i, c := range cs {
		v := cent(c.BldgAVPerSF)
		out.ourRates = append(out.ourRates, v)
		if i < 6 {
			out.closestRates = append(out.closestRates, v)
		}
	}
	for k := 3; k <= 6; k++ {
		if len(cs) == 0 {
			continue
		}
		top := 0.0
		for i := 0; i < min(k, len(cs)); i++ {
			top = math.Max(top, cent(cs[i].BldgAVPerSF))
		}
		if top > 0 {
			out.rangeGap[k] = cent(subject.BldgAVPerSF)/top - 1
		}
	}
	if len(out.closestRates) > 0 {
		out.low6, out.high6 = slicesMin(out.closestRates), slicesMax(out.closestRates)
	}
	if d.BestRange[1] > 0 {
		for _, end := range []float64{d.BestRange[0], d.BestRange[1]} {
			if containsRate(out.ourRates, end) {
				out.matchedBest++
			}
			if containsRate(out.closestRates, end) {
				out.matchedBest6++
			}
		}
	}
	return out
}

func containsRate(xs []float64, v float64) bool {
	for _, x := range xs {
		if math.Abs(x-v) < 0.006 {
			return true
		}
	}
	return false
}

func slicesMin(xs []float64) float64 {
	m := xs[0]
	for _, x := range xs {
		m = math.Min(m, x)
	}
	return m
}

func slicesMax(xs []float64) float64 {
	m := xs[0]
	for _, x := range xs {
		m = math.Max(m, x)
	}
	return m
}

// tukeyTrim is tools/tune's TukeyTrim: drop comps more than 1.5
// interquartile ranges outside the quartiles.
func tukeyTrim(cs []comps.Comp) []comps.Comp {
	if len(cs) < 4 {
		return cs
	}
	vals := make([]float64, len(cs))
	for i, c := range cs {
		vals[i] = c.BldgAVPerSF
	}
	sort.Float64s(vals)
	q := func(p float64) float64 {
		pos := p * float64(len(vals)-1)
		i := int(pos)
		if i+1 >= len(vals) {
			return vals[len(vals)-1]
		}
		return vals[i] + (pos-float64(i))*(vals[i+1]-vals[i])
	}
	q1, q3 := q(0.25), q(0.75)
	lo, hi := q1-1.5*(q3-q1), q3+1.5*(q3-q1)
	var out []comps.Comp
	for _, c := range cs {
		if c.BldgAVPerSF >= lo && c.BldgAVPerSF <= hi {
			out = append(out, c)
		}
	}
	return out
}

// uniformity reports whether d is a decided uniformity appeal the backtest scores.
func uniformity(d Decision) bool {
	return d.Equity && !d.Settlement && !d.Overvaluation && d.TaxYear >= 2022 && d.TaxYear <= 2025 &&
		(d.Outcome == "reduction" || d.Outcome == "no_change" || d.Outcome == "increase") && len(d.PIN) == 14
}

func runScore(ctx context.Context, dir, dbPath, out string, holdout bool) error {
	ds, err := readDecisions(dir)
	if err != nil {
		return err
	}
	attorney := map[string]bool{}
	for _, y := range []int{2022, 2023, 2024, 2025} {
		rows, err := readListing(listPath(dir, y))
		if err != nil {
			continue
		}
		for _, l := range rows {
			attorney[l.Docket[2:]] = l.Attorney
		}
	}
	db, err := store.OpenReadOnly(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	rules := candidates()
	pools := map[string][]comps.Home{}
	var cases []*scoredCase
	for _, d := range ds {
		if !uniformity(d) {
			continue
		}
		c := &scoredCase{d: d, won: d.Outcome == "reduction", byRule: map[string]result{}, attorney: attorney[d.Docket]}
		cases = append(cases, c)
		rows, err := db.QueryContext(ctx, homeSQL+`a.pin = ? AND a.year = ?`, d.PIN, d.TaxYear)
		if err != nil {
			return err
		}
		subj, err := scanHomes(rows)
		if err != nil {
			return err
		}
		switch {
		case len(subj) == 0:
			c.why = "no record that year"
			continue
		case !comps.InScope(subj[0].Class) || subj[0].NumCards != 1 || subj[0].BldgSF <= 0 || !subj[0].HasSplit || subj[0].nbhd == "":
			c.why = "not comparable in our data"
			continue
		}
		s := subj[0]
		c.joined = true
		c.impOK = d.SubjectImpr > 0 && math.Abs(d.SubjectImpr-s.BldgAV) <= 1
		key := s.nbhd + "/" + strconv.Itoa(d.TaxYear)
		pool, ok := pools[key]
		if !ok {
			rows, err := db.QueryContext(ctx, homeSQL+`a.year = ? AND a.nbhd = ? AND a.class IN ('`+strings.Join(comps.ScopeClasses(), "','")+`')`, d.TaxYear, s.nbhd)
			if err != nil {
				return err
			}
			hs, err := scanHomes(rows)
			if err != nil {
				return err
			}
			for _, h := range hs {
				pool = append(pool, h.Home)
			}
			pools[key] = pool
		}
		for _, r := range rules {
			c.byRule[r.name] = evaluate(s.Home, pool, r, d)
		}
	}
	w := io.Writer(os.Stdout)
	if out != "" {
		f, err := os.Create(out)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}
	if err := writeCases(filepath.Join(dir, "cases.tsv"), cases); err != nil {
		return err
	}
	if !holdout {
		// Until the one held-out run, nothing from the held-out year is
		// scored or printed.
		cases = subset(cases, func(c *scoredCase) bool { return c.d.TaxYear != testYear })
	}
	report(w, ds, cases, rules)
	return nil
}

// writeCases keeps one line per case for checking by hand (git-ignored,
// like everything under data/ptab).
func writeCases(path string, cases []*scoredCase) error {
	var b strings.Builder
	b.WriteString("docket\tyear\tpin\toutcome\tjoined\timp_ok\tptab_rate\tour_rate\tbest_lo\tbest_hi\tposition\tn\tgap\tlower\tflag\trange6_gap\tlow6\thigh6\tmatched_best\n")
	for _, c := range cases {
		r := c.byRule["shipped"]
		fmt.Fprintf(&b, "%s\t%d\t%s\t%s\t%t\t%t\t%.2f\t%.2f\t%.2f\t%.2f\t%s\t%d\t%.4f\t%d\t%t\t%.4f\t%.2f\t%.2f\t%d\n",
			c.d.Docket, c.d.TaxYear, c.d.PIN, c.d.Outcome, c.joined, c.impOK, c.d.SubjectRate, r.subjectRate,
			c.d.BestRange[0], c.d.BestRange[1], c.d.Position, r.n, r.gap, r.lower, r.flag, r.rangeGap[6], r.low6, r.high6, r.matchedBest)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// ---- metrics ----

// auc is the Mann–Whitney AUC of score for won against not won (ties ½).
func auc(scores []float64, won []bool) float64 {
	type pt struct {
		s float64
		w bool
	}
	ps := make([]pt, len(scores))
	for i := range scores {
		ps[i] = pt{scores[i], won[i]}
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].s < ps[j].s })
	var pos, neg, rankSum float64
	for i := 0; i < len(ps); {
		j := i
		for j < len(ps) && ps[j].s == ps[i].s {
			j++
		}
		avg := float64(i+j+1) / 2 // 1-based average rank
		for k := i; k < j; k++ {
			if ps[k].w {
				rankSum += avg
				pos++
			} else {
				neg++
			}
		}
		i = j
	}
	if pos == 0 || neg == 0 {
		return math.NaN()
	}
	return (rankSum - pos*(pos+1)/2) / (pos * neg)
}

// boot returns a 95% percentile interval of stat over case resamples.
func boot(n int, seed int64, stat func(idx []int) float64) (float64, float64) {
	rng := rand.New(rand.NewSource(seed))
	const reps = 2000
	vals := make([]float64, 0, reps)
	idx := make([]int, n)
	for r := 0; r < reps; r++ {
		for i := range idx {
			idx[i] = rng.Intn(n)
		}
		if v := stat(idx); !math.IsNaN(v) {
			vals = append(vals, v)
		}
	}
	if len(vals) == 0 {
		return math.NaN(), math.NaN()
	}
	sort.Float64s(vals)
	return vals[int(0.025*float64(len(vals)))], vals[int(0.975*float64(len(vals)-1))]
}

type binStats struct{ tp, fp, fn, tn int }

func (b binStats) precision() float64 { return ratio(b.tp, b.tp+b.fp) }
func (b binStats) recall() float64    { return ratio(b.tp, b.tp+b.fn) }

func ratio(a, b int) float64 {
	if b == 0 {
		return math.NaN()
	}
	return float64(a) / float64(b)
}

func confusion(flags, won []bool, idx []int) binStats {
	var b binStats
	for _, i := range idx {
		switch {
		case flags[i] && won[i]:
			b.tp++
		case flags[i]:
			b.fp++
		case won[i]:
			b.fn++
		default:
			b.tn++
		}
	}
	return b
}

func all(n int) []int {
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	return idx
}

func pct(v float64) string {
	if math.IsNaN(v) {
		return "–"
	}
	return fmt.Sprintf("%.1f%%", 100*v)
}

func f3(v float64) string {
	if math.IsNaN(v) {
		return "–"
	}
	return fmt.Sprintf("%.3f", v)
}

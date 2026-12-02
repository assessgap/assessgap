package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	"github.com/assessgap/assessgap/internal/comps"
)

// The "what the county has on file" backtest (docs/dev/2026-11-30-onfile.md):
// for each candidate please-verify flag, do appeals of flagged homes get a
// Board reduction more often than appeals of unflagged homes? The candidates
// are written here, apart from the engine, so many can be measured; the ones
// that ship are then coded in comps, and the "shipped" rows below run the
// engine's own DataFlags so the two can be checked against each other.

// onfileMinPeers is the fewest peers with a value on record that any
// candidate needs, as for the existing square-footage check.
const onfileMinPeers = 10

// mostShare: "unlike most peers" means at least this share of the peers have
// one value and the subject's differs.
const mostShare = 0.75

// onfileHome is one appeal's subject with its two peer groups: homes with the
// same rooms and bedrooms in its class group and neighborhood (as the
// square-footage check uses), and the report's similar homes.
type onfileHome struct {
	s      comps.Home
	layout []comps.Home
	cs     []comps.Comp
	st     comps.Stats
	year   int
	pool   []comps.Home
}

type candidate struct {
	name string
	fn   func(h onfileHome) bool
}

func layoutPeers(s comps.Home, pool []comps.Home) []comps.Home {
	if s.Rooms <= 0 {
		return nil
	}
	var out []comps.Home
	for _, h := range pool {
		if h.PIN != s.PIN && h.NumCards == 1 && h.BldgSF > 0 &&
			comps.ClassGroup(h.Class) == comps.ClassGroup(s.Class) && h.Rooms == s.Rooms && h.Beds == s.Beds {
			out = append(out, h)
		}
	}
	return out
}

func medianOf(xs []float64) float64 {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// numPeers collects f over homes where ok holds; the median is NaN with too
// few peers.
func numMedian[H any](hs []H, f func(H) (float64, bool)) float64 {
	var xs []float64
	for _, h := range hs {
		if v, ok := f(h); ok {
			xs = append(xs, v)
		}
	}
	if len(xs) < onfileMinPeers {
		return math.NaN()
	}
	return medianOf(xs)
}

// mode returns the most common value and its share, or "" with too few peers.
func mode[H any](hs []H, f func(H) string) (string, float64) {
	n := map[string]int{}
	total := 0
	for _, h := range hs {
		if v := f(h); v != "" {
			n[v]++
			total++
		}
	}
	if total < onfileMinPeers {
		return "", 0
	}
	best, bn := "", 0
	for v, c := range n {
		if c > bn || c == bn && v < best {
			best, bn = v, c
		}
	}
	return best, float64(bn) / float64(total)
}

func compHomes(cs []comps.Comp) []comps.Home {
	out := make([]comps.Home, len(cs))
	for i, c := range cs {
		out[i] = c.Home
	}
	return out
}

// Ranks for "more" or "less" basement and garage.
var bsmtRank = map[string]int{"Slab": 0, "Crawl": 0, "Partial": 1, "Full": 2}

func numDiff(h onfileHome, peers []comps.Home, f func(comps.Home) (float64, bool)) float64 {
	v, ok := f(h.s)
	if !ok {
		return math.NaN()
	}
	return v - numMedian(peers, f)
}

func ratio(h onfileHome, peers []comps.Home, f func(comps.Home) (float64, bool)) float64 {
	v, ok := f(h.s)
	if !ok {
		return math.NaN()
	}
	return v / numMedian(peers, f)
}

// unlike reports whether most peers share one value and the subject's differs,
// with the direction (+1 the subject has more, by rank, −1 less).
func unlike(h onfileHome, peers []comps.Home, f func(comps.Home) string, rank func(string) int) int {
	sv := f(h.s)
	m, share := mode(peers, f)
	if sv == "" || m == "" || share < mostShare || sv == m {
		return 0
	}
	if rank(sv) > rank(m) {
		return 1
	}
	if rank(sv) < rank(m) {
		return -1
	}
	return 2 // differs without an order
}

var (
	fSF    = func(h comps.Home) (float64, bool) { return h.BldgSF, h.BldgSF > 0 }
	fLand  = func(h comps.Home) (float64, bool) { return h.LandSF, h.LandSF > 0 }
	fFB    = func(h comps.Home) (float64, bool) { return float64(h.FullBaths), true }
	fHB    = func(h comps.Home) (float64, bool) { return float64(h.HalfBaths), true }
	fBaths = func(h comps.Home) (float64, bool) { return h.Baths(), true }
	fGar   = func(h comps.Home) (float64, bool) { g := h.GarageCars(); return g, g >= 0 }
	fFrpl  = func(h comps.Home) (float64, bool) { return float64(h.Fireplaces), h.Fireplaces >= 0 }
	fRooms = func(h comps.Home) (float64, bool) { return float64(h.Rooms), h.Rooms > 0 }
	fBeds  = func(h comps.Home) (float64, bool) { return float64(h.Beds), h.Beds > 0 }
	fYear  = func(h comps.Home) (float64, bool) { return float64(h.YearBuilt), h.YearBuilt > 0 }

	sBsmt = func(h comps.Home) string {
		if _, ok := bsmtRank[h.Basement]; ok {
			return h.Basement
		}
		return ""
	}
	sFin = func(h comps.Home) string {
		if h.Basement != "Full" && h.Basement != "Partial" {
			return ""
		}
		if h.BsmtFin == "Formal Rec Room" || h.BsmtFin == "Unfinished" {
			return h.BsmtFin
		}
		return ""
	}
	sAir    = func(h comps.Home) string { return h.CentralAir() }
	sGar    = func(h comps.Home) string { return h.GarageText() }
	rBsmt   = func(v string) int { return bsmtRank[v] }
	rFin    = func(v string) int { return map[string]int{"Unfinished": 0, "Formal Rec Room": 1}[v] }
	rAir    = func(v string) int { return map[string]int{"no": 0, "yes": 1}[v] }
	rGarage = func(v string) int {
		var n float64
		if _, err := fmt.Sscanf(v, "%g-car", &n); err != nil {
			return 0 // "none"
		}
		return int(2 * n)
	}
)

func shippedFlag(field string) func(onfileHome) bool {
	return func(h onfileHome) bool {
		for _, f := range comps.DataFlags(h.s, h.pool, h.cs, h.year) {
			if f.Field == field {
				return true
			}
		}
		return false
	}
}

var candidates = func() []candidate {
	ge := func(x, t float64) bool { return !math.IsNaN(x) && x >= t }
	le := func(x, t float64) bool { return !math.IsNaN(x) && x <= t }
	cs := func(h onfileHome) []comps.Home { return compHomes(h.cs) }
	return []candidate{
		// Today's checks, as the engine runs them.
		{"now: bldg_sf", shippedFlag("bldg_sf")},
		{"now: beds > rooms", shippedFlag("beds")},
		{"now: no full bath", shippedFlag("fbath")},
		{"now: year built", shippedFlag("yrblt")},
		{"now: land rate", shippedFlag("land")},
		// The checks that shipped, as the engine runs them: each must match
		// its candidate's row exactly.
		{"shipped: baths", shippedFlag("baths")},
		{"shipped: bsmt_fin", shippedFlag("bsmt_fin")},
		{"shipped: air", shippedFlag("air")},

		{"bldg_sf over 1.5× layout median", func(h onfileHome) bool { return ge(ratio(h, h.layout, fSF), 1.5) }},
		{"bldg_sf under 1/1.5 of layout median", func(h onfileHome) bool { return le(ratio(h, h.layout, fSF), 1/1.5) }},
		{"bldg_sf over 1.25× layout median", func(h onfileHome) bool { return ge(ratio(h, h.layout, fSF), 1.25) }},

		{"full baths ≥1 above layout median", func(h onfileHome) bool { return ge(numDiff(h, h.layout, fFB), 1) }},
		{"full baths ≥2 above layout median", func(h onfileHome) bool { return ge(numDiff(h, h.layout, fFB), 2) }},
		{"full baths ≥1 below layout median", func(h onfileHome) bool { return le(numDiff(h, h.layout, fFB), -1) }},
		{"half baths ≥1 above layout median", func(h onfileHome) bool { return ge(numDiff(h, h.layout, fHB), 1) }},
		{"half baths ≥1 below layout median", func(h onfileHome) bool { return le(numDiff(h, h.layout, fHB), -1) }},
		{"baths (full+½) ≥1 above layout median", func(h onfileHome) bool { return ge(numDiff(h, h.layout, fBaths), 1) }},
		{"baths (full+½) ≥1.5 above layout median", func(h onfileHome) bool { return ge(numDiff(h, h.layout, fBaths), 1.5) }},
		{"baths (full+½) ≥1 below layout median", func(h onfileHome) bool { return le(numDiff(h, h.layout, fBaths), -1) }},
		{"full baths ≥1 above similar homes' median", func(h onfileHome) bool { return ge(numDiff(h, cs(h), fFB), 1) }},

		{"basement more than most similar homes'", func(h onfileHome) bool { return unlike(h, cs(h), sBsmt, rBsmt) == 1 }},
		{"basement less than most similar homes'", func(h onfileHome) bool { return unlike(h, cs(h), sBsmt, rBsmt) == -1 }},
		{"basement unlike most similar homes'", func(h onfileHome) bool { return unlike(h, cs(h), sBsmt, rBsmt) != 0 }},
		{"basement more than most layout peers'", func(h onfileHome) bool { return unlike(h, h.layout, sBsmt, rBsmt) == 1 }},
		{"finished where most similar unfinished", func(h onfileHome) bool { return unlike(h, cs(h), sFin, rFin) == 1 }},
		{"unfinished where most similar finished", func(h onfileHome) bool { return unlike(h, cs(h), sFin, rFin) == -1 }},

		{"garage ≥1 car above similar median", func(h onfileHome) bool { return ge(numDiff(h, cs(h), fGar), 1) }},
		{"garage ≥1 car below similar median", func(h onfileHome) bool { return le(numDiff(h, cs(h), fGar), -1) }},
		{"garage larger than most similar homes'", func(h onfileHome) bool { return unlike(h, cs(h), sGar, rGarage) == 1 }},
		{"garage smaller than most similar homes'", func(h onfileHome) bool { return unlike(h, cs(h), sGar, rGarage) == -1 }},

		{"land_sf over 1.5× similar median", func(h onfileHome) bool { return ge(ratio(h, cs(h), fLand), 1.5) }},
		{"land_sf over 2× similar median", func(h onfileHome) bool { return ge(ratio(h, cs(h), fLand), 2) }},
		{"land_sf under 1/1.5 of similar median", func(h onfileHome) bool { return le(ratio(h, cs(h), fLand), 1/1.5) }},
		{"land_sf under ½ of similar median", func(h onfileHome) bool { return le(ratio(h, cs(h), fLand), 0.5) }},

		{"central air where most similar have none", func(h onfileHome) bool { return unlike(h, cs(h), sAir, rAir) == 1 }},
		{"no central air where most similar have it", func(h onfileHome) bool { return unlike(h, cs(h), sAir, rAir) == -1 }},
		{"fireplaces ≥1 above similar median", func(h onfileHome) bool { return ge(numDiff(h, cs(h), fFrpl), 1) }},
		{"fireplaces ≥2 above similar median", func(h onfileHome) bool { return ge(numDiff(h, cs(h), fFrpl), 2) }},
		{"rooms ≥2 above similar median", func(h onfileHome) bool { return ge(numDiff(h, cs(h), fRooms), 2) }},
		{"rooms ≥2 below similar median", func(h onfileHome) bool { return le(numDiff(h, cs(h), fRooms), -2) }},
		{"beds ≥2 above similar median", func(h onfileHome) bool { return ge(numDiff(h, cs(h), fBeds), 2) }},
		{"beds ≥2 below similar median", func(h onfileHome) bool { return le(numDiff(h, cs(h), fBeds), -2) }},
		{"year built ≥20 before similar median", func(h onfileHome) bool { return le(numDiff(h, cs(h), fYear), -20) }},
	}
}()

// flagCell counts one filer type's appeals in one year set.
type flagCell struct {
	n, won   int    // all supported appeals
	fn, fwon int    // flagged
	sn, sw   [6]int // unflagged by report group (5 = under 3 similar homes)
	sfn, sfw [6]int // flagged by report group
}

// runOnfile scores every candidate on the tuning years, or with holdout set,
// on the held-out year (2025) only. The tables go to stdout and, if outPath
// is set, to that file.
func runOnfile(cache string, holdout bool, outPath string) error {
	var w io.Writer = os.Stdout
	if outPath != "" {
		f, err := os.Create(outPath)
		if err != nil {
			return err
		}
		defer f.Close()
		w = io.MultiWriter(os.Stdout, f)
	}
	var d *Dataset
	var err error
	if holdout {
		d, err = load(filepath.Join(cache, "holdout.gob"))
	} else {
		d, err = loadTuning(cache)
	}
	if err != nil {
		return err
	}
	p := comps.DefaultParams()
	// cells[candidate][pro se 0/1]
	cells := make([][2]flagCell, len(candidates))
	var mu sync.Mutex
	idx := make(chan int, 1024)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := make([][2]flagCell, len(candidates))
			for i := range idx {
				a := d.Appeals[i]
				pool, subj := d.pool(a, recordsLatest) // as in the 2026-11-30 run
				if subj < 0 {
					continue
				}
				s := pool[subj]
				cs, _ := p.SelectComps(s, pool)
				h := onfileHome{s: s, layout: layoutPeers(s, pool), cs: cs, st: comps.ComputeStats(s, cs), year: a.Year, pool: pool}
				g := 5
				if len(cs) >= 3 {
					g = comps.Group(h.st)
				}
				pro := 0
				if a.Pro {
					pro = 1
				}
				for ci, c := range candidates {
					cell := &local[ci][pro]
					cell.n++
					won := b2i(a.Won)
					cell.won += won
					if c.fn(h) {
						cell.fn++
						cell.fwon += won
						cell.sfn[g]++
						cell.sfw[g] += won
					} else {
						cell.sn[g]++
						cell.sw[g] += won
					}
				}
			}
			mu.Lock()
			for ci := range local {
				for k := range 2 {
					c, l := &cells[ci][k], local[ci][k]
					c.n, c.won, c.fn, c.fwon = c.n+l.n, c.won+l.won, c.fn+l.fn, c.fwon+l.fwon
					for g := range 6 {
						c.sn[g] += l.sn[g]
						c.sw[g] += l.sw[g]
						c.sfn[g] += l.sfn[g]
						c.sfw[g] += l.sfw[g]
					}
				}
			}
			mu.Unlock()
		}()
	}
	for i := range d.Appeals {
		idx <- i
	}
	close(idx)
	wg.Wait()

	fmt.Fprintf(w, "years %v\n", d.Years)
	for _, k := range []int{1, 0} {
		who := map[int]string{1: "self-filed", 0: "all filers"}[k]
		fmt.Fprintf(w, "\n%s\n", who)
		fmt.Fprintln(w, "| Candidate | Flagged | Base rate | Flagged rate | Unflagged rate | Lift | Diff (95% CI) | Diff within report group |")
		fmt.Fprintln(w, "|---|--:|--:|--:|--:|--:|--:|--:|")
		for ci, c := range candidates {
			cell := cells[ci][1]
			if k == 0 {
				cell = flagCell{}
				for _, x := range cells[ci] {
					cell.n, cell.won, cell.fn, cell.fwon = cell.n+x.n, cell.won+x.won, cell.fn+x.fn, cell.fwon+x.fwon
					for g := range 6 {
						cell.sn[g] += x.sn[g]
						cell.sw[g] += x.sw[g]
						cell.sfn[g] += x.sfn[g]
						cell.sfw[g] += x.sfw[g]
					}
				}
			}
			fmt.Fprintln(w, cellRow(c.name, cell))
		}
	}
	return nil
}

// cellRow formats one candidate: rates, lift (flagged ÷ unflagged), the
// difference with a normal-approximation 95% interval, and the
// Mantel-Haenszel difference within the report's groups (does the flag add
// anything the comparison doesn't already say?).
func cellRow(name string, c flagCell) string {
	un, uw := c.n-c.fn, c.won-c.fwon
	base := rate(c.won, c.n)
	if c.fn == 0 || un == 0 {
		return fmt.Sprintf("| %s | 0 | %.1f%% | – | – | – | – | – |", name, 100*base)
	}
	pf, pu := rate(c.fwon, c.fn), rate(uw, un)
	diff := pf - pu
	se := math.Sqrt(pf*(1-pf)/float64(c.fn) + pu*(1-pu)/float64(un))
	var num, den float64
	for g := range 6 {
		n1, n0 := float64(c.sfn[g]), float64(c.sn[g])
		if n1 == 0 || n0 == 0 {
			continue
		}
		wt := n1 * n0 / (n1 + n0)
		num += wt * (float64(c.sfw[g])/n1 - float64(c.sw[g])/n0)
		den += wt
	}
	within := "–"
	if den > 0 {
		within = fmt.Sprintf("%+.1f pts", 100*num/den)
	}
	return fmt.Sprintf("| %s | %d (%.1f%%) | %.1f%% | %.1f%% | %.1f%% | %.2f | %+.1f pts (%+.1f to %+.1f) | %s |",
		name, c.fn, 100*rate(c.fn, c.n), 100*base, 100*pf, 100*pu, pf/pu,
		100*diff, 100*(diff-1.96*se), 100*(diff+1.96*se), within)
}

func rate(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

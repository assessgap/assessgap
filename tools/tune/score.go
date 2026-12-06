package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"runtime"
	"slices"
	"sort"
	"sync"

	"github.com/assessgap/assessgap/internal/comps"
)

// Trial is one candidate rule: overrides on a base rule plus the statistic
// that turns a comp set into a score.
type Trial struct {
	Name string `json:"name"`
	// Base: "" is rule25c (every trial logged before 2026-12-02); "1126" is
	// rule1126, the rule shipped on 2026-11-26.
	Base string `json:"base,omitempty"`
	// Records: the characteristic records scored, 2025 or 2026 (the latest).
	// 0 takes the command's -records.
	Records int `json:"records,omitempty"`
	// Stat: "median" (the report's gap from the median, the default),
	// "mean", "trim20" (mean without the top and bottom 20%), "wmedian"
	// (similarity-weighted median, weight 1/(1+distance)), "pctile" (the
	// subject's percentile rank among its comps) or "pctile_gap" (the
	// percentile, the gap breaking ties: comps.RankScore, the shipped score).
	// "range3"–"range6": the subject's rate relative to the highest of its k
	// most similar comps (the range test Property Tax Appeal Board decisions
	// apply); "tukey_pctile_gap": pctile_gap after dropping comps outside
	// 1.5 interquartile ranges of the quartiles (docs/dev/2026-12-06-ptab-backtest.md).
	Stat    string          `json:"stat,omitempty"`
	SFTols  []float64       `json:"sf_tols,omitempty"`  // per search step, overrides Steps[i].SFTolerance
	AgeTols []int           `json:"age_tols,omitempty"` // per search step, overrides Steps[i].AgeTol
	Params  json.RawMessage `json:"params,omitempty"`   // comps.Params fields to override
	// Reassess: further comps.Params overrides used only for homes whose
	// triad was reassessed that year (a separate rule for reassessment years).
	Reassess json.RawMessage `json:"reassess,omitempty"`
	// Sold: how recently sold similar homes enter the comparison (sales.go).
	// "" not at all; "only": the comps are the similar homes that sold, if 3
	// or more did; "firstK" (5, 10, 15): up to K of those first, then the nearest
	// others; "weight2": the usual comps, a sold one counting twice in the rank.
	Sold string `json:"sold,omitempty"`
	// Groups names a grouping (groupings): the score is the home's group,
	// then the rank within it, so the report can state the group's rate.
	Groups string `json:"groups,omitempty"`
}

// rule25c is the rule the 2026-11-26 trials were measured against: the
// engine's defaults from 2026-11-25c until that run changed them. Trials
// with no base override it, so the logged configs and that holdout keep
// their meaning.
// It is a literal, so a later Params field defaults to zero here rather than
// to whatever the engine's default becomes.
var rule25c = comps.Params{
	Steps: []comps.Search{
		{Level: 0, SameClass: true, SFTolerance: 0.25, AgeTol: 15},
		{Level: 1, SameClass: false, SFTolerance: 0.25, AgeTol: 15},
		{Level: 2, SameClass: false, SFTolerance: 0.35, AgeTol: 25},
		{Level: 3, SameClass: false, SFTolerance: 0.50, AgeTol: 40},
	},
	MinComps: 8, MaxComps: 20,
	WSF: 4, WAge: 1, AgeScale: 15, WBath: 0.5, WLand: 0.5,
	WTypeResd: 0.5, WExtWall: 0.5, WBasement: 0.5, WClass: 0.25,
	WMiles: 1, CapMiles: 1,
}

// rule1126 is the rule shipped on 2026-11-26 (comps.DefaultParams() when
// this run started; a test checks they agree): 4 per mile, size 1, no
// basement term, 30 comps. With stat pctile_gap it is the honest baseline of
// the 2026-12-02 run. A literal for the same reason as rule25c.
var rule1126 = comps.Params{
	Steps: []comps.Search{
		{Level: 0, SameClass: true, SFTolerance: 0.25, AgeTol: 15},
		{Level: 1, SameClass: false, SFTolerance: 0.25, AgeTol: 15},
		{Level: 2, SameClass: false, SFTolerance: 0.35, AgeTol: 25},
		{Level: 3, SameClass: false, SFTolerance: 0.50, AgeTol: 40},
	},
	MinComps: 8, MaxComps: 30,
	WSF: 1, WAge: 1, AgeScale: 15, WBath: 0.5, WLand: 0.5,
	WTypeResd: 0.5, WExtWall: 0.5, WBasement: 0, WClass: 0.25,
	WMiles: 4, CapMiles: 1,
}

// shippedTrial is the shipped rule and score on the given records.
func shippedTrial(name string, records int) Trial {
	return Trial{Name: name, Base: "1126", Records: records, Stat: "pctile_gap"}
}

// popTrial defines the fixed population of every measure: the appeals
// rule25c supports with 3+ comps on the latest records, as in 2026-11-26.
var popTrial = Trial{Name: "population", Records: recordsLatest}

var soldModes = map[string]bool{"": true, "only": true, "first5": true, "first10": true, "first15": true, "weight2": true}

// validate checks a trial before anything runs on it.
func (t Trial) validate() error {
	if !stats[t.stat()] {
		return fmt.Errorf("trial %s: unknown stat %q", t.Name, t.Stat)
	}
	if t.Base != "" && t.Base != "1126" {
		return fmt.Errorf("trial %s: unknown base %q", t.Name, t.Base)
	}
	if t.Records != 0 && t.Records != recordsLatest && t.Records != records2025 {
		return fmt.Errorf("trial %s: records must be %d or %d", t.Name, records2025, recordsLatest)
	}
	if !soldModes[t.Sold] {
		return fmt.Errorf("trial %s: unknown sold mode %q", t.Name, t.Sold)
	}
	if t.Groups != "" {
		if _, ok := groupings[t.Groups]; !ok {
			return fmt.Errorf("trial %s: unknown grouping %q", t.Name, t.Groups)
		}
		if t.stat() != "pctile_gap" {
			return fmt.Errorf("trial %s: a grouping ranks within groups by pctile_gap", t.Name)
		}
	}
	if _, err := t.params(); err != nil {
		return err
	}
	_, err := t.reassessParams()
	return err
}

func (t Trial) baseParams() comps.Params {
	p := rule25c
	if t.Base == "1126" {
		p = rule1126
	}
	p.Steps = append([]comps.Search(nil), p.Steps...) // never write through to the base rule
	return p
}

func (t Trial) params() (comps.Params, error) {
	p := t.baseParams()
	if len(t.Params) > 0 {
		if err := strictParams(t.Params, &p); err != nil {
			return p, fmt.Errorf("%s: params: %w", t.Name, err)
		}
	}
	if t.SFTols != nil && len(t.SFTols) != len(p.Steps) || t.AgeTols != nil && len(t.AgeTols) != len(p.Steps) {
		return p, fmt.Errorf("%s: need one tolerance per search step (%d)", t.Name, len(p.Steps))
	}
	for i := range p.Steps {
		if t.SFTols != nil {
			p.Steps[i].SFTolerance = t.SFTols[i]
		}
		if t.AgeTols != nil {
			p.Steps[i].AgeTol = t.AgeTols[i]
		}
	}
	return p, nil
}

// reassessParams is the rule for a reassessed triad's homes: the trial's
// rule with Reassess on top (the trial's rule when Reassess is empty).
func (t Trial) reassessParams() (comps.Params, error) {
	p, err := t.params()
	if err != nil || len(t.Reassess) == 0 {
		return p, err
	}
	p.Steps = append([]comps.Search(nil), p.Steps...)
	if err := strictParams(t.Reassess, &p); err != nil {
		return p, fmt.Errorf("%s: reassess: %w", t.Name, err)
	}
	return p, nil
}

// strictParams decodes overrides onto p and rejects unknown field names, so
// a misspelled weight can't silently leave the base rule in place.
func strictParams(raw json.RawMessage, p *comps.Params) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(p)
}

func (t Trial) stat() string {
	if t.Stat == "" {
		return "median"
	}
	return t.Stat
}

func (t Trial) isGap() bool {
	return t.stat() != "pctile" && t.stat() != "pctile_gap" && t.stat() != "tukey_pctile_gap"
}

// Scored is one appeal's result under a trial.
type Scored struct {
	OK    bool    // supported subject
	N     int     // comps found
	Score float64 // the trial's statistic
	Gap   float64 // the report's gap from the median, for tiers and the logistic models
	Pct   float64 // the subject's percentile among its comps
	Group int     // comps.Group: the report's five groups, 0 the highest
	Flags int     // data checks a report would show (bit 0 bldg_sf, 1 beds, 2 fbath, 3 yrblt, 4 land)
	Level int     // search step used

	// Sales (set when sales are asked for; NaN when not available).
	OwnLevel    float64 // log of the subject's own level (time-adjusted)
	OwnLevelRaw float64 // the same, not time-adjusted
	SoldLevel   float64 // log of the median level of the similar homes that sold (3+)
	NSold       int     // similar homes that sold
}

var flagBits = map[string]int{"bldg_sf": 1, "beds": 2, "fbath": 4, "yrblt": 8, "land": 16}

// scoreOpts are the extras a measure needs beyond the score.
type scoreOpts struct {
	flags bool // data checks
	sales bool // the sales fields
}

// score runs a trial on every appeal, in parallel across the CPU cores.
// A trial without Records must have been resolved by the caller.
func score(d *Dataset, t Trial, opt scoreOpts) ([]Scored, error) {
	if err := t.validate(); err != nil {
		return nil, err
	}
	if t.Records == 0 {
		return nil, fmt.Errorf("trial %s: records not set", t.Name)
	}
	p, err := t.params()
	if err != nil {
		return nil, err
	}
	pr, err := t.reassessParams()
	if err != nil {
		return nil, err
	}
	var levels map[int]map[string]homeSale
	if opt.sales || t.Sold != "" || t.Groups != "" {
		levels = d.saleLevels()
	}
	if t.Groups != "" {
		opt.flags = true // a grouping may split by a data check
	}
	out := make([]Scored, len(d.Appeals))
	idx := make(chan int, 1024)
	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range idx {
				a := d.Appeals[i]
				pp := p
				if len(t.Reassess) > 0 && reassessed(a.Triad, a.Year) {
					pp = pr
				}
				out[i] = scoreOne(d, a, pp, t, opt, levels[a.Year])
			}
		}()
	}
	for i := range d.Appeals {
		idx <- i
	}
	close(idx)
	wg.Wait()
	return out, nil
}

func scoreOne(d *Dataset, a Appeal, p comps.Params, t Trial, opt scoreOpts, levels map[string]homeSale) Scored {
	r := Scored{OwnLevel: math.NaN(), OwnLevelRaw: math.NaN(), SoldLevel: math.NaN(), Group: 2, Pct: 50}
	pool, subj := d.pool(a, t.Records)
	if subj < 0 {
		r.Score = neutral(t, a, r)
		return r
	}
	s := pool[subj]
	cs, search := p.SelectComps(s, pool)
	r.OK, r.Level = true, search.Level

	if levels != nil {
		if h, ok := levels[s.PIN]; ok {
			r.OwnLevel, r.OwnLevelRaw = math.Log(h.Level), math.Log(h.LevelRaw)
		}
		sold := soldComps(s, pool, p, levels)
		r.NSold = len(sold)
		if len(sold) >= 3 {
			ls := make([]float64, len(sold))
			for i, c := range sold {
				ls[i] = levels[c.PIN].Level
			}
			r.SoldLevel = math.Log(medianOf(ls))
		}
		switch t.Sold {
		case "only":
			if len(sold) >= 3 {
				cs = sold
			}
		case "first5", "first10", "first15":
			cs = soldFirst(sold, cs, map[string]int{"first5": 5, "first10": 10, "first15": 15}[t.Sold], p.MaxComps)
		}
	}

	st := comps.ComputeStats(s, cs)
	r.N, r.Gap, r.Pct, r.Group = len(cs), st.PctAboveMedian, st.SubjectPercentile, comps.Group(st)
	if opt.flags {
		for _, f := range comps.DataFlags(s, pool, cs, a.Year) {
			r.Flags |= flagBits[f.Field]
		}
	}
	if len(cs) < 3 {
		r.Group, r.Pct = 2, 50
		r.Score = neutral(t, a, r)
		return r
	}
	vals := make([]float64, len(cs))
	for i, c := range cs {
		vals[i] = c.BldgAVPerSF
	}
	switch t.stat() {
	case "median":
		r.Score = st.PctAboveMedian
	case "pctile":
		r.Score = st.SubjectPercentile
	case "pctile_gap":
		r.Score = comps.RankScore(st)
		if t.Sold == "weight2" {
			r.Score = weightedRank(s, cs, levels, st.PctAboveMedian)
		}
	case "range3", "range4", "range5", "range6":
		k := int(t.stat()[5] - '0')
		r.Score = rel(s.BldgAVPerSF, slices.Max(vals[:min(k, len(vals))]))
	case "tukey_pctile_gap":
		r.Score = comps.RankScore(comps.ComputeStats(s, TukeyTrim(cs)))
	case "mean":
		r.Score = rel(s.BldgAVPerSF, mean(vals))
	case "trim20":
		sort.Float64s(vals)
		k := len(vals) / 5
		r.Score = rel(s.BldgAVPerSF, mean(vals[k:len(vals)-k]))
	default: // "wmedian"; score validated the name before any run
		w := make([]float64, len(cs))
		for i, c := range cs {
			w[i] = 1 / (1 + c.Distance)
		}
		r.Score = rel(s.BldgAVPerSF, weightedMedian(vals, w))
	}
	if t.Groups != "" {
		r.Score = groupScore(t, a, r, r.Score)
	}
	return r
}

// neutral is the score of an appeal the trial can't compare with 3+ comps:
// the middle of its scale, so it can't gain by dropping hard cases. A
// grouping still places it by the facts that don't need comps.
func neutral(t Trial, a Appeal, r Scored) float64 {
	if t.Groups != "" {
		return groupScore(t, a, r, 50)
	}
	if t.isGap() {
		return 0
	}
	return 50
}

func groupScore(t Trial, a Appeal, r Scored, rank float64) float64 {
	return 1000*float64(groupings[t.Groups].of(a, r)) + rank
}

// soldComps are the similar homes that sold in the window, chosen by the
// same rule from the pool's sold homes only.
func soldComps(s comps.Home, pool []comps.Home, p comps.Params, levels map[string]homeSale) []comps.Comp {
	var sp []comps.Home
	for _, h := range pool {
		if _, ok := levels[h.PIN]; ok && h.PIN != s.PIN {
			sp = append(sp, h)
		}
	}
	if len(sp) == 0 {
		return nil
	}
	cs, _ := p.SelectComps(s, sp)
	return cs
}

// soldFirst takes up to k sold similar homes, then the nearest of the usual
// comps not already taken, up to max.
func soldFirst(sold, cs []comps.Comp, k, maxN int) []comps.Comp {
	out := make([]comps.Comp, 0, maxN)
	seen := map[string]bool{}
	for _, c := range sold {
		if len(out) == k {
			break
		}
		out = append(out, c)
		seen[c.PIN] = true
	}
	for _, c := range cs {
		if len(out) == maxN {
			break
		}
		if !seen[c.PIN] {
			out = append(out, c)
		}
	}
	return out
}

// weightedRank is RankScore with each comp that sold in the window counted twice.
func weightedRank(s comps.Home, cs []comps.Comp, levels map[string]homeSale, gap float64) float64 {
	var below, equal, total float64
	for _, c := range cs {
		w := 1.0
		if _, ok := levels[c.PIN]; ok {
			w = 2
		}
		total += w
		switch {
		case c.BldgAVPerSF < s.BldgAVPerSF:
			below += w
		case c.BldgAVPerSF == s.BldgAVPerSF:
			equal += w
		}
	}
	pct := math.Round(1000*(below+0.5*equal)/total) / 10
	return pct + 0.0005*math.Max(-1, math.Min(1, gap))
}

var stats = map[string]bool{"median": true, "mean": true, "trim20": true, "wmedian": true, "pctile": true, "pctile_gap": true,
	"range3": true, "range4": true, "range5": true, "range6": true, "tukey_pctile_gap": true}

// rel is the subject's rate relative to a center, rounded like the report's gap.
func rel(subject, center float64) float64 {
	if center <= 0 {
		return 0
	}
	return math.Round((subject/center-1)*1e4) / 1e4
}

func mean(xs []float64) float64 {
	t := 0.0
	for _, x := range xs {
		t += x
	}
	return t / float64(len(xs))
}

// weightedMedian is the smallest value whose cumulative weight reaches half.
func weightedMedian(vals, w []float64) float64 {
	ix := make([]int, len(vals))
	total := 0.0
	for i := range ix {
		ix[i] = i
		total += w[i]
	}
	sort.Slice(ix, func(a, b int) bool { return vals[ix[a]] < vals[ix[b]] })
	cum := 0.0
	for _, i := range ix {
		cum += w[i]
		if cum >= total/2 {
			return vals[i]
		}
	}
	return vals[ix[len(ix)-1]]
}

// TukeyTrim drops comps whose rate is more than 1.5 interquartile ranges
// outside the quartiles, keeping the rest in order. With fewer than 4 comps
// it keeps them all.
func TukeyTrim(cs []comps.Comp) []comps.Comp {
	if len(cs) < 4 {
		return cs
	}
	vals := make([]float64, len(cs))
	for i, c := range cs {
		vals[i] = c.BldgAVPerSF
	}
	sort.Float64s(vals)
	q1, q3 := quantile(vals, 0.25), quantile(vals, 0.75)
	lo, hi := q1-1.5*(q3-q1), q3+1.5*(q3-q1)
	out := make([]comps.Comp, 0, len(cs))
	for _, c := range cs {
		if c.BldgAVPerSF >= lo && c.BldgAVPerSF <= hi {
			out = append(out, c)
		}
	}
	return out
}

// quantile of sorted xs by linear interpolation.
func quantile(xs []float64, q float64) float64 {
	pos := q * float64(len(xs)-1)
	i := int(pos)
	if i+1 >= len(xs) {
		return xs[len(xs)-1]
	}
	return xs[i] + (pos-float64(i))*(xs[i+1]-xs[i])
}

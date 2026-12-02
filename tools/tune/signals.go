package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Context signals: facts on record before the Board decides, outside the
// comparison itself. Each is measured by how much it adds to a small logistic
// model of the gap alone, cross-validated by township and across years.

// gapFeatures is a piecewise-linear spline of the current gap (knots at −5%,
// 0, +5%, +20%), so the base model can follow the plateau above +5%.
func gapFeatures(g float64) []float64 {
	g = math.Max(-0.5, math.Min(1, g))
	return []float64{g, math.Max(0, g+0.05), math.Max(0, g), math.Max(0, g-0.05), math.Max(0, g-0.2)}
}

// reassessed reports whether a triad was reassessed in a tax year. From the
// data (mailed vs prior final values): South 2023, City 2024, North 2025,
// every three years; the Assessor publishes the schedule in advance.
func reassessed(triad string, year int) bool {
	base := map[string]int{"1": 2024, "2": 2025, "3": 2023}[triad]
	return base != 0 && (year-base)%3 == 0
}

func priorChange(a Appeal) (float64, bool) {
	if a.PriorFinal <= 0 || a.Certified <= 0 {
		return 0, false
	}
	return math.Max(-0.5, math.Min(1.5, a.Certified/a.PriorFinal-1)), true
}

func assessorCut(a Appeal) float64 {
	if a.Mailed <= 0 || a.Certified <= 0 {
		return 0
	}
	return math.Max(-0.5, math.Min(0.5, 1-a.Certified/a.Mailed))
}

// nbhdPrior is the global pro se win rate the neighborhood rates shrink to.
type nbhdPrior struct{ rate float64 }

const shrinkK = 20

func (np nbhdPrior) logit(a Appeal) float64 {
	r := (float64(a.NbhdWins) + shrinkK*np.rate) / (float64(a.NbhdN) + shrinkK)
	r = math.Max(0.01, math.Min(0.99, r))
	return math.Log(r / (1 - r))
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// signal adds features for one appeal.
type signal struct {
	name string
	feat func(a Appeal, s Scored, np nbhdPrior) []float64
}

var signals = []signal{
	{"prior_change", func(a Appeal, _ Scored, _ nbhdPrior) []float64 {
		dp, ok := priorChange(a)
		return []float64{dp, math.Max(0, dp-0.1), math.Max(0, dp-0.2), b2f(!ok)}
	}},
	{"assessor_cut", func(a Appeal, _ Scored, _ nbhdPrior) []float64 {
		c := assessorCut(a)
		return []float64{c, b2f(c > 0.001)}
	}},
	{"prior_appeals", func(a Appeal, _ Scored, _ nbhdPrior) []float64 {
		return []float64{b2f(a.PriorWins > 0), b2f(a.PriorAppeals > 0 && a.PriorWins == 0)}
	}},
	{"nbhd_rate", func(a Appeal, _ Scored, np nbhdPrior) []float64 { return []float64{np.logit(a)} }},
	{"reassessment", func(a Appeal, _ Scored, _ nbhdPrior) []float64 { return []float64{b2f(reassessed(a.Triad, a.Year))} }},
	{"data_flags", func(_ Appeal, s Scored, _ nbhdPrior) []float64 {
		return []float64{b2f(s.Flags&^16 != 0), b2f(s.Flags&16 != 0)}
	}},
	{"search_widened", func(_ Appeal, s Scored, _ nbhdPrior) []float64 {
		return []float64{b2f(s.Level >= 1), b2f(s.Level >= 2), b2f(s.N < 8)}
	}},
}

// Signals added on 2026-12-02. They are not part of "all", so the
// 2026-11-26 model keeps its meaning; "sales" names the three sales signals.
var signals1202 = []signal{
	// The subject's own assessment level from its latest sale in the window
	// (log, time-adjusted), with an indicator for having one.
	{"sale_own", func(_ Appeal, s Scored, _ nbhdPrior) []float64 {
		return levelFeatures(s.OwnLevel)
	}},
	// The same, price as sold.
	{"sale_own_raw", func(_ Appeal, s Scored, _ nbhdPrior) []float64 {
		return levelFeatures(s.OwnLevelRaw)
	}},
	// The subject's level relative to the median level of similar homes that sold.
	{"sale_rel", func(_ Appeal, s Scored, _ nbhdPrior) []float64 {
		return levelFeatures(s.OwnLevel - s.SoldLevel)
	}},
	// The median level of similar homes that sold: how assessments sit
	// against sale prices near the home, with or without its own sale.
	{"sold_level", func(_ Appeal, s Scored, _ nbhdPrior) []float64 {
		return levelFeatures(s.SoldLevel)
	}},
	{"district", func(a Appeal, _ Scored, _ nbhdPrior) []float64 {
		return []float64{b2f(a.District == "1"), b2f(a.District == "2")}
	}},
}

var salesSignals = []string{"sale_own", "sale_rel", "sold_level"}

// levelFeatures encodes a log level that may be missing (NaN): whether it
// is there, and a clipped linear spline with a knot at 0 (a level of 1).
func levelFeatures(l float64) []float64 {
	if math.IsNaN(l) {
		return []float64{0, 0, 0}
	}
	l = math.Max(-1, math.Min(1, l))
	return []float64{1, l, math.Max(0, l)}
}

// rankFeatures is a spline of the shipped score, the percentile among the
// comps (knots at 25, 50, 75), with the gap spline beside it, as the shipped
// groups use both.
func rankFeatures(s Scored) []float64 {
	p := s.Pct / 100
	return append([]float64{p, math.Max(0, p-0.25), math.Max(0, p-0.5), math.Max(0, p-0.75)}, gapFeatures(s.Gap)...)
}

func signalByName(name string) (signal, bool) {
	for _, sg := range append(append([]signal(nil), signals...), signals1202...) {
		if sg.name == name {
			return sg, true
		}
	}
	return signal{}, false
}

// parseModel splits a model name: a base ("gap" or "rank") and the signals
// added to it, joined by "+". "all" adds the 2026-11-26 signals and "sales"
// the three sales signals; the bare name "all" is that run's "gap+all".
func parseModel(model string) (base string, sigs []signal, err error) {
	if model == "all" {
		model = "gap+all"
	}
	parts := strings.Split(model, "+")
	base = parts[0]
	if base != "gap" && base != "rank" {
		return "", nil, fmt.Errorf("model %q: base must be gap or rank", model)
	}
	seen := map[string]bool{}
	add := func(name string) error {
		sg, ok := signalByName(name)
		if !ok {
			return fmt.Errorf("model %q: unknown signal %q", model, name)
		}
		if !seen[name] {
			seen[name] = true
			sigs = append(sigs, sg)
		}
		return nil
	}
	for _, p := range parts[1:] {
		switch p {
		case "all":
			for _, sg := range signals {
				_ = add(sg.name)
			}
		case "sales":
			for _, n := range salesSignals {
				_ = add(n)
			}
		default:
			if err := add(p); err != nil {
				return "", nil, err
			}
		}
	}
	return base, sigs, nil
}

// modelFeatures builds a row for a model parseModel accepts.
func modelFeatures(model string, a Appeal, s Scored, np nbhdPrior) []float64 {
	base, sigs, _ := parseModel(model) // validated by the caller
	var x []float64
	if base == "rank" {
		x = rankFeatures(s)
	} else {
		x = gapFeatures(s.Gap)
	}
	for _, sg := range sigs {
		x = append(x, sg.feat(a, s, np)...)
	}
	return x
}

func isSignalModel(m string) bool {
	_, _, err := parseModel(m)
	return err == nil
}

func globalPrior(d *Dataset) nbhdPrior {
	type ky struct {
		nb string
		y  int
	}
	seen := map[ky]bool{}
	var n, w int
	for _, a := range d.Appeals {
		k := ky{a.Nbhd, a.Year}
		if !seen[k] {
			seen[k] = true
			n += a.NbhdN
			w += a.NbhdWins
		}
	}
	if n == 0 {
		return nbhdPrior{0.5}
	}
	return nbhdPrior{float64(w) / float64(n)}
}

// ------------------------------------------------------------ logistic model

type logit struct {
	mu, sd, beta []float64 // beta[0] is the intercept
}

// fitLogit fits by Newton's method on standardized features, with a small
// ridge penalty so collinear spline terms stay well defined.
func fitLogit(X [][]float64, y []bool) logit {
	p := len(X[0])
	m := logit{mu: make([]float64, p), sd: make([]float64, p), beta: make([]float64, p+1)}
	for j := 0; j < p; j++ {
		var s, ss float64
		for _, x := range X {
			s += x[j]
			ss += x[j] * x[j]
		}
		n := float64(len(X))
		m.mu[j] = s / n
		m.sd[j] = math.Sqrt(math.Max(ss/n-m.mu[j]*m.mu[j], 0))
		if m.sd[j] < 1e-9 {
			m.sd[j] = 1
		}
	}
	z := make([]float64, p+1)
	const lambda = 1.0
	for iter := 0; iter < 25; iter++ {
		H := make([][]float64, p+1)
		for i := range H {
			H[i] = make([]float64, p+1)
		}
		g := make([]float64, p+1)
		for i, x := range X {
			m.row(x, z)
			eta := dot(m.beta, z)
			pr := 1 / (1 + math.Exp(-eta))
			r := b2f(y[i]) - pr
			wt := pr * (1 - pr)
			for a := 0; a <= p; a++ {
				g[a] += r * z[a]
				for b := 0; b <= a; b++ {
					H[a][b] += wt * z[a] * z[b]
				}
			}
		}
		for a := 0; a <= p; a++ {
			for b := 0; b < a; b++ {
				H[b][a] = H[a][b]
			}
			if a > 0 {
				H[a][a] += lambda
				g[a] -= lambda * m.beta[a]
			}
		}
		step := solve(H, g)
		maxStep := 0.0
		for a := range step {
			m.beta[a] += step[a]
			maxStep = math.Max(maxStep, math.Abs(step[a]))
		}
		if maxStep < 1e-7 {
			break
		}
	}
	return m
}

func (m logit) row(x, z []float64) {
	z[0] = 1
	for j := range x {
		z[j+1] = (x[j] - m.mu[j]) / m.sd[j]
	}
}

func (m logit) predict(x []float64) float64 {
	z := make([]float64, len(x)+1)
	m.row(x, z)
	return 1 / (1 + math.Exp(-dot(m.beta, z)))
}

func dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// solve does Gaussian elimination with partial pivoting on a copy.
func solve(A [][]float64, b []float64) []float64 {
	n := len(b)
	M := make([][]float64, n)
	for i := range M {
		M[i] = append(append([]float64(nil), A[i]...), b[i])
	}
	for c := 0; c < n; c++ {
		piv := c
		for r := c + 1; r < n; r++ {
			if math.Abs(M[r][c]) > math.Abs(M[piv][c]) {
				piv = r
			}
		}
		M[c], M[piv] = M[piv], M[c]
		if math.Abs(M[c][c]) < 1e-12 {
			continue
		}
		for r := c + 1; r < n; r++ {
			f := M[r][c] / M[c][c]
			for k := c; k <= n; k++ {
				M[r][k] -= f * M[c][k]
			}
		}
	}
	x := make([]float64, n)
	for r := n - 1; r >= 0; r-- {
		if math.Abs(M[r][r]) < 1e-12 {
			continue
		}
		s := M[r][n]
		for k := r + 1; k < n; k++ {
			s -= M[r][k] * x[k]
		}
		x[r] = s / M[r][r]
	}
	return x
}

// ------------------------------------------------------------ signals command

// cvResult is a model's out-of-fold AUC (township folds) and its
// train-2023 → test-2024 AUC, on pro se appeals.
type cvResult struct {
	cv, yearSplit float64
	foldAUC       [nFolds]float64
}

func crossValidate(d *Dataset, base []Scored, pop []int, model string, np nbhdPrior) cvResult {
	fold := folds(d)
	var res cvResult
	X := make([][]float64, len(pop))
	for k, i := range pop {
		X[k] = modelFeatures(model, d.Appeals[i], base[i], np)
	}
	oof := make([]obs, len(pop))
	for f := 0; f < nFolds; f++ {
		var tx [][]float64
		var ty []bool
		for k, i := range pop {
			if fold[d.Appeals[i].Town] != f {
				tx = append(tx, X[k])
				ty = append(ty, d.Appeals[i].Won)
			}
		}
		m := fitLogit(tx, ty)
		var fo []obs
		for k, i := range pop {
			if fold[d.Appeals[i].Town] == f {
				oof[k] = obs{m.predict(X[k]), d.Appeals[i].Won, 1}
				fo = append(fo, oof[k])
			}
		}
		res.foldAUC[f] = auc(fo)
	}
	res.cv = auc(oof)
	var tx [][]float64
	var ty []bool
	for k, i := range pop {
		if d.Appeals[i].Year == 2023 {
			tx = append(tx, X[k])
			ty = append(ty, d.Appeals[i].Won)
		}
	}
	m := fitLogit(tx, ty)
	var te []obs
	for k, i := range pop {
		if d.Appeals[i].Year == 2024 {
			te = append(te, obs{m.predict(X[k]), d.Appeals[i].Won, 1})
		}
	}
	res.yearSplit = auc(te)
	return res
}

// proPopulation is the pro se part of a population.
func proPopulation(d *Dataset, pop []int) []int {
	var out []int
	for _, i := range pop {
		if d.Appeals[i].Pro {
			out = append(out, i)
		}
	}
	return out
}

// signalBase is the trial whose comps and statistics the signal models use:
// the shipped rule on the given records, with flags and sales.
func signalBase(d *Dataset, records int) (Trial, []Scored, error) {
	t := shippedTrial("shipped", records)
	sc, err := score(d, t, scoreOpts{flags: true, sales: true})
	return t, sc, err
}

// runSignals fits each model by township 5-fold CV and 2023→2024 on the
// fixed population's pro se appeals. The first model is the reference the
// others' Δ is against. Models default to the 2026-11-26 set on the shipped
// rule's rank.
func runSignals(cache, logPath string, records int, modelList string) error {
	models := []string{"rank"}
	for _, s := range signals {
		models = append(models, "rank+"+s.name)
	}
	models = append(models, "rank+all")
	if modelList != "" {
		models = strings.Split(modelList, ",")
	}
	for _, m := range models {
		if _, _, err := parseModel(m); err != nil {
			return err
		}
	}
	d, err := loadTuning(cache)
	if err != nil {
		return err
	}
	start := time.Now()
	fixed, err := fixedPopulation(d)
	if err != nil {
		return err
	}
	bt, base, err := signalBase(d, records)
	if err != nil {
		return err
	}
	pop := proPopulation(d, fixed)
	np := globalPrior(d)
	w := os.Stdout
	var raw []obs
	for _, i := range pop {
		raw = append(raw, obs{value(bt, base[i]), d.Appeals[i].Won, 1})
	}
	fmt.Fprintf(w, "pro se appeals, 2023–2024, fixed population: %d; shipped rule on %d records, rank AUC %.4f (scored in %s); neighborhood rates shrink to %.3f with k=%d\n\n",
		len(pop), records, auc(raw), time.Since(start).Round(time.Second), np.rate, shrinkK)

	var ref cvResult
	fmt.Fprintf(w, "| model | CV AUC (township folds) | Δ vs %s | folds up | 2023→2024 AUC | Δ vs %s |\n", models[0], models[0])
	fmt.Fprintln(w, "|---|--:|--:|--:|--:|--:|")
	for mi, model := range models {
		t0 := time.Now()
		r := crossValidate(d, base, pop, model, np)
		if mi == 0 {
			ref = r
		}
		up := 0
		for f := range r.foldAUC {
			if r.foldAUC[f] > ref.foldAUC[f] {
				up++
			}
		}
		fmt.Fprintf(w, "| %s | %.4f | %+.4f | %d/5 | %.4f | %+.4f |\n", model, r.cv, r.cv-ref.cv, up, r.yearSplit, r.yearSplit-ref.yearSplit)
		secs := time.Since(t0).Seconds()
		if err := appendLog(logPath, func(id int) []string {
			cfg := fmt.Sprintf(`{"model":%q,"reference":%q,"records":%d,"fit":"logistic, township 5-fold CV and 2023→2024"}`, model, models[0], records)
			row := []string{strconv.Itoa(id), "signal", model, cfg,
				strconv.Itoa(len(pop)), "-", f3(r.cv), "-", f3(r.yearSplit), f3(r.cv - ref.cv), "-", f3(r.yearSplit - ref.yearSplit),
				fmt.Sprintf("%d/5", up), "-", "-", "-", "-", "-", "-", "-", "-", "-"}
			return append(row, fmt.Sprintf("%.0f", secs), "-", "-", "-", "-", models[0])
		}); err != nil {
			return err
		}
	}
	fmt.Fprintln(w)
	if modelList == "" {
		describeSignals(w, d, base, pop)
	}
	return nil
}

// levelBand names a band of a log level (NaN: no usable sale).
func levelBand(l float64) string {
	switch {
	case math.IsNaN(l):
		return "z: none"
	case l < math.Log(0.8):
		return "a: under 0.8"
	case l < math.Log(0.95):
		return "b: 0.8–0.95"
	case l < math.Log(1.05):
		return "c: 0.95–1.05"
	case l < math.Log(1.2):
		return "d: 1.05–1.2"
	default:
		return "e: 1.2 or more"
	}
}

// describeSignals prints plain win rates, with shares, for each signal's
// groups, overall and within the report's five groups.
func describeSignals(w io.Writer, d *Dataset, base []Scored, pop []int) {
	groups := []struct {
		name string
		of   func(a Appeal, s Scored) string
	}{
		{"change from last year's final assessment", func(a Appeal, _ Scored) string {
			dp, ok := priorChange(a)
			switch {
			case !ok:
				return "no prior value"
			case dp < 0:
				return "fell"
			case dp < 0.10:
				return "rose 0–10%"
			case dp < 0.20:
				return "rose 10–20%"
			case dp < 0.40:
				return "rose 20–40%"
			default:
				return "rose 40%+"
			}
		}},
		{"Assessor-stage change this year", func(a Appeal, _ Scored) string {
			if assessorCut(a) > 0.001 {
				return "Assessor lowered it"
			}
			return "no Assessor reduction"
		}},
		{"Board appeals on this PIN in the 2 prior years", func(a Appeal, _ Scored) string {
			switch {
			case a.PriorWins > 0:
				return "got a reduction before"
			case a.PriorAppeals > 0:
				return "appealed, no reduction"
			default:
				return "no prior appeal"
			}
		}},
		{"reassessment year", func(a Appeal, _ Scored) string {
			if reassessed(a.Triad, a.Year) {
				return "reassessed this year"
			}
			return "not reassessed"
		}},
		{"data checks", func(_ Appeal, s Scored) string {
			switch {
			case s.Flags&16 != 0:
				return "land flag"
			case s.Flags != 0:
				return "other flag"
			default:
				return "no flag"
			}
		}},
		{"search widened", func(_ Appeal, s Scored) string { return "level " + strconv.Itoa(s.Level) }},
		{"Board of Review district", func(a Appeal, _ Scored) string { return "district " + a.District }},
		{"own sale: assessment level (AV ÷ 10% of the time-adjusted price)", func(_ Appeal, s Scored) string {
			return levelBand(s.OwnLevel)
		}},
		{"own sale, relative to similar homes that sold (subject level ÷ their median)", func(_ Appeal, s Scored) string {
			return levelBand(s.OwnLevel - s.SoldLevel)
		}},
		{"similar homes that sold: their median level", func(_ Appeal, s Scored) string {
			return levelBand(s.SoldLevel)
		}},
	}
	for _, g := range groups {
		type cell struct{ n, wins int }
		tot := map[string]*cell{}
		byTier := map[string]*[5]cell{}
		for _, i := range pop {
			a, s := d.Appeals[i], base[i]
			k := g.of(a, s)
			if tot[k] == nil {
				tot[k] = &cell{}
				byTier[k] = &[5]cell{}
			}
			t := s.Group
			tot[k].n++
			byTier[k][t].n++
			if a.Won {
				tot[k].wins++
				byTier[k][t].wins++
			}
		}
		keys := make([]string, 0, len(tot))
		for k := range tot {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(w, "**%s** (pro se, share of appeals / reduction rate; then in the report's five groups)\n\n", g.name)
		fmt.Fprintln(w, "| group | share | won | ≥+1%, ≥¾ lower | ≥+1%, <¾ | within ±1% | <−1%, ≥¼ | <−1%, <¼ |")
		fmt.Fprintln(w, "|---|--:|--:|--:|--:|--:|--:|--:|")
		for _, k := range keys {
			c := tot[k]
			fmt.Fprintf(w, "| %s | %.1f%% (%d) | %.1f%% |", k, 100*float64(c.n)/float64(len(pop)), c.n, 100*float64(c.wins)/float64(c.n))
			for t := 0; t < 5; t++ {
				tc := byTier[k][t]
				if tc.n == 0 {
					fmt.Fprint(w, " - |")
					continue
				}
				fmt.Fprintf(w, " %.1f%% (%d) |", 100*float64(tc.wins)/float64(tc.n), tc.n)
			}
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w)
	}
}

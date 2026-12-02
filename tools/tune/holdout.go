package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Finalist is one pre-registered candidate. Type "a" is a comparison rule
// and "b" a grouping (both a Trial); "measurement" is a logistic model
// (Model, a parseModel name) fitted on the tuning years, measured but never
// shipped and never chosen by the gate.
type Finalist struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Why   string `json:"why"`
	Trial *Trial `json:"trial,omitempty"`
	Model string `json:"model,omitempty"`
}

const bootReps = 2000

// The ship gate (docs/dev/tune-2026-12-02/plan.md), against the honest
// baseline: the shipped rule on 2025 records.
const (
	gateMinGain     = 0.005  // pro se AUC Δ at least this, and its 95% CI above 0
	gateKeepShare   = 0.5    // at least half the 2023–24 pro se gain
	gateAttFloor    = -0.005 // attorney Δ CI lower bound above this
	gateMinFoldsUp  = 4      // of the 5 township groups, Δ > 0
	maxFinalists    = 3
	holdoutLogName  = "holdout-log.tsv"
	holdoutTSVName  = "holdout-appeals.tsv"
	holdoutMDName   = "holdout.md"
	holdoutJSONName = "gate.json"
)

// readFinalists decodes the file strictly and checks every finalist, so a
// typo can't use up the one look at the holdout.
func readFinalists(path string) ([]Finalist, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fs []Finalist
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&fs); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%s: trailing data after the finalists", path)
	}
	if len(fs) == 0 || len(fs) > maxFinalists {
		return nil, fmt.Errorf("need 1–%d finalists, got %d", maxFinalists, len(fs))
	}
	names := map[string]bool{}
	for _, f := range fs {
		if f.Name == "" || names[f.Name] || strings.ContainsAny(f.Name, "\t\n") {
			return nil, fmt.Errorf("finalist %q: names must be unique, non-empty, one line", f.Name)
		}
		names[f.Name] = true
		switch f.Type {
		case "a", "b":
			if f.Trial == nil || f.Model != "" {
				return nil, fmt.Errorf("finalist %q: type %s needs a trial and no model", f.Name, f.Type)
			}
			if f.Trial.Records != records2025 {
				return nil, fmt.Errorf("finalist %q: trial must set records %d", f.Name, records2025)
			}
			if err := f.Trial.validate(); err != nil {
				return nil, err
			}
			if (f.Type == "b") != (f.Trial.Groups != "") {
				return nil, fmt.Errorf("finalist %q: type b is exactly the trials with a grouping", f.Name)
			}
		case "measurement":
			if f.Trial != nil || f.Model == "" {
				return nil, fmt.Errorf("finalist %q: a measurement finalist is a model", f.Name)
			}
			if _, _, err := parseModel(f.Model); err != nil {
				return nil, fmt.Errorf("finalist %q: %w", f.Name, err)
			}
		default:
			return nil, fmt.Errorf("finalist %q: type must be a, b or measurement", f.Name)
		}
	}
	return fs, nil
}

// loadHoldout opens the held-out cache and checks it holds year only.
func loadHoldout(dir string, year int) (*Dataset, error) {
	d, err := load(filepath.Join(dir, "holdout.gob"))
	if err != nil {
		return nil, err
	}
	if len(d.Years) != 1 || d.Years[0] != year || len(d.Appeals) == 0 {
		return nil, fmt.Errorf("holdout.gob holds %v (%d appeals); want %d", d.Years, len(d.Appeals), year)
	}
	for _, a := range d.Appeals {
		if a.Year != year {
			return nil, fmt.Errorf("holdout.gob holds an appeal for %d", a.Year)
		}
	}
	return d, nil
}

// method is one scored column of the holdout.
type method struct {
	name      string
	kind      string // "baseline", "a", "b", "measurement"
	trial     *Trial
	vals      []float64 // per appeal in pop
	groups    []int     // the report's five groups per appeal in pop (-1: none)
	cells     []int     // a grouping's groups per appeal in pop (nil: none)
	tuneGain  float64   // 2023–24 pooled pro se Δ vs the baseline (CV for a model)
	tuneCells rates     // a grouping's 2023–24 pro se table
	tune5     rates     // the five groups on 2023–24, pro se
}

// runHoldout scores the baselines and each finalist on the held-out year,
// once, applies the gate and the choice rule, and writes everything into
// outDir. With dry set the held-out cache must hold 2024 (prep -holdout-year
// 2024): the whole command runs without 2025 being opened.
func runHoldout(cache, finalistsPath, outDir string, dry bool) error {
	fs, err := readFinalists(finalistsPath)
	if err != nil {
		return err
	}
	year := holdoutYears[0]
	if dry {
		year = tuneYears[len(tuneYears)-1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	logPath := filepath.Join(outDir, holdoutLogName)
	if lb, err := os.ReadFile(logPath); err == nil {
		for _, line := range strings.Split(string(lb), "\n") {
			if c := strings.Split(line, "\t"); len(c) > 1 {
				for _, f := range fs {
					if c[1] == f.Name {
						return fmt.Errorf("finalist %q was already evaluated on the holdout (%s)", f.Name, logPath)
					}
				}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	tune, err := loadTuning(cache)
	if err != nil {
		return err
	}
	hold, err := loadHoldout(cache, year)
	if err != nil {
		return err
	}
	if !dry {
		lf, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		for _, f := range fs {
			fmt.Fprintf(lf, "%s\t%s\topened %d holdout\n", time.Now().UTC().Format(time.RFC3339), f.Name, year)
		}
		if err := lf.Close(); err != nil {
			return err
		}
	}

	pop, err := fixedPopulation(hold)
	if err != nil {
		return err
	}
	tunePop, err := fixedPopulation(tune)
	if err != nil {
		return err
	}
	baseT := shippedTrial("shipped rule, 2025 records (honest baseline)", records2025)
	latestT := shippedTrial("shipped rule, 2026 records (as in 2026-11-26)", recordsLatest)
	opts := scoreOpts{flags: true, sales: true}
	holdBase, err := score(hold, baseT, opts)
	if err != nil {
		return err
	}
	tuneBase, err := score(tune, baseT, opts)
	if err != nil {
		return err
	}

	newMethod := func(name, kind string, t *Trial, sc []Scored) method {
		m := method{name: name, kind: kind, trial: t, vals: make([]float64, len(pop)), groups: make([]int, len(pop))}
		for k, i := range pop {
			m.vals[k] = value(*t, sc[i])
			m.groups[k] = sc[i].Group
		}
		if t.Groups != "" {
			m.cells = make([]int, len(pop))
			for k, i := range pop {
				m.cells[k] = groupings[t.Groups].of(hold.Appeals[i], sc[i])
			}
		}
		return m
	}
	// tuneSide fills a trial's 2023–24 gain and tables.
	tuneSide := func(m *method, t Trial) error {
		ts, err := score(tune, t, scoreOpts{})
		if err != nil {
			return err
		}
		mt := measure(tune, tunePop, tuneBase, ts, baseT, t)
		m.tuneGain, m.tune5 = mt.dPro, mt.groups
		if t.Groups != "" {
			m.tuneCells = cellRates(tune, tunePop, ts, t)
		}
		return nil
	}

	methods := []method{newMethod(baseT.Name, "baseline", &baseT, holdBase)}
	if err := tuneSide(&methods[0], baseT); err != nil {
		return err
	}
	latestSc, err := score(hold, latestT, scoreOpts{})
	if err != nil {
		return err
	}
	ml := newMethod(latestT.Name, "baseline", &latestT, latestSc)
	if err := tuneSide(&ml, latestT); err != nil {
		return err
	}
	methods = append(methods, ml)
	for _, f := range fs {
		if f.Trial != nil {
			t := *f.Trial
			sc, err := score(hold, t, scoreOpts{})
			if err != nil {
				return err
			}
			m := newMethod(f.Name, f.Type, &t, sc)
			if err := tuneSide(&m, t); err != nil {
				return err
			}
			methods = append(methods, m)
			continue
		}
		// A model: fitted on every 2023–24 pro se appeal of the fixed
		// population, on the baseline's comps, and applied to the held-out
		// year unchanged.
		np := globalPrior(tune)
		tp := proPopulation(tune, tunePop)
		X := make([][]float64, len(tp))
		y := make([]bool, len(tp))
		for k, i := range tp {
			X[k] = modelFeatures(f.Model, tune.Appeals[i], tuneBase[i], np)
			y[k] = tune.Appeals[i].Won
		}
		lm := fitLogit(X, y)
		m := method{name: f.Name, kind: f.Type, vals: make([]float64, len(pop)), groups: make([]int, len(pop))}
		for k, i := range pop {
			m.vals[k] = lm.predict(modelFeatures(f.Model, hold.Appeals[i], holdBase[i], np))
			m.groups[k] = -1
		}
		// Its 2023–24 gain: cross-validated AUC against the shipped rank itself.
		cv := crossValidate(tune, tuneBase, tp, f.Model, np)
		var raw []obs
		for _, i := range tp {
			raw = append(raw, obs{value(baseT, tuneBase[i]), tune.Appeals[i].Won, 1})
		}
		m.tuneGain = cv.cv - auc(raw)
		methods = append(methods, m)
	}

	res := evaluate(hold, pop, methods)
	var out strings.Builder
	w := io.MultiWriter(&out, os.Stdout)
	report(w, hold, pop, holdBase, methods, res, year, dry)
	if err := os.WriteFile(filepath.Join(outDir, holdoutMDName), []byte(out.String()), 0o644); err != nil {
		return err
	}
	gj, _ := json.MarshalIndent(res.gate, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, holdoutJSONName), append(gj, '\n'), 0o644); err != nil {
		return err
	}
	return writeHoldoutTSV(filepath.Join(outDir, holdoutTSVName), hold, pop, holdBase, methods)
}

// cellRates is a grouping's pro se table over a population.
func cellRates(d *Dataset, pop []int, sc []Scored, t Trial) rates {
	r := make(rates, 0)
	for _, i := range pop {
		a := d.Appeals[i]
		if !a.Pro {
			continue
		}
		c := groupings[t.Groups].of(a, sc[i])
		for len(r) <= c {
			r = append(r, struct{ n, wins int }{})
		}
		r.add(c, a.Won)
	}
	return r
}

// filerAUC is one method's AUC for one filer type, with bootstrap draws.
type filerAUC struct {
	point float64
	boots []float64
}

type gateRow struct {
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	ProAUC     float64 `json:"pro_se_auc"`
	ProDelta   float64 `json:"pro_se_delta"`
	ProDeltaLo float64 `json:"pro_se_delta_ci_lo"`
	ProDeltaHi float64 `json:"pro_se_delta_ci_hi"`
	TuneGain   float64 `json:"tune_gain_2023_24"`
	Kept       float64 `json:"share_of_tune_gain_kept"`
	AttDelta   float64 `json:"attorney_delta"`
	AttDeltaLo float64 `json:"attorney_delta_ci_lo"`
	FoldsUp    int     `json:"township_groups_up"`
	PassGain   bool    `json:"pass_gain"`
	PassKeep   bool    `json:"pass_keep_half"`
	PassAtt    bool    `json:"pass_attorney"`
	PassFolds  bool    `json:"pass_township_groups"`
	Pass       bool    `json:"pass"`
	Eligible   bool    `json:"eligible_to_ship"`
	Chosen     bool    `json:"chosen"`
}

type gateResult struct {
	Year     int       `json:"year"`
	Dry      bool      `json:"dry"`
	Baseline string    `json:"baseline"`
	Rows     []gateRow `json:"finalists"`
	Chosen   string    `json:"chosen"` // "" if none passes
}

type evalResult struct {
	auc   map[string][]filerAUC // filer -> per method
	subs  map[string][]int      // filer -> positions in pop
	folds [][nFolds]float64     // per method: pro se AUC Δ vs baseline by township group
	gate  gateResult
}

var filers = []string{"pro se", "attorney", "all"}

func evaluate(hold *Dataset, pop []int, methods []method) evalResult {
	// Cluster bootstrap by neighborhood: appeals in one neighborhood share
	// comps and a hearing officer's habits, so they aren't independent.
	clusterOf := make([]int, len(pop))
	cid := map[string]int{}
	for k, i := range pop {
		nb := hold.Appeals[i].Nbhd
		if _, ok := cid[nb]; !ok {
			cid[nb] = len(cid)
		}
		clusterOf[k] = cid[nb]
	}
	rng := rand.New(rand.NewPCG(2025, 1202))
	weights := make([][]float64, bootReps)
	for r := range weights {
		w := make([]float64, len(cid))
		for c := 0; c < len(cid); c++ {
			w[rng.IntN(len(cid))]++
		}
		weights[r] = w
	}
	res := evalResult{auc: map[string][]filerAUC{}, subs: map[string][]int{}}
	for _, filer := range filers {
		var sub []int
		for k, i := range pop {
			a := hold.Appeals[i]
			if filer == "all" || a.Pro == (filer == "pro se") {
				sub = append(sub, k)
			}
		}
		res.subs[filer] = sub
		for _, m := range methods {
			xs := make([]bobs, len(sub))
			for j, k := range sub {
				xs[j] = bobs{m.vals[k], hold.Appeals[pop[k]].Won, clusterOf[k]}
			}
			sort.Slice(xs, func(a, b int) bool { return xs[a].s < xs[b].s })
			fa := filerAUC{point: aucBoot(xs, nil), boots: make([]float64, bootReps)}
			for r := range fa.boots {
				fa.boots[r] = aucBoot(xs, weights[r])
			}
			res.auc[filer] = append(res.auc[filer], fa)
		}
	}
	fold := folds(hold)
	for _, m := range methods {
		var byFold, byFoldBase [nFolds][]obs
		for k, i := range pop {
			a := hold.Appeals[i]
			if !a.Pro {
				continue
			}
			f := fold[a.Town]
			byFold[f] = append(byFold[f], obs{m.vals[k], a.Won, 1})
			byFoldBase[f] = append(byFoldBase[f], obs{methods[0].vals[k], a.Won, 1})
		}
		var fd [nFolds]float64
		for f := range fd {
			fd[f] = auc(byFold[f]) - auc(byFoldBase[f])
		}
		res.folds = append(res.folds, fd)
	}

	g := gateResult{Year: hold.Years[0], Baseline: methods[0].name}
	best := math.Inf(-1)
	for mi, m := range methods {
		if m.kind == "baseline" {
			continue
		}
		pro, att := res.auc["pro se"], res.auc["attorney"]
		dlo, dhi := deltaCI(pro[mi].boots, pro[0].boots)
		alo, _ := deltaCI(att[mi].boots, att[0].boots)
		row := gateRow{Name: m.name, Type: m.kind, ProAUC: pro[mi].point,
			ProDelta: pro[mi].point - pro[0].point, ProDeltaLo: dlo, ProDeltaHi: dhi,
			TuneGain: m.tuneGain, AttDelta: att[mi].point - att[0].point, AttDeltaLo: alo}
		if m.tuneGain > 0 {
			row.Kept = row.ProDelta / m.tuneGain
		}
		for _, d := range res.folds[mi] {
			if d > 0 {
				row.FoldsUp++
			}
		}
		row.PassGain = row.ProDelta >= gateMinGain && dlo > 0
		row.PassKeep = m.tuneGain > 0 && row.ProDelta >= gateKeepShare*m.tuneGain
		row.PassAtt = alo > gateAttFloor
		row.PassFolds = row.FoldsUp >= gateMinFoldsUp
		row.Pass = row.PassGain && row.PassKeep && row.PassAtt && row.PassFolds
		row.Eligible = m.kind == "a" || m.kind == "b"
		g.Rows = append(g.Rows, row)
	}
	// The choice rule: of the eligible finalists that pass, the largest pro
	// se Δ; a tie (to 4 decimals) goes to the earlier finalist in the file.
	for i := range g.Rows {
		r := &g.Rows[i]
		if r.Pass && r.Eligible && math.Round(r.ProDelta*1e4) > math.Round(best*1e4) {
			best = r.ProDelta
			g.Chosen = r.Name
		}
	}
	for i := range g.Rows {
		g.Rows[i].Chosen = g.Rows[i].Name == g.Chosen
	}
	res.gate = g
	return res
}

func deltaCI(m, base []float64) (lo, hi float64) {
	d := make([]float64, len(m))
	for r := range d {
		d[r] = m[r] - base[r]
	}
	return ci(d)
}

func report(w io.Writer, hold *Dataset, pop []int, holdBase []Scored, methods []method, res evalResult, year int, dry bool) {
	label := fmt.Sprintf("%d holdout", year)
	if dry {
		label = fmt.Sprintf("DRY RUN on %d (a tuning year standing in for 2025; these numbers mean nothing for the gate)", year)
	}
	fmt.Fprintf(w, "# %s\n\n", label)
	fmt.Fprintf(w, "Fixed population: %d appeals that rule25c supports with 3+ comps on 2026 records (%d pro se, %d attorney). Bootstrap: %d replicates by neighborhood, the same draws for every method. Δ is against **%s**.\n\n",
		len(pop), len(res.subs["pro se"]), len(res.subs["attorney"]), bootReps, methods[0].name)
	unplaced := 0
	for _, i := range pop {
		if !holdBase[i].OK {
			unplaced++
		}
	}
	fmt.Fprintf(w, "On 2025 records, %d of them (%.2f%%) have no usable 2025 record and take a neutral score under every 2025-records method.\n\n",
		unplaced, 100*float64(unplaced)/float64(len(pop)))

	for _, filer := range filers {
		fmt.Fprintf(w, "## AUC, %s (n %d)\n\n| method | type | AUC | 95%% CI | Δ vs baseline | 95%% CI of Δ |\n|---|---|--:|--:|--:|--:|\n", filer, len(res.subs[filer]))
		fa := res.auc[filer]
		for mi, m := range methods {
			lo, hi := ci(fa[mi].boots)
			if mi == 0 {
				fmt.Fprintf(w, "| %s | %s | %.4f | %.4f – %.4f | | |\n", m.name, m.kind, fa[mi].point, lo, hi)
				continue
			}
			dlo, dhi := deltaCI(fa[mi].boots, fa[0].boots)
			fmt.Fprintf(w, "| %s | %s | %.4f | %.4f – %.4f | %+.4f | %+.4f – %+.4f |\n", m.name, m.kind, fa[mi].point, lo, hi, fa[mi].point-fa[0].point, dlo, dhi)
		}
		fmt.Fprintln(w)
	}

	// Methods[1] is the shipped rule on 2026 records: on 2025 it should give
	// the 2026-11-26 holdout's finalist 1 figure on the same population.
	fmt.Fprintf(w, "**Sanity check:** %s, pro se AUC %.4f on %d appeals; the 2026-11-26 holdout reported 0.8166 on 68,092 for 2025.\n\n",
		methods[1].name, res.auc["pro se"][1].point, len(res.subs["pro se"]))

	fmt.Fprintln(w, "## Township groups (pro se AUC Δ vs baseline; sorted township codes, round robin)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| method | group 1 | group 2 | group 3 | group 4 | group 5 | up |")
	fmt.Fprintln(w, "|---|--:|--:|--:|--:|--:|--:|")
	for mi, m := range methods[1:] {
		fd := res.folds[mi+1]
		up := 0
		cells := make([]string, nFolds)
		for f, d := range fd {
			cells[f] = fmt.Sprintf("%+.4f", d)
			if d > 0 {
				up++
			}
		}
		fmt.Fprintf(w, "| %s | %s | %d/5 |\n", m.name, strings.Join(cells, " | "), up)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Ship gate (plan.md)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| finalist | type | pro se Δ [95% CI] | ≥ +0.005, CI > 0 | 2023–24 gain | kept | ≥ half | attorney Δ, CI low | > −0.005 | groups up | ≥ 4/5 | passes |")
	fmt.Fprintln(w, "|---|---|--:|:-:|--:|--:|:-:|--:|:-:|--:|:-:|:-:|")
	yn := func(b bool) string {
		if b {
			return "yes"
		}
		return "no"
	}
	for _, r := range res.gate.Rows {
		pass := yn(r.Pass)
		if !r.Eligible {
			pass += " (measurement only)"
		}
		fmt.Fprintf(w, "| %s | %s | %+.4f [%+.4f, %+.4f] | %s | %+.4f | %.0f%% | %s | %+.4f, %+.4f | %s | %d/5 | %s | %s |\n",
			r.Name, r.Type, r.ProDelta, r.ProDeltaLo, r.ProDeltaHi, yn(r.PassGain), r.TuneGain, 100*r.Kept, yn(r.PassKeep),
			r.AttDelta, r.AttDeltaLo, yn(r.PassAtt), r.FoldsUp, yn(r.PassFolds), pass)
	}
	fmt.Fprintln(w)
	if res.gate.Chosen == "" {
		fmt.Fprintln(w, "**Choice rule result: no eligible finalist passes. Nothing ships; the shipped rule stays.**")
	} else {
		fmt.Fprintf(w, "**Choice rule result: %s** (the passing type (a) or (b) finalist with the largest pro se Δ).\n", res.gate.Chosen)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Top 25% by score: reduction rate (share taken)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| method | pro se | attorney | Spearman, score vs % cut, pro se winners |")
	fmt.Fprintln(w, "|---|--:|--:|--:|")
	for _, m := range methods {
		var pro, att []obs
		var ws, wc []float64
		for k, i := range pop {
			a := hold.Appeals[i]
			o := obs{m.vals[k], a.Won, 1}
			if a.Pro {
				pro = append(pro, o)
				if a.Won && !math.IsNaN(a.Cut) {
					ws, wc = append(ws, m.vals[k]), append(wc, a.Cut)
				}
			} else {
				att = append(att, o)
			}
		}
		tp, sp := topShareWin(pro)
		ta, sa := topShareWin(att)
		fmt.Fprintf(w, "| %s | %.1f%% (%.1f%%) | %.1f%% (%.1f%%) | %.3f |\n", m.name, 100*tp, 100*sp, 100*ta, 100*sa, spearman(ws, wc))
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Sales coverage (the baseline's comps; sales dated in [Y−3-01-01, Y-01-01))")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| filer | appeals | own usable sale | 3+ similar homes that sold | both |")
	fmt.Fprintln(w, "|---|--:|--:|--:|--:|")
	for _, filer := range filers[:2] {
		var n, own, sold, both int
		for _, i := range pop {
			a := hold.Appeals[i]
			if a.Pro != (filer == "pro se") {
				continue
			}
			n++
			s := holdBase[i]
			o, sl := !math.IsNaN(s.OwnLevel), !math.IsNaN(s.SoldLevel)
			own += b2i(o)
			sold += b2i(sl)
			both += b2i(o && sl)
		}
		pct := func(x int) string { return fmt.Sprintf("%.1f%% (%d)", 100*float64(x)/float64(max(1, n)), x) }
		fmt.Fprintf(w, "| %s | %d | %s | %s | %s |\n", filer, n, pct(own), pct(sold), pct(both))
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Group tables: share of appeals / reduction rate")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "The report's five groups: ≥+1% above the median and higher than ≥¾ of similar homes; ≥+1% and <¾; within ±1%; <−1% and higher than ≥¼; <−1% and <¼.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| method | appeals | group 1 | group 2 | group 3 | group 4 | group 5 |")
	fmt.Fprintln(w, "|---|---|--:|--:|--:|--:|--:|")
	for _, m := range methods {
		if m.groups[0] < 0 {
			continue
		}
		pro, att := make(rates, 5), make(rates, 5)
		for k, i := range pop {
			if hold.Appeals[i].Pro {
				pro.add(m.groups[k], hold.Appeals[i].Won)
			} else {
				att.add(m.groups[k], hold.Appeals[i].Won)
			}
		}
		fmt.Fprintf(w, "| %s | 2023–24 pro se | %s |\n", m.name, rateCells(m.tune5, 5))
		fmt.Fprintf(w, "| %s | %d pro se | %s |\n", m.name, year, rateCells(pro, 5))
		fmt.Fprintf(w, "| %s | %d attorney | %s |\n", m.name, year, rateCells(att, 5))
	}
	fmt.Fprintln(w)
	for _, m := range methods {
		if m.cells == nil {
			continue
		}
		n := len(m.tuneCells)
		for _, c := range m.cells {
			n = max(n, c+1)
		}
		pro, att := make(rates, n), make(rates, n)
		for k, i := range pop {
			if hold.Appeals[i].Pro {
				pro.add(m.cells[k], hold.Appeals[i].Won)
			} else {
				att.add(m.cells[k], hold.Appeals[i].Won)
			}
		}
		tc := append(rates(nil), m.tuneCells...)
		for len(tc) < n {
			tc = append(tc, struct{ n, wins int }{})
		}
		fmt.Fprintf(w, "**%s: %s** (group 0 is ranked last)\n\n", m.name, groupings[m.trial.Groups].desc)
		head := make([]string, n)
		for c := range head {
			head[c] = "group " + strconv.Itoa(c)
		}
		fmt.Fprintf(w, "| appeals | %s |\n|---|%s\n", strings.Join(head, " | "), strings.Repeat("--:|", n))
		fmt.Fprintf(w, "| 2023–24 pro se | %s |\n", rateCells(tc, n))
		fmt.Fprintf(w, "| %d pro se | %s |\n", year, rateCells(pro, n))
		fmt.Fprintf(w, "| %d attorney | %s |\n\n", year, rateCells(att, n))
	}
}

func rateCells(r rates, n int) string {
	t := r.total()
	c := make([]string, n)
	for i := range c {
		if i >= len(r) || r[i].n == 0 || t == 0 {
			c[i] = "–"
			continue
		}
		c[i] = fmt.Sprintf("%.1f%% / %.1f%%", 100*float64(r[i].n)/float64(t), 100*float64(r[i].wins)/float64(r[i].n))
	}
	return strings.Join(c, " | ")
}

// writeHoldoutTSV writes one line per appeal in the population with every
// method's score and group, for an independent recomputation. It names PINs,
// which are public; it goes into the output directory only.
func writeHoldoutTSV(path string, d *Dataset, pop []int, base []Scored, methods []method) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	bw := bufio.NewWriter(f)
	fold := folds(d)
	head := []string{"pin", "year", "nbhd", "township", "township_group", "pro_se", "won", "cut", "own_level", "sold_level"}
	for mi, m := range methods {
		head = append(head, fmt.Sprintf("m%d_score", mi), fmt.Sprintf("m%d_group5", mi))
		if m.cells != nil {
			head = append(head, fmt.Sprintf("m%d_cell", mi))
		}
	}
	fmt.Fprintln(bw, strings.Join(head, "\t"))
	for k, i := range pop {
		a := d.Appeals[i]
		cut := ""
		if !math.IsNaN(a.Cut) {
			cut = strconv.FormatFloat(a.Cut, 'g', -1, 64)
		}
		level := func(x float64) string {
			if math.IsNaN(x) {
				return ""
			}
			return strconv.FormatFloat(math.Exp(x), 'g', -1, 64)
		}
		row := []string{a.PIN, strconv.Itoa(a.Year), a.Nbhd, a.Town, strconv.Itoa(fold[a.Town] + 1), strconv.Itoa(b2i(a.Pro)), strconv.Itoa(b2i(a.Won)), cut,
			level(base[i].OwnLevel), level(base[i].SoldLevel)}
		for _, m := range methods {
			// Full precision: the rank's gap tie-break is below 0.001.
			row = append(row, strconv.FormatFloat(m.vals[k], 'g', -1, 64), strconv.Itoa(m.groups[k]+1))
			if m.cells != nil {
				row = append(row, strconv.Itoa(m.cells[k]))
			}
		}
		fmt.Fprintln(bw, strings.Join(row, "\t"))
	}
	if err := bw.Flush(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	// The method columns' names, so the file can be read without this code.
	var names strings.Builder
	fmt.Fprintln(&names, "column\ttype\tmethod\tconfig")
	for mi, m := range methods {
		cfg := "-"
		if m.trial != nil {
			b, _ := json.Marshal(m.trial)
			cfg = string(b)
		}
		fmt.Fprintf(&names, "m%d\t%s\t%s\t%s\n", mi, m.kind, m.name, cfg)
	}
	return os.WriteFile(strings.TrimSuffix(path, ".tsv")+"-methods.tsv", []byte(names.String()), 0o644)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// bobs is an observation with its bootstrap cluster.
type bobs struct {
	s       float64
	y       bool
	cluster int
}

// aucBoot is aucSorted with each observation weighted by its cluster's draw
// count (nil weights = 1 each). xs must be sorted by score.
func aucBoot(xs []bobs, w []float64) float64 {
	o := make([]obs, len(xs))
	for i, x := range xs {
		wt := 1.0
		if w != nil {
			wt = w[x.cluster]
		}
		o[i] = obs{x.s, x.y, wt}
	}
	return aucSorted(o)
}

func ci(xs []float64) (lo, hi float64) {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	return s[int(0.025*float64(len(s)))], s[int(math.Ceil(0.975*float64(len(s))))-1]
}

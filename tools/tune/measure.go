package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// metrics are one trial's measures on a dataset; the deltas are against the
// baseline trial on the same population.
type metrics struct {
	n                 int
	aucPro, aucAtt    float64
	aucAll            float64
	aucProYear        map[int]float64
	dPro, dAtt        float64
	dProYear          map[int]float64
	foldsUp           int
	minFoldD          float64
	foldD             [nFolds]float64
	top25, top25Share float64
	top25Base         float64
	spearman          float64
	calib             float64 // tiers from the first year quoted for the second
	coverage          float64
	tiers             tierTable // pro se, all years (gap statistics only)
	groups            rates     // pro se, the trial's comps in the report's five groups
	auc5Groups        float64   // pro se AUC of those five groups alone
	aucCells          float64   // pro se AUC of a grouping's groups alone (NaN without one)
}

// rates holds each group's count and reductions.
type rates []struct{ n, wins int }

func (r rates) add(k int, won bool) {
	r[k].n++
	if won {
		r[k].wins++
	}
}

func (r rates) total() int {
	t := 0
	for _, c := range r {
		t += c.n
	}
	return t
}

// String is "share/rate" per group, semicolon-separated.
func (r rates) String() string {
	t := r.total()
	if t == 0 {
		return "-"
	}
	var parts []string
	for _, c := range r {
		rate := math.NaN()
		if c.n > 0 {
			rate = float64(c.wins) / float64(c.n)
		}
		parts = append(parts, fmt.Sprintf("%.1f%%/%.1f%%", 100*float64(c.n)/float64(t), 100*rate))
	}
	return strings.Join(parts, "; ")
}

func measure(d *Dataset, pop []int, base, sc []Scored, baseT, t Trial) metrics {
	fold := folds(d)
	var pro, att, all, proBase, attBase, pro5, proCells []obs
	byYear, byYearBase := map[int][]obs{}, map[int][]obs{}
	var byFold, byFoldBase [nFolds][]obs
	var winScore, winCut []float64
	yearTiers := map[int]*tierTable{}
	m := metrics{n: len(pop), aucProYear: map[int]float64{}, dProYear: map[int]float64{}, groups: make(rates, 5), aucCells: math.NaN()}
	covered := 0
	for _, i := range pop {
		a := d.Appeals[i]
		v, vb := value(t, sc[i]), value(baseT, base[i])
		if sc[i].OK && sc[i].N >= 3 {
			covered++
		}
		o, ob := obs{v, a.Won, 1}, obs{vb, a.Won, 1}
		all = append(all, o)
		if !a.Pro {
			att = append(att, o)
			attBase = append(attBase, ob)
			continue
		}
		pro = append(pro, o)
		proBase = append(proBase, ob)
		pro5 = append(pro5, obs{float64(4 - sc[i].Group), a.Won, 1})
		if t.Groups != "" {
			proCells = append(proCells, obs{math.Floor(v / 1000), a.Won, 1})
		}
		m.groups.add(sc[i].Group, a.Won)
		byYear[a.Year] = append(byYear[a.Year], o)
		byYearBase[a.Year] = append(byYearBase[a.Year], ob)
		f := fold[a.Town]
		byFold[f] = append(byFold[f], o)
		byFoldBase[f] = append(byFoldBase[f], ob)
		if a.Won && !math.IsNaN(a.Cut) {
			winScore = append(winScore, v)
			winCut = append(winCut, a.Cut)
		}
		if t.isGap() {
			if yearTiers[a.Year] == nil {
				yearTiers[a.Year] = &tierTable{}
			}
			k := tierOf(v)
			for _, tt := range []*tierTable{yearTiers[a.Year], &m.tiers} {
				tt[k].n++
				if a.Won {
					tt[k].wins++
				}
			}
		}
	}
	m.coverage = float64(covered) / float64(len(pop))
	m.aucPro, m.aucAtt, m.aucAll = auc(pro), auc(att), auc(all)
	m.dPro, m.dAtt = m.aucPro-auc(proBase), m.aucAtt-auc(attBase)
	m.auc5Groups = auc(pro5)
	if t.Groups != "" {
		m.aucCells = auc(proCells)
	}
	for y, xs := range byYear {
		m.aucProYear[y] = auc(xs)
		m.dProYear[y] = m.aucProYear[y] - auc(byYearBase[y])
	}
	m.minFoldD = math.Inf(1)
	for f := 0; f < nFolds; f++ {
		dd := auc(byFold[f]) - auc(byFoldBase[f])
		m.foldD[f] = dd
		if dd > 0 {
			m.foldsUp++
		}
		m.minFoldD = math.Min(m.minFoldD, dd)
	}
	m.top25, m.top25Share = topShareWin(pro, 0.25)
	m.top25Base, _ = topShareWin(proBase, 0.25)
	m.spearman = spearman(winScore, winCut)
	m.calib = math.NaN()
	if ys := sortedYears(yearTiers); len(ys) == 2 {
		m.calib = calibErr(*yearTiers[ys[0]], *yearTiers[ys[1]])
	}
	return m
}

var logHeader = []string{"id", "kind", "name", "config", "n", "coverage",
	"auc_pro", "auc_pro_2023", "auc_pro_2024", "d_auc_pro", "d_2023", "d_2024", "folds_up", "min_fold_d",
	"auc_att", "auc_all", "top25_win_pro", "top25_share", "top25_win_current", "spearman_cut_winners", "calib_err_2023to2024",
	"tiers_pro(share/win)", "seconds",
	// Added 2026-12-02; the delta columns above are against the "baseline" column's trial.
	"d_auc_att", "groups5_pro(share/win)", "auc_pro_groups5_only", "auc_pro_cells_only", "baseline"}

func tierString(t tierTable) string {
	if t.total() == 0 {
		return "-"
	}
	var parts []string
	for i, name := range tierNames {
		parts = append(parts, fmt.Sprintf("%s %.1f%%/%.1f%%", name, 100*t.share(i), 100*t.rate(i)))
	}
	return strings.Join(parts, "; ")
}

func metricCells(m metrics) []string {
	return []string{strconv.Itoa(m.n), f3(m.coverage),
		f3(m.aucPro), f3(m.aucProYear[2023]), f3(m.aucProYear[2024]), f3(m.dPro), f3(m.dProYear[2023]), f3(m.dProYear[2024]),
		fmt.Sprintf("%d/%d", m.foldsUp, nFolds), f3(m.minFoldD),
		f3(m.aucAtt), f3(m.aucAll), f3(m.top25), f3(m.top25Share), f3(m.top25Base), f3(m.spearman), f3(m.calib),
		tierString(m.tiers)}
}

// decodeTrial reads one trial strictly and gives it the default records.
func decodeTrial(s string, records int) (Trial, error) {
	var t Trial
	dec := json.NewDecoder(strings.NewReader(s))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return t, fmt.Errorf("trial %q: %w", s, err)
	}
	if t.Records == 0 {
		t.Records = records
	}
	return t, t.validate()
}

func runTrials(cache, logPath, kind string, specs []string, records int) error {
	var trials []Trial
	for _, s := range specs {
		t, err := decodeTrial(s, records)
		if err != nil {
			return err
		}
		trials = append(trials, t)
	}
	d, err := loadTuning(cache)
	if err != nil {
		return err
	}
	pop, err := fixedPopulation(d)
	if err != nil {
		return err
	}
	baseT := shippedTrial("shipped", records)
	base, err := score(d, baseT, scoreOpts{})
	if err != nil {
		return err
	}
	for _, t := range trials {
		start := time.Now()
		sc, err := score(d, t, scoreOpts{})
		if err != nil {
			return err
		}
		m := measure(d, pop, base, sc, baseT, t)
		secs := time.Since(start).Seconds()
		cfg, _ := json.Marshal(t)
		printTrial(os.Stdout, t.Name, m)
		baseCfg, _ := json.Marshal(baseT)
		if err := appendLog(logPath, func(id int) []string {
			row := append([]string{strconv.Itoa(id), kind, t.Name, string(cfg)}, metricCells(m)...)
			return append(row, fmt.Sprintf("%.0f", secs), f3(m.dAtt), m.groups.String(), f3(m.auc5Groups), f3(m.aucCells), string(baseCfg))
		}); err != nil {
			return err
		}
	}
	return nil
}

func printTrial(w io.Writer, name string, m metrics) {
	fmt.Fprintf(w, "%-30s pro %.4f (23 %.4f, 24 %.4f) Δ %+.4f (23 %+.4f, 24 %+.4f) folds %d/5 min %+.4f | att %.4f Δ %+.4f | top25 %.3f vs %.3f | 5grp %.4f cells %s | cov %.4f\n",
		name, m.aucPro, m.aucProYear[2023], m.aucProYear[2024], m.dPro, m.dProYear[2023], m.dProYear[2024],
		m.foldsUp, m.minFoldD, m.aucAtt, m.dAtt, m.top25, m.top25Base, m.auc5Groups, f3(m.aucCells), m.coverage)
}

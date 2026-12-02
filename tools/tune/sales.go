package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"

	"github.com/assessgap/assessgap/internal/comps"
)

// Recent sales. For tax year Y a home's sale counts only if it is dated on or
// after January 1 of Y-3 and before January 1 of Y (prep reads no other), and
// only its latest such sale is used. Its assessment level is the year's
// assessed value over 10% of the sale price (Cook homes are assessed at 10%),
// with the price moved to the lien date by an index built from the same
// window's sales only.

// Fixed before any sales result was looked at (plan.md): a level outside
// these bounds is more likely a sale that wasn't a market sale, or a home
// that changed after it sold, so the sale is not used.
const (
	minLevel = 0.25
	maxLevel = 4.0
	// indexMinSales is the fewest sales a region-quarter needs for its own
	// index value; below it the county's value for the quarter is used.
	indexMinSales = 30
)

// homeSale is one pool home's latest usable sale for a tax year.
type homeSale struct {
	Level    float64 // AV ÷ (10% × price moved to the lien date)
	LevelRaw float64 // AV ÷ (10% × price as sold)
}

// saleLevels returns, per tax year, each pool home's usable sale. The price
// index is the median of log(price ÷ the year's AV) by triad and quarter of
// the window, so it uses no sale on or after the lien date.
func (d *Dataset) saleLevels() map[int]map[string]homeSale {
	d.levelsOnce.Do(func() {
		triadOf := map[string]string{}
		for _, a := range d.Appeals {
			triadOf[a.Town] = a.Triad
		}
		d.levels = map[int]map[string]homeSale{}
		for _, y := range d.Years {
			d.levels[y] = levelsForYear(d, y, triadOf)
		}
	})
	return d.levels
}

type saleObs struct {
	pin, triad string
	q          int
	price, av  float64
}

func levelsForYear(d *Dataset, y int, triadOf map[string]string) map[string]homeSale {
	av := map[string]float64{}
	triad := map[string]string{}
	suffix := "/" + strconv.Itoa(y)
	for k, p := range d.Pools {
		if len(k) < len(suffix) || k[len(k)-len(suffix):] != suffix {
			continue
		}
		t := triadOf[k[:2]]
		for _, pool := range [][]comps.Home{p, d.Pools25[k]} {
			for _, h := range pool {
				if h.AV > 0 {
					av[h.PIN], triad[h.PIN] = h.AV, t
				}
			}
		}
	}
	var obs []saleObs
	for pin, ss := range d.Sales[y] {
		if len(ss) == 0 || av[pin] <= 0 {
			continue
		}
		s := ss[0] // newest
		q := saleQuarter(s.Date, y)
		if q < 0 {
			continue
		}
		obs = append(obs, saleObs{pin, triad[pin], q, s.Price, av[pin]})
	}
	// Index: median log(price/AV) by triad-quarter, falling back to the
	// county's quarter when a cell is thin. Sorted for a stable median.
	sort.Slice(obs, func(i, j int) bool { return obs[i].pin < obs[j].pin })
	type cell struct {
		triad string
		q     int
	}
	vals := map[cell][]float64{}
	for _, o := range obs {
		r := math.Log(o.price / o.av)
		vals[cell{o.triad, o.q}] = append(vals[cell{o.triad, o.q}], r)
		vals[cell{"", o.q}] = append(vals[cell{"", o.q}], r)
	}
	med := func(c cell) (float64, bool) {
		v := vals[c]
		if len(v) < indexMinSales {
			if c.triad == "" {
				return 0, false
			}
			return med0(vals[cell{"", c.q}])
		}
		return medianOf(v), true
	}
	out := map[string]homeSale{}
	for _, o := range obs {
		m, ok1 := med(cell{o.triad, o.q})
		ref, ok2 := med(cell{o.triad, 11})
		adj := o.price
		if ok1 && ok2 {
			adj = o.price * math.Exp(ref-m)
		}
		h := homeSale{Level: o.av / (0.1 * adj), LevelRaw: o.av / (0.1 * o.price)}
		if h.Level >= minLevel && h.Level <= maxLevel {
			out[o.pin] = h
		}
	}
	return out
}

func med0(v []float64) (float64, bool) {
	if len(v) == 0 {
		return 0, false
	}
	return medianOf(v), true
}

// saleQuarter is the quarter of the window [Y-3, Y) a date falls in, 0–11,
// or -1 outside it.
func saleQuarter(date string, y int) int {
	if len(date) != 10 {
		return -1
	}
	yr, err1 := strconv.Atoi(date[:4])
	mo, err2 := strconv.Atoi(date[5:7])
	if err1 != nil || err2 != nil || mo < 1 || mo > 12 {
		return -1
	}
	q := (yr-(y-3))*4 + (mo-1)/3
	if q < 0 || q > 11 {
		return -1
	}
	return q
}

// salesCandidate is one sales signal measured alone.
type salesCandidate struct {
	name string
	of   func(s Scored) float64 // NaN when the appeal has no usable sale
}

var salesCandidates = []salesCandidate{
	{"own level, time-adjusted", func(s Scored) float64 { return s.OwnLevel }},
	{"own level, price as sold", func(s Scored) float64 { return s.OwnLevelRaw }},
	{"own level ÷ median level of similar homes that sold (3+)", func(s Scored) float64 { return s.OwnLevel - s.SoldLevel }},
	{"median level of similar homes that sold (3+), no own sale needed", func(s Scored) float64 { return s.SoldLevel }},
}

// runSales reports each sales candidate's coverage and AUC (pro se and
// attorney, 2023–2024, the shipped rule's comps on 2025 records): on the
// appeals it covers, next to the shipped rank on the same appeals, and on
// everyone, where an appeal it doesn't cover takes the covered median.
func runSales(cache string) error {
	d, err := loadTuning(cache)
	if err != nil {
		return err
	}
	pop, err := fixedPopulation(d)
	if err != nil {
		return err
	}
	bt, base, err := signalBase(d, records2025)
	if err != nil {
		return err
	}
	w := os.Stdout
	fmt.Fprintf(w, "Sales signals, 2023–2024, fixed population %d appeals; shipped rule on 2025 records. Sales window: [Y-3-01-01, Y-01-01).\n\n", len(pop))
	fmt.Fprintln(w, "| signal | filer | coverage | AUC, covered | shipped rank AUC, covered | AUC, everyone | 2023 / 2024 coverage |")
	fmt.Fprintln(w, "|---|---|--:|--:|--:|--:|--:|")
	for _, c := range salesCandidates {
		for _, pro := range []bool{true, false} {
			var cov, covRank, every []obs
			var vals []float64
			n, nYear, covYear := 0, map[int]int{}, map[int]int{}
			for _, i := range pop {
				a := d.Appeals[i]
				if a.Pro != pro {
					continue
				}
				n++
				nYear[a.Year]++
				if v := c.of(base[i]); !math.IsNaN(v) {
					vals = append(vals, v)
					covYear[a.Year]++
				}
			}
			med := 0.0
			if len(vals) > 0 {
				med = medianOf(vals)
			}
			for _, i := range pop {
				a := d.Appeals[i]
				if a.Pro != pro {
					continue
				}
				v := c.of(base[i])
				if math.IsNaN(v) {
					every = append(every, obs{med, a.Won, 1})
					continue
				}
				cov = append(cov, obs{v, a.Won, 1})
				covRank = append(covRank, obs{value(bt, base[i]), a.Won, 1})
				every = append(every, obs{v, a.Won, 1})
			}
			filer := "attorney"
			if pro {
				filer = "pro se"
			}
			fmt.Fprintf(w, "| %s | %s | %.1f%% (%d) | %.4f | %.4f | %.4f | %.1f%% / %.1f%% |\n", c.name, filer,
				100*float64(len(cov))/float64(n), len(cov), auc(cov), auc(covRank), auc(every),
				100*float64(covYear[2023])/float64(max(1, nYear[2023])), 100*float64(covYear[2024])/float64(max(1, nYear[2024])))
		}
	}
	fmt.Fprintln(w)
	return nil
}

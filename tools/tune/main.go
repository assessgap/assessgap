// Command tune measures candidate comparison rules against Board of Review
// outcomes, with an honest time split: rules are tuned on tax years
// 2023–2024 and checked once on 2025, which the search commands never open.
//
//	go run ./tools/tune prep    -db data/cook-c.db -cache data/tune        # cache appeals and pools (2 files)
//	go run ./tools/tune verify  -cache data/tune -tsv data/new-appeals.tsv # rule25c vs a backtest TSV from the 25c engine, not today's
//	go run ./tools/tune trial   -cache data/tune -log trials.tsv -kind T trials.jsonl ... # one JSON Trial per line
//	go run ./tools/tune signals -cache data/tune -log trials.tsv           # context signals, grouped CV
//	go run ./tools/tune holdout -cache data/tune -finalists finalists.json # 2025, once per finalist
//	go run ./tools/tune onfile  -cache data/tune [-holdout]               # candidate please-verify flags
//
// See docs/dev/2026-11-26-tune.md and docs/dev/2026-11-30-onfile.md.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		log.Fatal("usage: tune prep|records-check|verify|trial|signals|sales|holdout|onfile [flags]")
	}
	fl := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	cache := fl.String("cache", "data/tune", "cache directory (git-ignored)")
	dbPath := fl.String("db", "data/cook-c.db", "county database, opened read-only")
	logPath := fl.String("log", "docs/dev/tune-2026-11-26/trials.tsv", "trial log (appended)")
	kind := fl.String("kind", "select", "trial kind for the log")
	tsv := fl.String("tsv", "", "verify: the engine backtest's -tsv output")
	finalists := fl.String("finalists", "docs/dev/tune-2026-11-26/finalists.json", "holdout: finalists file")
	out := fl.String("out", "docs/dev/tune-2026-11-26", "holdout: output directory")
	onfileOut := fl.String("onfile-out", "", "onfile: also write the tables to this file")
	useHoldout := fl.Bool("holdout", false, "onfile: score the held-out year (2025) instead of the tuning years")
	dry := fl.Bool("dry", false, "holdout: score the tuning year in holdout.gob (prep -holdout-year 2024) in place of 2025")
	records := fl.Int("records", recordsLatest, "trial, signals, sales: characteristic records for trials that don't set them, and for the baseline (2025 or 2026)")
	holdoutYear := fl.Int("holdout-year", holdoutYears[0], "prep: the held-out year's cache; a tuning year only to dry-run the holdout")
	models := fl.String("models", "", "signals: comma-separated models to fit (default: the 2026-11-26 set)")
	if err := fl.Parse(os.Args[2:]); err != nil {
		log.Fatal(err)
	}
	if *records != recordsLatest && *records != records2025 {
		log.Fatalf("-records must be %d or %d", records2025, recordsLatest)
	}
	ctx := context.Background()
	var err error
	switch os.Args[1] {
	case "prep":
		err = prep(ctx, *dbPath, *cache, *holdoutYear)
	case "records-check":
		err = recordsCheck(ctx, *dbPath)
	case "verify":
		err = verify(*cache, *tsv)
	case "trial":
		var specs []string
		specs, err = trialSpecs(fl.Args())
		if err == nil {
			err = runTrials(*cache, *logPath, *kind, specs, *records)
		}
	case "signals":
		err = runSignals(*cache, *logPath, *records, *models)
	case "sales":
		err = runSales(*cache)
	case "holdout":
		err = runHoldout(*cache, *finalists, *out, *dry)
	case "onfile":
		err = runOnfile(*cache, *useHoldout, *onfileOut)
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}

// trialSpecs reads one JSON trial per non-empty line of each file; lines
// starting with # are comments.
func trialSpecs(files []string) ([]string, error) {
	var specs []string
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(b), "\n") {
			if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
				specs = append(specs, line)
			}
		}
	}
	return specs, nil
}

// verify checks that the default rule, run by this tool, gives exactly the
// engine backtest's comp count and gap for every appeal both cover.
func verify(cache, tsv string) error {
	d, err := loadTuning(cache)
	if err != nil {
		return err
	}
	sc, err := score(d, Trial{Name: "current", Records: recordsLatest}, scoreOpts{})
	if err != nil {
		return err
	}
	f, err := os.Open(tsv)
	if err != nil {
		return err
	}
	defer f.Close()
	want := map[string][2]string{}
	r := bufio.NewScanner(f)
	for r.Scan() {
		c := strings.Split(r.Text(), "\t")
		if len(c) >= 6 && c[0] != "pin" {
			want[c[0]+"/"+c[1]] = [2]string{c[4], c[5]}
		}
	}
	var checked, mismatch, missing, extra int
	for i, a := range d.Appeals {
		w, ok := want[fmt.Sprintf("%s/%d", a.PIN, a.Year)]
		inTSV := ok
		if !sc[i].OK {
			if inTSV {
				extra++
			}
			continue
		}
		if !inTSV {
			if a.Year == 2024 {
				missing++
			}
			continue
		}
		checked++
		if w[0] != strconv.Itoa(sc[i].N) || w[1] != fmt.Sprintf("%.4f", sc[i].Gap) {
			mismatch++
			if mismatch <= 5 {
				log.Printf("mismatch %s/%d: engine n=%s gap=%s, tune n=%d gap=%.4f", a.PIN, a.Year, w[0], w[1], sc[i].N, sc[i].Gap)
			}
		}
	}
	fmt.Printf("checked %d appeals: %d mismatches; supported here but not scored by the engine: %d; scored by the engine but unsupported here: %d\n",
		checked, mismatch, missing, extra)
	if mismatch+missing+extra > 0 {
		return errors.New("verify failed")
	}
	return nil
}

// population is the fixed set every trial is scored on: appeals that
// rule25c supports with 3 or more comps on the latest records (popTrial), the
// 2026-11-26 run's population. A trial that finds fewer than 3 comps for one,
// or (on 2025 records) can't place the subject, gets a neutral score, so
// dropping hard cases can't raise a trial's AUC.
func population(popBase []Scored) []int {
	var ix []int
	for i, b := range popBase {
		if b.OK && b.N >= 3 {
			ix = append(ix, i)
		}
	}
	return ix
}

// fixedPopulation scores popTrial on d and returns the population.
func fixedPopulation(d *Dataset) ([]int, error) {
	sc, err := score(d, popTrial, scoreOpts{})
	if err != nil {
		return nil, err
	}
	return population(sc), nil
}

func value(t Trial, s Scored) float64 {
	if t.Groups != "" {
		return s.Score // scoreOne places an unsupported home by its group
	}
	if !s.OK || s.N < 3 {
		if t.isGap() {
			return 0
		}
		return 50
	}
	return s.Score
}

// folds assigns townships to 5 groups (sorted codes, round robin), for
// cross-validation grouped by place.
func folds(d *Dataset) map[string]int {
	seen := map[string]bool{}
	var towns []string
	for _, a := range d.Appeals {
		if !seen[a.Town] {
			seen[a.Town] = true
			towns = append(towns, a.Town)
		}
	}
	sort.Strings(towns)
	f := map[string]int{}
	for i, t := range towns {
		f[t] = i % 5
	}
	return f
}

const nFolds = 5

func sortedYears[V any](m map[int]V) []int {
	var ys []int
	for y := range m {
		ys = append(ys, y)
	}
	sort.Ints(ys)
	return ys
}

func appendLog(path string, row func(id int) []string) error {
	n := 0
	if b, err := os.ReadFile(path); err == nil {
		n = strings.Count(string(b), "\n")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if n == 0 {
		fmt.Fprintln(f, strings.Join(logHeader, "\t"))
		n = 1
	}
	fmt.Fprintln(f, strings.Join(row(n), "\t"))
	return f.Close()
}

func f3(x float64) string {
	if math.IsNaN(x) {
		return "-"
	}
	return strconv.FormatFloat(x, 'f', 4, 64)
}

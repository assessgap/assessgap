// Command ptab backtests the comparison against Illinois Property Tax Appeal
// Board (PTAB) decisions on Cook County homes.
//
//	go run ./tools/ptab list   -years 2022,2023,2024        # docket list from the ASI search (GET)
//	go run ./tools/ptab fetch  -db cook.db -max 3000        # decision PDFs of in-scope homes
//	go run ./tools/ptab text                                # PDF text (built-in extractor, no dependency)
//	go run ./tools/ptab parse                               # one JSON decision per line
//	go run ./tools/ptab sample -n 40                        # cases for checking the parser by hand
//	go run ./tools/ptab score  -db cook.db [-holdout]       # join to county data and score
//
// Everything it downloads or derives goes under -dir (default data/ptab,
// git-ignored). Decisions name homeowners, so neither the PDFs nor any
// per-case row may be committed; only aggregate results are
// (docs/dev/2026-12-06-ptab-backtest.md).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		log.Fatal("usage: ptab list|fetch|text|parse|sample|score [flags]")
	}
	fl := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	dir := fl.String("dir", "data/ptab", "working directory (git-ignored)")
	dbPath := fl.String("db", "data/cook.db", "county database, opened read-only")
	years := fl.String("years", "2022,2023,2024", "tax years")
	maxFetch := fl.Int("max", 100, "fetch: at most this many PDFs in this run")
	n := fl.Int("n", 40, "sample: cases to draw")
	seed := fl.Int64("seed", 20261206, "sample, fetch: random seed")
	out := fl.String("out", "", "score: write the aggregate report here (default stdout)")
	holdout := fl.Bool("holdout", false, "score: also score the held-out year (once, after choosing on the tuning years)")
	if err := fl.Parse(os.Args[2:]); err != nil {
		log.Fatal(err)
	}
	ys, err := parseYears(*years)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "list":
		err = runList(*dir, ys)
	case "fetch":
		err = runFetch(ctx, *dir, *dbPath, ys, *maxFetch, *seed)
	case "text":
		err = runText(*dir)
	case "parse":
		err = runParse(*dir)
	case "sample":
		err = runSample(*dir, *n, *seed)
	case "score":
		err = runScore(ctx, *dir, *dbPath, *out, *holdout)
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}

func parseYears(s string) ([]int, error) {
	var ys []int
	for _, f := range strings.Split(s, ",") {
		y, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || y < 2000 || y > 2100 {
			return nil, fmt.Errorf("-years: %q is not a year", f)
		}
		ys = append(ys, y)
	}
	return ys, nil
}

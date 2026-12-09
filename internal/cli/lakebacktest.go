package cli

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"text/tabwriter"

	"github.com/assessgap/assessgap/internal/comps"
)

// runLakeBacktest scores Lake County's Board of Review complaints for a year
// against the Lake comparison on that year's pre-Board roll: how often homes
// in each tier and gap bucket were reduced. It is what sets Lake's
// provisional tiers (comps.Lake): run it on 2025 now, and on 2023 and 2024
// once their Data Extracts are imported too (db import-lake-extract keeps
// each year's pre-Board roll beside the others).
//
// It needs bor_appeal filled from the docket books and the year's Data
// Extract (its blue_* values are the pre-Board roll the Board heard). It
// compares each home on that roll (comps.LakePreBoard). Characteristics are
// today's GIS records, not the year's.
func runLakeBacktest(ctx context.Context, env *Env, args []string) error {
	fs := newFlags(env, "lake-backtest", "[-db path] -year Y")
	path := fs.String("db", DefaultLakeDB, "Lake County database with bor_appeal and the year's Data Extract")
	year := fs.Int("year", 0, "the Board's tax year to score")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if *year == 0 {
		fs.Usage()
		return errUsage
	}
	db, err := openCounty(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	cs, err := lakeComplaints(ctx, db, *year)
	if err != nil {
		return err
	}
	if len(cs) == 0 {
		return fmt.Errorf("no %d complaints in bor_appeal: load that year's docket book first (db import-lake-docket)", *year)
	}
	e := comps.NewFor(db, comps.LakePreBoard())
	e.CachePools = true
	var scored []lakeScored
	skipped := map[string]int{}
	for _, c := range cs {
		// The year's pre-Board roll comes only from its Data Extract.
		var pre bool
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) > 0 FROM assessment WHERE pin = ? AND year = ? AND mailed IS NOT NULL`, c.pin, *year).Scan(&pre); err != nil {
			return err
		}
		if !pre {
			skipped["no pre-Board value for the year (import that year's Data Extract)"]++
			continue
		}
		r, err := e.Report(ctx, c.pin, *year)
		switch {
		case errors.Is(err, comps.ErrNotFound):
			skipped["no pre-Board value for the year (import that year's Data Extract)"]++
			continue
		case err != nil:
			return err
		case r.Unsupported != "":
			skipped["not compared: "+r.Unsupported]++
			continue
		case r.Stats.TooFewToCompare():
			skipped["too few similar homes"]++
			continue
		}
		if r.Subject.AV != c.before {
			skipped["pre-Board AV differs from the docket's"]++
			continue
		}
		scored = append(scored, lakeScored{c, *r.Stats, r.Verdict})
	}
	return writeLakeBacktest(env.Stdout, *year, len(cs), scored, skipped)
}

type lakeComplaint struct {
	pin           string
	agent         bool
	before, after float64
}

type lakeScored struct {
	c       lakeComplaint
	st      comps.Stats
	verdict string
}

func (s lakeScored) reduced() bool { return s.c.after < s.c.before }

// lakeComplaints are the year's residential complaints (type C, land use 40),
// one per case: a case covering several PINs is left out, as the spike's
// robustness check advised (one agent case covered 316 PINs).
func lakeComplaints(ctx context.Context, db *sql.DB, year int) ([]lakeComplaint, error) {
	rows, err := db.QueryContext(ctx, `
SELECT pin, agent, av_before, av_after FROM bor_appeal
WHERE tax_year = ? AND appeal_type = 'C' AND land_use LIKE '40%'
  AND case_no IN (SELECT case_no FROM bor_appeal WHERE tax_year = ? GROUP BY case_no HAVING COUNT(*) = 1)
ORDER BY pin`, year, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []lakeComplaint
	for rows.Next() {
		var c lakeComplaint
		if err := rows.Scan(&c.pin, &c.agent, &c.before, &c.after); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// lakeGapBuckets are the spike's gap bands, kept fixed so runs compare.
var lakeGapBuckets = []struct {
	name   string
	lo, hi float64
}{
	{"20% or more above", 0.20, 1e9},
	{"10-20% above", 0.10, 0.20},
	{"5-10% above", 0.05, 0.10},
	{"1-5% above", 0.01, 0.05},
	{"within 1%", -0.01, 0.01},
	{"more than 1% below", -1e9, -0.01},
}

func writeLakeBacktest(w io.Writer, year, total int, scored []lakeScored, skipped map[string]int) error {
	fmt.Fprintf(w, "Lake County Board of Review, tax year %d: %d single-PIN residential complaints, %d scored.\n", year, total, len(scored))
	fmt.Fprintln(w, "Characteristics are today's GIS records. \"Reduced\" is a lower AV after the Board; \"no change\" also covers withdrawals and no-shows.")
	reasons := make([]string, 0, len(skipped))
	for k := range skipped {
		reasons = append(reasons, k)
	}
	sort.Strings(reasons)
	for _, k := range reasons {
		fmt.Fprintf(w, "  skipped %d: %s\n", skipped[k], k)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	row := func(name string, keep func(lakeScored) bool) {
		var all, red, self, selfRed int
		for _, s := range scored {
			if !keep(s) {
				continue
			}
			all++
			if s.reduced() {
				red++
			}
			if !s.c.agent {
				self++
				if s.reduced() {
					selfRed++
				}
			}
		}
		fmt.Fprintf(tw, "%s\t%d\t%s\t%d\t%s\t\n", name, all, rate(red, all), self, rate(selfRed, self))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(tw, "group\tall\treduced\tself-filed\treduced\t")
	for _, t := range []string{comps.Strong, comps.Possible, comps.Weak} {
		row("tier "+t, func(s lakeScored) bool { return s.verdict == t })
	}
	for _, b := range lakeGapBuckets {
		row(b.name, func(s lakeScored) bool { return s.st.PctAboveMedian >= b.lo && s.st.PctAboveMedian < b.hi })
	}
	row("all", func(lakeScored) bool { return true })
	if err := tw.Flush(); err != nil {
		return err
	}
	gap := func(s lakeScored) float64 { return s.st.PctAboveMedian }
	rank := func(s lakeScored) float64 { return comps.RankScore(s.st) }
	self := func(s lakeScored) bool { return !s.c.agent }
	everyone := func(lakeScored) bool { return true }
	_, err := fmt.Fprintf(w, "\nAUC, reduced vs not: gap %s (self-filed %s); Cook's rank score %s (self-filed %s)\n",
		aucText(lakeAUC(scored, gap, everyone)), aucText(lakeAUC(scored, gap, self)), aucText(lakeAUC(scored, rank, everyone)), aucText(lakeAUC(scored, rank, self)))
	return err
}

// aucText prints an AUC, or "-" when there was nothing to compare.
func aucText(a float64) string {
	if math.IsNaN(a) {
		return "-"
	}
	return fmt.Sprintf("%.3f", a)
}

func rate(n, d int) string {
	if d == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(d))
}

// lakeAUC is the chance a reduced complaint scores above one that wasn't
// (ties count half), among those keep admits.
func lakeAUC(scored []lakeScored, score func(lakeScored) float64, keep func(lakeScored) bool) float64 {
	var pos, neg []float64
	for _, s := range scored {
		if !keep(s) {
			continue
		}
		if s.reduced() {
			pos = append(pos, score(s))
		} else {
			neg = append(neg, score(s))
		}
	}
	if len(pos) == 0 || len(neg) == 0 {
		return math.NaN()
	}
	sort.Float64s(neg)
	var sum float64
	for _, p := range pos {
		lo := sort.SearchFloat64s(neg, p)
		hi := sort.Search(len(neg), func(i int) bool { return neg[i] > p })
		sum += float64(lo) + 0.5*float64(hi-lo)
	}
	return sum / float64(len(pos)*len(neg))
}

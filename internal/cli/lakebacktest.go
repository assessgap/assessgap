package cli

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"text/tabwriter"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/store"
)

// runLakeBacktest scores Lake County's Board of Review complaints for a year
// against the Lake comparison on that year's pre-Board roll: how often homes
// in each tier and gap bucket were reduced. It is what set Lake's tiers
// (comps.Lake), from 2023, 2024 and 2025 together (docs/methodology.md).
//
// It needs bor_appeal filled from the docket books, and the Data Extracts:
// a year's extract has that year's pre-Board roll (blue_*), the values the
// Board heard, and its characteristic records (res_char_year). Each home is
// compared on that roll (comps.LakePreBoard) and on the year's records.
//
// No extract is published for 2023, so for it -reconstruct rebuilds the
// pre-Board roll from the 2024 extract's 2023 final values, with each home
// on the year's docket set back to the value the docket says the Board
// heard, and -records 2024 compares on 2024's records.
func runLakeBacktest(ctx context.Context, env *Env, args []string) error {
	fs := newFlags(env, "lake-backtest", "[-db path] -year Y [-records Y] [-reconstruct]")
	path := fs.String("db", DefaultLakeDB, "Lake County database with bor_appeal and the Data Extracts")
	year := fs.Int("year", 0, "the Board's tax year to score")
	records := fs.Int("records", 0, "the year whose characteristic records to compare on (from its Data Extract); 0 for the scored year's, -1 for today's GIS records")
	reconstruct := fs.Bool("reconstruct", false, "rebuild the year's pre-Board roll from its final values and the docket (for a year with no extract of its own)")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if *year == 0 {
		fs.Usage()
		return errUsage
	}
	if *records == 0 {
		*records = *year
	}
	if _, err := os.Stat(*path); err != nil {
		return errNoDB(*path)
	}
	var db *sql.DB
	var err error
	if *records > 0 {
		db, err = store.OpenRecords(*path, *records)
	} else {
		db, err = store.OpenEval(*path)
	}
	if err != nil {
		return err
	}
	defer db.Close()
	var notes []string
	if *records > 0 {
		notes = append(notes, fmt.Sprintf("Characteristics are the %d Data Extract's records (today's GIS record where it has none).", *records))
	} else {
		notes = append(notes, "Characteristics are today's GIS records.")
	}
	if *reconstruct {
		n, err := reconstructPreBoard(ctx, db, *year)
		if err != nil {
			return err
		}
		notes = append(notes, n...)
	}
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
	nonReporting := 0
	skipped := map[string]int{}
	const noPre = "no pre-Board value for the year (import that year's Data Extract, or -reconstruct)"
	for _, c := range cs {
		var pre bool
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) > 0 FROM assessment WHERE pin = ? AND year = ? AND mailed IS NOT NULL`, c.pin, *year).Scan(&pre); err != nil {
			return err
		}
		if !pre {
			skipped[noPre]++
			continue
		}
		r, err := e.Report(ctx, c.pin, *year)
		switch {
		case errors.Is(err, comps.ErrNotFound):
			skipped[noPre]++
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
		if county.NonReporting(r.Township) {
			nonReporting++
		}
	}
	if *records > 0 {
		notes = append(notes, fmt.Sprintf("%d of the %d scored homes are in the six townships the extract has no records for, so they are compared on today's GIS records.", nonReporting, len(scored)))
	}
	// The temp tables must still be the ones the run built: a replaced
	// connection would have scored on other data without an error.
	if *records > 0 {
		if err := store.CheckRecords(db, *records); err != nil {
			return err
		}
	}
	if *reconstruct {
		if _, err := db.ExecContext(ctx, `SELECT 1 FROM temp.assessment LIMIT 1`); err != nil {
			return fmt.Errorf("the reconstructed roll's connection was replaced: %w", err)
		}
	}
	return writeLakeBacktest(env.Stdout, *year, len(cs), notes, scored, skipped)
}

// reconstructPreBoard stands a TEMP assessment table in for main's (db must
// be one connection, store.OpenEval) with year's pre-Board roll rebuilt: each
// home's final value, and for a home on the year's docket the value the
// docket says the Board heard, its land as final (the Board's change put on
// the building). A docket home whose value can't be rebuilt (lines that
// disagree, no land on record, or the Board's change on land) has none, so
// it isn't scored. Where the database has the year's real pre-Board roll, the notes
// say how closely the rebuild matches it: the test of the method.
func reconstructPreBoard(ctx context.Context, db *sql.DB, year int) ([]string, error) {
	for _, q := range []string{
		`CREATE TEMP TABLE assessment AS SELECT * FROM main.assessment`,
		`CREATE UNIQUE INDEX temp.assessment_pk ON assessment(pin, year)`,
		`CREATE INDEX temp.assessment_year ON assessment(year, nbhd, class)`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			return nil, fmt.Errorf("reconstruct: %w", err)
		}
	}
	// Every home's final value first; then each docket home goes back to the
	// value the Board heard, or, where that can't be rebuilt, to no value at
	// all, so it is skipped rather than scored on its post-Board value.
	if _, err := db.ExecContext(ctx, `UPDATE temp.assessment SET mailed = board, mailed_bldg = board_bldg, mailed_land = board_land WHERE year = ?`, year); err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, `
UPDATE temp.assessment SET mailed = NULL, mailed_bldg = NULL, mailed_land = NULL
WHERE year = ? AND pin IN (SELECT pin FROM bor_appeal WHERE tax_year = ?)`, year, year); err != nil {
		return nil, err
	}
	// The docket's value is the total the Board heard. Land stays final, so a
	// value at or below the final land (a change the Board put on land, not
	// the building) can't be split and stays unset.
	res, err := db.ExecContext(ctx, `
UPDATE temp.assessment SET mailed = d.av_before, mailed_bldg = d.av_before - assessment.board_land, mailed_land = assessment.board_land
FROM (SELECT pin, MAX(av_before) av_before FROM bor_appeal WHERE tax_year = ? AND av_before > 0
      GROUP BY pin HAVING COUNT(DISTINCT av_before) = 1) d
WHERE assessment.pin = d.pin AND assessment.year = ? AND assessment.board_land IS NOT NULL AND d.av_before > assessment.board_land`, year, year)
	if err != nil {
		return nil, err
	}
	set, _ := res.RowsAffected()
	var unset int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM temp.assessment WHERE year = ? AND mailed IS NULL AND pin IN (SELECT pin FROM bor_appeal WHERE tax_year = ?)`,
		year, year).Scan(&unset); err != nil {
		return nil, err
	}
	notes := []string{fmt.Sprintf("Pre-Board roll reconstructed: the %d final values, with %d homes on the docket set back to the value the Board heard (land as final); %d docket homes couldn't be rebuilt and are left out.", year, set, unset)}
	var n, total, bldg, dn, dtotal, dbldg int
	err = db.QueryRowContext(ctx, `
SELECT COUNT(*), COALESCE(SUM(t.mailed = m.mailed), 0), COALESCE(SUM(abs(t.mailed_bldg - m.mailed_bldg) <= 1), 0),
       COALESCE(SUM(d.pin IS NOT NULL), 0), COALESCE(SUM(d.pin IS NOT NULL AND t.mailed = m.mailed), 0),
       COALESCE(SUM(d.pin IS NOT NULL AND abs(t.mailed_bldg - m.mailed_bldg) <= 1), 0)
FROM temp.assessment t JOIN main.assessment m ON m.pin = t.pin AND m.year = t.year
LEFT JOIN (SELECT DISTINCT pin FROM bor_appeal WHERE tax_year = ?) d ON d.pin = t.pin
WHERE t.year = ? AND m.mailed IS NOT NULL AND t.mailed IS NOT NULL`, year, year).Scan(&n, &total, &bldg, &dn, &dtotal, &dbldg)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		notes = append(notes, fmt.Sprintf("Against the extract's real pre-Board roll for %d: total equal for %s of %d homes and building within $1 for %s; on the docket, %s and %s of %d.",
			year, rate(total, n), n, rate(bldg, n), rate(dtotal, dn), rate(dbldg, dn), dn))
	}
	return notes, nil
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
// robustness check advised (one agent case covered 316 PINs). A PIN with two
// such cases in a year is scored once, on its first case.
func lakeComplaints(ctx context.Context, db *sql.DB, year int) ([]lakeComplaint, error) {
	rows, err := db.QueryContext(ctx, `
SELECT pin, agent, av_before, av_after FROM (
  SELECT pin, agent, av_before, av_after, ROW_NUMBER() OVER (PARTITION BY pin ORDER BY case_no) rn FROM bor_appeal
  WHERE tax_year = ? AND appeal_type = 'C' AND land_use LIKE '40%'
    AND case_no IN (SELECT case_no FROM bor_appeal WHERE tax_year = ? GROUP BY case_no HAVING COUNT(*) = 1))
WHERE rn = 1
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

// lakeCuts are the top-tier rules weighed when the tiers were set: a gap
// alone at four cut points, and the 10% gap with Cook's share rule (above
// three quarters of similar homes). Each also needs MinComps similar homes
// and 3 assessed lower, as the tier does.
var lakeCuts = []struct {
	name       string
	gap, share float64
}{
	{"gap 5% or more", 0.05, 0},
	{"gap 10% or more", 0.10, 0},
	{"gap 15% or more", 0.15, 0},
	{"gap 20% or more", 0.20, 0},
	{"gap 10% or more, above 3/4", 0.10, 0.75},
}

// lakeMinCell is the fewest complaints a cell may rest on before its rate is
// read as evidence; smaller cells are marked.
const lakeMinCell = 50

func writeLakeBacktest(w io.Writer, year, total int, notes []string, scored []lakeScored, skipped map[string]int) error {
	fmt.Fprintf(w, "Lake County Board of Review, tax year %d: %d single-PIN residential complaints, %d scored.\n", year, total, len(scored))
	for _, n := range notes {
		fmt.Fprintln(w, n)
	}
	fmt.Fprintln(w, "\"Reduced\" is a lower AV after the Board; \"no change\" also covers withdrawals and no-shows.")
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
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t\n", name, cell(all), rate(red, all), cell(self), rate(selfRed, self))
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
	fmt.Fprintln(tw, "\t\t\t\t\t")
	fmt.Fprintln(tw, "top tier if\tall\treduced\tself-filed\treduced\t")
	for _, c := range lakeCuts {
		top := func(s lakeScored) bool {
			return s.st.PctAboveMedian >= c.gap && s.st.ShareLower() >= c.share &&
				s.st.NumComps >= comps.Lake.Params.MinComps && s.st.CompsLower >= 3
		}
		row(c.name, top)
		row("  the rest", func(s lakeScored) bool { return !top(s) })
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(w, "\n* fewer than %d complaints: too few to read as evidence.\n", lakeMinCell)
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

// cell prints a count, starred when it is too small to read as evidence.
func cell(n int) string {
	if n < lakeMinCell {
		return fmt.Sprintf("%d*", n)
	}
	return fmt.Sprint(n)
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

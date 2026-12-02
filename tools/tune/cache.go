package main

import (
	"context"
	"database/sql"
	"encoding/gob"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/assessgap/assessgap/internal/comps"
)

// Tuning years and the held-out year. The holdout's appeals and pools are
// written to a separate file that only the holdout command opens.
var (
	tuneYears    = []int{2023, 2024}
	holdoutYears = []int{2025}
)

// Appeal is one PIN-year decided by the Board of Review, with everything the
// tuning needs that was on record before the Board's decision. Won and Cut
// are the outcome: they are only ever used as labels, never as features.
type Appeal struct {
	PIN  string
	Year int
	Nbhd string // the year's Assessor neighborhood (as a report uses)
	Town string // township code: the neighborhood's first two digits
	Pro  bool   // filed by the homeowner
	Won  bool   // label: any Board reduction
	Cut  float64

	Subj   int // index of the subject in its pool (latest records), -1 if a report would be unsupported
	Subj25 int // the same in the pool built from 2025 records

	District string // Board of Review district (the parcel universe's, today's map)

	// Context, all known before the Board decides tax year Year.
	Mailed, Certified float64 // the Assessor's values for Year: the Board starts from Certified
	PriorFinal        float64 // final (Board) total for Year-1, 0 if none
	PriorAppeals      int     // Board appeals on this PIN in Year-2..Year-1
	PriorWins         int     // of those, reductions
	NbhdN, NbhdWins   int     // pro se appeals in Year-2..Year-1 by homes in this Year's neighborhood
	Triad             string  // 1 City, 2 North, 3 South
}

// Dataset is a cached set of appeals and their neighborhoods' pools.
type Dataset struct {
	Years   []int
	Appeals []Appeal
	Pools   map[string][]comps.Home // key poolKey(nbhd, year); latest characteristic records
	Pools25 map[string][]comps.Home // the same pools from 2025 records
	// Sales of homes in the pools, per tax year: arm's-length sales (the
	// build's filters) dated on or after January 1 of Year-3 and before
	// January 1 of Year, the lien date. Newest first.
	Sales map[int]map[string][]SaleRec

	levelsOnce sync.Once // saleLevels, computed on first use (not cached on disk)
	levels     map[int]map[string]homeSale
}

// SaleRec is one recorded sale.
type SaleRec struct {
	Date  string // YYYY-MM-DD
	Price float64
}

func poolKey(nbhd string, year int) string { return fmt.Sprintf("%s/%d", nbhd, year) }

// pool returns the appeal's pool from the given records and the subject's
// index in it (-1: unsupported).
func (d *Dataset) pool(a Appeal, records int) ([]comps.Home, int) {
	if records == records2025 {
		return d.Pools25[poolKey(a.Nbhd, a.Year)], a.Subj25
	}
	return d.Pools[poolKey(a.Nbhd, a.Year)], a.Subj
}

// appealsSQL mirrors the backtest's (internal/cli/eval.go backtestSQL): one row
// per PIN and tax year, any decrease is a win, pro se if any filing was.
// The joins add the year's Assessor values and the prior year's final value.
var appealsSQL = `
SELECT b.pin, b.tax_year,
       MAX(b.result = 'Decrease'),
       MAX(b.pro_se),
       MAX(CASE WHEN b.result = 'Decrease' AND b.av_before > 0
                THEN (b.av_before - b.av_after) / b.av_before END),
       COALESCE(a.nbhd, ''), COALESCE(a.mailed, 0), COALESCE(a.certified, 0),
       COALESCE(pa.board, pa.certified, 0)
FROM bor_appeal b
LEFT JOIN assessment a  ON a.pin = b.pin AND a.year = b.tax_year
LEFT JOIN assessment pa ON pa.pin = b.pin AND pa.year = b.tax_year - 1
WHERE b.tax_year = ?
  AND substr(b.class, 1, 3) IN ('` + strings.Join(comps.ScopeClasses(), "','") + `')
  AND b.result IN ('Decrease', 'No Change')
GROUP BY b.pin, b.tax_year
ORDER BY b.pin`

// priorSQL lists every Board appeal on any class in two earlier tax years.
const priorSQL = `
SELECT pin, tax_year, MAX(result = 'Decrease')
FROM bor_appeal WHERE tax_year IN (?, ?)
GROUP BY pin, tax_year`

// nbhdHistorySQL counts pro se in-scope decided appeals in two earlier tax
// years, grouped by the neighborhood each home is in for the target year.
var nbhdHistorySQL = `
SELECT a.nbhd, COUNT(*), SUM(h.won)
FROM (SELECT pin, MAX(result = 'Decrease') AS won
      FROM bor_appeal
      WHERE tax_year IN (?, ?) AND pro_se = 1
        AND substr(class, 1, 3) IN ('` + strings.Join(comps.ScopeClasses(), "','") + `')
        AND result IN ('Decrease', 'No Change')
      GROUP BY pin, tax_year) h
JOIN assessment a ON a.pin = h.pin AND a.year = ?
GROUP BY a.nbhd`

const triadSQL = `SELECT DISTINCT township_code, triad_code FROM raw_parcel_universe`

const districtSQL = `SELECT pin, COALESCE(cook_board_of_review_district_num, '') FROM raw_parcel_universe`

// salesWindowSQL reads the sales a tax year may use: dated on or after
// January 1 of Y-3 and strictly before January 1 of Y, the lien date. It is
// the only query in the tool that reads sales; nothing reads raw_sales.
const salesWindowSQL = `
SELECT pin, sale_date, price FROM sale
WHERE sale_date >= ? AND sale_date < ?
ORDER BY pin, sale_date DESC, price`

// saleWindow is the first date a tax year may use and the first it may not.
func saleWindow(y int) (from, until string) {
	return fmt.Sprintf("%04d-01-01", y-3), fmt.Sprintf("%04d-01-01", y)
}

// prep writes the tuning cache (2023–2024) and the held-out year's cache.
// holdoutYear is 2025, or a tuning year for a dry run of the holdout command.
// A database without the held-out year's appeals (the blinded copy) gets no
// holdout file, and that is not an error.
func prep(ctx context.Context, dbPath, dir string, holdoutYear int) error {
	for _, y := range tuneYears {
		for _, h := range holdoutYears {
			if y == h {
				return fmt.Errorf("tuning years include the held-out year %d", h)
			}
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	db, err := openRecords(ctx, dbPath, recordsLatest)
	if err != nil {
		return err
	}
	defer db.Close()
	db25, err := openRecords(ctx, dbPath, records2025)
	if err != nil {
		return err
	}
	defer db25.Close()
	e, e25 := comps.New(db), comps.New(db25)
	e.CachePools, e25.CachePools = false, false

	districts := map[string]string{}
	if err := eachRow(ctx, db, districtSQL, nil, func(rows *sql.Rows) error {
		var pin, dist string
		if err := rows.Scan(&pin, &dist); err != nil {
			return err
		}
		districts[pin] = dist
		return nil
	}); err != nil {
		return err
	}
	triads := map[string]string{}
	if err := eachRow(ctx, db, triadSQL, nil, func(rows *sql.Rows) error {
		var t, c sql.NullString
		if err := rows.Scan(&t, &c); err != nil {
			return err
		}
		triads[t.String] = c.String
		return nil
	}); err != nil {
		return err
	}

	for _, set := range []struct {
		file  string
		years []int
	}{{"tune.gob", tuneYears}, {"holdout.gob", []int{holdoutYear}}} {
		d := &Dataset{Years: set.years, Pools: map[string][]comps.Home{}, Pools25: map[string][]comps.Home{},
			Sales: map[int]map[string][]SaleRec{}}
		for _, y := range set.years {
			as, err := loadYear(ctx, db, y)
			if err != nil {
				return fmt.Errorf("appeals %d: %w", y, err)
			}
			for i := range as {
				as[i].Triad = triads[as[i].Town]
				as[i].District = districts[as[i].PIN]
			}
			d.Appeals = append(d.Appeals, as...)
		}
		path := filepath.Join(dir, set.file)
		if len(d.Appeals) == 0 {
			// The blinded database has no 2025 appeals: say so, write nothing.
			log.Printf("%s: no appeals for %v in this database; not written", set.file, set.years)
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			continue
		}
		// Pools: one query per neighborhood-year, through the engine's own loader.
		for i := range d.Appeals {
			a := &d.Appeals[i]
			a.Subj, a.Subj25 = -1, -1
			if a.Nbhd == "" {
				continue
			}
			k := poolKey(a.Nbhd, a.Year)
			if _, ok := d.Pools[k]; !ok {
				if d.Pools[k], err = e.Pool(ctx, a.Nbhd, a.Year); err != nil {
					return err
				}
				if d.Pools25[k], err = e25.Pool(ctx, a.Nbhd, a.Year); err != nil {
					return err
				}
			}
			a.Subj = subjectIndex(d.Pools[k], a.PIN)
			a.Subj25 = subjectIndex(d.Pools25[k], a.PIN)
		}
		nSales := 0
		for _, y := range set.years {
			if d.Sales[y], err = loadSales(ctx, db, d, y); err != nil {
				return err
			}
			nSales += len(d.Sales[y])
		}
		if err := save(path, d); err != nil {
			return err
		}
		log.Printf("%s: %d appeals, %d pools, %d pool homes with a sale in the window", set.file, len(d.Appeals), len(d.Pools), nSales)
	}
	return nil
}

// loadSales returns, for tax year y, the sales in its window of every home
// in that year's pools (either records).
func loadSales(ctx context.Context, db *sql.DB, d *Dataset, y int) (map[string][]SaleRec, error) {
	inPool := map[string]bool{}
	suffix := fmt.Sprintf("/%d", y)
	for k, p := range d.Pools {
		if !strings.HasSuffix(k, suffix) {
			continue
		}
		for _, h := range p {
			inPool[h.PIN] = true
		}
		for _, h := range d.Pools25[k] {
			inPool[h.PIN] = true
		}
	}
	from, until := saleWindow(y)
	out := map[string][]SaleRec{}
	err := eachRow(ctx, db, salesWindowSQL, []any{from, until}, func(rows *sql.Rows) error {
		var pin string
		var s SaleRec
		if err := rows.Scan(&pin, &s.Date, &s.Price); err != nil {
			return err
		}
		// The query bounds the dates; this repeats the check in Go so a
		// malformed date can't let a later sale in through string order.
		if len(s.Date) != 10 || s.Date < from || s.Date >= until {
			return fmt.Errorf("sale %s on %q is outside %s..%s", pin, s.Date, from, until)
		}
		if inPool[pin] {
			out[pin] = append(out[pin], s)
		}
		return nil
	})
	return out, err
}

// subjectIndex finds a supported subject in its pool. The pool holds every
// in-scope home with characteristics, so a subject missing from it is out of
// scope or has no characteristics; the other checks are the report's own
// (comps.unsupported): one building, square footage, an AV and a split.
func subjectIndex(pool []comps.Home, pin string) int {
	for i, h := range pool {
		if h.PIN == pin {
			if h.NumCards == 1 && h.BldgSF > 0 && h.AV > 0 && h.HasSplit {
				return i
			}
			return -1
		}
	}
	return -1
}

// eachRow runs q and calls fn for every row.
func eachRow(ctx context.Context, db *sql.DB, q string, args []any, fn func(*sql.Rows) error) error {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func loadYear(ctx context.Context, db *sql.DB, y int) ([]Appeal, error) {
	var as []Appeal
	if err := eachRow(ctx, db, appealsSQL, []any{y}, func(rows *sql.Rows) error {
		var a Appeal
		var cut sql.NullFloat64
		if err := rows.Scan(&a.PIN, &a.Year, &a.Won, &a.Pro, &cut, &a.Nbhd, &a.Mailed, &a.Certified, &a.PriorFinal); err != nil {
			return err
		}
		a.Cut = math.NaN()
		if cut.Valid {
			a.Cut = cut.Float64
		}
		if len(a.Nbhd) >= 2 {
			a.Town = a.Nbhd[:2]
		}
		as = append(as, a)
		return nil
	}); err != nil {
		return nil, err
	}

	// Earlier appeals on the same PIN (decided before this year's).
	type py struct {
		n, wins int
	}
	prior := map[string]py{}
	if err := eachRow(ctx, db, priorSQL, []any{y - 2, y - 1}, func(rows *sql.Rows) error {
		var pin string
		var yr, won int
		if err := rows.Scan(&pin, &yr, &won); err != nil {
			return err
		}
		p := prior[pin]
		p.n++
		p.wins += won
		prior[pin] = p
		return nil
	}); err != nil {
		return nil, err
	}

	hist := map[string][2]int{}
	if err := eachRow(ctx, db, nbhdHistorySQL, []any{y - 2, y - 1, y}, func(rows *sql.Rows) error {
		var nb sql.NullString
		var n, w int
		if err := rows.Scan(&nb, &n, &w); err != nil {
			return err
		}
		hist[nb.String] = [2]int{n, w}
		return nil
	}); err != nil {
		return nil, err
	}

	for i := range as {
		a := &as[i]
		p := prior[a.PIN]
		a.PriorAppeals, a.PriorWins = p.n, p.wins
		h := hist[a.Nbhd]
		a.NbhdN, a.NbhdWins = h[0], h[1]
	}
	sort.Slice(as, func(i, j int) bool { return as[i].PIN < as[j].PIN })
	return as, nil
}

func save(path string, d *Dataset) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := gob.NewEncoder(f).Encode(d); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func load(path string) (*Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var d Dataset
	if err := gob.NewDecoder(f).Decode(&d); err != nil {
		return nil, err
	}
	return &d, nil
}

// loadTuning opens only the tuning file and refuses one that holds a
// held-out year, so no search command can see the holdout.
func loadTuning(dir string) (*Dataset, error) {
	d, err := load(filepath.Join(dir, "tune.gob"))
	if err != nil {
		return nil, err
	}
	for _, a := range d.Appeals {
		for _, h := range holdoutYears {
			if a.Year == h {
				return nil, fmt.Errorf("tune.gob holds a held-out year (%d)", h)
			}
		}
	}
	return d, nil
}

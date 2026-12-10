package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/assessgap/assessgap/internal/lakeingest"
	"github.com/assessgap/assessgap/internal/store"
)

// DefaultLakeDB is Lake County's database (docs/design/multi-county.md: one
// database per county).
const DefaultLakeDB = "data/lake.db"

// lakeSteps are the db steps for Lake County, listed in dbUsage.
const lakeUsage = `
Lake County, IL (its own database, default ` + DefaultLakeDB + `):
  lake-sync     lake-fetch, lake-load and lake-build in one go
  lake-fetch    download the county GIS layer's homes into <raw>/lake_gis/ (about 225 requests)
  lake-load     (re)build raw_lake_* tables from downloaded pages
  lake-build    turn raw_lake_* tables into the typed tables
  lake-validate compare a freshly built lake.db with the one in service
  import-lake-extract  read the county Data Extract (.xlsx, downloaded by hand) before lake-build
  import-lake-docket   read a Board of Review docket book (PDF, downloaded by hand) before lake-build; no names are kept`

func runLakeDB(ctx context.Context, env *Env, step string, args []string) error {
	switch step {
	case "lake-sync", "lake-fetch", "lake-load":
		return lakePipeline(ctx, env, step, args)
	case "lake-build":
		return lakeBuild(ctx, env, args)
	case "lake-validate":
		return lakeValidate(ctx, env, args)
	case "import-lake-extract":
		return lakeExtract(ctx, env, args)
	case "import-lake-docket":
		return lakeDocket(ctx, env, args)
	}
	return errUsage
}

func lakePipeline(ctx context.Context, env *Env, step string, args []string) error {
	fl := newFlags(env, "db "+step, "[-raw dir] [-db path] [-roll-year Y] [-max-requests N]")
	rawDir := fl.String("raw", "data/raw-lake", "directory for downloaded pages; fetch needs a fresh one")
	path := fl.String("db", DefaultLakeDB, "database to load into")
	roll := fl.Int("roll-year", lakeingest.RollYear, "the GIS layer's current roll year (its _assyr values; checked "+lakeingest.RollYearAsOf+")")
	maxReq := fl.Int("max-requests", 300, "most requests the fetch may make")
	delay := fl.Duration("delay", 500*time.Millisecond, "pause between requests")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	logf := logger(env)
	if step == "lake-fetch" || step == "lake-sync" {
		if _, err := lakeingest.Fetch(ctx, *rawDir, lakeingest.FetchOptions{RollYear: *roll, MaxRequests: *maxReq, Delay: *delay, Log: logf}); err != nil {
			return err
		}
	}
	if step == "lake-fetch" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(*path), 0o755); err != nil {
		return err
	}
	db, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := lakeingest.Load(db, *rawDir, logf); err != nil {
		return err
	}
	if step == "lake-load" {
		return nil
	}
	if err := lakeingest.Build(ctx, db, logf); err != nil {
		return err
	}
	return lakeCounts(ctx, env, *path)
}

func lakeBuild(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db lake-build", "[-db path]")
	path := fl.String("db", DefaultLakeDB, "database holding raw_lake_* tables")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	if _, err := os.Stat(*path); err != nil {
		return err // store.Open would silently create an empty database
	}
	db, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := lakeingest.Build(ctx, db, logger(env)); err != nil {
		return err
	}
	return lakeCounts(ctx, env, *path)
}

func lakeCounts(ctx context.Context, env *Env, path string) error {
	db, err := store.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	s, err := lakeingest.Take(ctx, db)
	if err != nil {
		return err
	}
	fmt.Fprint(env.Stderr, lakeingest.Summary(nil, s))
	logger(env)("database ready: %s", path)
	return nil
}

// lakeExtract reads the Data Extract workbook. The county serves it behind a
// browser check, so it is downloaded by hand once a year and never fetched.
func lakeExtract(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db import-lake-extract", "-file LAKE_COUNTY.xlsx [-db path]")
	file := fl.String("file", "", "the county-wide Data Extract workbook, downloaded by hand")
	path := fl.String("db", DefaultLakeDB, "database to load into (after lake-load)")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	if *file == "" {
		fl.Usage()
		return errUsage
	}
	if _, err := os.Stat(*path); err != nil {
		return err
	}
	db, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = lakeingest.ImportExtract(ctx, db, *file, logger(env))
	return err
}

// lakeDocket reads a Board of Review docket book: the year's appeals, one
// line per PIN, for the backtest. Like the extract, it is downloaded by hand.
// Appellant and agent names are never kept: only whether an agent is listed.
func lakeDocket(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db import-lake-docket", "-file BOOK.pdf -year Y [-db path]")
	file := fl.String("file", "", "the Board's docket book for a tax year (PDF), downloaded by hand")
	year := fl.Int("year", 0, "the book's tax year")
	path := fl.String("db", DefaultLakeDB, "database to load into (after lake-load)")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	if *file == "" || *year < 2000 {
		fl.Usage()
		return errUsage
	}
	if _, err := os.Stat(*path); err != nil {
		return err
	}
	db, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = lakeingest.ImportDocket(ctx, db, *file, *year, logger(env))
	return err
}

// lakeValidate is db validate for Lake: it refuses a new lake.db that lost
// rows, coverage or its roll year.
func lakeValidate(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db lake-validate", "-old OLD.db -new NEW.db [-max-shrink 0.02]")
	oldPath := fl.String("old", DefaultLakeDB, "database currently in service")
	newPath := fl.String("new", DefaultLakeDB+".new", "freshly built database")
	maxShrink := fl.Float64("max-shrink", 0.02, "largest allowed drop in any table's row count (fraction)")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	cur, err := openExisting(*newPath)
	if err != nil {
		return err
	}
	defer cur.Close()
	newSnap, err := lakeingest.Take(ctx, cur)
	if err != nil {
		return fmt.Errorf("%s: %w", *newPath, err)
	}
	var oldSnap *lakeingest.Snapshot
	old, err := openExisting(*oldPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		logger(env)("no current database at %s; first build, skipping comparisons", *oldPath)
	case err != nil:
		return err
	default:
		defer old.Close()
		s, err := lakeingest.Take(ctx, old)
		if err != nil {
			return fmt.Errorf("%s: %w", *oldPath, err)
		}
		oldSnap = &s
	}
	fmt.Fprint(env.Stdout, lakeingest.Summary(oldSnap, newSnap))
	if problems := lakeingest.Check(oldSnap, newSnap, *maxShrink); len(problems) > 0 {
		for _, p := range problems {
			logger(env)("FAIL %s", p)
		}
		return fmt.Errorf("%d validation problem(s); not swapping", len(problems))
	}
	fmt.Fprintln(env.Stdout, "validation: ok")
	return nil
}

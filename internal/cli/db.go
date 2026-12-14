package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/assessgap/assessgap/core/ingest"
	"github.com/assessgap/assessgap/core/refresh"
	"github.com/assessgap/assessgap/core/store"
	"github.com/assessgap/assessgap/internal/web"
)

const dbUsage = `usage: assessgap db <step> [flags]

Steps:
  sync      fetch, load and build in one go (what you usually want)
  fetch     download dataset pages into <data>/raw/<dataset>/
  load      (re)build raw_<dataset> tables from downloaded pages
  ptaxsim   copy the homeowner exemptions from a downloaded PTAXSIM database (before build)
  build     turn raw_* tables into the typed, indexed tables the engine reads
  validate  compare a freshly built database with the one in service (ops/refresh.sh)
  finalize  checkpoint and switch a built database to a single file (ops/refresh.sh)
  serving-tables  list the tables the website reads (ops/deploy/sync-data.sh ships them)
  build-info      print a database's build record (which build, county, years, core) as JSON

` + lakeUsage + `

Run "assessgap db <step> -h" for its flags.`

func runDB(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
		fmt.Fprintln(env.Stderr, dbUsage)
		if len(args) == 0 {
			return errUsage
		}
		return nil
	}
	step, args := args[0], args[1:]
	switch step {
	case "sync", "fetch", "load":
		return dbPipeline(ctx, env, step, args)
	case "ptaxsim":
		return dbPTAXSIM(ctx, env, args)
	case "build":
		return dbBuild(ctx, env, args)
	case "validate":
		return dbValidate(ctx, env, args)
	case "finalize":
		return dbFinalize(ctx, env, args)
	case "serving-tables":
		return dbServingTables(ctx, env, args)
	case "build-info":
		return dbBuildInfo(ctx, env, args)
	case "lake-sync", "lake-fetch", "lake-load", "lake-build", "lake-validate", "import-lake-extract", "import-lake-docket":
		return runLakeDB(ctx, env, step, args)
	}
	fmt.Fprintf(env.Stderr, "unknown step %q\n\n%s\n", step, dbUsage)
	return errUsage
}

func logger(env *Env) func(string, ...any) {
	l := log.New(env.Stderr, "", log.LstdFlags)
	return l.Printf
}

// dbPipeline runs fetch, load, or (sync) fetch + load + build.
func dbPipeline(ctx context.Context, env *Env, step string, args []string) error {
	fl := newFlags(env, "db "+step, "[-data dir] [-raw dir] [-db path] [-pin-prefix P] [dataset...]")
	dataDir := fl.String("data", "data", "data directory")
	rawFlag := fl.String("raw", "", "directory for downloaded pages (default <data>/raw). Fetch skips pages already there, so use a fresh dir for a refresh")
	dbFlag := fl.String("db", "", "database to load into (default <data>/cook.db)")
	pageSize := fl.Int("page", 50000, "rows per request")
	pinPrefix := fl.String("pin-prefix", "", "only rows whose PIN starts with this (for small samples)")
	names, err := parseArgs(fl, args)
	if err != nil {
		return err
	}
	sel, err := ingest.Select(names, *pinPrefix)
	if err != nil {
		return &exitError{2, err.Error()}
	}
	rawDir, path := *rawFlag, *dbFlag
	if rawDir == "" {
		rawDir = filepath.Join(*dataDir, "raw")
	}
	if path == "" {
		path = filepath.Join(*dataDir, "cook.db")
	}
	logf := logger(env)

	if step == "fetch" || step == "sync" {
		if err := ingest.Fetch(ctx, ingest.NewClient(*pageSize, logf), sel, rawDir, logf); err != nil {
			return err
		}
	}
	if step == "fetch" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	db, err := store.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := ingest.Load(db, sel, rawDir, logf); err != nil {
		return err
	}
	// The test fixture keeps PTAXSIM's raw tables as pages too, so
	// "db load -raw testdata/fixture" gives the whole fixture. A real download
	// has none: there "db ptaxsim" fills them from the PTAXSIM file.
	if _, err := os.Stat(filepath.Join(rawDir, ingest.PTAXSIM[0].Name)); err == nil && len(names) == 0 {
		if err := ingest.Load(db, ingest.PTAXSIM, rawDir, logf); err != nil {
			return err
		}
	}
	if step == "load" {
		return nil
	}
	if err := ingest.Build(ctx, db, logf); err != nil {
		return err
	}
	return logCounts(ctx, db, logf, path)
}

func dbBuild(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db build", "[-db path]")
	path := fl.String("db", DefaultDB, "database holding raw_* tables")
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
	logf := logger(env)
	if err := ingest.Build(ctx, db, logf); err != nil {
		return err
	}
	return logCounts(ctx, db, logf, *path)
}

// dbPTAXSIM copies the exemption columns from a PTAXSIM file into raw tables.
// The file is about 10 GB and changes once a year, so it is downloaded by hand
// (see ingest.PTAXSIMURL), not by fetch.
func dbPTAXSIM(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db ptaxsim", "-src ptaxsim.db [-downloaded YYYY-MM-DD] [-db path]")
	src := fl.String("src", "", "decompressed PTAXSIM database (opened read-only); download: "+ingest.PTAXSIMURL)
	downloaded := fl.String("downloaded", "", "date the file was downloaded (default: its modification date)")
	path := fl.String("db", DefaultDB, "database to load into")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	if *src == "" {
		fl.Usage()
		return errUsage
	}
	fi, err := os.Stat(*src)
	if err != nil {
		return err
	}
	if *downloaded == "" {
		*downloaded = fi.ModTime().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", *downloaded); err != nil {
		return &exitError{2, "-downloaded: want YYYY-MM-DD"}
	}
	if _, err := os.Stat(*path); err != nil {
		return err // load the Socrata datasets first; store.Open would create an empty file
	}
	db, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	return ingest.ImportPTAXSIM(ctx, db, *src, *downloaded, logger(env))
}

func logCounts(ctx context.Context, db *sql.DB, logf func(string, ...any), path string) error {
	n, err := ingest.Counts(ctx, db)
	if err != nil {
		return err
	}
	for _, t := range ingest.Tables {
		logf("%-16s %d rows", t, n[t])
	}
	logf("database ready: %s", path)
	return nil
}

// dbValidate compares row counts and the latest assessment year of a new
// database with the one in service, and fails if the new one must not
// replace it. A missing -old file means a first build: only the non-empty
// rule applies.
func dbValidate(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db validate", "-old OLD.db -new NEW.db [-max-shrink 0.02]")
	oldPath := fl.String("old", DefaultDB, "database currently in service")
	newPath := fl.String("new", DefaultDB+".new", "freshly built database")
	maxShrink := fl.Float64("max-shrink", 0.02, "largest allowed drop in any table's row count (fraction)")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	cur, err := openExisting(*newPath)
	if err != nil {
		return err
	}
	defer cur.Close()
	if err := refresh.QuickCheck(ctx, cur); err != nil {
		return fmt.Errorf("%s: %w", *newPath, err)
	}
	newSnap, err := refresh.Take(ctx, cur)
	if err != nil {
		return fmt.Errorf("%s: %w", *newPath, err)
	}

	logf := logger(env)
	var oldSnap *refresh.Snapshot
	old, err := openExisting(*oldPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		logf("no current database at %s; first build, skipping comparisons", *oldPath)
	case err != nil:
		return err
	default:
		defer old.Close()
		s, err := refresh.Take(ctx, old)
		if err != nil {
			return fmt.Errorf("%s: %w", *oldPath, err)
		}
		oldSnap = &s
	}

	fmt.Fprint(env.Stdout, refresh.Summary(oldSnap, newSnap))
	if oldSnap != nil {
		sc, err := refresh.CertifiedSince(ctx, old, cur, newSnap.LatestYear)
		if err != nil {
			return fmt.Errorf("stage change: %w", err)
		}
		fmt.Fprintln(env.Stdout, sc)
	}
	if problems := refresh.Check(oldSnap, newSnap, *maxShrink); len(problems) > 0 {
		for _, p := range problems {
			logf("FAIL %s", p)
		}
		return fmt.Errorf("%d validation problem(s); not swapping", len(problems))
	}
	fmt.Fprintln(env.Stdout, "validation: ok")
	return nil
}

// dbFinalize checkpoints the WAL and switches to rollback journaling, so the
// file can be renamed into place without -wal/-shm companions.
func dbFinalize(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db finalize", "-db NEW.db")
	path := fl.String("db", DefaultDB+".new", "database to finalize")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	if _, err := os.Stat(*path); err != nil {
		return err
	}
	db, err := store.Open(*path)
	if err != nil {
		return err
	}
	if err := refresh.Finalize(ctx, db); err != nil {
		db.Close()
		return err
	}
	return db.Close()
}

// dbServingTables prints web.ServingTables, one per line, for
// ops/deploy/sync-data.sh. With -check it prints nothing and fails unless
// the database has every one of them.
func dbServingTables(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db serving-tables", "[-county cook|lake] [-check DB]")
	check := fl.String("check", "", "database that must hold every serving table")
	cnty := fl.String("county", "cook", "the county whose tables: cook, or lake (hidden until launch)")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	tables, missing := web.ServingTables, web.MissingTables
	switch *cnty {
	case "cook":
		// Shipped too; -check doesn't require them.
		tables = append(slices.Clip(tables), web.OptionalServingTables...)
	case "lake":
		tables, missing = append(slices.Clip(web.LakeServingTables), web.LakeOptionalServingTables...), web.MissingLakeTables
	default:
		return &exitError{2, "-county: cook or lake"}
	}
	if *check == "" {
		for _, t := range tables {
			fmt.Fprintln(env.Stdout, t)
		}
		return nil
	}
	db, err := openExisting(*check)
	if err != nil {
		return err
	}
	defer db.Close()
	gone, err := missing(ctx, db)
	if err != nil {
		return err
	}
	if len(gone) > 0 {
		return fmt.Errorf("%s lacks tables the website reads: %s", *check, strings.Join(gone, ", "))
	}
	return nil
}

// dbBuildInfo prints the database's build record (store.BuildInfo) as JSON,
// for ops/deploy/sync-data.sh's log. It exits 3 on a database built before
// builds recorded one.
func dbBuildInfo(ctx context.Context, env *Env, args []string) error {
	fl := newFlags(env, "db build-info", "[-db path]")
	path := fl.String("db", DefaultDB, "database")
	if _, err := parseArgs(fl, args); err != nil {
		return err
	}
	db, err := openExisting(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	b, err := store.ReadBuildInfo(ctx, db)
	if errors.Is(err, store.ErrNoBuildInfo) {
		// Its own status, so sync-data.sh can warn on this and stop on any
		// other failure.
		return &exitError{3, fmt.Sprintf("%s: %v", *path, err)}
	}
	if err != nil {
		return fmt.Errorf("%s: %w", *path, err)
	}
	enc := json.NewEncoder(env.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(b)
}

// openExisting opens a database read-only, failing (with fs.ErrNotExist)
// when the file is missing instead of creating an empty one.
func openExisting(path string) (*sql.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	return store.OpenReadOnly(path)
}

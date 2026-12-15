package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/assessgap/assessgap/core"
)

// BuildInfo identifies one build of a county database: which build, of which
// county, from which years, made when and by which code. The build writes it
// (ingest.Build, lakeingest.Build) into the build_info table, which ships
// inside the serving database, so another app reading the same file can
// record exactly which data its figures came from.
type BuildInfo struct {
	// ID is random and new for every build: two files with the same ID are
	// copies of one build.
	ID string `json:"id"`
	// County is the county's key, its URL path without the slash:
	// "il/cook", "il/lake".
	County string `json:"county"`
	// FirstYear and LastYear are the assessment table's years.
	FirstYear int `json:"first_year"`
	LastYear  int `json:"last_year"`
	// BuiltAt is when the build finished, in UTC to the second.
	BuiltAt time.Time `json:"built_at"`
	// Core is the core that built it (core.Version).
	Core core.Info `json:"core"`
}

// BuildInfoTable is the table BuildInfo lives in. It ships with each
// county's serving tables.
const BuildInfoTable = "build_info"

// ErrNoBuildInfo means a database has no build_info table, or an empty one:
// it was built before builds recorded it.
var ErrNoBuildInfo = errors.New("the database records no build information")

// One row, enforced by the key.
const buildInfoSchema = `
CREATE TABLE build_info (
  one            INTEGER PRIMARY KEY CHECK (one = 1),
  build_id       TEXT NOT NULL,
  county         TEXT NOT NULL,
  first_year     INTEGER NOT NULL,
  last_year      INTEGER NOT NULL,
  built_at       TEXT NOT NULL,  -- RFC 3339, UTC
  core_tree      TEXT NOT NULL,  -- core.Info.Tree
  core_module    TEXT NOT NULL,  -- core.Info.Module
  builder_commit TEXT NOT NULL,  -- core.Info.Revision, '' when unknown
  builder_modified INTEGER NOT NULL
)`

// StampBuild records a new build of county in db, replacing any earlier
// record: a fresh ID, now, this binary's core, and the assessment table's
// years. A build calls it last, once every table is in place.
func StampBuild(ctx context.Context, db *sql.DB, county string) (BuildInfo, error) {
	b := BuildInfo{ID: rand.Text(), County: county, BuiltAt: time.Now().UTC().Truncate(time.Second), Core: core.Version()}
	var first, last sql.NullInt64
	if err := db.QueryRowContext(ctx, `SELECT MIN(year), MAX(year) FROM assessment`).Scan(&first, &last); err != nil {
		return b, fmt.Errorf("build_info: assessment years: %w", err)
	}
	b.FirstYear, b.LastYear = int(first.Int64), int(last.Int64)
	return b, WriteBuildInfo(ctx, db, b)
}

// WriteBuildInfo replaces db's build_info with b. Builds call StampBuild; the
// test fixture calls this to give its databases fixed values.
func WriteBuildInfo(ctx context.Context, db *sql.DB, b BuildInfo) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS build_info`); err != nil {
		return fmt.Errorf("build_info: %w", err)
	}
	if _, err := tx.ExecContext(ctx, buildInfoSchema); err != nil {
		return fmt.Errorf("build_info: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO build_info VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.County, b.FirstYear, b.LastYear, b.BuiltAt.UTC().Format(time.RFC3339),
		b.Core.Tree, b.Core.Module, b.Core.Revision, b.Core.Modified)
	if err != nil {
		return fmt.Errorf("build_info: %w", err)
	}
	return tx.Commit()
}

// ReadBuildInfo returns db's build record, or ErrNoBuildInfo for a database
// built before builds recorded one.
func ReadBuildInfo(ctx context.Context, db *sql.DB) (BuildInfo, error) {
	var b BuildInfo
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'build_info'`).Scan(&n); err != nil {
		return b, err
	}
	if n == 0 {
		return b, ErrNoBuildInfo
	}
	var at string
	err := db.QueryRowContext(ctx, `SELECT build_id, county, first_year, last_year, built_at,
		core_tree, core_module, builder_commit, builder_modified FROM build_info`).
		Scan(&b.ID, &b.County, &b.FirstYear, &b.LastYear, &at, &b.Core.Tree, &b.Core.Module, &b.Core.Revision, &b.Core.Modified)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrNoBuildInfo
	}
	if err != nil {
		return b, fmt.Errorf("build_info: %w", err)
	}
	if b.BuiltAt, err = time.Parse(time.RFC3339, at); err != nil {
		return b, fmt.Errorf("build_info: built_at: %w", err)
	}
	return b, nil
}

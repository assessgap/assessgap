package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/assessgap/assessgap/internal/ingest"
)

// Characteristic records. The build keeps one res_char row per PIN from the
// latest year the Assessor publishes (2026 today), and every appeal year was
// scored with it. An appeal that got a home's recorded size corrected then
// leaks the corrected size back into earlier years. The tool rebuilds
// res_char from 2025 records for every appeal year. (2025 was the earliest
// year in the database the 2026-12-02 run used. The county publishes records
// back to 1999; the build keeps them from 2023 since 2026-12-02, and
// assessgap backtest scores each year on its own.)
const (
	recordsLatest = 2026 // the build's res_char, as every run before 2026-12-02 used
	records2025   = 2025
)

// resCharStatements returns the build's own res_char statements, rewritten
// to fill a TEMP table from records no later than maxYear. The rewrite is
// textual and checked: if build.sql changes shape, this fails rather than
// quietly building something else.
func resCharStatements(maxYear int) ([]string, error) {
	var out []string
	for _, stmt := range ingest.SplitSQL(ingest.BuildSQL()) {
		switch {
		case strings.Contains(stmt, "DROP TABLE IF EXISTS res_char;"):
			// The TEMP table is new on its own connection.
		case strings.Contains(stmt, "CREATE TABLE res_char ("):
			out = append(out, strings.Replace(stmt, "CREATE TABLE res_char (", "CREATE TEMP TABLE res_char (", 1))
		case strings.Contains(stmt, "INSERT INTO res_char\n"): // not res_char_year
			const from = "SELECT pin, MAX(CAST(year AS REAL)) y FROM raw_res_chars WHERE CAST(year AS REAL) >= 2025 GROUP BY pin"
			if strings.Count(stmt, from) != 1 {
				return nil, fmt.Errorf("build.sql res_char statement changed shape: %q not found once", from)
			}
			to := fmt.Sprintf("SELECT pin, MAX(CAST(year AS REAL)) y FROM raw_res_chars WHERE CAST(year AS REAL) >= 2025 AND CAST(year AS REAL) <= %d GROUP BY pin", maxYear)
			out = append(out, strings.Replace(stmt, from, to, 1))
		}
	}
	if len(out) != 2 {
		return nil, fmt.Errorf("build.sql: found %d of the 2 res_char statements", len(out))
	}
	return out, nil
}

// openRecords opens the database read-only on a single connection and, for
// records other than the latest, builds a TEMP res_char from them. SQLite
// resolves an unqualified name to the TEMP table first, so the engine's own
// queries then read the chosen year's records without any change.
func openRecords(ctx context.Context, path string, records int) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=busy_timeout(5000)&_pragma=cache_size(-200000)&_pragma=mmap_size(1073741824)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // a TEMP table lives on one connection
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if records == recordsLatest {
		return db, nil
	}
	if err := buildTempResChar(ctx, db, records); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func buildTempResChar(ctx context.Context, db *sql.DB, maxYear int) error {
	stmts, err := resCharStatements(maxYear)
	if err != nil {
		return err
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("res_char from %d records: %w", maxYear, err)
		}
	}
	return nil
}

// recordsCheck rebuilds res_char through the rewrite with no effective cap
// and compares it with the build's table, row for row: the rewrite must
// reproduce the build exactly before its 2025 version is trusted. It also
// reports how the 2025 records differ.
func recordsCheck(ctx context.Context, path string) error {
	db, err := openRecords(ctx, path, 9999)
	if err != nil {
		return err
	}
	defer db.Close()
	var onlyTemp, onlyMain, n int
	q := func(s string, dst *int) error { return db.QueryRowContext(ctx, s).Scan(dst) }
	if err := q(`SELECT COUNT(*) FROM (SELECT * FROM temp.res_char EXCEPT SELECT * FROM main.res_char)`, &onlyTemp); err != nil {
		return err
	}
	if err := q(`SELECT COUNT(*) FROM (SELECT * FROM main.res_char EXCEPT SELECT * FROM temp.res_char)`, &onlyMain); err != nil {
		return err
	}
	if err := q(`SELECT COUNT(*) FROM temp.res_char`, &n); err != nil {
		return err
	}
	fmt.Printf("rewrite with no cap: %d rows; rows not in the build's res_char: %d; build rows missing: %d\n", n, onlyTemp, onlyMain)
	if onlyTemp+onlyMain > 0 {
		return fmt.Errorf("the res_char rewrite does not reproduce the build")
	}
	if _, err := db.ExecContext(ctx, `DROP TABLE temp.res_char`); err != nil {
		return err
	}
	if err := buildTempResChar(ctx, db, records2025); err != nil {
		return err
	}
	var n25, sfDiff, missing int
	if err := q(`SELECT COUNT(*) FROM temp.res_char`, &n25); err != nil {
		return err
	}
	if err := q(`SELECT COUNT(*) FROM temp.res_char t JOIN main.res_char m USING (pin) WHERE t.bldg_sf IS NOT m.bldg_sf`, &sfDiff); err != nil {
		return err
	}
	if err := q(`SELECT COUNT(*) FROM main.res_char m WHERE m.pin NOT IN (SELECT pin FROM temp.res_char)`, &missing); err != nil {
		return err
	}
	fmt.Printf("2025 records: %d PINs; building sq ft differs from the latest record for %d; %d PINs have only later records\n", n25, sfDiff, missing)
	return nil
}

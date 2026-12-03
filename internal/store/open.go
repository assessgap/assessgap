package store

import (
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

// OpenReadOnly opens a database for concurrent reads (the website's view of cook.db).
//
// The page cache is per connection and the Go SQLite driver keeps what it
// grows, so it is sized for one request, not for the server: the largest
// neighborhood's report reads about 14 MB of pages, and the OS file cache and
// the mmap window hold the rest. At 200 MB each, the 2 idle connections alone
// could keep 400 MB on the 1 GB server (docs/dev/2026-11-26-audit.md).
func OpenReadOnly(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(5000)&_pragma=cache_size(-32000)&_pragma=mmap_size(1073741824)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(2) // database/sql's default, stated: idle connections keep their cache
	return db, db.Ping()
}

// OpenRecords opens the full county database read-only on a single
// connection, with res_char replaced by year's characteristic records from
// res_char_year. SQLite resolves an unqualified name to the TEMP table first,
// so the engine reads that year's records with no change to its queries.
// For evaluations (assessgap backtest), never the website.
func OpenRecords(path string, year int) (*sql.DB, error) {
	// No query_only: it would refuse the TEMP table. mode=ro still keeps the
	// file itself unwritten.
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=busy_timeout(5000)&_pragma=cache_size(-200000)&_pragma=mmap_size(1073741824)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // a TEMP table lives on its connection
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM main.res_char_year WHERE year = ?`, year).Scan(&n); err != nil {
		db.Close()
		return nil, fmt.Errorf("characteristic records by year (res_char_year; rebuild with assessgap db build): %w", err)
	}
	if n == 0 {
		db.Close()
		return nil, fmt.Errorf("res_char_year has no %d records", year)
	}
	_, err = db.Exec(`CREATE TEMP TABLE res_char AS SELECT * FROM main.res_char_year WHERE year = ?`, year)
	if err == nil {
		_, err = db.Exec(`CREATE UNIQUE INDEX temp.res_char_pin ON res_char (pin)`)
	}
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("res_char from %d records: %w", year, err)
	}
	return db, nil
}

// CheckRecords returns an error unless db's res_char is still the TEMP table
// of year's records that OpenRecords built.
func CheckRecords(db *sql.DB, year int) error {
	var n, other int
	err := db.QueryRow(`SELECT COUNT(*), COUNT(*) FILTER (WHERE year != ?) FROM temp.res_char`, year).Scan(&n, &other)
	if err != nil {
		return fmt.Errorf("the connection holding %d's records was replaced: %w", year, err)
	}
	if n == 0 || other != 0 {
		return fmt.Errorf("the connection holding %d's records changed: %d rows, %d from other years", year, n, other)
	}
	return nil
}

// RecordYears lists the years in res_char_year, ascending.
func RecordYears(db *sql.DB) ([]int, error) {
	rows, err := db.Query(`SELECT DISTINCT year FROM res_char_year ORDER BY year`)
	if err != nil {
		return nil, fmt.Errorf("characteristic records by year (res_char_year; rebuild with assessgap db build): %w", err)
	}
	defer rows.Close()
	var ys []int
	for rows.Next() {
		var y int
		if err := rows.Scan(&y); err != nil {
			return nil, err
		}
		ys = append(ys, y)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ys) == 0 {
		return nil, fmt.Errorf("res_char_year is empty")
	}
	return ys, nil
}

// OpenApp opens (or creates) the small read-write app database (email signups).
func OpenApp(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		return nil, err
	}
	if _, err := db.Exec(appSchema); err != nil {
		return db, err
	}
	return db, migrateSignupKey(db)
}

// migrateSignupKey widens an older signup table's key from (email, pin) to
// (email, pin, township). Township-page signups have no PIN, so under the old
// key a second township from the same email was dropped. SQLite can't alter a
// table constraint, so this copies the rows into a new table in one transaction.
func migrateSignupKey(db *sql.DB) error {
	var ddl string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'signup'`).Scan(&ddl); err != nil {
		return err
	}
	if !strings.Contains(ddl, "UNIQUE (email, pin)") {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`ALTER TABLE signup RENAME TO signup_old`,
		signupTable,
		`INSERT INTO signup (id, email, pin, township, reason, created_at)
		 SELECT id, email, pin, township, reason, created_at FROM signup_old`,
		`DROP TABLE signup_old`,
	} {
		if _, err := tx.Exec(q); err != nil {
			return fmt.Errorf("migrate signup key: %w", err)
		}
	}
	return tx.Commit()
}

const appSchema = signupTable

const signupTable = `
CREATE TABLE IF NOT EXISTS signup (
  id         INTEGER PRIMARY KEY,
  email      TEXT NOT NULL,
  pin        TEXT NOT NULL DEFAULT '',
  township   TEXT NOT NULL DEFAULT '',
  reason     TEXT NOT NULL DEFAULT '',   -- e.g. "township-opens", "condo-support"
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
  UNIQUE (email, pin, township)
);`

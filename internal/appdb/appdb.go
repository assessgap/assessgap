// Package appdb opens the website's own database, app.db: the email
// signups and their send state, never county data. It is the site's,
// not the core's (docs/dev/core-package.md).
package appdb

import (
	"context"
	crand "crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/assessgap/assessgap/internal/signup"

	_ "modernc.org/sqlite" // the "sqlite" driver
)

// AppVersion is the app database's schema version (PRAGMA user_version).
// 0 is a database from before December 2026, whose signup table had a pin
// column; 1 means the PINs are dropped but the file isn't yet vacuumed.
//
// A change an older binary can live with (a column with a default, which its
// INSERTs leave out) keeps the version and is checked by its column instead,
// so rolling back a deploy still starts: signup.lang is one.
const AppVersion = 2

// ErrAppSchema means app.db's schema isn't the one this binary knows: older
// (start "assessgap serve" first, which migrates it) or newer.
var ErrAppSchema = errors.New("app database schema")

// journal_size_limit(0) lets a checkpoint shrink the WAL, which otherwise
// keeps old copies of deleted rows (signup.Compact truncates it).
const appDSN = "?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(10000)" +
	"&_pragma=foreign_keys(1)&_pragma=secure_delete(1)&_pragma=journal_size_limit(0)&_txlock=immediate"

// ErrVacuumPending means the PINs are dropped but another reader kept the
// file from being rewritten; the old pages wait for the next start. The
// database is usable: OpenApp returns it with this error.
var ErrVacuumPending = errors.New("app database: vacuum after dropping PINs is pending (another reader held the file)")

// OpenApp opens (or creates) the small read-write app database (email
// signups and their send state) and migrates it. Only the website calls it,
// so exactly one process migrates; the mail commands use OpenAppCurrent.
//
// secure_delete is in the DSN so every connection zeroes deleted content: an
// address removed by an unsubscribe or the 30-day purge, or a PIN dropped by
// the migration, doesn't linger in free pages. Transactions start IMMEDIATE,
// so the website and the sender never both read and then race to write.
//
// If only the final vacuum is blocked, it returns the database with
// ErrVacuumPending: the site can serve, and the next start tries again.
func OpenApp(path string) (*sql.DB, error) {
	db, err := openApp(path)
	if err != nil {
		return nil, err
	}
	if err := migrateApp(db); errors.Is(err, ErrVacuumPending) {
		return db, err
	} else if err != nil {
		db.Close()
		return nil, fmt.Errorf("%w: migrate: %w", ErrAppSchema, err)
	}
	return db, nil
}

// OpenAppCurrent opens the app database read-write without migrating it, and
// fails with ErrAppSchema unless the schema is AppVersion, or 1 (the PINs are
// gone; only the vacuum is pending), with signup.lang: without it this
// binary's website hasn't migrated the file yet, and the sender's queries
// read the column.
func OpenAppCurrent(path string) (*sql.DB, error) {
	db, err := openApp(path)
	if err != nil {
		return nil, err
	}
	var v int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil {
		db.Close()
		return nil, err
	}
	if v != AppVersion && v != 1 {
		db.Close()
		return nil, fmt.Errorf("%w: version %d, want %d (start the website first; it migrates app.db)", ErrAppSchema, v, AppVersion)
	}
	hasLang, err := hasColumn(db, "signup", "lang")
	if err != nil {
		db.Close()
		return nil, err
	}
	if !hasLang {
		db.Close()
		return nil, fmt.Errorf("%w: no signup.lang (start the website first; it migrates app.db)", ErrAppSchema)
	}
	return db, nil
}

func openApp(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+appDSN)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// migrateApp brings the schema to AppVersion, one idempotent step at a time,
// so a crash between steps resumes at the next start.
func migrateApp(db *sql.DB) error {
	var v int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil {
		return err
	}
	if v > AppVersion {
		return fmt.Errorf("version %d is newer than this binary's %d", v, AppVersion)
	}
	if v == 0 {
		if err := dropPINs(db); err != nil {
			return err
		}
	}
	// At every version, checked by the column (see AppVersion), and before
	// the vacuum, which can be left pending: the site signs people up
	// meanwhile, and every signup stores its language.
	if err := addLang(db); err != nil {
		return err
	}
	if v <= 1 {
		return vacuum(db)
	}
	return nil
}

// addLang adds the signup's language, the prefix its email links get
// (internal/mail). Rows from before it were all made on the English site.
// Idempotent: a fresh or just-copied table already has the column.
func addLang(db *sql.DB) error {
	has, err := hasColumn(db, "signup", "lang")
	if err != nil || has {
		return err
	}
	_, err = db.Exec(`ALTER TABLE signup ADD COLUMN lang TEXT NOT NULL DEFAULT 'en'`)
	return err
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	var has bool
	err := db.QueryRow(`SELECT COUNT(*) > 0 FROM pragma_table_info(?) WHERE name = ?`, table, column).Scan(&has)
	return has, err
}

// dropPINs creates the current schema, or copies a pre-December 2026 signup
// table into it without the pin column: no address may stay linked to a PIN.
//
// Rows that collapse onto the same (email, township, reason) keep one. An old
// empty reason was the default, a township reminder. A township reminder
// without a township (its PIN wasn't found in the county data) is deleted:
// nothing could ever be sent for it, and so is an address today's form
// wouldn't take (signup.Address). Copied rows are unconfirmed; created_at
// restarts at the migration's date, so the 30-day purge of unconfirmed rows
// counts from when a confirmation could first be sent. They are inserted in
// random order: new ids in the old order would line up with the old request
// logs, which recorded each signup's page and so its PIN.
func dropPINs(db *sql.DB) error {
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var hasPIN bool
	if err := tx.QueryRow(`SELECT COUNT(*) > 0 FROM pragma_table_info('signup') WHERE name = 'pin'`).Scan(&hasPIN); err != nil {
		return err
	}
	if hasPIN {
		if _, err := tx.Exec(`ALTER TABLE signup RENAME TO signup_with_pin`); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(appSchema); err != nil {
		return err
	}
	if hasPIN {
		if err := copyWithoutPIN(tx); err != nil {
			return fmt.Errorf("copy signups without the PIN: %w", err)
		}
		if _, err := tx.Exec(`DROP TABLE signup_with_pin`); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`PRAGMA user_version = 1`); err != nil {
		return err
	}
	return tx.Commit()
}

func copyWithoutPIN(tx *sql.Tx) error {
	keep, err := oldSignups(tx)
	if err != nil {
		return err
	}
	today := time.Now().UTC().Format(time.DateOnly)
	rand.Shuffle(len(keep), func(i, j int) { keep[i], keep[j] = keep[j], keep[i] })
	for _, r := range keep {
		email, err := signup.Address(r[0])
		if err != nil {
			continue
		}
		r[0] = email
		b := make([]byte, 16)
		if _, err := crand.Read(b); err != nil {
			return err
		}
		// OR IGNORE: two old spellings can normalize to one address.
		_, err = tx.Exec(`INSERT OR IGNORE INTO signup (email, township, reason, nonce, created_at) VALUES (?, ?, ?, ?, ?)`,
			r[0], r[1], r[2], hex.EncodeToString(b), today)
		if err != nil {
			return err
		}
	}
	return nil
}

// oldSignups reads the pre-December 2026 rows to keep, as (email, township,
// reason), without the PIN.
func oldSignups(tx *sql.Tx) ([][3]string, error) {
	rows, err := tx.Query(`
		SELECT lower(trim(email)), township, CASE WHEN reason IN ('condo-support', 'unsupported') THEN reason ELSE 'township-opens' END AS r
		FROM signup_with_pin
		WHERE trim(email) <> ''
		GROUP BY 1, 2, 3
		HAVING NOT (r = 'township-opens' AND township = '')
		ORDER BY MIN(id)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keep [][3]string
	for rows.Next() {
		var r [3]string
		if err := rows.Scan(&r[0], &r[1], &r[2]); err != nil {
			return nil, err
		}
		keep = append(keep, r)
	}
	return keep, rows.Err()
}

// vacuum rewrites the file without the dropped table's pages and empties the
// WAL, which held copies of them. A checkpoint that another reader blocks
// returns busy rather than an error, so it is checked: then the version stays
// at 1, to retry at the next start, and it returns ErrVacuumPending.
func vacuum(db *sql.DB) error {
	checkpoint := func() error {
		var busy, logFrames, done int
		for range 3 {
			if err := db.QueryRow(`PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &logFrames, &done); err != nil {
				return err
			}
			if busy == 0 && logFrames == 0 {
				return nil
			}
			time.Sleep(time.Second)
		}
		return ErrVacuumPending
	}
	// Don't hold up the website's start for long behind a reader: wait 1 s
	// per attempt, not the usual 10.
	if _, err := db.Exec(`PRAGMA busy_timeout = 1000`); err != nil {
		return err
	}
	defer db.Exec(`PRAGMA busy_timeout = 10000`) //nolint:errcheck // restoring the DSN's value; the connection works either way
	if err := checkpoint(); err != nil {
		return err
	}
	if _, err := db.Exec(`VACUUM`); err != nil {
		return fmt.Errorf("%w: %w", ErrVacuumPending, err)
	}
	if err := checkpoint(); err != nil {
		return err
	}
	_, err := db.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, AppVersion))
	return err
}

// appSchema is the app database. Nothing in it holds a PIN or a street
// address, and links carry only a row's nonce, signed (internal/mail).
//
// Times are coarse on purpose: dates, or the hour for what the sender needs to
// pace by, so a row's times can't be lined up with a page view in a server
// log.
const appSchema = `
-- One row per (address, township, reason). email is NULL once someone
-- unsubscribes: the row stays for the counts, without the address.
CREATE TABLE IF NOT EXISTS signup (
  id              INTEGER PRIMARY KEY,
  email           TEXT,
  township        TEXT NOT NULL DEFAULT '',
  reason          TEXT NOT NULL DEFAULT '',   -- "township-opens", "condo-support" or "unsupported"
  created_at      TEXT NOT NULL,              -- date
  nonce           TEXT NOT NULL UNIQUE,       -- 16 random bytes, hex: finds the row from a signed link
  confirm_batch   TEXT,                       -- nonce of the confirmation email that listed this row
  confirmed_at    TEXT,                       -- hour
  unsubscribed_at TEXT,                       -- date
  last_error      TEXT NOT NULL DEFAULT '',   -- the provider's status and error name, never an address
  lang            TEXT NOT NULL DEFAULT 'en', -- the site's language at signup ("en", "es", "pl"): its email links' prefix
  UNIQUE (email, township, reason),
  CHECK (email IS NOT NULL OR unsubscribed_at IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS signup_email ON signup (email);
CREATE INDEX IF NOT EXISTS signup_batch ON signup (confirm_batch);

-- The outbox: one row per email a signup is due, claimed before it is sent.
-- The unique key is what makes every email go out at most once per signup,
-- window and kind. win is a Board of Review window, "<session year>-<group>"
-- from core/bor ("2026-5"), or the attempt ("1", "2", "3") for a
-- confirmation. idem is the Resend Idempotency-Key, fixed per row, so a retry
-- after an unclear outcome (a timeout) can't send twice.
CREATE TABLE IF NOT EXISTS send (
  id        INTEGER PRIMARY KEY,
  signup_id INTEGER NOT NULL REFERENCES signup (id) ON DELETE CASCADE,
  kind      TEXT NOT NULL,                -- "confirm", "open" or "last7"
  win       TEXT NOT NULL,
  state     TEXT NOT NULL,                -- "claimed", "sent", "failed", "gave-up" or "skipped"
  tries     INTEGER NOT NULL DEFAULT 0,
  idem      TEXT NOT NULL,
  claimed_at TEXT NOT NULL,               -- hour of the first claim: an unclear send isn't retried past Resend's 24-hour key
  at        TEXT NOT NULL,                -- hour of the last change
  error     TEXT NOT NULL DEFAULT '',     -- status and error name, never an address
  UNIQUE (signup_id, kind, win)
);
CREATE INDEX IF NOT EXISTS send_state ON send (state);

-- Per address, keyed by an HMAC of the normalized address (never the
-- address): how many confirmations it was sent and when, and whether it
-- unsubscribed. It stops the form from being used to mail someone over and
-- over, and stops a resignup after an unsubscribe. Kept a year after the
-- last activity.
CREATE TABLE IF NOT EXISTS address_guard (
  key             TEXT PRIMARY KEY,
  confirms        INTEGER NOT NULL DEFAULT 0,  -- confirmations sent since the last confirm
  last_confirm    TEXT,                        -- hour
  unsubscribed_at TEXT,                        -- date
  touched         TEXT NOT NULL                -- date
);

-- One row per email sent or failed, with no address and no signup: the daily
-- limit and "assessgap mail stats" count these.
CREATE TABLE IF NOT EXISTS mail_log (
  id   INTEGER PRIMARY KEY,
  kind TEXT NOT NULL,      -- "confirm", "open" or "last7"
  ok   INTEGER NOT NULL,   -- 1 sent, 0 failed
  at   TEXT NOT NULL       -- hour
);
CREATE INDEX IF NOT EXISTS mail_log_at ON mail_log (at);`

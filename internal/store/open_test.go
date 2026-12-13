package store

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// The two signup tables that came before the PIN was dropped.
const (
	signupKeyEmailPIN = `UNIQUE (email, pin)`
	signupKeyTownship = `UNIQUE (email, pin, township)`
)

func oldSignupDB(t *testing.T, key string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.db")
	old, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	_, err = old.Exec(`
CREATE TABLE signup (
  id         INTEGER PRIMARY KEY,
  email      TEXT NOT NULL,
  pin        TEXT NOT NULL DEFAULT '',
  township   TEXT NOT NULL DEFAULT '',
  reason     TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
  ` + key + `
);
INSERT INTO signup (email, pin, township, reason, created_at) VALUES
  ('gu@example.com', '', 'Worth', 'township-opens', '2026-11-30T12:00:00Z'),
  ('ann@example.com', '13331030130000', 'Jefferson', 'township-opens', '2026-11-30T12:00:00Z'),
  ('ann@example.com', '13331020180000', 'Jefferson', 'township-opens', '2026-12-01T12:00:00Z'),
  ('bo@example.com', '13331120411001', 'Jefferson', 'condo-support', '2026-12-01T12:00:00Z'),
  ('cy@example.com', '99999999999999', '', 'township-opens', '2026-12-01T12:00:00Z'),
  ('Di@Example.com ', '17000000000000', 'Lake', '', '2026-12-02T12:00:00Z'),
  ('di@example.com', '17000000000001', 'Lake', 'township-opens', '2026-12-02T12:00:00Z'),
  ('x@localhost', '17000000000002', 'Lake', 'township-opens', '2026-12-02T12:00:00Z'),
  ('josé@example.com', '17000000000003', 'Lake', 'township-opens', '2026-12-02T12:00:00Z');`)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// TestOpenAppDropsPIN: an app.db from either older schema loses the pin
// column and every PIN byte in the file, keeps one row per (email, township,
// reason), drops reminders with no township and addresses today's form
// wouldn't take, and then works with the new key.
func TestOpenAppDropsPIN(t *testing.T) {
	for _, key := range []string{signupKeyEmailPIN, signupKeyTownship} {
		t.Run(key, func(t *testing.T) {
			path := oldSignupDB(t, key)
			for range 2 { // the second open must leave the migrated table alone
				db, err := OpenApp(path)
				if err != nil {
					t.Fatal(err)
				}
				db.Close()
			}
			for _, f := range []string{path, path + "-wal"} {
				b, err := os.ReadFile(f)
				if os.IsNotExist(err) {
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				for _, pin := range []string{"13331030130000", "13331020180000", "13331120411001", "99999999999999", "17000000000000", "17000000000001", "17000000000002", "17000000000003"} {
					if bytes.Contains(b, []byte(pin)) {
						t.Errorf("%s still holds PIN %s", filepath.Base(f), pin)
					}
				}
			}

			db, err := OpenApp(path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var cols string
			if err := db.QueryRow(`SELECT group_concat(name) FROM pragma_table_info('signup')`).Scan(&cols); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(","+cols+",", ",pin,") {
				t.Errorf("signup still has a pin column: %s", cols)
			}
			var got string
			err = db.QueryRow(`SELECT group_concat(email || '|' || township || '|' || reason || '|' || length(nonce) || '|' || (confirmed_at IS NULL), ',')
				FROM (SELECT * FROM signup ORDER BY email, township, reason)`).Scan(&got)
			want := "ann@example.com|Jefferson|township-opens|32|1,bo@example.com|Jefferson|condo-support|32|1," +
				"di@example.com|Lake|township-opens|32|1,gu@example.com|Worth|township-opens|32|1"
			if err != nil || got != want {
				t.Errorf("signups\n %q (%v)\nwant\n %q", got, err, want)
			}
			var v int
			if err := db.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil || v != AppVersion {
				t.Errorf("user_version %d (%v), want %d", v, err, AppVersion)
			}
			// The new key: a second township for the same email is a new row.
			if _, err := db.Exec(`INSERT INTO signup (email, township, reason, nonce, created_at) VALUES ('gu@example.com', 'Lake', 'township-opens', 'x', '2026-12-06')`); err != nil {
				t.Errorf("second township: %v", err)
			}
			if _, err := db.Exec(`INSERT INTO signup (email, township, reason, nonce, created_at) VALUES ('gu@example.com', 'Lake', 'township-opens', 'y', '2026-12-06')`); err == nil {
				t.Error("a repeat of (email, township, reason) was stored")
			}
		})
	}
}

// TestOpenAppAddsLang: an app.db from before signups had a language (version
// 2, or 1 with the vacuum pending) is refused by the sender until the website
// adds the column. The version stays 2, so the previous binary still starts
// on the migrated file after a rollback, and its INSERTs, which leave the
// column out, store English; so do the rows that were there.
func TestOpenAppAddsLang(t *testing.T) {
	for _, version := range []int{2, 1} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.db")
			db, err := OpenApp(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, q := range []string{
				`INSERT INTO signup (email, township, reason, nonce, created_at) VALUES ('ann@example.com', 'Worth', 'township-opens', 'n1', '2026-12-10')`,
				`ALTER TABLE signup DROP COLUMN lang`,
				fmt.Sprintf(`PRAGMA user_version = %d`, version),
			} {
				if _, err := db.Exec(q); err != nil {
					t.Fatalf("%s: %v", q, err)
				}
			}
			db.Close()
			if cur, err := OpenAppCurrent(path); !errors.Is(err, ErrAppSchema) {
				if cur != nil {
					cur.Close()
				}
				t.Fatalf("version %d without lang: err %v, want ErrAppSchema", version, err)
			}
			db, err = OpenApp(path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			// The previous binary's INSERT, without lang.
			if _, err := db.Exec(`INSERT INTO signup (email, township, reason, nonce, created_at) VALUES ('bo@example.com', 'Worth', 'township-opens', 'n2', '2026-12-13')`); err != nil {
				t.Fatalf("an INSERT without lang: %v", err)
			}
			var v int
			var langs string
			if err := db.QueryRow(`SELECT (SELECT user_version FROM pragma_user_version), group_concat(lang, ',') FROM (SELECT lang FROM signup ORDER BY nonce)`).Scan(&v, &langs); err != nil {
				t.Fatal(err)
			}
			if v != 2 || langs != "en,en" {
				t.Errorf("after migrating: version %d, langs %q; want 2, \"en,en\"", v, langs)
			}
			if cur, err := OpenAppCurrent(path); err != nil {
				t.Errorf("the sender after the website's migration: %v", err)
			} else {
				cur.Close()
			}
		})
	}
}

// TestOpenAppCurrent: the mail commands refuse an app.db the website hasn't
// migrated, and leave it as it was.
func TestOpenAppCurrent(t *testing.T) {
	path := oldSignupDB(t, signupKeyTownship)
	if db, err := OpenAppCurrent(path); !errors.Is(err, ErrAppSchema) {
		if db != nil {
			db.Close()
		}
		t.Fatalf("old schema: err %v, want ErrAppSchema", err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte("13331030130000")) {
		t.Error("OpenAppCurrent changed the old database")
	}
	db, err := OpenApp(path)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = OpenAppCurrent(path)
	if err != nil {
		t.Fatalf("after the website's migration: %v", err)
	}
	db.Close()
}

// TestOpenAppVacuumPending: a reader holding the old pages (a backup, say)
// doesn't keep the site from starting. The PINs are already gone from the
// table, and the next start finishes the vacuum.
func TestOpenAppVacuumPending(t *testing.T) {
	path := oldSignupDB(t, signupKeyEmailPIN)
	reader, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := reader.Begin()
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM signup`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	db, err := OpenApp(path)
	if !errors.Is(err, ErrVacuumPending) || db == nil {
		t.Fatalf("with a reader: %v, want ErrVacuumPending and the database", err)
	}
	if _, err := db.Exec(`INSERT INTO signup (email, township, reason, nonce, created_at) VALUES ('ed@example.com', 'Lake', 'township-opens', 'z', '2026-12-06')`); err != nil {
		t.Errorf("signups while the vacuum waits: %v", err)
	}
	db.Close()
	if cur, err := OpenAppCurrent(path); err != nil {
		t.Errorf("the sender at version 1: %v", err)
	} else {
		cur.Close()
	}
	tx.Rollback()
	reader.Close()
	db, err = OpenApp(path)
	if err != nil {
		t.Fatalf("after the reader left: %v", err)
	}
	defer db.Close()
	var v int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil || v != AppVersion {
		t.Errorf("user_version %d (%v), want %d", v, err, AppVersion)
	}
}

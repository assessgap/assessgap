package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// TestOpenAppMigratesSignupKey: an app.db made before the key included the
// township keeps its rows, and then takes a second township for the same email.
func TestOpenAppMigratesSignupKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`
CREATE TABLE signup (
  id         INTEGER PRIMARY KEY,
  email      TEXT NOT NULL,
  pin        TEXT NOT NULL DEFAULT '',
  township   TEXT NOT NULL DEFAULT '',
  reason     TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
  UNIQUE (email, pin)
);
INSERT INTO signup (email, township, reason, created_at) VALUES ('gu@example.com', 'Worth', 'township-opens', '2026-11-30T12:00:00Z');`)
	old.Close()
	if err != nil {
		t.Fatal(err)
	}

	for range 2 { // the second open must leave the migrated table alone
		db, err := OpenApp(path)
		if err != nil {
			t.Fatal(err)
		}
		db.Close()
	}
	db, err := OpenApp(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO signup (email, township, reason) VALUES ('gu@example.com', 'Lake', 'township-opens')
		ON CONFLICT (email, pin, township) DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	var got string
	err = db.QueryRow(`SELECT group_concat(township || '@' || created_at, ',') FROM (SELECT * FROM signup ORDER BY id)`).Scan(&got)
	if err != nil || len(got) < len("Worth@2026-11-30T12:00:00Z,Lake@") || got[:len("Worth@2026-11-30T12:00:00Z,Lake@")] != "Worth@2026-11-30T12:00:00Z,Lake@" {
		t.Errorf("signups %q (%v), want the old Worth row kept and Lake added", got, err)
	}
}

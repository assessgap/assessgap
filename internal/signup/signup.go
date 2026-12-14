// Package signup reads and writes the email signups in the app database
// (schema in internal/appdb). A signup is an address, a township and a
// reason: never a PIN or a street address. Nothing here logs an address.
package signup

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// Reasons a signup is for.
const (
	TownshipOpens = "township-opens" // the township's Board of Review window
	CondoSupport  = "condo-support"  // when condos can be checked; nothing is sent automatically
	Unsupported   = "unsupported"    // when another property type can be checked; same
	// LakeTownshipOpens is a Lake County township's Board of Review dates:
	// one email when they're posted (internal/mail, KindLakeDates).
	LakeTownshipOpens = "lake-township-opens"
)

// Reason maps a form value to a reason, defaulting to TownshipOpens.
func Reason(s string) string {
	if s == CondoSupport || s == Unsupported || s == LakeTownshipOpens {
		return s
	}
	return TownshipOpens
}

// ErrAddress is an email address the form doesn't take.
var ErrAddress = errors.New("not an email address")

// Address validates a typed address and returns it lowercased: a bare
// addr-spec ("ann@example.com", no display name or comments), at most 254
// bytes, printable ASCII, with a dot in the domain. Anything else could put
// odd bytes in a header or a link.
func Address(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 254 {
		return "", ErrAddress
	}
	for _, r := range s {
		if r <= ' ' || r >= 0x7f {
			return "", ErrAddress
		}
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || a.Name != "" {
		return "", ErrAddress
	}
	at := strings.LastIndexByte(s, '@')
	if at < 1 || strings.ContainsAny(s, `"\`) || !hostname(strings.ToLower(s[at+1:])) {
		return "", ErrAddress
	}
	return strings.ToLower(s), nil
}

// hostname is a domain of two or more labels of letters, digits and inner
// hyphens, ending in a letter-only top-level label.
func hostname(d string) bool {
	labels := strings.Split(d, ".")
	if len(labels) < 2 || len(d) > 253 {
		return false
	}
	for i, l := range labels {
		if l == "" || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
		for _, r := range l {
			letter := r >= 'a' && r <= 'z'
			if !letter && (i == len(labels)-1 || (r != '-' && (r < '0' || r > '9'))) {
				return false
			}
		}
	}
	return true
}

// NewNonce is a row's link key: 16 random bytes, hex.
func NewNonce() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Date and Hour are the schema's coarse timestamps, in UTC.
func Date(t time.Time) string { return t.UTC().Format(time.DateOnly) }

// Hour is t truncated to the hour, as "2006-01-02T15:00:00Z".
func Hour(t time.Time) string { return t.UTC().Truncate(time.Hour).Format(time.RFC3339) }

// Add stores a signup unless the same (email, township, reason) is already
// there, and returns the row's id and whether it is new. email must come from
// Address; lang is the site's language it was made in ("en", "es"), which
// its email links keep. A repeat keeps the first row's language.
func Add(ctx context.Context, db *sql.DB, email, township, reason, lang string, now time.Time) (id int64, added bool, err error) {
	nonce, err := NewNonce()
	if err != nil {
		return 0, false, err
	}
	reason = Reason(reason)
	err = db.QueryRowContext(ctx, `
		INSERT INTO signup (email, township, reason, nonce, created_at, lang) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (email, township, reason) DO NOTHING
		RETURNING id`, email, township, reason, nonce, Date(now), lang).Scan(&id)
	if err == nil {
		return id, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, fmt.Errorf("add signup: %w", err)
	}
	err = db.QueryRowContext(ctx, `SELECT id FROM signup WHERE email = ? AND township = ? AND reason = ?`,
		email, township, reason).Scan(&id)
	if err != nil {
		return 0, false, fmt.Errorf("find signup: %w", err)
	}
	return id, false, nil
}

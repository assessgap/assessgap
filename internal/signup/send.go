package signup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Kinds of email, as the send and mail_log tables name them.
const (
	KindConfirm = "confirm"
	KindOpen    = "open"
	KindLast7   = "last7"
	// KindLakeDates is a Lake County township's "dates posted" email: one
	// per signup and posted window (internal/mail).
	KindLakeDates = "lake-dates"
)

// noticeReason is the signup list a township email of kind goes to.
func noticeReason(kind string) string {
	if kind == KindLakeDates {
		return LakeTownshipOpens
	}
	return TownshipOpens
}

// States of a send row.
const (
	StateClaimed = "claimed" // being sent, or the outcome was unclear: retried with the same key
	StateSent    = "sent"
	StateFailed  = "failed"  // refused: retried
	StateGaveUp  = "gave-up" // MaxTries reached
	StateSkipped = "skipped" // not due (a "7 days left" after a late "open")
)

// MaxTries is how many times one email is attempted.
const MaxTries = 3

// UnclearFor is how long an email whose outcome was unclear (it may have gone
// out) is retried: Resend keeps an Idempotency-Key for 24 hours, so a retry
// after that could send it twice.
const UnclearFor = 20 * time.Hour

// Confirmation limits per address (by its guard key).
const (
	ConfirmGap      = 24 * time.Hour // between confirmation emails
	ConfirmsPerAddr = 3              // confirmation emails until one is confirmed
)

// Limits caps sends over rolling windows, below the provider's quota.
// Confirmations have their own, smaller share so a flood of signups can't use
// up what the township emails need.
type Limits struct {
	Day        int // every kind, last 24 hours
	ConfirmDay int // confirmations, last 24 hours
	Month      int // every kind, last 30 days
}

// Errors a claim returns when nothing was claimed and nothing should be sent.
var (
	ErrLimit      = errors.New("send limit reached")
	ErrThrottled  = errors.New("address throttled")
	ErrSuppressed = errors.New("address unsubscribed")
)

// Claim is one email to send, claimed in the outbox.
type Claim struct {
	SendID   int64
	Kind     string
	Win      string // the window, or the confirmation batch
	Idem     string
	Email    string
	Nonce    string // the signup's nonce, for its unsubscribe link
	Township string
	// Lang is the language of the signup the send row names, for the email's
	// links: a retry reads the same row, so every attempt has the same links.
	Lang  string
	Tries int
	Items []Item // a confirmation's list
}

// Item is one signup a confirmation lists.
type Item struct{ Township, Reason string }

// Allowed returns ErrLimit if one more email of kind would pass a limit.
func Allowed(ctx context.Context, db *sql.DB, kind string, lim Limits, now time.Time) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	return checkLimits(ctx, tx, kind, lim, now)
}

// checkLimits returns ErrLimit if one more email of kind would pass a limit.
// In-flight claims count too, so the website and the sender can't overshoot
// together.
func checkLimits(ctx context.Context, tx *sql.Tx, kind string, lim Limits, now time.Time) error {
	count := func(since time.Time, kinds string) (int, error) {
		var n int
		err := tx.QueryRowContext(ctx, `
			SELECT (SELECT COUNT(*) FROM mail_log WHERE at > ? AND (? = '' OR kind = ?))
			     + (SELECT COUNT(*) FROM send WHERE state = 'claimed' AND tries = 0 AND (? = '' OR kind = ?))`,
			Hour(since), kinds, kinds, kinds, kinds).Scan(&n)
		return n, err
	}
	for _, c := range []struct {
		max   int
		since time.Duration
		kind  string
	}{{lim.Day, 24 * time.Hour, ""}, {lim.Month, 30 * 24 * time.Hour, ""}, {lim.ConfirmDay, 24 * time.Hour, KindConfirm}} {
		if c.kind != "" && c.kind != kind {
			continue
		}
		n, err := count(now.Add(-c.since), c.kind)
		if err != nil {
			return err
		}
		if n >= c.max {
			return ErrLimit
		}
	}
	return nil
}

// PendingAddresses lists the addresses with signups waiting for a
// confirmation email.
func PendingAddresses(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT email FROM signup
		WHERE email IS NOT NULL AND confirmed_at IS NULL AND confirm_batch IS NULL GROUP BY email ORDER BY MIN(id)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ClaimConfirm claims one confirmation email for email's unconfirmed signups
// that no earlier confirmation listed. guard is the address's guard key, idem
// makes the Idempotency-Key from the batch. It returns (nil, nil) when there
// is nothing to send, or ErrThrottled, ErrSuppressed or ErrLimit.
func ClaimConfirm(ctx context.Context, db *sql.DB, email, guard string, idem func(batch string) string, lim Limits, now time.Time) (*Claim, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var confirms int
	var last, unsub sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT confirms, last_confirm, unsubscribed_at FROM address_guard WHERE key = ?`, guard).Scan(&confirms, &last, &unsub)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	switch {
	case unsub.Valid:
		return nil, ErrSuppressed
	case confirms >= ConfirmsPerAddr, last.Valid && last.String >= Hour(now.Add(-ConfirmGap)):
		return nil, ErrThrottled
	}
	c := &Claim{Kind: KindConfirm, Email: email}
	ids, err := unlisted(ctx, tx, c)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	if err := checkLimits(ctx, tx, KindConfirm, lim, now); err != nil {
		return nil, err
	}
	if c.Win, err = NewNonce(); err != nil {
		return nil, err
	}
	c.Idem = idem(c.Win)
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE signup SET confirm_batch = ? WHERE id = ?`, c.Win, id); err != nil {
			return nil, err
		}
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO send (signup_id, kind, win, state, idem, claimed_at, at) VALUES (?, ?, ?, 'claimed', ?, ?, ?) RETURNING id`,
		ids[0], KindConfirm, c.Win, c.Idem, Hour(now), Hour(now)).Scan(&c.SendID)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO address_guard (key, confirms, last_confirm, touched) VALUES (?, 1, ?, ?)
		ON CONFLICT (key) DO UPDATE SET confirms = confirms + 1, last_confirm = excluded.last_confirm, touched = excluded.touched`,
		guard, Hour(now), Date(now))
	if err != nil {
		return nil, err
	}
	return c, tx.Commit()
}

// unlisted fills c with email's unconfirmed signups that no confirmation has
// listed yet, and returns their ids.
func unlisted(ctx context.Context, tx *sql.Tx, c *Claim) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, nonce, township, reason, lang FROM signup
		WHERE email = ? AND confirmed_at IS NULL AND confirm_batch IS NULL ORDER BY id`, c.Email)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		var nonce, lang string
		var it Item
		if err := rows.Scan(&id, &nonce, &it.Township, &it.Reason, &lang); err != nil {
			return nil, err
		}
		// The first row is the one the send row names (ids[0]), so its
		// nonce and language are what a retry reads back too. One
		// confirmation lists several rows only when they were all waiting
		// at once, almost always from one visit in one language.
		if len(ids) == 0 {
			c.Nonce, c.Township, c.Lang = nonce, it.Township, lang
		}
		ids = append(ids, id)
		c.Items = append(c.Items, it)
	}
	return ids, rows.Err()
}

// ClaimNotice claims one township email of kind ("open" or "last7", or Lake's
// "lake-dates") for win to one confirmed signup in township, on that kind's
// list, that hasn't had it. With skipLast7, an
// "open" claim also marks that signup's "7 days left" as skipped: the window
// is already in its last week, and the opening email says when it closes.
// It returns (nil, nil) when no one else is due, or ErrLimit.
func ClaimNotice(ctx context.Context, db *sql.DB, kind, win, township string, skipLast7 bool, idem func(nonce string) string, lim Limits, now time.Time) (*Claim, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// "7 days left" goes only to signups that had the "open" email's turn.
	q := `SELECT s.id, s.email, s.nonce, s.lang FROM signup s
		WHERE s.reason = ? AND s.township = ? AND s.email IS NOT NULL AND s.confirmed_at IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM send d WHERE d.signup_id = s.id AND d.kind = ? AND d.win = ?)`
	args := []any{noticeReason(kind), township, kind, win}
	if kind == KindLast7 {
		q += ` AND EXISTS (SELECT 1 FROM send d WHERE d.signup_id = s.id AND d.kind = 'open' AND d.win = ? AND d.state IN ('sent', 'gave-up'))`
		args = append(args, win)
	}
	q += ` ORDER BY s.id LIMIT 1`
	c := &Claim{Kind: kind, Win: win, Township: township}
	var id int64
	err = tx.QueryRowContext(ctx, q, args...).Scan(&id, &c.Email, &c.Nonce, &c.Lang)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := checkLimits(ctx, tx, kind, lim, now); err != nil {
		return nil, err
	}
	c.Idem = idem(c.Nonce)
	err = tx.QueryRowContext(ctx, `INSERT INTO send (signup_id, kind, win, state, idem, claimed_at, at) VALUES (?, ?, ?, 'claimed', ?, ?, ?) RETURNING id`,
		id, kind, win, c.Idem, Hour(now), Hour(now)).Scan(&c.SendID)
	if err != nil {
		return nil, err
	}
	if kind == KindOpen && skipLast7 {
		if err := skipLast7In(ctx, tx, id, win, now); err != nil {
			return nil, err
		}
	}
	return c, tx.Commit()
}

func skipLast7In(ctx context.Context, tx *sql.Tx, signupID int64, win string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO send (signup_id, kind, win, state, idem, claimed_at, at) VALUES (?, 'last7', ?, 'skipped', '', ?, ?)
		ON CONFLICT DO NOTHING`, signupID, win, Hour(now), Hour(now))
	return err
}

// SkipLast7 marks the "7 days left" email of an "open" send's signup as not
// due: the opening email went out in the last week (a retry, say) and says
// it is the only one.
func SkipLast7(ctx context.Context, db *sql.DB, openSendID int64, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int64
	var win string
	if err := tx.QueryRowContext(ctx, `SELECT signup_id, win FROM send WHERE id = ?`, openSendID).Scan(&id, &win); err != nil {
		return err
	}
	if err := skipLast7In(ctx, tx, id, win, now); err != nil {
		return err
	}
	return tx.Commit()
}

// Retries lists sends to try again: refused, or with an unclear outcome,
// from an earlier hour (so not one the website is sending right now), and
// under MaxTries. Their keys are unchanged, so a retry of an email that did
// go out isn't sent twice. An unclear one first claimed more than UnclearFor
// ago is given up instead: its key may have expired.
func Retries(ctx context.Context, db *sql.DB, now time.Time) ([]Claim, error) {
	if _, err := db.ExecContext(ctx, `UPDATE send SET state = 'gave-up', error = 'unclear past the key''s lifetime'
		WHERE state = 'claimed' AND claimed_at < ?`, Hour(now.Add(-UnclearFor))); err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `
		SELECT d.id, d.kind, d.win, d.idem, d.tries, s.email, s.nonce, s.township, s.lang
		FROM send d JOIN signup s ON s.id = d.signup_id
		WHERE d.state IN ('claimed', 'failed') AND d.at < ? AND d.tries < ? AND s.email IS NOT NULL
		ORDER BY d.id`, Hour(now), MaxTries)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Claim
	for rows.Next() {
		var c Claim
		if err := rows.Scan(&c.SendID, &c.Kind, &c.Win, &c.Idem, &c.Tries, &c.Email, &c.Nonce, &c.Township, &c.Lang); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range out {
		if out[i].Kind == KindConfirm {
			if out[i].Items, err = BatchItems(ctx, db, out[i].Win); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// Drop marks a claimed send that can't go out any more (its window closed,
// its address unsubscribed) as skipped.
func Drop(ctx context.Context, db *sql.DB, sendID int64, now time.Time) error {
	_, err := db.ExecContext(ctx, `UPDATE send SET state = 'skipped', at = ? WHERE id = ?`, Hour(now), sendID)
	return err
}

// Finish records a send's outcome: state "sent", "failed" (refused, to
// retry), "gave-up" (refused for good) or "claimed" (unclear). A try counts
// unless counted is false (the run stopped for a reason that wasn't this
// email's: the rate limit, a bad key). errName is the provider's status and
// error name. A send skipped meanwhile (an unsubscribe) stays skipped.
func Finish(ctx context.Context, db *sql.DB, c Claim, state string, counted bool, errName string, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	tries := c.Tries
	if counted {
		tries++
	}
	if state != StateSent && tries >= MaxTries {
		state = StateGaveUp
	}
	if _, err := tx.ExecContext(ctx, `UPDATE send SET state = ?, tries = ?, at = ?, error = ? WHERE id = ? AND state <> 'skipped'`,
		state, tries, Hour(now), errName, c.SendID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE signup SET last_error = ? WHERE id = (SELECT signup_id FROM send WHERE id = ?)`,
		errName, c.SendID); err != nil {
		return err
	}
	ok := 0
	if state == StateSent {
		ok = 1
	}
	if counted || ok == 1 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO mail_log (kind, ok, at) VALUES (?, ?, ?)`, c.Kind, ok, Hour(now)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// BatchItems lists what a confirmation batch covers, for its email and the
// confirm page. Unsubscribed rows are left out.
func BatchItems(ctx context.Context, db *sql.DB, batch string) ([]Item, error) {
	rows, err := db.QueryContext(ctx, `SELECT township, reason FROM signup WHERE confirm_batch = ? AND email IS NOT NULL ORDER BY id`, batch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.Township, &it.Reason); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// Confirm confirms the signups a confirmation email listed (its batch) and
// returns them. Confirming again changes nothing. guard makes an address's
// guard key; a confirmed address may be sent confirmations again later.
func Confirm(ctx context.Context, db *sql.DB, batch string, guard func(email string) string, now time.Time) ([]Item, error) {
	items, err := BatchItems(ctx, db, batch)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var email string
	if err := tx.QueryRowContext(ctx, `SELECT email FROM signup WHERE confirm_batch = ? AND email IS NOT NULL LIMIT 1`, batch).Scan(&email); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE signup SET confirmed_at = ? WHERE confirm_batch = ? AND email IS NOT NULL AND confirmed_at IS NULL`,
		Hour(now), batch); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE address_guard SET confirms = 0, touched = ? WHERE key = ?`, Date(now), guard(email)); err != nil {
		return nil, err
	}
	return items, tx.Commit()
}

// Unsubscribe deletes the address of the signup with nonce from every
// signup that has it, and marks the address's guard so the form can't sign
// it up again. It reports whether the nonce was found; repeating it is
// harmless.
func Unsubscribe(ctx context.Context, db *sql.DB, nonce string, guard func(email string) string, now time.Time) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var email sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT email FROM signup WHERE nonce = ?`, nonce).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !email.Valid {
		return true, nil // already unsubscribed
	}
	// Every spelling that reaches the same inbox ("ann+x@", Gmail's dots).
	key := guard(email.String)
	spellings, err := spellingsOf(ctx, tx, key, guard)
	if err != nil {
		return false, err
	}
	for _, e := range spellings {
		if _, err := tx.ExecContext(ctx, `UPDATE signup SET email = NULL, unsubscribed_at = ? WHERE email = ?`, Date(now), e); err != nil {
			return false, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE send SET state = 'skipped' WHERE state IN ('claimed', 'failed')
		AND signup_id IN (SELECT id FROM signup WHERE email IS NULL AND unsubscribed_at IS NOT NULL)`); err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO address_guard (key, unsubscribed_at, touched) VALUES (?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET unsubscribed_at = excluded.unsubscribed_at, touched = excluded.touched`,
		key, Date(now), Date(now))
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	Compact(ctx, db)
	return true, nil
}

// spellingsOf lists the stored addresses whose guard key is key. A scan of
// every address: the list is small, and the key needs the secret.
func spellingsOf(ctx context.Context, tx *sql.Tx, key string, guard func(string) string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT email FROM signup WHERE email IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err != nil {
			return nil, err
		}
		if guard(e) == key {
			out = append(out, e)
		}
	}
	return out, rows.Err()
}

// Suppressed reports whether the address with guard key unsubscribed (in
// the last GuardDays). The form doesn't store such an address again.
func Suppressed(ctx context.Context, db *sql.DB, key string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM address_guard WHERE key = ? AND unsubscribed_at IS NOT NULL`, key).Scan(&n)
	return n > 0, err
}

// Compact empties the WAL into the file, so a deleted address isn't left in
// it. Best effort: a busy checkpoint is caught up by a later one.
func Compact(ctx context.Context, db *sql.DB) {
	_, _ = db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
}

// Retention.
const (
	UnconfirmedDays = 30  // unconfirmed signups are deleted after this
	GuardDays       = 365 // an address guard is kept this long after its last use
	LogDays         = 400 // mail_log rows
)

// Purge deletes unconfirmed signups (with their sends) UnconfirmedDays after
// the signup, or after its confirmation email if that went later (the
// limits can hold one back), and stale address guards and old mail_log
// rows. It returns the number of signups deleted.
func Purge(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	day := func(n int) string { return Date(now.AddDate(0, 0, -n)) }
	res, err := db.ExecContext(ctx, `DELETE FROM signup WHERE confirmed_at IS NULL AND email IS NOT NULL AND created_at < ?
		AND NOT EXISTS (SELECT 1 FROM send d WHERE d.kind = 'confirm' AND d.win = signup.confirm_batch AND d.claimed_at >= ?)`,
		day(UnconfirmedDays), Hour(now.AddDate(0, 0, -UnconfirmedDays)))
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM address_guard WHERE touched < ?`, day(GuardDays)); err != nil {
		return n, err
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM mail_log WHERE at < ?`, day(LogDays)); err != nil {
		return n, err
	}
	if n > 0 {
		Compact(ctx, db)
	}
	return n, nil
}

// Count is one line of Stats.
type Count struct {
	Label string
	N     int
}

// Stats counts signups by reason and township, confirmed or not, the sends
// by kind and state, unsubscribes and the last 30 days' sends and failures.
// Counts only.
func Stats(ctx context.Context, db *sql.DB, now time.Time) ([]Count, error) {
	var out []Count
	add := func(q string, args ...any) error {
		rows, err := db.QueryContext(ctx, q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c Count
			if err := rows.Scan(&c.Label, &c.N); err != nil {
				return err
			}
			out = append(out, c)
		}
		return rows.Err()
	}
	for _, q := range []string{
		`SELECT 'signups ' || reason || CASE WHEN township <> '' THEN ' ' || township ELSE '' END || CASE WHEN confirmed_at IS NULL THEN ' unconfirmed' ELSE ' confirmed' END, COUNT(*)
		 FROM signup WHERE email IS NOT NULL GROUP BY 1 ORDER BY 1`,
		`SELECT 'unsubscribed', COUNT(*) FROM signup WHERE email IS NULL`,
		`SELECT 'send ' || kind || ' ' || state, COUNT(*) FROM send GROUP BY 1 ORDER BY 1`,
		`SELECT 'signups with an error', COUNT(*) FROM signup WHERE last_error <> '' AND email IS NOT NULL`,
	} {
		if err := add(q); err != nil {
			return nil, fmt.Errorf("stats: %w", err)
		}
	}
	since := Hour(now.AddDate(0, 0, -30))
	if err := add(`SELECT 'last 30 days ' || kind || CASE ok WHEN 1 THEN ' sent' ELSE ' failed' END, COUNT(*) FROM mail_log WHERE at > ? GROUP BY 1 ORDER BY 1`, since); err != nil {
		return nil, fmt.Errorf("stats: %w", err)
	}
	return out, nil
}

// Unbatch asks for a new confirmation for a signup someone submitted again
// while unconfirmed, but only when its last one never went out (given up or
// skipped). A confirmation that was sent keeps its link working: unbatching
// it would let anyone who knows the address void it.
func Unbatch(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, `UPDATE signup SET confirm_batch = NULL WHERE id = ? AND confirmed_at IS NULL AND confirm_batch IN
		(SELECT win FROM send WHERE kind = 'confirm' AND state IN ('gave-up', 'skipped'))`, id)
	return err
}

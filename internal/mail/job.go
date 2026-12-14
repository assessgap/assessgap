// Package mail sends AssessGap's few emails through Resend: the confirmation
// a signup asks for, and for township reminders, one email when the Board of
// Review opens the township and one 7 days before it closes. Dates come from
// internal/bor only; a township without posted dates gets nothing. A Lake
// County township's signups get one email when its dates are in the county
// profile (county.LakeWindows), and nothing until then.
//
// Every email is claimed in the app database's outbox before it is sent,
// once per signup, kind and window, and carries a fixed Idempotency-Key, so
// running the job twice, or the job and the website at once, sends nothing
// twice. Addresses and link tokens are never logged.
package mail

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/signup"
)

// Defaults: Resend's free plan allows 100 emails a day and 3,000 a month.
const (
	DefaultFrom    = "AssessGap <notices@assessgap.com>"
	DefaultReplyTo = "support@assessgap.com"
	DefaultBase    = "https://assessgap.com"
)

// DefaultLimits stay under that quota.
var DefaultLimits = signup.Limits{Day: 90, ConfirmDay: 40, Month: 2900}

// ErrNotConfigured means the environment lacks RESEND_API_KEY or
// ASSESSGAP_MAIL_SECRET.
var ErrNotConfigured = errors.New("mail not configured: set RESEND_API_KEY and ASSESSGAP_MAIL_SECRET (32+ bytes)")

// Sender sends one message (Resend, or a fake in tests).
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// Job sends what is due. The website uses it for prompt confirmations, and
// "assessgap mail send" runs it from a timer.
type Job struct {
	DB     *sql.DB
	Sender Sender
	Keys   Keys
	Base   string // the site's origin, for links
	Limits signup.Limits
	Log    *slog.Logger
	Pace   time.Duration // between sends, under Resend's rate limit
	Now    func() time.Time
	// Lake sends Lake County's emails: on with the site's Lake switch
	// (ASSESSGAP_LAKE_DB), so no email links to a Lake page that is off.
	Lake bool
	// Langs are the site's languages on besides English (ASSESSGAP_LANGS,
	// as for the site). An email's links keep its signup's language only
	// while that language is on, so none leads to a 404.
	Langs []i18n.Lang
}

// FromEnv builds a Job from the environment: RESEND_API_KEY,
// ASSESSGAP_MAIL_SECRET, and optionally ASSESSGAP_BASE_URL, MAIL_FROM,
// MAIL_DAILY_LIMIT, MAIL_CONFIRM_LIMIT, MAIL_MONTHLY_LIMIT,
// ASSESSGAP_LAKE_DB (Lake County on, as for the site) and ASSESSGAP_LANGS
// (the languages on, as for the site). Without the key or the secret it
// returns ErrNotConfigured.
func FromEnv(getenv func(string) string, db *sql.DB, log *slog.Logger) (*Job, error) {
	key, secret := getenv("RESEND_API_KEY"), getenv("ASSESSGAP_MAIL_SECRET")
	if key == "" || secret == "" {
		return nil, ErrNotConfigured
	}
	keys, err := NewKeys(secret)
	if err != nil {
		return nil, fmt.Errorf("%w (%w)", ErrNotConfigured, err)
	}
	from := getenv("MAIL_FROM")
	if from == "" {
		from = DefaultFrom
	}
	base := strings.TrimRight(getenv("ASSESSGAP_BASE_URL"), "/")
	if base == "" {
		base = DefaultBase
	}
	lim := DefaultLimits
	for _, l := range []struct {
		env string
		n   *int
	}{{"MAIL_DAILY_LIMIT", &lim.Day}, {"MAIL_CONFIRM_LIMIT", &lim.ConfirmDay}, {"MAIL_MONTHLY_LIMIT", &lim.Month}} {
		if v := getenv(l.env); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return nil, fmt.Errorf("%s: not a count", l.env)
			}
			*l.n = n
		}
	}
	langs, err := i18n.ParseList(getenv("ASSESSGAP_LANGS"))
	if err != nil {
		return nil, fmt.Errorf("ASSESSGAP_LANGS: %w", err)
	}
	url := getenv("RESEND_API_URL") // tests only
	if url == "" {
		url = ResendURL
	}
	return &Job{
		DB: db, Keys: keys, Base: base, Limits: lim, Log: log, Pace: 600 * time.Millisecond, Now: time.Now,
		Sender: &Resend{Key: key, URL: url, From: from, ReplyTo: DefaultReplyTo, HTTP: &http.Client{Timeout: 15 * time.Second}},
		Lake:   lakeOn(getenv("ASSESSGAP_LAKE_DB")),
		Langs:  langs,
	}, nil
}

// Counts is what a run did, by kind: the only thing it logs.
type Counts struct {
	Sent, Refused, Unclear, Skipped map[string]int
	Deferred                        int // not sent because of a limit; the next run picks them up
	Throttled                       int // addresses spaced out or unsubscribed
	Purged                          int64
}

func newCounts() *Counts {
	return &Counts{Sent: map[string]int{}, Refused: map[string]int{}, Unclear: map[string]int{}, Skipped: map[string]int{}}
}

// LogAttrs are the counts as log attributes.
func (c *Counts) LogAttrs() []any {
	var a []any
	skipped := 0
	for _, k := range []string{signup.KindConfirm, signup.KindOpen, signup.KindLast7, signup.KindLakeDates} {
		a = append(a, k+"_sent", c.Sent[k], k+"_refused", c.Refused[k], k+"_unclear", c.Unclear[k])
		skipped += c.Skipped[k]
	}
	return append(a, "skipped", skipped,
		"deferred", c.Deferred, "throttled", c.Throttled, "purged", c.Purged)
}

// WindowID is a Board of Review window's id in the outbox: its opening date
// and group, "2026-12-01-5", so next year's windows are new ids even if
// someone forgets to change bor.SessionYear.
func WindowID(g *bor.Group) string { return g.Open.Format(time.DateOnly) + "-" + g.Name }

// Last7Days is when the "7 days left" email goes: bor's DaysLeft counts
// today, so 8 is the day exactly 7 days before the close date. An opening
// email sent on or after that day is the only one for the window.
const Last7Days = 8

// Township emails go out between 8 a.m. and 8 p.m. in Chicago; a run outside
// those hours leaves them for a later one. Confirmations go any time.
const quietFrom, quietTo = 20, 8

func (j *Job) daytime(now time.Time) bool {
	h := bor.InChicago(now).Hour()
	return h >= quietTo && h < quietFrom
}

// errStop ends a run early: the provider refused in a way every later email
// would share.
type errStop struct{ err *SendError }

func (e errStop) Error() string { return "stopped: " + e.err.Error() }

// Run sends everything due: retries first, then township emails, then
// confirmations, then deletes unconfirmed signups past 30 days.
func (j *Job) Run(ctx context.Context) (*Counts, error) {
	c := newCounts()
	err := j.run(ctx, c)
	if n, perr := signup.Purge(ctx, j.DB, j.Now()); perr == nil {
		c.Purged = n
	} else if err == nil {
		err = perr
	}
	return c, err
}

func (j *Job) run(ctx context.Context, c *Counts) error {
	retries, err := signup.Retries(ctx, j.DB, j.Now())
	if err != nil {
		return err
	}
	for _, r := range retries {
		// Township emails keep to daytime, retried or not; every retry
		// counts against the limits like a first try.
		if r.Kind != signup.KindConfirm && !j.daytime(j.Now()) {
			continue
		}
		if err := signup.Allowed(ctx, j.DB, r.Kind, j.Limits, j.Now()); errors.Is(err, signup.ErrLimit) {
			c.Deferred++
			continue
		} else if err != nil {
			return err
		}
		if err := j.deliver(ctx, c, r); err != nil {
			return err
		}
	}
	if j.daytime(j.Now()) {
		if err := j.notices(ctx, c); err != nil {
			return err
		}
		if err := j.lakeNotices(ctx, c); err != nil {
			return err
		}
	}
	addrs, err := signup.PendingAddresses(ctx, j.DB)
	if err != nil {
		return err
	}
	for _, a := range addrs {
		if err := j.confirm(ctx, c, a); errors.Is(err, signup.ErrLimit) {
			break // the rest wait for a later run
		} else if err != nil {
			return err
		}
	}
	return nil
}

// notices claims and sends the township emails due now, one at a time.
func (j *Job) notices(ctx context.Context, c *Counts) error {
	for _, t := range bor.Townships {
		st := bor.StatusOf(t, j.Now())
		if !dated(st) {
			continue
		}
		win := WindowID(st.Group)
		// Below 2 it would arrive on the last day, too late to help.
		last7 := st.DaysLeft <= Last7Days && st.DaysLeft >= 2
		for _, kind := range []string{signup.KindOpen, signup.KindLast7} {
			if kind == signup.KindLast7 && !last7 {
				continue
			}
			for {
				claim, err := signup.ClaimNotice(ctx, j.DB, kind, win, t, !Reminds(st),
					func(nonce string) string { return j.Keys.Idem(kind, nonce, win) }, j.Limits, j.Now())
				if errors.Is(err, signup.ErrLimit) {
					c.Deferred++
					return nil
				}
				if err != nil {
					return err
				}
				if claim == nil {
					break
				}
				if err := j.deliver(ctx, c, *claim); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// lakeOn is the site's Lake switch as the sender sees it: a Lake database
// named and there. The site also checks the file's tables and keeps Lake
// off without them; then /healthz says so, and the checklist's first step
// is to remove the switch, which stops these emails too.
func lakeOn(path string) bool {
	if path == "" {
		return false
	}
	fi, err := os.Stat(path)
	return err == nil && fi.Size() > 0
}

// LakeWindowID is a Lake session's id in the outbox, "lake-2027": one
// "dates posted" email per signup and year, as the signup form promises, so
// a date the county corrects later doesn't send a second one.
func LakeWindowID(session int) string { return "lake-" + strconv.Itoa(session) }

// lakeDue is township t's posted window for the session while its last day
// to file hasn't passed: after it, the email could only say it had. Dates
// are calendar dates (county.LakeWindows), compared as such with today in
// Chicago.
func lakeDue(t string, now time.Time) (county.LakeWindow, bool) {
	w, ok := county.LakePosted(t, county.LakeSession)
	if !ok {
		return w, false
	}
	return w, bor.InChicago(now).Format(time.DateOnly) <= w.Deadline.Format(time.DateOnly)
}

// lakeNotices claims and sends Lake's "dates posted" emails, one at a time:
// one per signup and session, for each township whose dates are in the
// profile. With none entered (until the county posts 2027's), or with Lake
// off, nothing.
func (j *Job) lakeNotices(ctx context.Context, c *Counts) error {
	if !j.Lake {
		return nil
	}
	for _, t := range county.LakeTownships {
		if _, ok := lakeDue(t, j.Now()); !ok {
			continue
		}
		win := LakeWindowID(county.LakeSession)
		for {
			claim, err := signup.ClaimNotice(ctx, j.DB, signup.KindLakeDates, win, t, false,
				func(nonce string) string { return j.Keys.Idem(signup.KindLakeDates, nonce, win) }, j.Limits, j.Now())
			if errors.Is(err, signup.ErrLimit) {
				c.Deferred++
				return nil
			}
			if err != nil {
				return err
			}
			if claim == nil {
				break
			}
			if err := j.deliver(ctx, c, *claim); err != nil {
				return err
			}
		}
	}
	return nil
}

// dated is an open window with every date posted. A township the Board
// opened without dates in internal/bor gets nothing: we never guess a date.
func dated(st bor.Status) bool {
	return st.State == bor.Open && st.Group != nil && !st.Group.Open.IsZero() && !st.Group.Close.IsZero() && !st.Group.EvidenceDue.IsZero()
}

// Reminds reports whether township status st's window still has its "7 days
// left" email to come: it is open with every date posted, and more than
// Last7Days days are left. Otherwise an opening email is the window's only
// one (Window.Only). It describes the window today, not one signup: an
// address confirmed late (or a signup with 9 days left after 8 p.m., whose
// opening email waits for the morning) can still get only the opening email,
// on day 8. The sender, the confirm pages and the signup form's label all
// use it.
func Reminds(st bor.Status) bool { return dated(st) && st.DaysLeft > Last7Days }

// ConfirmAddress sends email's confirmation now if one is due, as the
// website does right after a signup. Throttling and the limits apply as in
// Run; when they hold it back, Run sends it later.
func (j *Job) ConfirmAddress(ctx context.Context, email string) error {
	c := newCounts()
	err := j.confirm(ctx, c, email)
	var stop errStop
	if errors.As(err, &stop) || errors.Is(err, signup.ErrLimit) {
		return nil // recorded or left for a later run
	}
	return err
}

func (j *Job) confirm(ctx context.Context, c *Counts, email string) error {
	claim, err := signup.ClaimConfirm(ctx, j.DB, email, j.Keys.AddressKey(email),
		func(batch string) string { return j.Keys.Idem(signup.KindConfirm, batch, "") }, j.Limits, j.Now())
	switch {
	case errors.Is(err, signup.ErrLimit):
		c.Deferred++
		return err
	case errors.Is(err, signup.ErrThrottled), errors.Is(err, signup.ErrSuppressed):
		c.Throttled++
		return nil
	case err != nil:
		return err
	case claim == nil:
		return nil
	}
	return j.deliver(ctx, c, *claim)
}

// deliver renders and sends one claimed email and records the outcome.
func (j *Job) deliver(ctx context.Context, c *Counts, cl signup.Claim) error {
	r, ok, err := j.message(cl)
	m := r.Message
	if err != nil {
		return err
	}
	if !ok {
		c.Skipped[cl.Kind]++
		return signup.Drop(ctx, j.DB, cl.SendID, j.Now())
	}
	m.Idem = cl.Idem
	sendErr := j.Sender.Send(ctx, m)
	state, counted, name := signup.StateSent, true, ""
	var se *SendError
	switch {
	case sendErr == nil:
		c.Sent[cl.Kind]++
	case errors.As(sendErr, &se):
		name = se.Error()
		switch {
		case se.Outcome == Unclear:
			state = signup.StateClaimed
			c.Unclear[cl.Kind]++
		case se.Final:
			state = signup.StateGaveUp
			c.Refused[cl.Kind]++
		default:
			state = signup.StateFailed
			c.Refused[cl.Kind]++
		}
		counted = !se.Stop
	default:
		state, name = signup.StateClaimed, "send error"
		c.Unclear[cl.Kind]++
	}
	// The outcome is recorded even if the run's context has ended.
	if err := signup.Finish(context.WithoutCancel(ctx), j.DB, cl, state, counted, name, j.Now()); err != nil {
		return err
	}
	if sendErr == nil && cl.Kind == signup.KindOpen && r.final {
		// It said it was the only email; make it so.
		if err := signup.SkipLast7(context.WithoutCancel(ctx), j.DB, cl.SendID, j.Now()); err != nil {
			return err
		}
	}
	if se != nil && se.Stop {
		return errStop{se}
	}
	if j.Pace > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(j.Pace):
		}
	}
	return nil
}

// rendered is a message and whether it is an opening email that says it is
// the only one for its window.
type rendered struct {
	Message
	final bool
}

// message renders a claim, or reports false when it is no longer due: a
// confirmation whose signups were all unsubscribed, or a township email whose
// window has closed or changed (a Lake one whose dates were removed,
// corrected or have passed).
func (j *Job) message(cl signup.Claim) (rendered, bool, error) {
	unsub := j.link(cl, "/unsubscribe?t="+j.Keys.Token(PurposeUnsub, cl.Nonce))
	if cl.Kind == signup.KindConfirm {
		if len(cl.Items) == 0 {
			return rendered{}, false, nil
		}
		m, err := RenderConfirm(cl.Email, Confirm{Items: cl.Items, Now: j.Now(), Unsubscribe: unsub,
			ConfirmURL: j.link(cl, "/confirm?t="+j.Keys.Token(PurposeConfirm, cl.Win))})
		return rendered{Message: m}, err == nil, err
	}
	if cl.Kind == signup.KindLakeDates {
		w, ok := lakeDue(cl.Township, j.Now())
		if !j.Lake || !ok || LakeWindowID(county.LakeSession) != cl.Win {
			return rendered{}, false, nil
		}
		m, err := RenderLakeDates(cl.Email, LakeDates{Township: cl.Township, Session: county.LakeSession,
			Published: w.Published, Deadline: w.Deadline, TownshipURL: j.link(cl, county.Lake.Path("/townships/")+county.Slug(cl.Township)), Unsubscribe: unsub})
		return rendered{Message: m}, err == nil, err
	}
	st := bor.StatusOf(cl.Township, j.Now())
	if !dated(st) || WindowID(st.Group) != cl.Win || (cl.Kind == signup.KindLast7 && st.DaysLeft < 2) {
		return rendered{}, false, nil
	}
	w := Window{Township: cl.Township, Opened: st.Group.Open, Closes: st.Group.Close, EvidenceDue: st.Group.EvidenceDue,
		TownshipURL: j.link(cl, county.Cook.Path("/townships/")+bor.Slug(cl.Township)), Unsubscribe: unsub, Only: !Reminds(st)}
	var m Message
	var err error
	if cl.Kind == signup.KindOpen {
		m, err = RenderOpen(cl.Email, w)
	} else {
		m, err = RenderLast7(cl.Email, w)
	}
	return rendered{Message: m, final: cl.Kind == signup.KindOpen && w.Only}, err == nil, err
}

// link is the site path p as an absolute URL in the language of cl's signup,
// or in English when that language isn't on now (turned off since, or never
// on for this sender): its prefix would be a 404. The email's words stay
// English either way.
func (j *Job) link(cl signup.Claim, p string) string {
	l := i18n.Lang(cl.Lang)
	if !slices.Contains(j.Langs, l) {
		l = i18n.En
	}
	return j.Base + i18n.Path(l, p)
}

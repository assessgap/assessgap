package mail

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/signup"
	"github.com/assessgap/assessgap/internal/store"
)

const testSecret = "test-secret-test-secret-test-secret-0123"

// fakeSender records messages and answers with the next queued error.
type fakeSender struct {
	mu   sync.Mutex
	sent []Message
	errs []error
}

func (f *fakeSender) Send(_ context.Context, m Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.errs) > 0 {
		err := f.errs[0]
		f.errs = f.errs[1:]
		if err != nil {
			var se *SendError
			if !errors.As(err, &se) || se.Outcome != Unclear {
				return err
			}
			f.sent = append(f.sent, m) // an unclear outcome may have gone out
			return err
		}
	}
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeSender) take() []Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.sent
	f.sent = nil
	return s
}

// chicago is a moment on a Chicago date and hour.
func chicago(t *testing.T, day string, hour int) time.Time {
	t.Helper()
	d, err := time.ParseInLocation("2006-01-02", day, bor.InChicago(time.Now()).Location())
	if err != nil {
		t.Fatal(err)
	}
	return d.Add(time.Duration(hour)*time.Hour + 5*time.Minute)
}

type testJob struct {
	*Job
	db   *sql.DB
	fake *fakeSender
	now  time.Time
	logs *bytes.Buffer
}

func newTestJob(t *testing.T) *testJob {
	t.Helper()
	db, err := store.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	keys, err := NewKeys(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	tj := &testJob{db: db, fake: &fakeSender{}, logs: &bytes.Buffer{}}
	tj.Job = &Job{DB: db, Sender: tj.fake, Keys: keys, Base: "https://assessgap.com", Limits: DefaultLimits,
		Log: slog.New(slog.NewTextHandler(tj.logs, nil)), Now: func() time.Time { return tj.now }}
	return tj
}

func (tj *testJob) add(t *testing.T, email, township, reason string) int64 {
	t.Helper()
	id, _, err := signup.Add(context.Background(), tj.db, email, township, reason, "en", tj.now)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (tj *testJob) run(t *testing.T) *Counts {
	t.Helper()
	c, err := tj.Run(context.Background())
	if err != nil {
		t.Fatalf("run at %s: %v", tj.now.Format(time.RFC3339), err)
	}
	return c
}

// confirmAll follows the confirm link in each confirmation email.
func (tj *testJob) confirmAll(t *testing.T, msgs []Message) {
	t.Helper()
	for _, m := range msgs {
		i := strings.Index(m.Text, "/confirm?t=")
		if i < 0 {
			continue
		}
		tok := strings.Fields(m.Text[i+len("/confirm?t="):])[0]
		batch, err := tj.Keys.Nonce(PurposeConfirm, tok)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := signup.Confirm(context.Background(), tj.db, batch, tj.Keys.AddressKey, tj.now); err != nil {
			t.Fatal(err)
		}
	}
}

func confirmations(msgs []Message) []Message {
	var out []Message
	for _, m := range msgs {
		if m.Subject == "Confirm your email" {
			out = append(out, m)
		}
	}
	return out
}

func subjects(msgs []Message) string {
	var s []string
	for _, m := range msgs {
		s = append(s, m.To+": "+m.Subject)
	}
	return strings.Join(s, "; ")
}

// TestJobWindow follows one Lake Township signup (group 5: open December 1
// to 30, 2026) from confirmation to the last email, running the job twice
// at each step: nothing is ever sent twice.
func TestJobWindow(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-11-20", 10) // before the window
	tj.add(t, "ann@example.com", "Lake", signup.TownshipOpens)

	steps := []struct {
		day  string
		hour int
		want string
	}{
		{"2026-11-20", 10, "ann@example.com: Confirm your email"},
		{"2026-11-20", 11, ""}, // confirmed below; nothing due before the window
		{"2026-12-01", 7, ""},  // open, but before 8 a.m. in Chicago
		{"2026-12-01", 8, "ann@example.com: Lake Township is open for appeals until December 30"},
		{"2026-12-10", 12, ""},
		{"2026-12-22", 12, ""}, // 9 days left counting today
		{"2026-12-23", 12, "ann@example.com: Lake Township appeals close December 30"}, // 7 days before the 30th
		{"2026-12-24", 12, ""},
		{"2026-12-29", 12, ""},
		{"2026-12-31", 12, ""}, // closed
	}
	for _, s := range steps {
		tj.now = chicago(t, s.day, s.hour)
		tj.run(t)
		got := tj.fake.take()
		tj.confirmAll(t, got)
		tj.run(t) // a second run sends nothing more
		if again := tj.fake.take(); len(again) > 0 {
			t.Errorf("%s %d:00: second run sent %s", s.day, s.hour, subjects(again))
		}
		if subjects(got) != s.want {
			t.Errorf("%s %d:00: sent %q, want %q", s.day, s.hour, subjects(got), s.want)
		}
	}
	if strings.Contains(tj.logs.String(), "ann@example.com") {
		t.Errorf("the job logged an address:\n%s", tj.logs)
	}
}

// TestJobLinksKeepLanguage: a Spanish signup's emails (the confirmation, a
// Cook opening email and its retry after an unclear outcome, a Lake "dates
// posted" email) link under /es while the sender has Spanish on, and to the
// plain English pages while it is off. The words stay English.
func TestJobLinksKeepLanguage(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		langs                      []i18n.Lang
		confirm, unsub, cook, lake string
	}{
		{"es on", []i18n.Lang{i18n.Es}, "https://assessgap.com/es/confirm?t=", "https://assessgap.com/es/unsubscribe?t=",
			"https://assessgap.com/es/il/cook/townships/lake", "https://assessgap.com/es/il/lake/townships/ela"},
		{"es off", nil, "https://assessgap.com/confirm?t=", "https://assessgap.com/unsubscribe?t=",
			"https://assessgap.com/il/cook/townships/lake", "https://assessgap.com/il/lake/townships/ela"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tj := newTestJob(t)
			tj.Langs = tc.langs
			add := func(email, township, reason string) {
				if _, _, err := signup.Add(context.Background(), tj.db, email, township, reason, "es", tj.now); err != nil {
					t.Fatal(err)
				}
			}
			check := func(step string, msgs []Message, want string) {
				t.Helper()
				if len(msgs) != 1 {
					t.Fatalf("%s: sent %s", step, subjects(msgs))
				}
				m := msgs[0]
				if !strings.Contains(m.Text, want) || !strings.HasPrefix(m.Unsubscribe, tc.unsub) || !strings.Contains(m.Text, tc.unsub) {
					t.Errorf("%s: want %s and %s…:\n%s", step, want, tc.unsub, m.Text)
				}
			}

			tj.now = chicago(t, "2026-11-20", 12)
			add("ann@example.com", "Lake", signup.TownshipOpens)
			tj.run(t)
			sent := tj.fake.take()
			check("confirmation", sent, tc.confirm)
			tj.confirmAll(t, sent)

			tj.now = chicago(t, "2026-12-01", 9)
			tj.fake.errs = []error{&SendError{Status: 503, Name: "error", Outcome: Unclear}}
			tj.run(t)
			check("opening email", tj.fake.take(), tc.cook)
			tj.now = tj.now.Add(time.Hour)
			tj.run(t)
			check("its retry", tj.fake.take(), tc.cook)

			withLakeDates(t, map[string]county.LakeWindow{"Ela": fakeLakeWindow})
			tj.Lake = true
			tj.now = chicago(t, "2027-08-21", 9)
			add("bo@example.com", "Ela", signup.LakeTownshipOpens)
			tj.run(t)
			tj.confirmAll(t, tj.fake.take())
			tj.now = tj.now.Add(time.Hour)
			tj.run(t)
			check("Lake dates", tj.fake.take(), tc.lake)
		})
	}
}

// TestJobLateSignup: a signup confirmed in the window's last week gets the
// "open" email (which says when it closes) and no "7 days left" after it.
// One confirmed while the window is open gets the "open" email at once.
func TestJobLateSignup(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-12-26", 9)
	tj.add(t, "bo@example.com", "Proviso", signup.TownshipOpens)
	tj.run(t)
	tj.confirmAll(t, tj.fake.take())
	tj.now = tj.now.Add(time.Hour)
	tj.run(t)
	got := tj.fake.take()
	if subjects(got) != "bo@example.com: Proviso Township is open for appeals until December 30" {
		t.Fatalf("after confirming: %q", subjects(got))
	}
	if !strings.Contains(got[0].Text, "This is the only email for this window.") || strings.Contains(got[0].Text, "one more") {
		t.Errorf("a late opening email promises another:\n%s", got[0].Text)
	}
	tj.now = chicago(t, "2026-12-27", 12)
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("a late signup got %s", subjects(got))
	}
}

// TestJobNoDates: townships with no posted dates, and condo signups, get the
// confirmation and nothing else.
func TestJobNoDates(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-12-02", 12)
	tj.add(t, "cy@example.com", "Jefferson", signup.TownshipOpens) // no 2026 group
	tj.add(t, "di@example.com", "Lake", signup.CondoSupport)
	tj.run(t)
	tj.confirmAll(t, tj.fake.take())
	for _, day := range []string{"2026-12-02", "2026-12-24", "2027-06-01"} {
		tj.now = chicago(t, day, 13)
		tj.run(t)
		if got := tj.fake.take(); len(got) > 0 {
			t.Errorf("%s: sent %s", day, subjects(got))
		}
	}
}

// TestJobConfirmThrottle: one confirmation email per address a day, three
// until one is confirmed, counting "+tag" and Gmail's dots as one address. A
// later signup is listed in the next confirmation, not the earlier one.
func TestJobConfirmThrottle(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-12-02", 12)
	tj.add(t, "ann@gmail.com", "Lake", signup.TownshipOpens)
	tj.run(t)
	first := tj.fake.take()
	if len(first) != 1 {
		t.Fatalf("first confirmation: %s", subjects(first))
	}
	tj.add(t, "a.nn+x@gmail.com", "Worth", signup.TownshipOpens)
	tj.add(t, "ann@gmail.com", "Lake", signup.TownshipOpens) // again: stores nothing
	tj.now = tj.now.Add(23 * time.Hour)
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("within a day: %s", subjects(got))
	}
	tj.now = tj.now.Add(2 * time.Hour)
	tj.run(t)
	second := tj.fake.take()
	if len(second) != 1 || !strings.Contains(second[0].Text, "Worth Township") || strings.Contains(second[0].Text, "Lake Township") {
		t.Fatalf("second confirmation lists the wrong signups:\n%s", subjects(second))
	}
	// Confirming the first email confirms only what it listed.
	tj.confirmAll(t, first)
	var n int
	if err := tj.db.QueryRow(`SELECT COUNT(*) FROM signup WHERE confirmed_at IS NOT NULL`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d signups confirmed by the first email (%v), want 1", n, err)
	}
	// A third address variant, two more days: the third email is the last.
	for i := range 3 {
		tj.add(t, "an.n+"+string(rune('a'+i))+"@googlemail.com", "Lyons", signup.TownshipOpens)
		tj.now = tj.now.Add(25 * time.Hour)
		tj.run(t)
	}
	// Confirming reset the count, so all three go out. (Lake has opened by
	// now, so the confirmed signup also gets its township email.)
	if got := confirmations(tj.fake.take()); len(got) != 3 {
		t.Errorf("after a confirm: %d confirmations, want 3: %s", len(got), subjects(got))
	}
	tj.add(t, "ann+z@gmail.com", "Lemont", signup.TownshipOpens)
	tj.now = tj.now.Add(25 * time.Hour)
	tj.run(t)
	if got := confirmations(tj.fake.take()); len(got) > 0 {
		t.Errorf("a fourth unconfirmed confirmation went out: %s", subjects(got))
	}
}

// TestJobUnsubscribe: an unsubscribe deletes the address from every signup,
// stops every email, and a new signup of the address gets no confirmation.
func TestJobUnsubscribe(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-11-20", 12)
	tj.add(t, "ed@example.com", "Lake", signup.TownshipOpens)
	tj.add(t, "ed@example.com", "Worth", signup.TownshipOpens)
	tj.run(t)
	msgs := tj.fake.take()
	tj.confirmAll(t, msgs)
	i := strings.Index(msgs[0].Unsubscribe, "?t=")
	nonce, err := tj.Keys.Nonce(PurposeUnsub, msgs[0].Unsubscribe[i+3:])
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if ok, err := signup.Unsubscribe(context.Background(), tj.db, nonce, tj.Keys.AddressKey, tj.now); err != nil || !ok {
			t.Fatalf("unsubscribe: %v %v", ok, err)
		}
	}
	var left int
	if err := tj.db.QueryRow(`SELECT COUNT(*) FROM signup WHERE email IS NOT NULL`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d addresses left after unsubscribing (%v)", left, err)
	}
	tj.now = chicago(t, "2026-12-02", 12)
	tj.add(t, "ed@example.com", "Lake", signup.TownshipOpens)
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("after unsubscribing: %s", subjects(got))
	}
}

// TestJobFailures: a refused send is retried in a later hour; an unclear one
// (a timeout) is retried with the same Idempotency-Key; three tries is the
// end; the rate limit stops the run without using a try.
func TestJobFailures(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-11-20", 12)
	tj.add(t, "fe@example.com", "Lake", signup.TownshipOpens)
	tj.fake.errs = []error{&SendError{Status: 500, Name: "internal_server_error", Outcome: Unclear}}
	tj.run(t)
	first := tj.fake.take()
	tj.run(t) // same hour: not retried yet
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("retried within the hour: %s", subjects(got))
	}
	tj.now = tj.now.Add(time.Hour)
	tj.fake.errs = []error{&SendError{Status: 429, Name: "rate_limit_exceeded", Outcome: Refused, Stop: true}}
	if _, err := tj.Run(context.Background()); err == nil {
		t.Error("a rate-limited run returned no error")
	}
	tj.fake.take()
	tj.now = tj.now.Add(time.Hour)
	tj.run(t)
	retry := tj.fake.take()
	if len(first) != 1 || len(retry) != 1 || first[0].Idem != retry[0].Idem || first[0].Idem == "" {
		t.Fatalf("the retry after an unclear outcome must reuse the key: %v then %v", first, retry)
	}

	// Refused three times: given up, never sent again.
	tj.add(t, "gu@example.com", "Lake", signup.TownshipOpens)
	refuse := &SendError{Status: 422, Name: "validation_error", Outcome: Refused}
	for i := range 4 {
		tj.fake.errs = []error{refuse}
		tj.now = tj.now.Add(time.Hour)
		tj.run(t)
		if got := len(tj.fake.take()); i == 3 && got != 0 {
			t.Errorf("try %d after giving up sent %d", i+1, got)
		}
	}
	var state string
	err := tj.db.QueryRow(`SELECT d.state FROM send d JOIN signup s ON s.id = d.signup_id WHERE s.email = 'gu@example.com'`).Scan(&state)
	if err != nil || state != signup.StateGaveUp {
		t.Errorf("state %q (%v), want %s", state, err, signup.StateGaveUp)
	}
}

// TestJobLimits: confirmations can't use the township emails' share, and
// the day's limit holds township emails back for a later run.
func TestJobLimits(t *testing.T) {
	tj := newTestJob(t)
	tj.Limits = signup.Limits{Day: 3, ConfirmDay: 2, Month: 100}
	tj.now = chicago(t, "2026-11-20", 12)
	for _, e := range []string{"a@example.com", "b@example.com", "c@example.com"} {
		tj.add(t, e, "Lake", signup.TownshipOpens)
	}
	c := tj.run(t)
	sent := tj.fake.take()
	if len(sent) != 2 || c.Deferred != 1 {
		t.Fatalf("sent %d confirmations, deferred %d; want 2 and 1", len(sent), c.Deferred)
	}
	tj.confirmAll(t, sent)
	tj.now = tj.now.Add(25 * time.Hour)
	tj.run(t)
	tj.confirmAll(t, tj.fake.take())

	tj.Limits.Day = 2
	tj.now = chicago(t, "2026-12-01", 9)
	c = tj.run(t)
	if got := len(tj.fake.take()); got != 2 || c.Deferred != 1 {
		t.Errorf("opening day: %d emails, %d deferred; want 2 and 1", got, c.Deferred)
	}
	tj.now = chicago(t, "2026-12-02", 10)
	tj.run(t)
	if got := subjects(tj.fake.take()); !strings.Contains(got, "is open for appeals") {
		t.Errorf("the next day: %q, want the deferred opening email", got)
	}
}

// TestJobPurge: unconfirmed signups go after 30 days; confirmed ones stay.
func TestJobPurge(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-11-01", 12)
	tj.add(t, "ha@example.com", "Lake", signup.TownshipOpens)
	tj.add(t, "io@example.com", "Lake", signup.TownshipOpens)
	tj.run(t)
	msgs := tj.fake.take()
	tj.confirmAll(t, msgs[:1])
	tj.now = chicago(t, "2026-12-01", 7)
	if c := tj.run(t); c.Purged != 0 {
		t.Errorf("day 30: purged %d", c.Purged)
	}
	tj.now = chicago(t, "2026-12-02", 7)
	if c := tj.run(t); c.Purged != 1 {
		t.Errorf("day 31: purged %d, want 1", c.Purged)
	}
	var left string
	if err := tj.db.QueryRow(`SELECT group_concat(email) FROM signup`).Scan(&left); err != nil || left != msgs[0].To {
		t.Errorf("left %q (%v), want %s", left, err, msgs[0].To)
	}
}

// TestJobDaysLeftBoundary pins the "7 days left" email to bor's count: it
// goes the day DaysLeft reaches 8 (the close date seven days on), never on
// the last day.
func TestJobDaysLeftBoundary(t *testing.T) {
	for _, tt := range []struct {
		day   string
		left  int
		last7 bool
	}{{"2026-12-22", 9, false}, {"2026-12-23", 8, true}, {"2026-12-29", 2, true}, {"2026-12-30", 1, false}} {
		tj := newTestJob(t)
		tj.now = chicago(t, "2026-11-20", 12)
		tj.add(t, "jo@example.com", "Worth", signup.TownshipOpens)
		tj.run(t)
		tj.confirmAll(t, tj.fake.take())
		tj.now = chicago(t, "2026-12-02", 12)
		tj.run(t)
		tj.fake.take()
		tj.now = chicago(t, tt.day, 12)
		if st := bor.StatusOf("Worth", tj.now); st.DaysLeft != tt.left {
			t.Fatalf("%s: DaysLeft %d, want %d", tt.day, st.DaysLeft, tt.left)
		}
		tj.run(t)
		if got := len(tj.fake.take()) == 1; got != tt.last7 {
			t.Errorf("%s: sent %v, want %v", tt.day, got, tt.last7)
		}
	}
}

// TestJobUnsubscribeSpellings: unsubscribing stops every spelling that
// reaches the same inbox, not only the one the email went to.
func TestJobUnsubscribeSpellings(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-11-20", 12)
	tj.add(t, "john.smith@gmail.com", "Lake", signup.TownshipOpens)
	tj.run(t)
	first := tj.fake.take()
	tj.confirmAll(t, first)
	tj.add(t, "johnsmith+tax@gmail.com", "Worth", signup.TownshipOpens)
	tj.now = tj.now.Add(25 * time.Hour)
	tj.run(t)
	tj.confirmAll(t, tj.fake.take())
	i := strings.Index(first[0].Unsubscribe, "?t=")
	nonce, err := tj.Keys.Nonce(PurposeUnsub, first[0].Unsubscribe[i+3:])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := signup.Unsubscribe(context.Background(), tj.db, nonce, tj.Keys.AddressKey, tj.now); err != nil {
		t.Fatal(err)
	}
	tj.now = chicago(t, "2026-12-02", 12)
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("after unsubscribing one spelling: %s", subjects(got))
	}
}

// TestJobRetryRules: township retries wait for daytime; a refusal of the
// email itself (422) isn't retried; an unclear send isn't retried once its
// key may have expired.
func TestJobRetryRules(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2026-11-20", 12)
	tj.add(t, "ki@example.com", "Lake", signup.TownshipOpens)
	tj.run(t)
	tj.confirmAll(t, tj.fake.take())

	tj.now = chicago(t, "2026-12-02", 19) // 7 p.m.: the opening email is unclear
	tj.fake.errs = []error{&SendError{Status: 503, Name: "error", Outcome: Unclear}}
	tj.run(t)
	tj.fake.take()
	tj.now = chicago(t, "2026-12-02", 21) // 9 p.m.: no township email, not even a retry
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("a retry at 9 p.m.: %s", subjects(got))
	}
	tj.now = chicago(t, "2026-12-03", 16) // 21 hours on: past the key's safe life
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("an unclear send retried after its key could expire: %s", subjects(got))
	}

	tj.add(t, "lu@example.com", "Worth", signup.TownshipOpens)
	tj.fake.errs = []error{&SendError{Status: 422, Name: "validation_error", Outcome: Refused, Final: true}}
	tj.run(t)
	tj.fake.take()
	tj.now = tj.now.Add(2 * time.Hour)
	tj.run(t)
	if got := confirmations(tj.fake.take()); len(got) > 0 {
		t.Errorf("a final refusal was retried: %s", subjects(got))
	}
}

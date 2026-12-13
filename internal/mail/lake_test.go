package mail

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/signup"
)

// fakeLakeWindow is made up: the county hasn't posted any 2027 dates.
var fakeLakeWindow = county.LakeWindow{Published: county.LakeDate("2027-07-26"), Deadline: county.LakeDate("2027-08-25")}

// withLakeDates enters ws as the session's posted Lake windows for the test.
// It changes a package variable: no test here may run in parallel with it.
func withLakeDates(t *testing.T, ws map[string]county.LakeWindow) {
	t.Helper()
	old := county.LakeWindows
	county.LakeWindows = map[int]map[string]county.LakeWindow{county.LakeSession: ws}
	t.Cleanup(func() { county.LakeWindows = old })
}

// TestJobLakeDates follows Lake County signups. With no dates in the county
// profile, or with Lake off, nothing but the confirmation is ever sent. Once a
// township's dates are entered its confirmed signups get one email, in the
// daytime, once a year: a date corrected later sends nothing more. The email
// has the dates, the one-click unsubscribe and no PIN, and no other list or
// township hears of it. The last day to file still sends; the day after
// doesn't.
func TestJobLakeDates(t *testing.T) {
	tj := newTestJob(t)
	tj.Lake = true
	tj.now = chicago(t, "2027-06-01", 10)
	tj.add(t, "ann@example.com", "Ela", signup.LakeTownshipOpens)
	tj.add(t, "bo@example.com", "Avon", signup.LakeTownshipOpens)
	tj.add(t, "cy@example.com", "Ela", signup.TownshipOpens) // Cook's list, under a Lake name: never a Lake email
	tj.run(t)
	sent := tj.fake.take()
	tj.confirmAll(t, sent)
	for _, m := range sent {
		if m.To == "ann@example.com" && !strings.Contains(m.Text, "Ela Township, Lake County: one email when the county posts its 2027 dates.") {
			t.Errorf("Ann's confirmation doesn't say what she'll get:\n%s", m.Text)
		}
	}
	for _, day := range []string{"2027-06-02", "2027-07-26", "2027-08-20"} {
		tj.now = chicago(t, day, 12)
		tj.run(t)
		if got := tj.fake.take(); len(got) > 0 {
			t.Errorf("%s, no Lake dates entered: sent %s", day, subjects(got))
		}
	}

	withLakeDates(t, map[string]county.LakeWindow{"Ela": fakeLakeWindow})
	tj.Lake = false // the site's Lake switch is off: no email links to a Lake page that 404s
	tj.now = chicago(t, "2027-08-21", 9)
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("Lake off: sent %s", subjects(got))
	}
	tj.Lake = true
	for _, s := range []struct {
		day  string
		hour int
		want string
	}{
		{"2027-08-21", 7, ""}, // before 8 a.m. in Chicago
		{"2027-08-21", 8, "ann@example.com: Ela Township, Lake County: appeal dates posted"},
		{"2027-08-22", 12, ""},
	} {
		tj.now = chicago(t, s.day, s.hour)
		tj.run(t)
		got := tj.fake.take()
		tj.run(t)
		if again := tj.fake.take(); len(again) > 0 {
			t.Errorf("%s %d:00: second run sent %s", s.day, s.hour, subjects(again))
		}
		if subjects(got) != s.want {
			t.Fatalf("%s %d:00: sent %q, want %q", s.day, s.hour, subjects(got), s.want)
		}
		if len(got) == 1 {
			m := got[0]
			for _, want := range []string{"Publication date: Monday, July 26, 2027", "Last day to file: Wednesday, August 25, 2027"} {
				if !strings.Contains(m.Text, want) {
					t.Errorf("the email lacks %q:\n%s", want, m.Text)
				}
			}
			for _, want := range []string{"https://assessgap.com/il/lake/townships/ela", county.LakeSmartfileURL} {
				if !strings.Contains(m.Text, want) || !strings.Contains(m.HTML, want) {
					t.Errorf("the email lacks the link %s", want)
				}
			}
			if m.Unsubscribe == "" || !strings.Contains(m.Text, m.Unsubscribe) {
				t.Errorf("the email has no one-click unsubscribe")
			}
		}
	}

	// The county corrects the date: the email said it was the only one.
	corrected := fakeLakeWindow
	corrected.Deadline = county.LakeDate("2027-08-26")
	withLakeDates(t, map[string]county.LakeWindow{"Ela": corrected})
	tj.now = chicago(t, "2027-08-23", 12)
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("after a corrected date: sent %s", subjects(got))
	}
	withLakeDates(t, map[string]county.LakeWindow{"Ela": fakeLakeWindow})

	// Signed up on the last day to file: still sent, at once.
	tj.now = chicago(t, "2027-08-25", 9)
	tj.add(t, "di@example.com", "Ela", signup.LakeTownshipOpens)
	tj.run(t)
	tj.confirmAll(t, tj.fake.take())
	tj.now = tj.now.Add(time.Hour)
	tj.run(t)
	if got := subjects(tj.fake.take()); got != "di@example.com: Ela Township, Lake County: appeal dates posted" {
		t.Errorf("on the last day to file: sent %q", got)
	}

	// The day after, a new signup hears nothing.
	tj.now = chicago(t, "2027-08-26", 12)
	tj.add(t, "ed@example.com", "Ela", signup.LakeTownshipOpens)
	tj.run(t)
	tj.confirmAll(t, tj.fake.take())
	tj.now = tj.now.Add(time.Hour)
	tj.run(t)
	if got := tj.fake.take(); len(got) > 0 {
		t.Errorf("after the deadline: sent %s", subjects(got))
	}
	if strings.Contains(tj.logs.String(), "@example.com") {
		t.Errorf("the job logged an address:\n%s", tj.logs)
	}
}

// TestLakeOn: the sender's Lake switch is a Lake database named and there,
// so a switch left pointing at a missing file sends no Lake email.
func TestLakeOn(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lake.db")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{"": false, file + ".missing": false, file: true} {
		if got := lakeOn(path); got != want {
			t.Errorf("lakeOn(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestItemLineLake: the confirmation's line for a Lake signup in each state
// of its township's dates.
func TestItemLineLake(t *testing.T) {
	it := signup.Item{Township: "Ela", Reason: signup.LakeTownshipOpens}
	at := func(day string) time.Time { return county.LakeDate(day).Add(12 * time.Hour) }
	if got, want := ItemLine(it, at("2027-08-01")), "Ela Township, Lake County: one email when the county posts its 2027 dates."; got != want {
		t.Errorf("no dates: %q, want %q", got, want)
	}
	withLakeDates(t, map[string]county.LakeWindow{"Ela": fakeLakeWindow, "Avon": {Published: fakeLakeWindow.Published}})
	for _, tc := range []struct{ town, day, want string }{
		{"Ela", "2027-08-25", "Ela Township, Lake County: one email with its 2027 dates, which the county has posted. The last day to file is August 25, 2027."},
		{"Ela", "2027-08-26", "Ela Township, Lake County: its 2027 filing window closed on August 25, 2027."},
		{"Avon", "2027-08-01", "Avon Township, Lake County: one email when the county posts its 2027 dates."}, // half-entered: not posted
	} {
		if got := ItemLine(signup.Item{Township: tc.town, Reason: signup.LakeTownshipOpens}, at(tc.day)); got != tc.want {
			t.Errorf("%s on %s: %q, want %q", tc.town, tc.day, got, tc.want)
		}
	}
}

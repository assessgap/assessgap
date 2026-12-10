package mail

import (
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/signup"
)

// lakeDay is a date in Chicago, as Lake's posted dates are.
func lakeDay(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, bor.InChicago(time.Now()).Location())
}

// fakeLakeWindow is made up: the county hasn't posted any 2027 dates.
var fakeLakeWindow = county.LakeWindow{Published: lakeDay(2027, time.July, 26), Deadline: lakeDay(2027, time.August, 25)}

// withLakeDates enters ws as the session's posted Lake windows for the test.
func withLakeDates(t *testing.T, ws map[string]county.LakeWindow) {
	t.Helper()
	old := county.LakeWindows
	county.LakeWindows = map[int]map[string]county.LakeWindow{county.LakeSession: ws}
	t.Cleanup(func() { county.LakeWindows = old })
}

// TestJobLakeDates follows Lake County signups: with no dates in the county
// profile nothing but the confirmation is ever sent; once a township's dates
// are entered its confirmed signups get one email, in the daytime, once; a
// corrected date is a new window; the email has the dates, the one-click
// unsubscribe and no PIN; and no other list or township hears of it.
func TestJobLakeDates(t *testing.T) {
	tj := newTestJob(t)
	tj.now = chicago(t, "2027-06-01", 10)
	tj.add(t, "ann@example.com", "Ela", signup.LakeTownshipOpens)
	tj.add(t, "bo@example.com", "Avon", signup.LakeTownshipOpens)
	tj.add(t, "cy@example.com", "Ela", signup.TownshipOpens) // Cook's list, under a Lake name: never a Lake email
	tj.run(t)
	sent := tj.fake.take()
	tj.confirmAll(t, sent)
	for _, m := range sent {
		if m.To == "ann@example.com" && !strings.Contains(m.Text, "Ela Township, Lake County: one email when the Board of Review posts its dates.") {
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
			for _, want := range []string{"Assessments published: Monday, July 26, 2027", "Last day to file: Wednesday, August 25, 2027"} {
				if !strings.Contains(m.Text, want) {
					t.Errorf("the email lacks %q:\n%s", want, m.Text)
				}
			}
			for _, want := range []string{"https://assessgap.com/lake/townships/ela", county.LakeSmartfileURL} {
				if !strings.Contains(m.Text, want) || !strings.Contains(m.HTML, want) {
					t.Errorf("the email lacks the link %s", want)
				}
			}
			if m.Unsubscribe == "" || !strings.Contains(m.Text, m.Unsubscribe) {
				t.Errorf("the email has no one-click unsubscribe")
			}
		}
	}

	// The county corrects the date: a new window, so one more email.
	corrected := fakeLakeWindow
	corrected.Deadline = lakeDay(2027, time.August, 26)
	withLakeDates(t, map[string]county.LakeWindow{"Ela": corrected})
	tj.now = chicago(t, "2027-08-23", 12)
	tj.run(t)
	if got := subjects(tj.fake.take()); got != "ann@example.com: Ela Township, Lake County: appeal dates posted" {
		t.Errorf("after a corrected date: sent %q", got)
	}

	// After the last day to file, a new signup hears nothing.
	tj.now = chicago(t, "2027-08-27", 12)
	tj.add(t, "di@example.com", "Ela", signup.LakeTownshipOpens)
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

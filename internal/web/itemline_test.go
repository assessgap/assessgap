package web

import (
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/mail"
	"github.com/assessgap/assessgap/internal/signup"
)

// TestItemLineEnglish: the confirm page words each signup from the catalog,
// and the confirmation email from internal/mail; in English the two must
// say the same, on every day of the session for every list and township,
// so the page and the email can't drift apart.
func TestItemLineEnglish(t *testing.T) {
	saved := county.LakeWindows
	t.Cleanup(func() { county.LakeWindows = saved })
	county.LakeWindows = map[int]map[string]county.LakeWindow{county.LakeSession: {
		"Ela":  {Published: county.LakeDate("2027-07-26"), Deadline: county.LakeDate("2027-08-25")},
		"Avon": {Published: county.LakeDate("2027-07-26")}, // half-entered: not posted
	}}
	var items []signup.Item
	for _, tw := range bor.Townships {
		for _, r := range []string{signup.TownshipOpens, signup.CondoSupport, signup.Unsupported} {
			items = append(items, signup.Item{Township: tw, Reason: r})
		}
	}
	for _, tw := range []string{"Ela", "Avon", "Antioch"} {
		items = append(items, signup.Item{Township: tw, Reason: signup.LakeTownshipOpens})
	}
	days := []time.Time{}
	for d := county.LakeDate("2026-07-01"); d.Before(county.LakeDate("2027-09-15")); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Add(12*time.Hour), d.Add(21*time.Hour))
	}
	for _, it := range items {
		for _, now := range days {
			if got, want := itemLine(i18n.En, it, now), mail.ItemLine(it, now); got != want {
				t.Fatalf("%s %s on %s: page %q, email %q", it.Township, it.Reason, now, got, want)
			}
		}
	}
}

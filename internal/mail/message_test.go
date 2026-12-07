package mail

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/golden"
	"github.com/assessgap/assessgap/internal/signup"
)

// sampleEmails are one email of each kind, with fixed tokens and Lake Township's
// 2026 dates from internal/bor. The goldens and the compliance scan
// (internal/golden) read them.
func sampleEmails() map[string]Message {
	k, _ := NewKeys(testSecret)
	const base = "https://assessgap.com"
	unsub := base + "/unsubscribe?t=" + k.Token(PurposeUnsub, "00112233445566778899aabbccddeeff")
	g := bor.StatusOf("Lake", bor.Schedule[4].Open).Group
	w := Window{Township: "Lake", Opened: g.Open, Closes: g.Close, EvidenceDue: g.EvidenceDue,
		TownshipURL: base + "/townships/" + bor.Slug("Lake"), Unsubscribe: unsub}
	confirm, _ := RenderConfirm("delivered@resend.dev", Confirm{
		Items: []signup.Item{{Township: "Lake", Reason: signup.TownshipOpens}, {Township: "Lake View", Reason: signup.TownshipOpens},
			{Township: "Lake", Reason: signup.CondoSupport}, {Township: "Lake", Reason: signup.Unsupported}},
		Now:         bor.Schedule[4].Open.Add(36 * time.Hour), // December 2, 2026, noon in Chicago
		ConfirmURL:  base + "/confirm?t=" + k.Token(PurposeConfirm, "ffeeddccbbaa99887766554433221100"),
		Unsubscribe: unsub,
	})
	open, _ := RenderOpen("delivered@resend.dev", w)
	last7, _ := RenderLast7("delivered@resend.dev", w)
	w.Only = true
	only, _ := RenderOpen("delivered@resend.dev", w)
	return map[string]Message{"confirm": confirm, "open": open, "open-only": only, "last7": last7}
}

// TestGoldenEmails: each email's subject, headers, text and HTML. Rewrite
// with go test ./internal/mail -run Golden -update.
func TestGoldenEmails(t *testing.T) {
	for name, m := range sampleEmails() {
		lines := []string{"Subject: " + m.Subject, "List-Unsubscribe: <" + m.Unsubscribe + ">", "", "--- text"}
		lines = append(lines, strings.Split(strings.TrimRight(m.Text, "\n"), "\n")...)
		lines = append(lines, "--- html")
		lines = append(lines, strings.Split(strings.TrimSpace(m.HTML), "\n")...)
		golden.CheckLines(t, "mail/"+name+".txt", name+" email",
			"The "+name+" email (internal/mail), Lake Township's 2026 dates\nRegenerate deliberately: go test ./internal/mail -run Golden -update", lines)
	}
}

// TestEmailLinks: no images, and every link goes to the site or the Board
// of Review, so nothing in an email tracks its reader. The unsubscribe link
// is in the header, the text and the HTML alike.
func TestEmailLinks(t *testing.T) {
	href := regexp.MustCompile(`href="([^"]*)"`)
	url := regexp.MustCompile(`https?://\S+`)
	for name, m := range sampleEmails() {
		if strings.Contains(strings.ToLower(m.HTML), "<img") {
			t.Errorf("%s: HTML has an image", name)
		}
		var links []string
		for _, h := range href.FindAllStringSubmatch(m.HTML, -1) {
			links = append(links, strings.ReplaceAll(h[1], "&amp;", "&"))
		}
		links = append(links, url.FindAllString(m.Text, -1)...)
		for _, l := range links {
			if !strings.HasPrefix(l, "https://assessgap.com/") && !strings.HasPrefix(l, "https://www.cookcountyboardofreview.com/") &&
				!strings.HasPrefix(l, "https://appeals.cookcountyboardofreview.com/") {
				t.Errorf("%s: link %s", name, l)
			}
			if strings.Contains(l, "utm_") {
				t.Errorf("%s: tracking parameter in %s", name, l)
			}
		}
		if !strings.Contains(m.Text, m.Unsubscribe) || !strings.Contains(m.HTML, m.Unsubscribe) {
			t.Errorf("%s: the unsubscribe link isn't in both parts", name)
		}
		if len(m.Subject) > 70 {
			t.Errorf("%s: subject %d characters", name, len(m.Subject))
		}
	}
}

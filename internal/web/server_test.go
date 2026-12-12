package web

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/store"
)

func TestMain(m *testing.M) { os.Exit(fixture.Main(m)) }

// newSite serves the frozen fixture database (testdata/fixture) with an
// empty app database.
func newSite(t *testing.T, dev bool) (*Server, *httptest.Server) {
	t.Helper()
	app, err := store.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	site, err := New(fixture.Open(t), app, dev, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	<-site.Ready()
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)
	return site, ts
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	_, ts := newSite(t, true)
	return ts
}

// get fetches url and returns the status, headers and body.
func get(t *testing.T, url string) (int, http.Header, []byte) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, body
}

func TestReportPDF(t *testing.T) {
	ts := newTestServer(t)
	tests := []struct {
		name        string
		path        string
		status      int
		disposition string // "" for errors, which must not be PDFs
	}{
		{"supported", "/il/cook/check/13331030130000/report.pdf", 200, `attachment; filename="assessgap-13331030130000.pdf"`},
		{"dashes are stripped", "/il/cook/check/13-33-103-013-0000/report.pdf", 200, `attachment; filename="assessgap-13331030130000.pdf"`},
		{"unsupported property", "/il/cook/check/13331120411001/report.pdf", 404, ""},
		{"unknown PIN", "/il/cook/check/99999999999999/report.pdf", 404, ""},
		{"malformed PIN", "/il/cook/check/1328abc/report.pdf", 404, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, header, body := get(t, ts.URL+tt.path)
			if status != tt.status {
				t.Fatalf("status %d, want %d", status, tt.status)
			}
			if got := header.Get("Content-Disposition"); got != tt.disposition {
				t.Errorf("Content-Disposition %q, want %q", got, tt.disposition)
			}
			if isPDF := bytes.HasPrefix(body, []byte("%PDF-")); isPDF != (tt.disposition != "") {
				t.Errorf("PDF body = %v, want %v", isPDF, tt.disposition != "")
			}
		})
	}
}

// TestReportPageOffersPDF checks the one rule for the evidence report (#57):
// the packet screen offers it to every home we can compare, above, in line or
// below, and report.pdf serves it to exactly those. A home with no report gets
// a page that says so, never "couldn't find that page or PIN".
func TestReportPageOffersPDF(t *testing.T) {
	ts := newTestServer(t)
	tests := []struct {
		name, pin string
		offer     bool
	}{
		{"above", "13331030130000", true},
		{"in line", "13331110210000", true},
		{"below, lowest tier", "13331020180000", true},
		{"too few similar homes", "13332280060000", false},
		{"condo", "13331120411001", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _, body := get(t, ts.URL+"/il/cook/check/"+tt.pin+"/packet")
			if status != 200 {
				t.Fatalf("status %d", status)
			}
			if got := bytes.Contains(body, []byte("/il/cook/check/"+tt.pin+"/report.pdf")); got != tt.offer {
				t.Errorf("PDF link shown = %v, want %v", got, tt.offer)
			}
			status, _, body = get(t, ts.URL+"/il/cook/check/"+tt.pin+"/report.pdf")
			if isPDF := status == 200 && bytes.HasPrefix(body, []byte("%PDF-")); isPDF != tt.offer {
				t.Errorf("report.pdf: status %d, PDF %v, want PDF %v", status, isPDF, tt.offer)
			}
			if !tt.offer && (!bytes.Contains(body, []byte("so there's none for this one")) ||
				bytes.Contains(body, []byte("couldn't find")) || !bytes.Contains(body, []byte(`href="/il/cook/check/`+tt.pin+`"`))) {
				t.Errorf("report.pdf for a home without one doesn't say so, or lacks the link to its check:\n%s", body)
			}
		})
	}
}

// TestSecurityHeaders checks the headers every response carries, and that
// search engines are asked not to index a dev server or, in production, a
// report or its PDF (they name the home and its neighbors).
func TestSecurityHeaders(t *testing.T) {
	for _, dev := range []bool{false, true} {
		_, ts := newSite(t, dev)
		for _, path := range []string{"/", "/il/cook/check/13331030130000", "/il/cook/check/13331030130000/report.pdf", "/nope"} {
			_, h, _ := get(t, ts.URL+path)
			want := map[string]string{
				"Content-Security-Policy": "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; " +
					"form-action 'self'; frame-ancestors 'none'; base-uri 'self'",
				"X-Content-Type-Options": "nosniff",
				"Referrer-Policy":        "strict-origin-when-cross-origin",
			}
			switch {
			case dev:
				want["X-Robots-Tag"] = "noindex, nofollow"
			case strings.HasPrefix(path, "/il/cook/check/"):
				want["X-Robots-Tag"] = "noindex"
			default:
				want["X-Robots-Tag"] = ""
			}
			for k, v := range want {
				if h.Get(k) != v {
					t.Errorf("dev=%v %s: %s = %q, want %q", dev, path, k, h.Get(k), v)
				}
			}
		}
	}
}

func postNotify(t *testing.T, ts *httptest.Server, form url.Values, header map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest("POST", ts.URL+"/notify", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body) + "\nRetry-After: " + resp.Header.Get("Retry-After")
}

// TestNotifyCrossOrigin checks that another site can't post the signup form.
func TestNotifyCrossOrigin(t *testing.T) {
	_, ts := newSite(t, false)
	form := url.Values{"email": {"a@example.com"}}
	if code, _ := postNotify(t, ts, form, map[string]string{"Sec-Fetch-Site": "cross-site"}); code != http.StatusForbidden {
		t.Errorf("cross-site post: status %d, want 403", code)
	}
	if code, _ := postNotify(t, ts, form, map[string]string{"Sec-Fetch-Site": "same-origin"}); code != 200 {
		t.Errorf("same-origin post: status %d, want 200", code)
	}
}

// TestNotifyRateLimit checks 10 signups per client per 10 minutes. The test
// client is loopback, so X-Forwarded-For (set by Caddy in production) names it.
func TestNotifyRateLimit(t *testing.T) {
	_, ts := newSite(t, false)
	form := url.Values{"email": {"a@example.com"}}
	for i := 1; i <= 10; i++ {
		if code, _ := postNotify(t, ts, form, map[string]string{"X-Forwarded-For": "203.0.113.1"}); code != 200 {
			t.Fatalf("request %d: status %d, want 200", i, code)
		}
	}
	code, body := postNotify(t, ts, form, map[string]string{"X-Forwarded-For": "203.0.113.1"})
	if code != http.StatusTooManyRequests || !strings.HasSuffix(body, "Retry-After: 600") {
		t.Errorf("11th request: status %d, %q; want 429 with Retry-After 600", code, body)
	}
	if code, _ := postNotify(t, ts, form, map[string]string{"X-Forwarded-For": "203.0.113.2"}); code != 200 {
		t.Errorf("another client: status %d, want 200", code)
	}
}

// TestNotifyInput checks what the signup form stores: never the PIN, which
// only finds the township.
func TestNotifyInput(t *testing.T) {
	site, ts := newSite(t, false)
	tests := []struct {
		name   string
		form   url.Values
		status int
		stored string // "email|township|reason", or "" for nothing stored
	}{
		{"valid, with PIN", url.Values{"email": {"Ann@Example.com"}, "pin": {"13331030130000"}, "reason": {"unsupported"}},
			200, "ann@example.com|Jefferson|unsupported"},
		{"bad PIN and reason are dropped", url.Values{"email": {"bo@example.com"}, "pin": {"1333'; --"}, "reason": {"<script>"}, "township": {"worth"}},
			200, "bo@example.com|Worth|township-opens"},
		{"a township reminder needs a township", url.Values{"email": {"bo@example.com"}, "pin": {"1333'; --"}}, 200, ""},
		{"township page", url.Values{"email": {"di@example.com"}, "township": {"lake-view"}, "reason": {"township-opens"}},
			200, "di@example.com|Lake View|township-opens"},
		{"PIN's township wins", url.Values{"email": {"ed@example.com"}, "pin": {"13331030130000"}, "township": {"worth"}},
			200, "ed@example.com|Jefferson|township-opens"},
		{"unknown township refused", url.Values{"email": {"fe@example.com"}, "township": {"springfield"}}, 200, ""},
		{"condo needs no township", url.Values{"email": {"fe@example.com"}, "reason": {"condo-support"}}, 200, "fe@example.com||condo-support"},
		{"display-name form rejected", url.Values{"email": {"Cy <cy@example.com>"}}, 200, ""},
		{"not an email", url.Values{"email": {"nope"}}, 200, ""},
		{"header injection", url.Values{"email": {"a@example.com\r\nBcc: b@example.com"}}, 200, ""},
		{"no dot in the domain", url.Values{"email": {"a@localhost"}}, 200, ""},
		{"too long", url.Values{"email": {strings.Repeat("a", 250) + "@example.com"}}, 200, ""},
		{"oversized body", url.Values{"email": {"d@example.com"}, "x": {strings.Repeat("x", 5000)}}, 400, ""},
		// The one form for a home we can't check (#88): each ticked list is a
		// row, still without the PIN.
		{"both lists", url.Values{"email": {"gi@example.com"}, "pin": {"13331120411001"},
			"offer": {"township-opens", "condo-support"}, "reason": {"township-opens", "condo-support"}},
			200, "gi@example.com|Jefferson|condo-support,gi@example.com|Jefferson|township-opens"},
		{"one list ticked", url.Values{"email": {"gi@example.com"}, "pin": {"13331120411001"},
			"offer": {"township-opens", "condo-support"}, "reason": {"condo-support"}},
			200, "gi@example.com|Jefferson|condo-support"},
		{"none ticked", url.Values{"email": {"gi@example.com"}, "pin": {"13331120411001"},
			"offer": {"township-opens", "condo-support"}}, 200, ""},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := site.App.Exec(`DELETE FROM signup`); err != nil {
				t.Fatal(err)
			}
			// Each case from its own client, clear of the per-IP limit.
			code, _ := postNotify(t, ts, tt.form, map[string]string{"X-Forwarded-For": "203.0.113." + strconv.Itoa(i+1)})
			if code != tt.status {
				t.Fatalf("status %d, want %d", code, tt.status)
			}
			var got string
			err := site.App.QueryRow(`SELECT COALESCE(group_concat(email || '|' || township || '|' || reason, ','), '')
				FROM (SELECT * FROM signup ORDER BY reason)`).Scan(&got)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.stored {
				t.Errorf("stored %q, want %q", got, tt.stored)
			}
		})
	}
}

// TestNotifyFocus: a reply marks where the page puts focus after the swap
// (htmx and flow.js focus [autofocus]), and a rejected address comes back
// as typed, to correct rather than retype (#182).
func TestNotifyFocus(t *testing.T) {
	_, ts := newSite(t, false)
	field := regexp.MustCompile(`<input [^>]*id="email"[^>]*>`)
	errLine := regexp.MustCompile(`<p [^>]*id="email-error"[^>]*>`)
	tests := []struct {
		name      string
		form      url.Values
		field     []string // in the email input
		fieldNot  []string
		errLine   []string // in the error message's <p>
		elsewhere string   // a pattern anywhere in the reply
	}{
		{"bad address: focus it, as typed", url.Values{"email": {"a@b"}, "township": {"worth"}},
			[]string{`value="a@b"`, "autofocus", `aria-invalid="true"`, `aria-describedby="email-error"`}, nil, nil, ""},
		{"none ticked: focus the message, keep the address", url.Values{"email": {"hu@example.com"}, "pin": {"13331120411001"},
			"offer": {"township-opens", "condo-support"}},
			[]string{`value="hu@example.com"`}, []string{"autofocus"}, []string{`tabindex="-1"`, "autofocus"}, ""},
		{"no township: focus the message, the address isn't wrong", url.Values{"email": {"kim@example.com"}, "township": {"springfield"}},
			[]string{`value="kim@example.com"`}, []string{"autofocus", "aria-invalid"}, []string{`tabindex="-1"`, "autofocus"}, ""},
		{"thanks: focus it", url.Values{"email": {"jo@example.com"}, "township": {"worth"}},
			nil, nil, nil, `<div [^>]*aria-labelledby="notify-thanks"[^>]* autofocus [^>]*role="group" [^>]*tabindex="-1"`},
	}
	client := 0
	for _, tt := range tests {
		for _, htmx := range []bool{true, false} {
			client++ // each post from its own client, clear of the per-IP limit
			h := map[string]string{"X-Forwarded-For": "203.0.113." + strconv.Itoa(client)}
			if htmx {
				h["HX-Request"] = "true"
			}
			_, body := postNotify(t, ts, tt.form, h)
			f, e := field.FindString(body), errLine.FindString(body)
			for _, want := range tt.field {
				if !strings.Contains(f, want) {
					t.Errorf("%s (htmx %v): email field %q lacks %s", tt.name, htmx, f, want)
				}
			}
			for _, not := range tt.fieldNot {
				if strings.Contains(f, not) {
					t.Errorf("%s (htmx %v): email field %q has %s", tt.name, htmx, f, not)
				}
			}
			for _, want := range tt.errLine {
				if !strings.Contains(e, want) {
					t.Errorf("%s (htmx %v): error line %q lacks %s", tt.name, htmx, e, want)
				}
			}
			if !regexp.MustCompile(tt.elsewhere).MatchString(body) {
				t.Errorf("%s (htmx %v): reply lacks %s", tt.name, htmx, tt.elsewhere)
			}
		}
	}
}

// TestNotifyNoneTicked: the two-list form sent with no box ticked comes back
// with the boxes as they were, and the error isn't pinned on the address.
func TestNotifyNoneTicked(t *testing.T) {
	_, ts := newSite(t, false)
	_, body := postNotify(t, ts, url.Values{"email": {"hu@example.com"}, "pin": {"13331120411001"},
		"offer": {"township-opens", "condo-support"}}, nil)
	ticked := regexp.MustCompile(`<input [^>]*\schecked[\s>]`)
	if !strings.Contains(body, "Choose at least one") || ticked.MatchString(body) || strings.Contains(body, `aria-invalid`) {
		t.Errorf("none-ticked reply re-ticks a box or marks the address wrong:\n%s", body)
	}
}

// TestNotifyRepeat: signing up twice keeps one row, and the reply is the
// same both times, so the form can't tell anyone who is on the list. It needs
// its own server: TestNotifyInput's posts use up the per-IP limit.
func TestNotifyRepeat(t *testing.T) {
	site, ts := newSite(t, false)
	form := url.Values{"email": {"ann@example.com"}, "pin": {"13331030130000"}}
	var replies []string
	for i := range 2 {
		code, body := postNotify(t, ts, form, nil)
		if code != 200 {
			t.Fatalf("signup %d: status %d, want 200", i+1, code)
		}
		replies = append(replies, body)
	}
	if replies[0] != replies[1] {
		t.Errorf("a repeat signup's reply differs from a new one's:\n%s\n---\n%s", replies[0], replies[1])
	}
	var n int
	if err := site.App.QueryRow(`SELECT COUNT(*) FROM signup WHERE email = 'ann@example.com'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d rows after a repeat signup (%v), want 1", n, err)
	}
}

// TestNotifySecondTownship: the same email can sign up from two township
// pages (they send no PIN), and repeating one township stores nothing.
func TestNotifySecondTownship(t *testing.T) {
	site, ts := newSite(t, false)
	postNotify(t, ts, url.Values{"email": {"gu@example.com"}, "township": {"worth"}}, nil)
	postNotify(t, ts, url.Values{"email": {"gu@example.com"}, "township": {"lake"}}, nil)
	postNotify(t, ts, url.Values{"email": {"gu@example.com"}, "township": {"lake"}}, nil)
	var got string
	if err := site.App.QueryRow(`SELECT group_concat(township, ',') FROM (SELECT township FROM signup WHERE email = 'gu@example.com' ORDER BY township)`).Scan(&got); err != nil || got != "Lake,Worth" {
		t.Errorf("stored townships %q (%v), want Lake,Worth", got, err)
	}
}

// TestBackTo: the details page's "Back to your steps" returns only to this
// home's own guided-check screens, never off the site or to another home.
func TestBackTo(t *testing.T) {
	const pin = "13331030130000"
	for _, c := range []struct {
		from, want string
		flow       bool
	}{
		{"/il/cook/check/" + pin, "/il/cook/check/" + pin, true},
		{"/il/cook/check/" + pin + "?rec=no&wrong=sf", "/il/cook/check/" + pin + "?rec=no&wrong=sf", true},
		{"/il/cook/check/" + pin + "/packet?rec=yes", "/il/cook/check/" + pin + "/packet?rec=yes", true},
		{"", "/il/cook/check/" + pin, false},
		{"https://evil.example/", "/il/cook/check/" + pin, false},
		{"//evil.example/check/" + pin, "/il/cook/check/" + pin, false},
		{"/il/cook/check/" + pin + "//evil.example", "/il/cook/check/" + pin, false},
		{"/il/cook/check/" + pin + "/\\evil.example", "/il/cook/check/" + pin, false},
		{"/il/cook/check/13331020180000", "/il/cook/check/" + pin, false},
		{"/il/cook/check/" + pin + "0", "/il/cook/check/" + pin, false},
		{"/il/cook/check/" + pin + "/details?from=x", "/il/cook/check/" + pin, false},
		// A details link shared before the move: its step, at the new URL.
		{"/check/" + pin + "/file?rec=no", "/il/cook/check/" + pin + "/file?rec=no", true},
		{"/check/" + pin + "//evil.example", "/il/cook/check/" + pin, false},
	} {
		got, flow := backTo(pin, c.from)
		if got != c.want || flow != c.flow {
			t.Errorf("backTo(%q) = %q, %v; want %q, %v", c.from, got, flow, c.want, c.flow)
		}
	}
}

// TestClientIPv6: one IPv6 host's /64 counts as one client.
func TestClientIPv6(t *testing.T) {
	for _, c := range [][2]string{
		{"203.0.113.9:4000", "203.0.113.9"},
		{"[2001:db8:1:2:aaaa::1]:4000", "2001:db8:1:2::/64"},
		{"[2001:db8:1:2:bbbb::9]:4000", "2001:db8:1:2::/64"},
	} {
		r := httptest.NewRequest("POST", "/notify", nil)
		r.RemoteAddr = c[0]
		if got := clientIP(r); got != c[1] {
			t.Errorf("clientIP(%s) = %s, want %s", c[0], got, c[1])
		}
	}
}

// TestMaskPIN: the request log never has a PIN.
func TestMaskPIN(t *testing.T) {
	for in, want := range map[string]string{
		"/il/cook/check/13331030130000/packet": "/il/cook/check/{pin}/packet",
		"/il/cook/check/13-33-103-013-0000":    "/il/cook/check/{pin}",
		"/il/cook/townships/lake":              "/il/cook/townships/lake",
		"/il/lake/check/02-07-401-105/file":    "/il/lake/check/{pin}/file",
		"/es/il/cook/check/13331030130000":     "/es/il/cook/check/{pin}",
		"/pl/pl/il/lake/check/0207401105":      "/pl/pl/il/lake/check/{pin}",
		// Old URLs still arrive, and are logged as they redirect.
		"/check/13331030130000/report.pdf": "/check/{pin}/report.pdf",
		"/lake/check/0207401105":           "/lake/check/{pin}",
		"/es/check/13-33-103-013-0000":     "/es/check/{pin}",
	} {
		if got := maskPIN(in); got != want {
			t.Errorf("maskPIN(%s) = %s, want %s", in, got, want)
		}
	}
}

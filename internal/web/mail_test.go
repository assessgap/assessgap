package web

import (
	"bytes"
	"context"
	"html"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/mail"
)

type recorder struct {
	mu   sync.Mutex
	msgs []mail.Message
}

func (r *recorder) Send(_ context.Context, m mail.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.msgs = append(r.msgs, m)
	return nil
}

// link is the token of the first path link in text.
func link(t *testing.T, text, path string) string {
	t.Helper()
	i := strings.Index(text, path+"?t=")
	if i < 0 {
		t.Fatalf("no %s link in:\n%s", path, text)
	}
	return strings.Fields(text[i+len(path)+3:])[0]
}

func post(t *testing.T, u, ctype string, body io.Reader, header map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest("POST", u, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", ctype)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// TestMailFlow: a signup gets its confirmation without waiting on the
// request; opening the link changes nothing until the button; one-click
// unsubscribe works from another origin with either body encoding; and the
// pages keep their token out of Referer headers, caches and logs.
func TestMailFlow(t *testing.T) {
	site, ts := newSite(t, false)
	var logs bytes.Buffer
	site.Log = slog.New(slog.NewTextHandler(&logs, nil))
	keys, err := mail.NewKeys("web-test-secret-web-test-secret-0123456")
	if err != nil {
		t.Fatal(err)
	}
	rec := &recorder{}
	site.SetMail(&keys, &mail.Job{DB: site.App, Sender: rec, Keys: keys, Base: "https://assessgap.com",
		Limits: mail.DefaultLimits, Log: site.Log, Now: time.Now})

	if code, _ := postNotify(t, ts, url.Values{"email": {"Ann@Example.com"}, "township": {"lake"}}, nil); code != 200 {
		t.Fatalf("signup: %d", code)
	}
	site.Close(context.Background())
	if len(rec.msgs) != 1 || rec.msgs[0].To != "ann@example.com" {
		t.Fatalf("confirmations: %+v", rec.msgs)
	}
	m := rec.msgs[0]
	confirm := link(t, m.Text, "/confirm")
	unsub := link(t, m.Text, "/unsubscribe")

	confirmed := func() bool {
		var n int
		if err := site.App.QueryRow(`SELECT COUNT(*) FROM signup WHERE confirmed_at IS NOT NULL`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	code, hdr, body := get(t, ts.URL+"/confirm?t="+confirm)
	if code != 200 || !strings.Contains(string(body), "Lake Township") || !strings.Contains(string(body), `method="post"`) {
		t.Errorf("GET /confirm: %d\n%s", code, body)
	}
	if hdr.Get("Referrer-Policy") != "no-referrer" || hdr.Get("Cache-Control") != "no-store" {
		t.Errorf("GET /confirm headers: %v", hdr)
	}
	if confirmed() {
		t.Error("opening the confirm link confirmed")
	}
	if code, body := post(t, ts.URL+"/confirm?t="+confirm, "application/x-www-form-urlencoded", nil, nil); code != 200 || !strings.Contains(body, "Your email is confirmed") {
		t.Errorf("POST /confirm: %d\n%s", code, body)
	}
	if !confirmed() {
		t.Error("the button didn't confirm")
	}

	// A confirm token can't unsubscribe, and nonsense or no token gets the
	// unsubscribe link's own page with a 400 (#193), by GET or POST.
	for _, bad := range []string{confirm, "x", ""} {
		code, body := post(t, ts.URL+"/unsubscribe?t="+bad, "application/x-www-form-urlencoded", strings.NewReader("List-Unsubscribe=One-Click"), nil)
		if code != http.StatusBadRequest || !isPage(body, "mail.unsub_invalid.title") {
			t.Errorf("POST /unsubscribe?t=%q: %d\n%s", bad, code, body)
		}
	}
	for _, p := range []string{"/unsubscribe", "/unsubscribe?t=x", "/unsubscribe?t=" + confirm} {
		if code, _, body := get(t, ts.URL+p); code != http.StatusBadRequest || !isPage(string(body), "mail.unsub_invalid.title") {
			t.Errorf("GET %s: %d\n%s", p, code, body)
		}
	}
	// And a confirm link with no token, or another's, gets the confirm page's.
	for _, p := range []string{"/confirm", "/confirm?t=x", "/confirm?t=" + unsub} {
		if code, _, body := get(t, ts.URL+p); code != http.StatusBadRequest || !isPage(string(body), "mail.invalid.title") {
			t.Errorf("GET %s: %d\n%s", p, code, body)
		}
	}
	if _, _, body := get(t, ts.URL+"/unsubscribe?t="+unsub); !strings.Contains(string(body), "Unsubscribe") {
		t.Errorf("GET /unsubscribe:\n%s", body)
	}
	// RFC 8058, posted from a webmail origin, urlencoded then multipart.
	cross := map[string]string{"Origin": "https://mail.yahoo.com", "Sec-Fetch-Site": "cross-site"}
	code, sbody := post(t, ts.URL+"/unsubscribe?t="+unsub, "application/x-www-form-urlencoded", strings.NewReader("List-Unsubscribe=One-Click"), cross)
	if code != 200 || !strings.Contains(sbody, "unsubscribed</h1>") {
		t.Errorf("one-click unsubscribe: %d\n%s", code, sbody)
	}
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	if err := mw.WriteField("List-Unsubscribe", "One-Click"); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	if code, body := post(t, ts.URL+"/unsubscribe?t="+unsub, mw.FormDataContentType(), &mp, cross); code != 200 || !strings.Contains(body, "unsubscribed</h1>") {
		t.Errorf("one-click again, multipart: %d\n%s", code, body)
	}
	var left int
	if err := site.App.QueryRow(`SELECT COUNT(*) FROM signup WHERE email IS NOT NULL`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d addresses after unsubscribing (%v)", left, err)
	}
	// The confirm token is still ours, but its signups are gone: 404.
	if code, _, body := get(t, ts.URL+"/confirm?t="+confirm); code != http.StatusNotFound || !isPage(string(body), "mail.invalid.title") {
		t.Errorf("GET /confirm after unsubscribing: %d\n%s", code, body)
	}
	// The form doesn't store an unsubscribed address again (any spelling),
	// and answers as it always does.
	if code, body := postNotify(t, ts, url.Values{"email": {"ann+again@example.com"}, "township": {"lake"}}, nil); code != 200 || !strings.Contains(body, "Check your email") {
		t.Errorf("signup after unsubscribing: %d\n%s", code, body)
	}
	if err := site.App.QueryRow(`SELECT COUNT(*) FROM signup WHERE email IS NOT NULL`).Scan(&left); err != nil || left != 0 {
		t.Errorf("an unsubscribed address was stored again (%d rows, %v)", left, err)
	}
	// The confirm form still refuses another origin.
	if code, _ := post(t, ts.URL+"/confirm?t="+confirm, "application/x-www-form-urlencoded", nil, cross); code != http.StatusForbidden {
		t.Errorf("cross-site POST /confirm: %d, want 403", code)
	}
	if strings.Contains(logs.String(), "ann@") || strings.Contains(logs.String(), confirm) || strings.Contains(logs.String(), unsub) {
		t.Errorf("the server logged an address or a token:\n%s", logs.String())
	}
}

// TestMailLinksKeepLanguage: a signup made on the Spanish site gets email
// links under /es while the sender has Spanish on, and those pages and their
// buttons stay in Spanish; with Spanish off for the sender, the links are the
// plain English ones, never a prefix that would 404.
func TestMailLinksKeepLanguage(t *testing.T) {
	for _, tc := range []struct {
		name      string
		jobLangs  []i18n.Lang
		confirm   string
		unsub     string
		prefix    string // the links' path prefix, for following them
		pagesLang i18n.Lang
	}{
		{"es on", []i18n.Lang{i18n.Es}, "https://assessgap.com/es/confirm?t=", "https://assessgap.com/es/unsubscribe?t=", "/es", i18n.Es},
		{"es off", nil, "https://assessgap.com/confirm?t=", "https://assessgap.com/unsubscribe?t=", "", i18n.En},
	} {
		t.Run(tc.name, func(t *testing.T) {
			site, ts := newSite(t, false)
			site.EnableLangs([]i18n.Lang{i18n.Es})
			keys, err := mail.NewKeys("web-test-secret-web-test-secret-0123456")
			if err != nil {
				t.Fatal(err)
			}
			rec := &recorder{}
			site.SetMail(&keys, &mail.Job{DB: site.App, Sender: rec, Keys: keys, Base: "https://assessgap.com",
				Limits: mail.DefaultLimits, Log: site.Log, Now: time.Now, Langs: tc.jobLangs})
			form := url.Values{"email": {"ann@example.com"}, "township": {"lake"}}
			if code, body := post(t, ts.URL+"/es/notify", "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), nil); code != 200 {
				t.Fatalf("signup: %d\n%s", code, body)
			}
			site.Close(context.Background())
			if len(rec.msgs) != 1 {
				t.Fatalf("confirmations: %+v", rec.msgs)
			}
			m := rec.msgs[0]
			if !strings.Contains(m.Text, tc.confirm) || !strings.Contains(m.Text, tc.unsub) || !strings.HasPrefix(m.Unsubscribe, tc.unsub) {
				t.Fatalf("links, want %s and %s:\n%s", tc.confirm, tc.unsub, m.Text)
			}
			prefix := tc.prefix
			confirm := link(t, m.Text, prefix+"/confirm")
			unsub := link(t, m.Text, prefix+"/unsubscribe")

			heading := func(body string, key string) bool {
				return strings.Contains(html.UnescapeString(body), ">"+i18n.T(tc.pagesLang, key)+"</h1>")
			}
			code, _, body := get(t, ts.URL+prefix+"/confirm?t="+confirm)
			if code != 200 || !heading(string(body), "mail.confirm.title") || !strings.Contains(string(body), `action="`+prefix+`/confirm?t=`) {
				t.Errorf("GET %s/confirm: %d\n%s", prefix, code, body)
			}
			if code, body := post(t, ts.URL+prefix+"/confirm?t="+confirm, "application/x-www-form-urlencoded", nil, nil); code != 200 || !heading(body, "mail.confirmed.title") {
				t.Errorf("POST %s/confirm: %d\n%s", prefix, code, body)
			}
			code, _, body = get(t, ts.URL+prefix+"/unsubscribe?t="+unsub)
			if code != 200 || !heading(string(body), "mail.unsub.title") || !strings.Contains(string(body), `action="`+prefix+`/unsubscribe?t=`) {
				t.Errorf("GET %s/unsubscribe: %d\n%s", prefix, code, body)
			}
			if code, body := post(t, ts.URL+prefix+"/unsubscribe?t="+unsub, "application/x-www-form-urlencoded", nil, nil); code != 200 || !heading(body, "mail.unsubscribed.title") {
				t.Errorf("POST %s/unsubscribe: %d\n%s", prefix, code, body)
			}
		})
	}
}

// TestMailNotConfigured: without the secret a signup is still stored, and a
// link gets the friendly page.
func TestMailNotConfigured(t *testing.T) {
	site, ts := newSite(t, false)
	postNotify(t, ts, url.Values{"email": {"bo@example.com"}, "township": {"worth"}}, nil)
	var n int
	if err := site.App.QueryRow(`SELECT COUNT(*) FROM signup`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d signups (%v), want 1", n, err)
	}
	for p, title := range map[string]string{"/confirm?t=abc": "mail.invalid.title", "/unsubscribe?t=abc": "mail.unsub_invalid.title"} {
		if code, _, body := get(t, ts.URL+p); code != http.StatusBadRequest || !isPage(string(body), title) {
			t.Errorf("%s: %d\n%s", p, code, body)
		}
	}
}

// isPage: body is the mail page whose heading is the catalog's key, in
// English. The key, not the words, tells the pages apart.
func isPage(body, key string) bool {
	return strings.Contains(html.UnescapeString(body), ">"+i18n.T(i18n.En, key)+"</h1>")
}

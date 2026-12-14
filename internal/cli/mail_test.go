package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/appdb"
	"github.com/assessgap/assessgap/internal/signup"
)

// TestMailSendNotConfigured: without the key or the secret, "mail send"
// says so, exits 1 and sends nothing; "mail stats" counts without addresses.
func TestMailSendNotConfigured(t *testing.T) {
	app := filepath.Join(t.TempDir(), "app.db")
	db, err := appdb.OpenApp(app)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := signup.Add(context.Background(), db, "ann@example.com", "Lake", signup.TownshipOpens, "en", time.Now()); err != nil {
		t.Fatal(err)
	}
	db.Close()

	for _, env := range []map[string]string{
		{},
		{"RESEND_API_KEY": "re_x"},
		{"RESEND_API_KEY": "re_x", "ASSESSGAP_MAIL_SECRET": "too short"},
	} {
		var out, errb bytes.Buffer
		e := &Env{Stdout: &out, Stderr: &errb, Getenv: func(k string) string { return env[k] }}
		if code := Run(context.Background(), e, []string{"mail", "send", "-app", app}); code != 1 {
			t.Errorf("%v: exit %d, want 1", env, code)
		}
		if !strings.Contains(errb.String(), "not configured") || strings.Contains(errb.String(), "ann@") {
			t.Errorf("%v: stderr %q", env, errb.String())
		}
	}
	var out bytes.Buffer
	e := &Env{Stdout: &out, Stderr: &out, Getenv: func(string) string { return "" }}
	if code := Run(context.Background(), e, []string{"mail", "stats", "-app", app}); code != 0 {
		t.Fatalf("stats: exit %d\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "1  signups township-opens Lake unconfirmed") || strings.Contains(out.String(), "@") {
		t.Errorf("stats:\n%s", out.String())
	}
}

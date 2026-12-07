package mail

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestResendSend checks the request: the fields, the one-click unsubscribe
// headers, the Idempotency-Key, and no tracking options.
func TestResendSend(t *testing.T) {
	var got map[string]any
	var hdr http.Header
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hdr = r.Header
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &got); err != nil {
			t.Error(err)
		}
		w.Write([]byte(`{"id":"49a3999c-0ce1-4ea6-ab68-afcd6dc2e794"}`))
	}))
	defer ts.Close()
	r := &Resend{Key: "re_test", URL: ts.URL, From: DefaultFrom, ReplyTo: DefaultReplyTo, HTTP: ts.Client()}
	err := r.Send(context.Background(), Message{To: "ann@example.com", Subject: "S", Text: "T", HTML: "<p>H</p>",
		Unsubscribe: "https://assessgap.com/unsubscribe?t=abc", Idem: "k1"})
	if err != nil {
		t.Fatal(err)
	}
	if hdr.Get("Authorization") != "Bearer re_test" || hdr.Get("Idempotency-Key") != "k1" {
		t.Errorf("headers %v", hdr)
	}
	want := map[string]any{
		"from": "AssessGap <notices@assessgap.com>", "to": []any{"ann@example.com"}, "subject": "S", "text": "T", "html": "<p>H</p>",
		"reply_to": "support@assessgap.com",
		"headers": map[string]any{
			"List-Unsubscribe":      "<https://assessgap.com/unsubscribe?t=abc>",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		},
	}
	gb, _ := json.Marshal(got)
	wb, _ := json.Marshal(want)
	if string(gb) != string(wb) {
		t.Errorf("body\n %s\nwant\n %s", gb, wb)
	}
}

// TestResendErrors: each reply's outcome, and that an error never carries
// the reply's message, which can quote the address.
func TestResendErrors(t *testing.T) {
	tests := []struct {
		status  int
		body    string
		outcome Outcome
		stop    bool
		ok      bool
	}{
		{200, `{"id":"x"}`, Sent, false, true},
		{200, `{}`, Unclear, false, false},
		{422, `{"name":"validation_error","message":"Invalid ` + "`to`" + ` field: ann@example.com"}`, Refused, false, false},
		{403, `{"name":"validation_error","message":"The assessgap.com domain is not verified"}`, Refused, true, false},
		{401, `{"name":"restricted_api_key","message":"ann@example.com"}`, Refused, true, false},
		{429, `{"name":"rate_limit_exceeded"}`, Refused, true, false},
		{409, `{"name":"invalid_idempotent_request"}`, Sent, false, true},
		{409, `{"name":"concurrent_idempotent_requests"}`, Unclear, false, false},
		{500, `{"name":"ann@example.com"}`, Unclear, false, false},
		{502, `<html>ann@example.com</html>`, Unclear, false, false},
	}
	for _, tt := range tests {
		err := classify(tt.status, []byte(tt.body), "")
		if tt.ok {
			if err != nil {
				t.Errorf("%d %s: %v, want success", tt.status, tt.body, err)
			}
			continue
		}
		var se *SendError
		if !errors.As(err, &se) {
			t.Fatalf("%d: %v, want a SendError", tt.status, err)
		}
		if se.Outcome != tt.outcome || se.Stop != tt.stop {
			t.Errorf("%d %s: outcome %v stop %v, want %v %v", tt.status, tt.body, se.Outcome, se.Stop, tt.outcome, tt.stop)
		}
		if strings.Contains(err.Error(), "@") || strings.Contains(err.Error(), "domain") {
			t.Errorf("%d: error %q quotes the reply", tt.status, err)
		}
	}
}

// TestResendTimeout: no reply in time is an unclear outcome, not a refusal.
func TestResendTimeout(t *testing.T) {
	block := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-block }))
	defer ts.Close()
	defer close(block)
	c := ts.Client()
	c.Timeout = 50e6
	err := (&Resend{URL: ts.URL, HTTP: c}).Send(context.Background(), Message{})
	var se *SendError
	if !errors.As(err, &se) || se.Outcome != Unclear {
		t.Errorf("timeout: %v, want an unclear outcome", err)
	}
}

package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"
)

// ResendURL is Resend's send endpoint.
const ResendURL = "https://api.resend.com/emails"

// Message is one email, ready to send.
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
	// Unsubscribe is the one-click URL for the List-Unsubscribe header
	// (RFC 8058); every email has one.
	Unsubscribe string
	// Idem is the Idempotency-Key: Resend sends a key's email once, for 24
	// hours, however often it is posted.
	Idem string
}

// Resend sends through Resend's API.
type Resend struct {
	Key     string
	URL     string // ResendURL; a test server in tests
	From    string // "AssessGap <notices@assessgap.com>"
	ReplyTo string // support@assessgap.com
	HTTP    *http.Client
}

// Outcome is what a send attempt says about whether the email went out.
type Outcome int

const (
	Sent    Outcome = iota // accepted
	Refused                // definitely not sent: retry later
	Unclear                // may have been sent: retry only with the same Idempotency-Key
)

// SendError is a failed send: the HTTP status (0 for no response) and
// Resend's error name. It never holds the message, the response body or the
// address, so it is safe to log and to store.
type SendError struct {
	Status     int
	Name       string
	RetryAfter time.Duration
	Outcome    Outcome
	// Stop means every later send would fail the same way (a bad key, an
	// unverified domain, the rate limit): end the run.
	Stop bool
	// Final is a refusal of this email itself (400, 422: a bad address, say)
	// that a retry would only repeat.
	Final bool
}

func (e *SendError) Error() string {
	if e.Status == 0 {
		return "resend: no response (" + e.Name + ")"
	}
	return "resend " + strconv.Itoa(e.Status) + " " + e.Name
}

type resendBody struct {
	From    string            `json:"from"`
	To      []string          `json:"to"`
	Subject string            `json:"subject"`
	Text    string            `json:"text"`
	HTML    string            `json:"html"`
	ReplyTo string            `json:"reply_to,omitempty"`
	Headers map[string]string `json:"headers"`
}

// Send posts m. It returns a *SendError for anything but success.
func (r *Resend) Send(ctx context.Context, m Message) error {
	body, err := json.Marshal(resendBody{
		From: r.From, To: []string{m.To}, Subject: m.Subject, Text: m.Text, HTML: m.HTML, ReplyTo: r.ReplyTo,
		Headers: map[string]string{
			"List-Unsubscribe":      "<" + m.Unsubscribe + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		},
	})
	if err != nil {
		return &SendError{Name: "encode", Outcome: Refused}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.URL, bytes.NewReader(body))
	if err != nil {
		return &SendError{Name: "request", Outcome: Refused, Stop: true}
	}
	req.Header.Set("Authorization", "Bearer "+r.Key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "assessgap-mail")
	if m.Idem != "" {
		req.Header.Set("Idempotency-Key", m.Idem)
	}
	resp, err := r.HTTP.Do(req)
	if err != nil {
		// The request may have reached Resend before the connection failed.
		name := "network"
		if errors.Is(err, context.DeadlineExceeded) {
			name = "timeout"
		}
		return &SendError{Name: name, Outcome: Unclear}
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return classify(resp.StatusCode, b, resp.Header.Get("Retry-After"))
}

// classify turns Resend's reply into nil or a *SendError, keeping only the
// error's name: Resend's messages can quote the address.
func classify(status int, body []byte, retryAfter string) error {
	var reply struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	_ = json.Unmarshal(body, &reply)
	if status >= 200 && status < 300 {
		if reply.ID == "" {
			return &SendError{Status: status, Name: "no id", Outcome: Unclear}
		}
		return nil
	}
	name := safeName(reply.Name)
	e := &SendError{Status: status, Name: name, Outcome: Refused}
	switch {
	case status == http.StatusConflict && name == "invalid_idempotent_request":
		// The key was used before with other content: the first post was
		// accepted, so this email has gone out.
		return nil
	case status == http.StatusConflict:
		e.Outcome = Unclear // concurrent_idempotent_requests: another attempt is in flight
	case status == http.StatusTooManyRequests:
		e.Stop = true
		if s, err := strconv.Atoi(retryAfter); err == nil {
			e.RetryAfter = time.Duration(s) * time.Second
		}
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		e.Stop = true
	case status >= 500:
		e.Outcome = Unclear
	case status == http.StatusBadRequest || status == http.StatusUnprocessableEntity:
		e.Final = true
	}
	return e
}

// safeName keeps an error name only if it looks like one ("validation_error"),
// so nothing else from the reply reaches a log.
func safeName(s string) string {
	if s == "" || len(s) > 64 {
		return "error"
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && r != '_' {
			return "error"
		}
	}
	return s
}

// String names an outcome for logs and counts.
func (o Outcome) String() string {
	switch o {
	case Sent:
		return "sent"
	case Refused:
		return "refused"
	}
	return "unclear"
}

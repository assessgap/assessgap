package web

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/mail"
	"github.com/assessgap/assessgap/internal/signup"
	"github.com/assessgap/assessgap/internal/web/views"
)

// SetMail turns on the email routes' tokens and, with a job, the prompt
// confirmation after a signup. Without keys, signups are still stored, and
// confirm and unsubscribe links get the "doesn't work" page.
func (s *Server) SetMail(keys *mail.Keys, job *mail.Job) {
	s.mailKeys, s.mailJob = keys, job
}

// Close waits, up to ctx, for confirmations the website is still sending,
// so their outcome is recorded before the database closes.
func (s *Server) Close(ctx context.Context) {
	done := make(chan struct{})
	go func() { s.mailWG.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// confirmSoon sends email's confirmation in the background, so a signup
// never waits for or fails with the provider. At most two run at once;
// when both are busy, or the send fails, the hourly job sends it.
func (s *Server) confirmSoon(email string) {
	if s.mailJob == nil {
		return
	}
	select {
	case s.mailSem <- struct{}{}:
	default:
		return
	}
	s.mailWG.Add(1)
	go func() {
		defer s.mailWG.Done()
		defer func() { <-s.mailSem }()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := s.mailJob.ConfirmAddress(ctx, email); err != nil {
			s.Log.Error("confirmation email", "err", err) // a status or a database error: never the address
		}
	}()
}

// mailHeaders keep a link's token out of other sites' logs (no Referer),
// out of caches and out of search results.
func mailHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Robots-Tag", "noindex")
}

// token reads the t parameter from the URL (never the body: a one-click
// unsubscribe posts only "List-Unsubscribe=One-Click") and checks it.
func (s *Server) token(r *http.Request, purpose string) (string, bool) {
	if s.mailKeys == nil {
		return "", false
	}
	nonce, err := s.mailKeys.Nonce(purpose, r.URL.Query().Get("t"))
	return nonce, err == nil
}

func selfURL(path, token string) string { return path + "?t=" + url.QueryEscape(token) }

func (s *Server) handleConfirmAsk(w http.ResponseWriter, r *http.Request) {
	mailHeaders(w)
	batch, ok := s.token(r, mail.PurposeConfirm)
	if !ok {
		s.render(w, r, views.MailLinkInvalid(s.site))
		return
	}
	items, err := signup.BatchItems(r.Context(), s.App, batch)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(items) == 0 {
		s.render(w, r, views.MailLinkInvalid(s.site))
		return
	}
	lines := make([]string, len(items))
	for i, it := range items {
		lines[i] = mail.ItemLine(it, time.Now())
	}
	s.render(w, r, views.ConfirmAsk(s.site, lines, selfURL("/confirm", r.URL.Query().Get("t"))))
}

func (s *Server) handleConfirm(w http.ResponseWriter, r *http.Request) {
	mailHeaders(w)
	batch, ok := s.token(r, mail.PurposeConfirm)
	if !ok {
		s.render(w, r, views.MailLinkInvalid(s.site))
		return
	}
	now := time.Now()
	items, err := signup.Confirm(r.Context(), s.App, batch, s.mailKeys.AddressKey, now)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(items) == 0 {
		s.render(w, r, views.MailLinkInvalid(s.site))
		return
	}
	lines := make([]string, len(items))
	for i, it := range items {
		lines[i] = next(it, now)
	}
	s.render(w, r, views.Confirmed(s.site, lines))
}

func (s *Server) handleUnsubscribeAsk(w http.ResponseWriter, r *http.Request) {
	mailHeaders(w)
	if _, ok := s.token(r, mail.PurposeUnsub); !ok {
		s.render(w, r, views.MailLinkInvalid(s.site))
		return
	}
	s.render(w, r, views.UnsubscribeAsk(s.site, selfURL("/unsubscribe", r.URL.Query().Get("t"))))
}

// handleUnsubscribe is the button on that page and RFC 8058's one-click
// POST from a mail client. It answers 200 for an address already off the
// list, or one never on it, so the answer says nothing about who is.
func (s *Server) handleUnsubscribe(w http.ResponseWriter, r *http.Request) {
	mailHeaders(w)
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	nonce, ok := s.token(r, mail.PurposeUnsub)
	if !ok {
		s.render(w, r, views.MailLinkInvalid(s.site))
		return
	}
	if _, err := signup.Unsubscribe(r.Context(), s.App, nonce, s.mailKeys.AddressKey, time.Now()); err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, views.Unsubscribed(s.site))
}

// next is what a confirmed signup gets, from the township's dates today.
func next(it signup.Item, now time.Time) string {
	if it.Reason != signup.TownshipOpens {
		return mail.ItemLine(it, now)
	}
	t := it.Township + " Township"
	st := bor.StatusOf(it.Township, now)
	evening := bor.InChicago(now).Hour() >= 20
	switch {
	case st.State == bor.Open && st.Group != nil && st.DaysLeft == 1 && evening:
		return t + "'s filing closes today, " + format.LongDate(st.Group.Close) + ". We send only between 8 a.m. and 8 p.m., so there's no email for this window."
	case st.State == bor.Open && st.Group != nil && st.DaysLeft <= mail.Last7Days:
		return t + " is open for appeals until " + format.LongDate(st.Group.Close) + ". We'll email its dates soon (we send between 8 a.m. and 8 p.m.). That's the only email for this window."
	case st.State == bor.Open && st.Group != nil:
		return t + " is open for appeals until " + format.LongDate(st.Group.Close) + ". We'll email its dates soon (we send between 8 a.m. and 8 p.m.), and once more 7 days before it closes."
	case st.State == bor.Upcoming && st.Group != nil:
		return t + " opens for appeals on " + format.LongDate(st.Group.Open) + ". We'll email you that day or soon after, and 7 days before it closes."
	}
	return "The Board of Review hasn't posted " + t + "'s next dates. We'll email you when it opens the township, and 7 days before it closes."
}

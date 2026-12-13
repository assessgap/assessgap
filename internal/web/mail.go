package web

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/mail"
	"github.com/assessgap/assessgap/internal/signup"
	"github.com/assessgap/assessgap/internal/web/views"
)

// SetMail turns on the email routes' tokens and, with a job, the prompt
// confirmation after a signup. Without keys, signups are still stored, and
// confirm and unsubscribe links get their "doesn't work" page.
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

// linkFailed answers an email link that doesn't work, with its page and a
// 4xx (#193): 400 when the t parameter is missing or can't be verified as a
// token signed for this route (the route exists, so not 404). That includes
// a server running without mail keys, where no token verifies; production
// always has them, and a 503 would read as an outage with this same page.
// 404 when a confirm token is ours but the signups it names are gone
// (deleted unconfirmed after 30 days, or unsubscribed). Either way nothing
// changed. These routes stay out of the request log at any status.
func (s *Server) linkFailed(w http.ResponseWriter, r *http.Request, status int, page templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	s.render(w, r, page)
}

func (s *Server) handleConfirmAsk(w http.ResponseWriter, r *http.Request) {
	mailHeaders(w)
	batch, ok := s.token(r, mail.PurposeConfirm)
	if !ok {
		s.linkFailed(w, r, http.StatusBadRequest, views.MailLinkInvalid(s.site))
		return
	}
	items, err := signup.BatchItems(r.Context(), s.App, batch)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(items) == 0 {
		s.linkFailed(w, r, http.StatusNotFound, views.MailLinkInvalid(s.site))
		return
	}
	l := i18n.From(r.Context())
	lines := make([]string, len(items))
	for i, it := range items {
		lines[i] = itemLine(l, it, time.Now())
	}
	s.render(w, r, views.ConfirmAsk(s.site, lines, i18n.Path(l, selfURL("/confirm", r.URL.Query().Get("t")))))
}

func (s *Server) handleConfirm(w http.ResponseWriter, r *http.Request) {
	mailHeaders(w)
	batch, ok := s.token(r, mail.PurposeConfirm)
	if !ok {
		s.linkFailed(w, r, http.StatusBadRequest, views.MailLinkInvalid(s.site))
		return
	}
	now := time.Now()
	items, err := signup.Confirm(r.Context(), s.App, batch, s.mailKeys.AddressKey, now)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(items) == 0 {
		s.linkFailed(w, r, http.StatusNotFound, views.MailLinkInvalid(s.site))
		return
	}
	l := i18n.From(r.Context())
	lines := make([]string, len(items))
	for i, it := range items {
		lines[i] = next(l, it, now)
	}
	s.render(w, r, views.Confirmed(s.site, lines))
}

func (s *Server) handleUnsubscribeAsk(w http.ResponseWriter, r *http.Request) {
	mailHeaders(w)
	if _, ok := s.token(r, mail.PurposeUnsub); !ok {
		s.linkFailed(w, r, http.StatusBadRequest, views.UnsubscribeLinkInvalid(s.site))
		return
	}
	s.render(w, r, views.UnsubscribeAsk(s.site, i18n.Path(i18n.From(r.Context()), selfURL("/unsubscribe", r.URL.Query().Get("t")))))
}

// handleUnsubscribe is the button on that page and RFC 8058's one-click
// POST from a mail client. It answers 200 for an address already off the
// list, or one never on it, so the answer says nothing about who is.
func (s *Server) handleUnsubscribe(w http.ResponseWriter, r *http.Request) {
	mailHeaders(w)
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	nonce, ok := s.token(r, mail.PurposeUnsub)
	if !ok {
		s.linkFailed(w, r, http.StatusBadRequest, views.UnsubscribeLinkInvalid(s.site))
		return
	}
	if _, err := signup.Unsubscribe(r.Context(), s.App, nonce, s.mailKeys.AddressKey, time.Now()); err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, views.Unsubscribed(s.site))
}

// itemLine is mail.ItemLine (how the confirmation email lists a signup) in
// language l, for the confirm page; the email itself stays in English.
func itemLine(l i18n.Lang, it signup.Item, now time.Time) string {
	tw := i18n.A("township", it.Township)
	switch it.Reason {
	case signup.CondoSupport:
		return i18n.T(l, "mail.item.condo")
	case signup.Unsupported:
		return i18n.T(l, "mail.item.unsupported")
	case signup.LakeTownshipOpens:
		y := i18n.A("year", strconv.Itoa(county.LakeSession))
		if w, ok := county.LakePosted(it.Township, county.LakeSession); ok {
			// Due through the deadline's day in Chicago, as the email job counts it.
			if bor.InChicago(now).Format(time.DateOnly) <= w.Deadline.Format(time.DateOnly) {
				return i18n.T(l, "mail.item.lake_due", tw, y, i18n.A("date", i18n.LongDate(l, w.Deadline)))
			}
			return i18n.T(l, "mail.item.lake_closed", tw, y, i18n.A("date", i18n.LongDate(l, w.Deadline)))
		}
		return i18n.T(l, "mail.item.lake_waiting", tw, y)
	}
	st := bor.StatusOf(it.Township, now)
	switch {
	case st.State == bor.Open && st.Group != nil && mail.Reminds(st):
		return i18n.T(l, "mail.item.open", tw, i18n.A("date", i18n.LongDate(l, st.Group.Close)))
	case st.State == bor.Open && st.Group != nil:
		return i18n.T(l, "mail.item.open_last_week", tw, i18n.A("date", i18n.LongDate(l, st.Group.Close)))
	case st.State == bor.Upcoming && st.Group != nil:
		return i18n.T(l, "mail.item.upcoming", tw, i18n.A("date", i18n.LongDate(l, st.Group.Open)))
	}
	return i18n.T(l, "mail.item.not_posted", tw)
}

// next is what a confirmed signup gets, from the township's dates today.
func next(l i18n.Lang, it signup.Item, now time.Time) string {
	if it.Reason != signup.TownshipOpens {
		return itemLine(l, it, now)
	}
	tw := i18n.A("township", it.Township)
	st := bor.StatusOf(it.Township, now)
	evening := bor.InChicago(now).Hour() >= 20
	switch {
	case st.State == bor.Open && st.Group != nil && st.DaysLeft == 1 && evening:
		return i18n.T(l, "mail.next.closes_tonight", tw, i18n.A("date", i18n.LongDate(l, st.Group.Close)))
	case st.State == bor.Open && st.Group != nil && mail.Reminds(st):
		return i18n.T(l, "mail.next.open", tw, i18n.A("date", i18n.LongDate(l, st.Group.Close)))
	case st.State == bor.Open && st.Group != nil:
		return i18n.T(l, "mail.next.open_last_week", tw, i18n.A("date", i18n.LongDate(l, st.Group.Close)))
	case st.State == bor.Upcoming && st.Group != nil:
		return i18n.T(l, "mail.next.upcoming", tw, i18n.A("date", i18n.LongDate(l, st.Group.Open)))
	}
	return i18n.T(l, "mail.next.not_posted", tw)
}

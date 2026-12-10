package mail

import (
	"bytes"
	htmltemplate "html/template"
	"strconv"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/signup"
)

// ItemLine is how the confirmation email (and the confirm page) lists a
// signup, from the township's dates at now: a township reminder, or a
// property type we can't check yet.
func ItemLine(it signup.Item, now time.Time) string {
	switch it.Reason {
	case signup.CondoSupport:
		return "Condos: we can't check them yet, and there's no date. Nothing is sent automatically for this. If we add condos, we'll write once."
	case signup.Unsupported:
		return "Your property type: we can't check it yet, and there's no date. Nothing is sent automatically for this. If we add it, we'll write once."
	case signup.LakeTownshipOpens:
		t := it.Township + " Township, Lake County"
		if w, ok := lakeDue(it.Township, now); ok {
			return t + ": the Board of Review has posted its dates (the last day to file is " + format.LongDate(w.Deadline) + "): one email with them."
		}
		if w, ok := county.LakeWindowOf(it.Township, county.LakeSession); ok {
			return t + ": its " + strconv.Itoa(county.LakeSession) + " filing window closed on " + format.LongDate(w.Deadline) + ". Nothing will be sent for it."
		}
		return t + ": one email when the Board of Review posts its dates."
	}
	t := it.Township + " Township"
	st := bor.StatusOf(it.Township, now)
	switch {
	case st.State == bor.Open && st.Group != nil && st.DaysLeft > Last7Days:
		return t + " is open for appeals until " + format.LongDate(st.Group.Close) + ": an email with its dates, and one 7 days before it closes."
	case st.State == bor.Open && st.Group != nil:
		return t + " is open for appeals until " + format.LongDate(st.Group.Close) + ": one email with its dates."
	case st.State == bor.Upcoming && st.Group != nil:
		return t + " opens for appeals on " + format.LongDate(st.Group.Open) + ": an email when it opens, and one 7 days before it closes."
	}
	return t + ": an email when the Board of Review opens it for appeals, and one 7 days before it closes."
}

// Confirm is the confirmation email's content.
type Confirm struct {
	Items       []signup.Item
	Now         time.Time // for the township dates the lines give
	ConfirmURL  string
	Unsubscribe string
}

// Lines are the signups the email lists.
func (c Confirm) Lines() []string {
	out := make([]string, len(c.Items))
	for i, it := range c.Items {
		out[i] = ItemLine(it, c.Now)
	}
	return out
}

// Window is a "window open" or "7 days left" email's content, from
// internal/bor's dates.
type Window struct {
	Township    string
	Opened      time.Time
	Closes      time.Time
	EvidenceDue time.Time
	TownshipURL string // the township's page on the site
	Unsubscribe string
	// Only: the opening email goes out in the window's last week, so no
	// "7 days left" email follows it.
	Only bool
}

// Dates and links the templates print.
func (w Window) OpenedText() string { return format.LongDate(w.Opened) }
func (w Window) ClosesText() string {
	return w.Closes.Weekday().String() + ", " + format.LongDate(w.Closes)
}
func (w Window) ClosesShort() string { return w.Closes.Format("January 2") }
func (w Window) Evidence() string {
	return w.EvidenceDue.Weekday().String() + ", " + format.LongDate(w.EvidenceDue)
}
func (w Window) PortalURL() string { return bor.PortalURL }
func (w Window) DatesURL() string  { return bor.DatesURL }

// LakeDates is a Lake township's "dates posted" email's content, from the
// county profile's posted dates (county.LakeWindows).
type LakeDates struct {
	Township            string
	Session             int
	Published, Deadline time.Time
	TownshipURL         string // the township's page on the site
	Unsubscribe         string
}

// Dates and links the templates print.
func (l LakeDates) PublishedText() string {
	return l.Published.Weekday().String() + ", " + format.LongDate(l.Published)
}
func (l LakeDates) DeadlineText() string {
	return l.Deadline.Weekday().String() + ", " + format.LongDate(l.Deadline)
}
func (l LakeDates) SmartfileURL() string { return county.LakeSmartfileURL }
func (l LakeDates) DatesURL() string     { return county.LakeDatesURL }

// Subject is the "dates posted" email's subject.
func (l LakeDates) Subject() string {
	return l.Township + " Township, Lake County: appeal dates posted"
}

// RenderLakeDates builds a Lake township's "dates posted" email.
func RenderLakeDates(addr string, l LakeDates) (Message, error) {
	return render(addr, l.Subject(), l.Unsubscribe, "lake-dates", l)
}

// Subjects stay short and plain: the fact, no product name (the sender's name
// says it).
func (c Confirm) Subject() string { return "Confirm your email" }

// OpenSubject is the "window open" email's subject.
func (w Window) OpenSubject() string {
	return w.Township + " Township is open for appeals until " + w.ClosesShort()
}

// Last7Subject is the "7 days left" email's subject.
func (w Window) Last7Subject() string {
	return w.Township + " Township appeals close " + w.ClosesShort()
}

// RenderConfirm builds the confirmation email to addr.
func RenderConfirm(addr string, c Confirm) (Message, error) {
	return render(addr, c.Subject(), c.Unsubscribe, "confirm", c)
}

// RenderOpen builds the "window open" email.
func RenderOpen(addr string, w Window) (Message, error) {
	return render(addr, w.OpenSubject(), w.Unsubscribe, "open", w)
}

// RenderLast7 builds the "7 days left" email.
func RenderLast7(addr string, w Window) (Message, error) {
	return render(addr, w.Last7Subject(), w.Unsubscribe, "last7", w)
}

func render(addr, subject, unsub, name string, data any) (Message, error) {
	var t, h bytes.Buffer
	if err := textTemplates.ExecuteTemplate(&t, name, data); err != nil {
		return Message{}, err
	}
	if err := htmlTemplates.ExecuteTemplate(&h, name, data); err != nil {
		return Message{}, err
	}
	return Message{To: addr, Subject: subject, Text: strings.TrimSpace(t.String()) + "\n", HTML: h.String(), Unsubscribe: unsub}, nil
}

// The footer every email ends with: why it came, the unsubscribe link, and
// that a reply reaches a person.
const textFooter = `{{define "footer"}}
--
You asked for this at assessgap.com. To stop all our emails: {{.Unsubscribe}}
Questions? Reply to this email.{{end}}
{{define "confirm-footer"}}
--
Someone entered this address at assessgap.com. To stop all our emails: {{.Unsubscribe}}
Questions? Reply to this email.{{end}}`

var textTemplates = texttemplate.Must(texttemplate.New("").Parse(textFooter + `
{{define "confirm"}}Please confirm your email address. We'll send nothing else until you do.

You asked for:
{{range .Lines}}
- {{.}}{{end}}

Confirm: {{.ConfirmURL}}

If you didn't ask, ignore this email. We delete unconfirmed addresses after 30 days.
{{template "confirm-footer" .}}{{end}}

{{define "open"}}The Cook County Board of Review opened {{.Township}} Township for appeals on {{.OpenedText}}.

Filing closes: {{.ClosesText}}
Evidence due: {{.Evidence}}

{{.Township}} Township's dates and how to file on your own: {{.TownshipURL}}
The Board's appeal portal: {{.PortalURL}}
The Board's dates and deadlines: {{.DatesURL}}

{{if .Only}}This is the only email for this window.{{else}}We'll send one more email for this window, 7 days before it closes.{{end}}
{{template "footer" .}}{{end}}

{{define "last7"}}Filing for {{.Township}} Township at the Cook County Board of Review closes on {{.ClosesText}}.

Evidence due: {{.Evidence}}

{{.Township}} Township's dates and how to file on your own: {{.TownshipURL}}
The Board's appeal portal: {{.PortalURL}}

This is the last email for this window.
{{template "footer" .}}{{end}}

{{define "lake-dates"}}The Lake County Board of Review has posted {{.Township}} Township's {{.Session}} dates.

Assessments published: {{.PublishedText}}
Last day to file: {{.DeadlineText}}

Appeals are filed online on the Board's Smartfile portal.

{{.Township}} Township's page: {{.TownshipURL}}
Smartfile: {{.SmartfileURL}}
The Board's dates for every township: {{.DatesURL}}

This is the only email for this signup.
{{template "footer" .}}{{end}}
`))

// The HTML part says the same as the text, with no images, no tracking and
// no styles beyond a readable width: every link is visible and goes to
// assessgap.com or the Board of Review.
var htmlTemplates = htmltemplate.Must(htmltemplate.New("").Parse(`
{{define "head"}}<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"></head>
<body style="margin:0;padding:16px;font-family:-apple-system,Segoe UI,Helvetica,Arial,sans-serif;font-size:16px;line-height:1.5;color:#1c1917"><div style="max-width:560px">{{end}}
{{define "footer"}}<p style="margin-top:32px;font-size:14px;color:#57534e">You asked for this at assessgap.com. <a href="{{.Unsubscribe}}">Unsubscribe from all our emails</a>. Questions? Reply to this email.</p></div></body></html>{{end}}
{{define "confirm-footer"}}<p style="margin-top:32px;font-size:14px;color:#57534e">Someone entered this address at assessgap.com. <a href="{{.Unsubscribe}}">Unsubscribe from all our emails</a>. Questions? Reply to this email.</p></div></body></html>{{end}}

{{define "confirm"}}{{template "head"}}
<p>Please confirm your email address. We'll send nothing else until you do.</p>
<p>You asked for:</p>
<ul>{{range .Lines}}<li>{{.}}</li>{{end}}</ul>
<p><a href="{{.ConfirmURL}}" style="font-weight:600">Confirm your email</a></p>
<p>If you didn't ask, ignore this email. We delete unconfirmed addresses after 30 days.</p>
{{template "confirm-footer" .}}{{end}}

{{define "open"}}{{template "head"}}
<p>The Cook County Board of Review opened {{.Township}} Township for appeals on {{.OpenedText}}.</p>
<p>Filing closes: <strong>{{.ClosesText}}</strong><br>Evidence due: <strong>{{.Evidence}}</strong></p>
<p><a href="{{.TownshipURL}}">{{.Township}} Township's dates and how to file on your own</a><br>
<a href="{{.PortalURL}}">The Board's appeal portal</a><br>
<a href="{{.DatesURL}}">The Board's dates and deadlines</a></p>
<p>{{if .Only}}This is the only email for this window.{{else}}We'll send one more email for this window, 7 days before it closes.{{end}}</p>
{{template "footer" .}}{{end}}

{{define "last7"}}{{template "head"}}
<p>Filing for {{.Township}} Township at the Cook County Board of Review closes on <strong>{{.ClosesText}}</strong>.</p>
<p>Evidence due: <strong>{{.Evidence}}</strong></p>
<p><a href="{{.TownshipURL}}">{{.Township}} Township's dates and how to file on your own</a><br>
<a href="{{.PortalURL}}">The Board's appeal portal</a></p>
<p>This is the last email for this window.</p>
{{template "footer" .}}{{end}}

{{define "lake-dates"}}{{template "head"}}
<p>The Lake County Board of Review has posted {{.Township}} Township's {{.Session}} dates.</p>
<p>Assessments published: <strong>{{.PublishedText}}</strong><br>Last day to file: <strong>{{.DeadlineText}}</strong></p>
<p>Appeals are filed online on the Board's Smartfile portal.</p>
<p><a href="{{.TownshipURL}}">{{.Township}} Township's page</a><br>
<a href="{{.SmartfileURL}}">Smartfile</a><br>
<a href="{{.DatesURL}}">The Board's dates for every township</a></p>
<p>This is the only email for this signup.</p>
{{template "footer" .}}{{end}}
`))

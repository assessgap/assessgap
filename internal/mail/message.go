package mail

import (
	"bytes"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/signup"
)

// line is how the confirmation email lists a signup: a township reminder,
// or a property type we can't check yet.
func line(it signup.Item) string {
	switch it.Reason {
	case signup.CondoSupport:
		return "Condos: we can't check them yet, and there's no date. Nothing is sent automatically for this. If we add condos, we'll write once."
	case signup.Unsupported:
		return "Your property type: we can't check it yet, and there's no date. Nothing is sent automatically for this. If we add it, we'll write once."
	}
	return it.Township + " Township: an email when the Board of Review opens it for appeals, and one 7 days before it closes."
}

// Confirm is the confirmation email's content.
type Confirm struct {
	Items       []signup.Item
	ConfirmURL  string
	Unsubscribe string
}

// Lines are the signups the email lists.
func (c Confirm) Lines() []string {
	out := make([]string, len(c.Items))
	for i, it := range c.Items {
		out[i] = line(it)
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
Questions? Reply to this email.{{end}}`

var textTemplates = texttemplate.Must(texttemplate.New("").Parse(textFooter + `
{{define "confirm"}}Please confirm your email address. We'll send nothing else until you do.

You asked for:
{{range .Lines}}
- {{.}}{{end}}

Confirm: {{.ConfirmURL}}

If you didn't ask, ignore this email. We delete unconfirmed addresses after 30 days.
{{template "footer" .}}{{end}}

{{define "open"}}The Cook County Board of Review opened {{.Township}} Township for appeals on {{.OpenedText}}.

Filing closes: {{.ClosesText}}
Evidence due: {{.Evidence}}

{{.Township}} Township's dates and how to file on your own: {{.TownshipURL}}
The Board's appeal portal: {{.PortalURL}}
The Board's dates and deadlines: {{.DatesURL}}

We'll send one more email for this window, 7 days before it closes.
{{template "footer" .}}{{end}}

{{define "last7"}}Filing for {{.Township}} Township at the Cook County Board of Review closes on {{.ClosesText}}.

Evidence due: {{.Evidence}}

{{.Township}} Township's dates and how to file on your own: {{.TownshipURL}}
The Board's appeal portal: {{.PortalURL}}

This is the last email for this window.
{{template "footer" .}}{{end}}
`))

// The HTML part says the same as the text, with no images, no tracking and
// no styles beyond a readable width: every link is visible and goes to
// assessgap.com or the Board of Review.
var htmlTemplates = htmltemplate.Must(htmltemplate.New("").Parse(`
{{define "head"}}<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"></head>
<body style="margin:0;padding:16px;font-family:-apple-system,Segoe UI,Helvetica,Arial,sans-serif;font-size:16px;line-height:1.5;color:#1c1917"><div style="max-width:560px">{{end}}
{{define "footer"}}<p style="margin-top:32px;font-size:14px;color:#57534e">You asked for this at assessgap.com. <a href="{{.Unsubscribe}}">Unsubscribe from all our emails</a>. Questions? Reply to this email.</p></div></body></html>{{end}}

{{define "confirm"}}{{template "head"}}
<p>Please confirm your email address. We'll send nothing else until you do.</p>
<p>You asked for:</p>
<ul>{{range .Lines}}<li>{{.}}</li>{{end}}</ul>
<p><a href="{{.ConfirmURL}}" style="font-weight:600">Confirm your email</a></p>
<p>If you didn't ask, ignore this email. We delete unconfirmed addresses after 30 days.</p>
{{template "footer" .}}{{end}}

{{define "open"}}{{template "head"}}
<p>The Cook County Board of Review opened {{.Township}} Township for appeals on {{.OpenedText}}.</p>
<p>Filing closes: <strong>{{.ClosesText}}</strong><br>Evidence due: <strong>{{.Evidence}}</strong></p>
<p><a href="{{.TownshipURL}}">{{.Township}} Township's dates and how to file on your own</a><br>
<a href="{{.PortalURL}}">The Board's appeal portal</a><br>
<a href="{{.DatesURL}}">The Board's dates and deadlines</a></p>
<p>We'll send one more email for this window, 7 days before it closes.</p>
{{template "footer" .}}{{end}}

{{define "last7"}}{{template "head"}}
<p>Filing for {{.Township}} Township at the Cook County Board of Review closes on <strong>{{.ClosesText}}</strong>.</p>
<p>Evidence due: <strong>{{.Evidence}}</strong></p>
<p><a href="{{.TownshipURL}}">{{.Township}} Township's dates and how to file on your own</a><br>
<a href="{{.PortalURL}}">The Board's appeal portal</a></p>
<p>This is the last email for this window.</p>
{{template "footer" .}}{{end}}
`))

// Package packet renders a printable filing packet (PDF) from a comps report:
// a summary page, a grid of similar homes, and a filing checklist.
//
// Like the rest of the product, it states facts about assessed values only.
// It never states or estimates market value and never tells the homeowner
// what to argue.
//
// This file holds the entry points and the layout primitives. Each page has
// its own file: summary.go (1), grid.go (2), steps.go (3). words.go has the
// PDF's own wording and placeholders, and pdf.go the minimal PDF writer.
package packet

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
)

// NotAffiliated goes on every page.
const NotAffiliated = "AssessGap is not affiliated with Cook County. You file and sign your own appeal."

// Pages is the number of pages Render produces.
const Pages = 3

// ErrUnsupported means the report has no comparison to print.
var ErrUnsupported = errors.New("packet: report has no comparison")

// TooFewReason is why a supported home with fewer than 3 similar homes gets
// no evidence report.
const TooFewReason = "too few similar homes were found to compare"

const (
	margin   = 54.0 // 0.75 in
	contentW = pageW - 2*margin
	bodySize = 10.5
	leading  = 14.5
)

// Render writes the packet for r. generated is printed as the preparation date.
func Render(w io.Writer, r *comps.Report, generated time.Time) error {
	return RenderFor(w, r, generated, Owner{})
}

// RenderFor is Render with the homeowner's answers from the website's guided
// check, each added as a sentence.
func RenderFor(w io.Writer, r *comps.Report, generated time.Time, o Owner) error {
	d, err := build(r, generated, o)
	if err != nil {
		return err
	}
	return d.writeTo(w)
}

// Available reports whether r has an evidence report: the one rule the site
// offers the PDF by and serves report.pdf by (#57). Any home we can compare
// has one; it lists similar homes lower and higher, so it's facts for a home
// above, in line with or below its neighbors alike.
func Available(r *comps.Report) bool {
	return r != nil && r.Subject != nil && r.Stats != nil && !r.Stats.TooFewToCompare()
}

func build(r *comps.Report, generated time.Time, o Owner) (*doc, error) {
	if r == nil || r.Subject == nil || r.Stats == nil {
		reason := "no subject"
		if r != nil && r.Unsupported != "" {
			reason = r.Unsupported
		}
		return nil, fmt.Errorf("%w: %s", ErrUnsupported, reason)
	}
	// With fewer than 3 similar homes every surface says there are too few to
	// compare (comps' decide, the web page, the CLI), so there is no median to
	// print: with none, page 1 would state a $0.00 median.
	if r.Stats.TooFewToCompare() {
		return nil, fmt.Errorf("%w: %s", ErrUnsupported, TooFewReason)
	}
	p := &pager{doc: newDoc(fmt.Sprintf("Evidence report, PIN %s, tax year %d", format.PIN(r.PIN), r.Year)), r: r, owner: o}
	for _, page := range []func(){func() { p.summary(generated) }, p.grid, func() { p.steps(generated) }} {
		page()
		p.footer()
		if p.y > p.bottom() {
			return nil, fmt.Errorf("packet: page %d content runs into the footer (y=%.0f > %.0f)", p.page, p.y, p.bottom())
		}
	}
	return p.doc, nil
}

// bottom is the lowest y body content may reach on the current page (the
// footer sits below it).
func (p *pager) bottom() float64 { return p.cur.h - p.m - 12 }

// Text returns every string drawn in the packet, in order, one per line.
// It is meant for checks such as banned-word tests.
func Text(r *comps.Report, generated time.Time) (string, error) {
	return TextFor(r, generated, Owner{})
}

// TextFor is Text with the homeowner's answers.
func TextFor(r *comps.Report, generated time.Time, o Owner) (string, error) {
	d, err := build(r, generated, o)
	if err != nil {
		return "", err
	}
	return strings.Join(d.texts, "\n"), nil
}

// pager tracks the write position on the current page.
type pager struct {
	*doc
	r     *comps.Report
	owner Owner
	// county is a county other than Cook (RenderCounty); nil for Cook.
	county *County
	y      float64
	page   int
	m      float64 // the current page's margin
	rowH   float64 // grid row height (page 2)
}

// newPage starts a portrait page with the standard margin.
func (p *pager) newPage(title string) { p.newPageSized(title, pageW, pageH, margin) }

// newPageSized starts a page of size w × h with margin m.
func (p *pager) newPageSized(title string, w, h, m float64) {
	p.addPage(w, h)
	p.page++
	p.m = m
	p.y = m + 14
	p.tag("H1", func() { p.text(m, p.y, bold, 16, title) })
	p.y += 8
	p.line(m, p.y, w-m, p.y, 1)
	p.y += 20
}

// footer draws the current page's running footer. It is drawn after the
// page's body, so the content stream reads in order, and it is a pagination
// artifact, outside the structure a screen reader reads (#184). The
// not-affiliated line is printed nowhere else (#77), so on the last page it
// is a paragraph, the last thing a screen reader reads; on the other pages it
// is part of the artifact, so it isn't read three times.
func (p *pager) footer() {
	m, w := p.m, p.cur.w
	y := p.cur.h - m + 6
	pin := fmt.Sprintf("PIN %s · Tax year %d", format.PIN(p.r.PIN), p.r.Year)
	notAffiliated := NotAffiliated
	if c := p.county; c != nil {
		pin = fmt.Sprintf("PIN %s · %s · %d assessment", c.PIN(p.r.PIN), c.Name, p.r.Year)
		notAffiliated = "AssessGap is not affiliated with " + c.Name + ". You file and sign your own appeal."
	}
	last := p.page == Pages
	p.drawArtifact("<< /Type /Pagination /Subtype /Footer >>", func() {
		p.line(m, y-12, w-m, y-12, 0.5)
		p.text(m, y, regular, 8, pin)
		p.textRight(w-m, y, regular, 8, fmt.Sprintf("Page %d of %d", p.page, Pages))
		if !last {
			p.text(m, y+11, regular, 8, notAffiliated)
		}
	})
	if last {
		p.tag("P", func() { p.text(m, y+11, regular, 8, notAffiliated) })
	}
}

// pin writes a PIN in the report's county's format.
func (p *pager) pin(s string) string {
	if p.county != nil {
		return p.county.PIN(s)
	}
	return format.PIN(s)
}

func (p *pager) heading(s string) {
	p.y += 6
	p.tag("H2", func() { p.text(margin, p.y, bold, 12, s) })
	p.y += leading + 2
}

// para writes wrapped text at x with width w as a paragraph and advances the
// cursor.
func (p *pager) para(x, w float64, f font, size float64, s string) {
	lead := size * 1.38
	p.tag("P", func() {
		for _, ln := range wrap(f, size, w, s) {
			p.text(x, p.y, f, size, ln)
			p.y += lead
		}
	})
	p.y += 4
}

func (p *pager) body(s string) { p.para(margin, contentW, regular, bodySize, s) }

// keyValues writes a two-column table, each key the header of its row.
func (p *pager) keyValues(rows [][2]string) {
	const keyW = 105
	p.tag("Table", func() {
		for _, kv := range rows {
			p.tag("TR", func() {
				p.tagWith("TH", "/A << /O /Table /Scope /Row >>", func() { p.text(margin, p.y, bold, bodySize, kv[0]) })
				p.tag("TD", func() {
					lines := wrap(regular, bodySize, contentW-keyW, kv[1])
					for i, ln := range lines {
						p.text(margin+keyW, p.y, regular, bodySize, ln)
						if i < len(lines)-1 {
							p.y += leading
						}
					}
				})
			})
			p.y += leading
		}
	})
	p.y += 4
}

// list draws f's items as a list (L); bullet and checkItem draw the items.
func (p *pager) list(f func()) { p.tag("L", f) }

// item writes one list item: its label (Lbl) at x and its text (LBody) at
// indent from the margin.
func (p *pager) item(lbl func(), indent float64, s string) {
	p.tag("LI", func() {
		p.tag("Lbl", lbl)
		p.tag("LBody", func() { p.para(margin+indent, contentW-indent, regular, bodySize, s) })
	})
}

func (p *pager) bullet(s string) {
	p.item(func() { p.text(margin+4, p.y, regular, bodySize, "•") }, 16, s)
}

// boxed writes s inside a light gray bordered box.
func (p *pager) boxed(s string) {
	const pad, size = 8.0, 9.0
	lines := wrap(regular, size, contentW-2*pad, s)
	h := float64(len(lines))*size*1.38 + 2*pad - 2
	p.fillRect(margin, p.y, contentW, h, 0.95)
	p.strokeRect(margin, p.y, contentW, h, 0.5)
	y := p.y + pad + size
	p.tag("P", func() {
		for _, ln := range lines {
			p.text(margin+pad, y, regular, size, ln)
			y += size * 1.38
		}
	})
	p.y += h + 8
}

package views

import (
	"context"
	"io"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/internal/i18n"
)

// The guided check: one short screen per step, for a homeowner on a phone.
// Package web builds each screen's data from the report, the township's
// window today and the answers carried in the URL.

// FlowHead is what every screen of the guided check shares.
type FlowHead struct {
	PIN   string
	Name  string // the address, or "PIN 13-…" when there's none
	Step  int    // this screen's number; 0 for a screen off the numbered path
	Total int
	Label string // this screen's name, for the progress line
	Back  string // the previous screen, with the answers
	// BackText names Back when it doesn't go to the previous step ("Check
	// another home" on step 1); "" is "Back".
	BackText string
	Details  string   // the full report
	Steps    []string // every numbered screen's name, in order, for the desktop step bar
	// Optional replaces the step count on a screen off the numbered path
	// that the homeowner chose to open ("If you decide to appeal").
	Optional string
}

// backLabel is a Back link's words: text, or "Back".
func backLabel(ctx context.Context, text string) string {
	if text == "" {
		return T(ctx, "flow.back")
	}
	return text
}

// Progress is "Step 2 of 5", the Optional line off the numbered path, or "".
func (h FlowHead) Progress(ctx context.Context) string {
	if h.Step == 0 {
		return h.Optional
	}
	return T(ctx, "flow.progress", i18n.A("step", h.Step), i18n.A("total", h.Total))
}

// Stand is the first screen: where the home stands, in one sentence and the
// chart, and one way onward.
type Stand struct {
	FlowHead
	// The headline is Pre + Gap + Post; Gap ("45% higher") is drawn in the
	// gap color, and is "" when the home isn't above similar homes.
	Pre, Gap, Post string
	Fact           string // "30 of 30 similar homes nearby are assessed lower per sq ft."
	Detail         string // a second sentence: why there's no comparison, for instance
	HasChart       bool
	Chart          Chart  // the phone-scale layout
	Rate           string // past appeals for homes in this spot; "" for none
	Status         FlowStatus
	Assessor       string // the township's Assessor window while it's open; "" otherwise
	Next, NextText string
}

// FlowStatus is the township's Board of Review window in one sentence, with
// the email signup's link while it isn't open.
type FlowStatus struct {
	State             string // open | upcoming | closed | unscheduled
	Text              string // "" when the township isn't known
	LinkText, LinkURL string
}

// Checks is the quick checks: yes/no questions about public facts, with the
// county's answer shown.
type Checks struct {
	FlowHead
	Action     string // the next screen; the form is a GET
	Record     string // "We have your home as …"; "" when not asked
	Flagged    string // a recorded detail that stands out from similar homes
	Details    []CheckDetail
	RecordYes  bool // the answer so far; neither is preselected
	RecordNo   bool
	OthersURL  string // the Assessor's page for senior, disability and veterans exemptions
	ExemptQ    string // the exemption question; "" when not asked
	ExemptLead string // the fact behind it
	HomeYes    bool
	HomeNo     bool
	ExemptOK   string // every bill shows the exemption; "" otherwise
}

// CheckDetail is one recorded detail the owner can mark as wrong.
type CheckDetail struct {
	Key, Name, Value string
	Checked          bool
}

// Todo is one item on a checklist: what to do and the one link to do it.
type Todo struct {
	Title, Text       string
	Notes             []string // smaller lines under the text
	LinkText, LinkURL string
	Download          bool // the link is the PDF
	External          bool
}

// Packet is the third screen: the evidence that goes with the appeal, or,
// for a home without an evidence report, what the checks turned up.
type Packet struct {
	FlowHead
	Above          bool // the full path: the evidence report is the packet's first item
	Intro          string
	Todos          []Todo
	Report         Todo   // the evidence report beside "If you decide to appeal", off the full path; zero for none
	Also           []Todo // separate from the appeal: what the checks turned up
	Nothing        string // said when the checks turned up nothing to do
	Note           string
	Window         string // the township's dates, for "If you decide to appeal"
	Assessor       string // the township's Assessor window, only while it's open
	FileText       string
	FileURL        string
	FileLink       string // the link's words
	Next, NextText string
}

// File is the Board of Review's filing steps, with the values to type.
type File struct {
	FlowHead
	Window   string
	Assessor string // the township's Assessor window, only while it's open
	Due      string // the evidence date, when it's posted
	Open     bool
	Wait     string // what to do while the window isn't open
	// NotifyReasons are the lists the email form offers, as signup reasons;
	// none for no form, two as choices in one form.
	NotifyReasons []string
	StepsLead     string
	Steps         []FileStep
	PortalText    string
	PortalURL     string
	Next          string
	NextText      string
	PINFmt        string
	CopyPIN       string
	HasEvidence   bool
	// NotifyRemind names the township whose closing reminder the form's
	// township list still sends, so the form asks for that rather than the
	// dates shown above it; "" for the usual words.
	NotifyRemind string
}

// FileStep is one thing to do on the Board's portal. Value, when set, is what
// to choose or type, drawn so it stands out.
type FileStep struct {
	Text, Value string
	Copy        bool // the value gets a copy button
	After       string
	PINs        []string // other homes' PINs to copy, folded under the step
	// LinkText and LinkURL, when set, are a page on this site that helps with
	// the step (the written-statement guide for the upload).
	LinkText, LinkURL string
	// DatesText and DatesURL, when set, are the Board's dates page, where an
	// evidence deadline not yet posted will be.
	DatesText, DatesURL string
}

// After is what happens once the appeal is filed.
type After struct {
	FlowHead
	Lines []Todo
}

// currentStep marks the current screen in the desktop step bar.
func currentStep(on bool) templ.Attributes {
	if on {
		return templ.Attributes{"aria-current": "step"}
	}
	return templ.Attributes{}
}

// todoCols lays a short list of cards side by side on a desktop.
func todoCols(n int) string {
	switch {
	case n == 4: // two rows of two, not three and one (#183)
		return "lg:grid-cols-2"
	case n >= 3:
		return "lg:grid-cols-3"
	case n == 2:
		return "lg:grid-cols-2"
	}
	return ""
}

// othersLink is the Assessor's page for the exemptions the check doesn't
// cover: a wrapper for the words of the message that links it, with the
// new-tab mark right after the words.
func othersLink(href string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		words := templ.GetChildren(ctx)
		inner := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := words.Render(ctx, w); err != nil {
				return err
			}
			return newTab().Render(ctx, w)
		})
		return TextLink(href, "", templ.Attributes{"target": "_blank", "rel": "noopener"}).Render(templ.WithChildren(ctx, inner), w)
	})
}

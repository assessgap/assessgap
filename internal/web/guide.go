package web

import (
	"fmt"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/web/views"
)

// guide is the report's numbered next steps, fitted to the home and to its
// township's filing window. Every step is the Board's or the Assessor's
// published procedure (docs/bor-filing-facts.md), never advice: homes with an
// evidence report get the filing steps under "if you decide to appeal"; the
// rest get what they can check, and the window if they decide to file.
// tooFew is the engine's Stats.TooFewToCompare; st is the window today (the
// report's township, at time.Now()), so the steps aren't goldened: TestGuide
// pins them.
func guide(v views.ReportData, tooFew bool, st bor.Status) views.Guide {
	g := views.Guide{Window: windowSentence(st)}
	town := ""
	if st.Township != "" {
		town = st.Township + " Township"
	}
	steps := func() string {
		if v.Window.TownshipURL == "" {
			return ""
		}
		return v.Window.TownshipURL + "#file"
	}()
	record := views.Step{
		Title: "Check what the Assessor has on file",
		Text: "The Assessor values your home from details like its size, bathrooms and basement. " +
			"If one is wrong, you can ask for a correction any time of year.",
		LinkText: "Your home's details", LinkURL: "#on-file",
	}
	if v.Verify > 0 {
		record.Text += " " + plural(v.Verify, "detail stands", "details stand") + " out from similar homes."
	}
	exempt, hasExempt := exemptStep(v.Exemptions)

	switch {
	case v.Unsupported != "":
		g.Heading = "What you can do now"
		if hasExempt {
			g.Steps = append(g.Steps, exempt)
		}
		g.Steps = append(g.Steps, views.Step{
			Title: "If you decide to file",
			// Rule 1 (bor-filing-facts §3).
			Text: "You can appeal to the Board of Review for a home in your own name (Board Rule 1). " +
				"Listing comparable properties is optional: the Board's analysts prepare their own for every appeal.",
			LinkText: linkIf(steps, "How to file in "+town), LinkURL: steps,
		})
		notify := views.Step{Title: "Hear when we can check this property", Notify: "unsupported"}
		if v.IsCondo {
			notify = views.Step{Title: "Hear when we can check condos", Notify: "condo-support"}
		}
		g.Steps = append(g.Steps, notify)
		return g

	case v.Verdict == "weak":
		g.Heading = "What you can check"
		// A bill missing the exemption is a fact about money already paid, so
		// it comes before the general record check (the usability re-run).
		if hasExempt && v.Exemptions.Missing > 0 {
			g.Steps = append(g.Steps, exempt, record)
		} else {
			g.Steps = append(g.Steps, record)
			if hasExempt {
				g.Steps = append(g.Steps, exempt)
			}
		}
		// No email form here: for a home that isn't above similar homes, a
		// signup read as a nudge to file. The township page has the dates.
		g.Steps = append(g.Steps, views.Step{
			Title: "If you decide to file",
			Text: "You don't need a list of other homes to appeal. The Board's analysts prepare their own " +
				"for every appeal.",
			LinkText: linkIf(steps, "Dates and steps for "+town), LinkURL: steps,
		})
		switch {
		case tooFew:
			g.Note = "There's no evidence report for this home. We offer one only when we find enough similar homes to compare."
		case strings.HasSuffix(v.GapLabel, " above"):
			g.Note = "There's no evidence report for this home. We offer one when enough similar homes are assessed lower than yours."
		default:
			g.Note = "There's no evidence report for this home. We offer one when a building is assessed at least 1% " +
				"above the median of similar homes."
		}
		return g
	}

	g.Heading = "How to appeal on your own"
	g.Intro = "If you decide to appeal, these are the steps, in order. Filing is free."
	g.Steps = append(g.Steps, record, views.Step{
		Title: "Download your evidence report and take a photo",
		Text: "The free PDF lists the similar homes assessed lower, with their PINs, and the Board's filing steps. " +
			"The Board's Rule 14 asks for a brief (your written case) with a color photo of the front of your home, " +
			"taken in the last 12 months.",
		LinkText: "Download the PDF", LinkURL: "/check/" + v.PIN + "/report.pdf", Download: true,
	})
	g.Steps = append(g.Steps, windowSteps(st, v.PINFmt, steps)...)
	if st.State == bor.Open || st.State == bor.Upcoming {
		g.Steps = append(g.Steps, views.Step{
			Title: "After you file",
			Text: fmt.Sprintf("The Board says decisions come %s weeks after the township closes, by mail, and by email "+
				"too if you filed with an account. If you disagree, you can ask for a re-review within %d days of "+
				"the decision letter, or appeal to the state Property Tax Appeal Board within %d days.",
				bor.DecisionWeeks, bor.ReReviewDays, bor.PTABDays),
			LinkText: "The Board's decision search", LinkURL: bor.DecisionsURL, External: true,
		})
	}
	if hasExempt && v.Exemptions.Missing > 0 {
		g.Steps = append(g.Steps, exempt)
	}
	g.Note = "You can also hire an attorney or tax firm to file for you. Many take a share of what you save."
	return g
}

// windowSteps are the filing steps for a home with an evidence report, by the
// state of its township's window.
func windowSteps(st bor.Status, pinFmt, steps string) []views.Step {
	town := st.Township + " Township"
	switch st.State {
	case bor.Open:
		return []views.Step{{
			Title: "File at the Board of Review by " + format.LongDate(st.Group.Close),
			Text: "On the Board's portal, choose “Submit an Appeal”, then the appeal type “" + bor.AppealType +
				"”, and enter your PIN, " + pinFmt + ". You can file with an account or as a guest. " +
				"Guests get the decision by mail only. You'll also choose whether to ask for a hearing: it's optional, " +
				"by phone, and the Board says skipping it isn't held against you.",
			LinkText: "Go to the Board's portal", LinkURL: bor.PortalURL, External: true, Primary: true,
		}, {
			Title: "Upload your evidence by " + format.LongDate(st.Group.EvidenceDue),
			Text: "Upload the brief with the photo after you submit, and the PDF if you want to use it. " +
				"The Board doesn't accept late evidence.",
			LinkText: linkIf(steps, "Every step for "+town), LinkURL: steps,
		}}
	case bor.Upcoming:
		return []views.Step{{
			Title: fmt.Sprintf("File between %s and %s", day(st.Group.Open), format.LongDate(st.Group.Close)),
			Text: "On the Board's portal, choose the appeal type “" + bor.AppealType + "”. Upload your evidence by " +
				format.LongDate(st.Group.EvidenceDue) + ". The Board doesn't accept late evidence.",
			LinkText: linkIf(steps, "Every step for "+town), LinkURL: steps,
			Notify: "township-opens",
		}}
	case bor.Closed:
		return []views.Step{{
			Title: fmt.Sprintf("Wait for %s to open again", town),
			Text: fmt.Sprintf("Its %d window closed on %s. The Board opens each township for appeals once a session.",
				bor.SessionYear, format.LongDate(st.Group.Close)),
			LinkText: linkIf(steps, "Every step for "+town), LinkURL: steps,
			Notify: "township-opens",
		}}
	}
	if st.Township == "" {
		return nil
	}
	return []views.Step{{
		Title: "Wait for " + town + "'s dates",
		Text: "The Board opens each township once the Assessor finishes it, for at least 30 days, and doesn't set " +
			"dates in advance. You can pre-register with the Board now.",
		LinkText: "Pre-register with the Board", LinkURL: bor.PortalURL, External: true,
		Notify: "township-opens",
	}}
}

// exemptStep points to the exemptions section. ok is false without tax-bill
// data, when the section isn't shown.
func exemptStep(x *views.Exemptions) (views.Step, bool) {
	if x == nil {
		return views.Step{}, false
	}
	s := views.Step{Title: "Check your exemptions", LinkText: "Exemptions on your tax bills", LinkURL: "#exemptions"}
	onRecord := 0
	for _, r := range x.Rows {
		if r.State != "none" {
			onRecord++
		}
	}
	switch {
	case x.Missing > 0:
		verb, which, them := "show", "those years", "them"
		if x.Missing == 1 {
			verb, which, them = "shows", "that year", "it"
		}
		s.Text = fmt.Sprintf("%s from %s %s no homeowner exemption. If this was your main home on January 1 of "+
			"%s, the Assessor's Certificate of Error process covers %s.",
			plural(x.Missing, "tax bill", "tax bills"), x.Years, verb, which, them)
	case onRecord == 0:
		s.Text = "We have no tax bills on record for this property from " + x.Years + ". Your tax bill is the official record."
	default:
		s.Text = "Every tax bill on record from " + x.Years + " has the homeowner exemption. " +
			"Senior, disability and veterans exemptions are listed there too."
	}
	return s, true
}

// windowSentence states the township's window with its dates, for the top of
// the steps.
func windowSentence(st bor.Status) string {
	if st.Township == "" {
		return ""
	}
	t := st.Township + " Township"
	switch st.State {
	case bor.Open:
		return fmt.Sprintf("%s is open for Board of Review appeals until %s (%s).", t, day(st.Group.Close), format.DaysLeft(st.DaysLeft))
	case bor.Upcoming:
		return fmt.Sprintf("%s opens for Board of Review appeals on %s and closes on %s.", t, day(st.Group.Open), day(st.Group.Close))
	case bor.Closed:
		return fmt.Sprintf("%s's %d Board of Review window closed on %s.", t, bor.SessionYear, day(st.Group.Close))
	}
	return fmt.Sprintf("The Board of Review hasn't posted %s's dates yet.", t)
}

// day is a date in the current session, without the year: "December 30".
func day(t time.Time) string { return t.Format("January 2") }

func linkIf(url, text string) string {
	if url == "" {
		return ""
	}
	return text
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

package packet

import (
	"fmt"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/format"
)

// Page 3: the filing steps, from the Board of Review's published rules.

func (p *pager) steps(now time.Time) {
	r := p.r
	p.newPage("Filing steps: Cook County Board of Review")
	p.para(margin, contentW, regular, 9.5,
		"How a homeowner files their own appeal, from the Board of Review's published instructions and rules (checked "+
			format.LongISODate(p.owner.boardChecked())+"). Rules and dates change; the Board's website is the final word. This is general "+
			"information, not legal advice. You file, sign and present your own appeal.")
	p.y += 4
	steps := []string{
		windowStep(r.Township, now),
		"Take a color photo of the front of your home. The Board's Rule 14 requires one, taken within the last 12 " +
			"months, in the brief you upload. Mark the date it was taken. Photos of the comparable properties you list are encouraged.",
		"Check the details on page 2 (square feet, year built, bedrooms, baths) against your home. If the Assessor " +
			"has something wrong, say so in your brief.",
		"Go to " + bor.PortalURL + " and choose Submit an Appeal. You can create an account or continue as a guest " +
			"(guests get the decision by mail only; account holders also get it by email).",
		"Choose \"" + bor.AppealType + "\" as the type of appeal and enter PIN " + format.PIN(r.PIN) + ". When asked if " +
			"you are a Board of Review attorney, answer No. Choose your appellant type (owner).",
		"Decide whether you want a hearing. It is optional, held by phone for homeowners, and the Board says you are " +
			"not penalized for skipping it. You choose this when you file.",
		// Page 2 lists the most similar homes whatever their assessment (the
		// 2026-12-06 PTAB backtest): boards weigh their own comparables beside
		// the owner's, and the Assessor's Rule 15 asks filers not to list only
		// lower-assessed homes.
		fmt.Sprintf("Enter comparable properties if you like (optional: the Board's analysts pull their own and weigh "+
			"them beside yours). Page 2 lists your home's %d most similar homes, lower and higher alike. The Assessor's "+
			"rules ask filers not to pick only homes assessed lower.", len(Closest(r))),
		"For each comparable you list, print its property record from " + assessorSearch + " (search by PIN) and " +
			"add it to your evidence.",
		"Review, initial, confirm and submit before the deadline. Save your complaint number.",
		"Upload your evidence after submitting: your brief with the photo, and this evidence report if you wish, by the " +
			"evidence deadline for your township.",
		fmt.Sprintf("Watch for the decision, usually %s weeks after your township closes. You can check status at %s. "+
			"If you disagree, %s, or appeal to the Property Tax Appeal Board within %d days of its decision.",
			bor.DecisionWeeks, bor.DecisionsURL, bor.ReReviewShort, bor.PTABDays),
	}
	if s := p.owner.exemptionStep(r.Exemptions); s != "" {
		steps = append(steps, s)
	}
	p.list(func() {
		for i, s := range steps {
			p.checkItem(i+1, s)
		}
	})
	p.y += 8
	p.boxed(r.Disclaimer) // NotAffiliated is in the footer (#77)
}

// boardChecked is BoardChecked when it's a date later than bor.ScheduleAsOf,
// else the constant: a value that isn't a date never reaches the page.
func (o Owner) boardChecked() string {
	if _, err := time.Parse(time.DateOnly, o.BoardChecked); err != nil {
		return bor.ScheduleAsOf
	}
	return max(bor.ScheduleAsOf, o.BoardChecked)
}

// windowStep describes the township's filing window at time now.
func windowStep(township string, now time.Time) string {
	st := bor.StatusOf(township, now)
	day := format.LongDate
	switch st.State {
	case bor.Open:
		return fmt.Sprintf("File by %s. %s Township is open for Board of Review appeals now. Evidence is due by %s.",
			day(st.Group.Close), township, day(st.Group.EvidenceDue))
	case bor.Upcoming:
		return fmt.Sprintf("%s Township opens for Board of Review appeals on %s and closes on %s. Evidence is due by %s.",
			township, day(st.Group.Open), day(st.Group.Close), day(st.Group.EvidenceDue))
	case bor.Closed:
		s := fmt.Sprintf("%s Township's %d Board of Review window closed on %s.", township, bor.SessionYear, day(st.Group.Close))
		if bor.EvidenceAhead(st.Group, now) {
			// Appeals filed in time still upload until then (#187).
			s += fmt.Sprintf(" If you filed before it closed, evidence is due by %s.", day(st.Group.EvidenceDue))
		}
		return s + fmt.Sprintf(" Check %s for next year's dates.", bor.DatesURL)
	default:
		return fmt.Sprintf("Check when %s Township opens. The Board hasn't posted its dates yet; each township is open "+
			"at least 30 days. Pre-registering on the Board's portal before it opens is optional. Dates: %s", township, bor.DatesURL)
	}
}

// checkItem writes step n of a list: a box to tick (an artifact), the number
// as the item's label, and s.
func (p *pager) checkItem(n int, s string) {
	const box, indent = 9.0, 38.0
	p.item(func() {
		p.strokeRect(margin, p.y-box+1, box, box, 0.7)
		p.text(margin+box+6, p.y, bold, bodySize, fmt.Sprintf("%d.", n))
	}, indent, s)
	p.y += 2
}

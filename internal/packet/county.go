package packet

import (
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
)

// County is what an evidence report for a county other than Cook says in that
// county's own words (docs/design/multi-county.md). The comparison and the
// grid of similar homes are the same as Cook's; page 1's sources and page 3's
// filing steps are the county's.
type County struct {
	Name   string              // "Lake County"
	Scheme comps.Scheme        // the county's comparison, for the differences' wording
	Source string              // the data, as page 1's first line names it
	PIN    func(string) string // the county's PIN format
	Stage  string              // what the value's stage is, for page 1
	Nbhd   string              // what the county calls a neighborhood
	Sale   string              // the recent qualified sale, as a fact; "" for none
	// GridIntro opens page 2; StepsTitle, StepsIntro and Steps are page 3.
	GridIntro              string
	StepsTitle, StepsIntro string
	Steps                  []string
}

// RenderCounty writes the evidence report for a home in county c.
func RenderCounty(w io.Writer, r *comps.Report, generated time.Time, c County) error {
	d, err := buildCounty(r, generated, c)
	if err != nil {
		return err
	}
	return d.writeTo(w)
}

// TextCounty returns every string drawn in county c's evidence report, in
// order, one per line, for checks such as banned-word tests.
func TextCounty(r *comps.Report, generated time.Time, c County) (string, error) {
	d, err := buildCounty(r, generated, c)
	if err != nil {
		return "", err
	}
	return strings.Join(d.texts, "\n"), nil
}

func buildCounty(r *comps.Report, generated time.Time, c County) (*doc, error) {
	if !Available(r) {
		reason := TooFewReason
		if r != nil && r.Unsupported != "" {
			reason = r.Unsupported
		}
		return nil, fmt.Errorf("%w: %s", ErrUnsupported, reason)
	}
	p := &pager{doc: newDoc(fmt.Sprintf("Evidence report, PIN %s, %s, %d", c.PIN(r.PIN), c.Name, r.Year)), r: r, county: &c}
	for _, page := range []func(){func() { p.countySummary(generated) }, p.grid, p.countySteps} {
		page()
		p.footer()
		if p.y > p.bottom() {
			return nil, fmt.Errorf("packet: page %d content runs into the footer (y=%.0f > %.0f)", p.page, p.y, p.bottom())
		}
	}
	return p.doc, nil
}

// countySummary is page 1: the property, the comparison and the uniformity
// figure, as Cook's page 1 states them, in the county's terms.
func (p *pager) countySummary(generated time.Time) {
	c, r, s, st := p.county, p.r, p.r.Subject, p.r.Stats
	p.newPage(fmt.Sprintf("Evidence report: %s, %d", c.Name, r.Year))
	p.para(margin, contentW, regular, 9, fmt.Sprintf("Prepared %s from %s.", format.LongDate(generated), c.Source))

	p.heading("Property")
	addr := format.TitleCase(s.Address)
	if r.City != "" {
		addr += ", " + format.TitleCase(r.City)
	}
	p.keyValues([][2]string{
		{"Address", addr},
		{"PIN", c.PIN(r.PIN)},
		{"Township", r.Township},
		{"Assessment year", fmt.Sprint(r.Year)},
		{"Assessed value", fmt.Sprintf("%s (building %s + land %s)", format.Money(s.AV), format.Money(s.BldgAV), format.Money(s.LandAV))},
		{"Value stage", c.Stage},
		{"Building", fmt.Sprintf("%s sq ft above ground, built %s", format.Num(s.BldgSF), yearOr(s.YearBuilt))},
	})
	if c.Sale != "" {
		p.body(c.Sale)
	}

	p.heading("Comparison with similar homes")
	p.body(fmt.Sprintf(
		"The property's building is assessed at %s per square foot of above-ground living area (building AV %s ÷ %s sq ft). "+
			"The median of %d similar homes in the same %s is %s per square foot, so the property is %s the median.",
		format.PerSF(s.BldgAVPerSF), format.Money(s.BldgAV), format.Num(s.BldgSF), st.NumComps, c.Nbhd,
		format.PerSF(st.MedianBldgAVPerSF), gapPhrase(st.PctAboveMedian)))
	below := comps.CountBelow(*s, r.Comps)
	p.body(fmt.Sprintf("%d of the %d similar homes have a building assessed lower per square foot than the property, "+
		"which ranks at the %s percentile of them. %s",
		below, st.NumComps, ordinal(int(math.Round(st.SubjectPercentile))), spanOf(r).short()))
	if r.Search != nil {
		p.body(fmt.Sprintf("How similar homes were chosen: %s (%s %s), excluding multi-building "+
			"parcels and homes without recorded square footage or a building assessment. The %d most similar by distance "+
			"(weighted most), size, age, baths, lot and construction are listed on page 2, most similar first.",
			r.Search.Description, c.Nbhd, r.Nbhd, st.NumComps))
	}

	p.heading("Uniformity figure")
	p.body(uniformityText(*s, *st))
	if len(r.Flags) > 0 {
		p.heading("Please verify")
		p.list(func() {
			for _, f := range r.Flags {
				p.bullet(f.Message)
			}
		})
	}
	p.y += 6
	p.boxed(r.Disclaimer)
}

// countySteps is page 3: the county's published filing steps.
func (p *pager) countySteps() {
	c := p.county
	p.newPage(c.StepsTitle)
	p.para(margin, contentW, regular, 9.5, c.StepsIntro)
	p.y += 4
	p.list(func() {
		for i, s := range c.Steps {
			p.checkItem(i+1, s)
		}
	})
	p.y += 8
	p.boxed(p.r.Disclaimer)
}

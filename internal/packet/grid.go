package packet

import (
	"fmt"
	"strings"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
)

// Page 2: the comparable-property grid, on a landscape page.

type column struct {
	title string
	w     float64
	right bool
	val   func(gridRow) string
}

// gridRow is one home in the grid: the home, its Assessor neighborhood (every
// comp shares the subject's) and how its building rate compares with the
// subject's ("" on the subject's own row).
type gridRow struct {
	comps.Comp
	pin  string // the PIN in the county's format
	nbhd string
	vs   string
}

// columns are the grid's, in the order PTAB decisions describe comparables.
// Titles may break onto a second line with "\n". Widths add up to the
// landscape page's 732 pt content width.
var columns = []column{
	{"PIN", 69, false, func(c gridRow) string { return c.pin }},
	{"Address", 50, false, func(c gridRow) string { return format.TitleCase(c.Address) }},
	{"Away", 30, true, func(c gridRow) string { return milesText(c.Miles) }},
	{"Nbhd", 26, false, func(c gridRow) string { return c.nbhd }},
	{"Class", 21, false, func(c gridRow) string { return c.Class }},
	{"Stories", 39, false, func(c gridRow) string { return dash(c.Features().Stories) }},
	{"Construction", 72, false, func(c gridRow) string { return dash(c.Features().Construction) }},
	{"Bldg\nsq ft", 26, true, func(c gridRow) string { return format.Num(c.BldgSF) }},
	{"Built", 23, true, func(c gridRow) string {
		if c.YearBuilt <= 0 {
			return "–"
		}
		return fmt.Sprint(c.YearBuilt)
	}},
	{"Beds /\nbaths", 28, true, func(c gridRow) string { return fmt.Sprintf("%d / %s", c.Beds, format.Baths(c.Baths())) }},
	{"Basement", 66, false, func(c gridRow) string { return dash(c.Features().Basement) }},
	{"Central\nair", 26, false, func(c gridRow) string { return dash(c.Features().Air) }},
	{"Fire-\nplaces", 24, true, func(c gridRow) string { return dash(c.Features().Fireplaces) }},
	{"Garage", 30, false, func(c gridRow) string { return dash(c.Features().Garage) }},
	{"Land\nsq ft", 29, true, func(c gridRow) string { return landSF(c.LandSF) }},
	{"Building\nAV", 36, true, func(c gridRow) string { return format.Money(c.BldgAV) }},
	{"Land\nAV", 33, true, func(c gridRow) string { return format.Money(c.LandAV) }},
	{"Total\nAV", 36, true, func(c gridRow) string { return format.Money(c.AV) }},
	{"Bldg AV\n/ sq ft", 31, true, func(c gridRow) string { return format.PerSF(c.BldgAVPerSF) }},
	// Wide enough for "property" in its header; Address, the one column that
	// may be shortened, gave up the room.
	{"vs\nproperty", 37, false, func(c gridRow) string { return c.vs }},
}

// spoken is what a screen reader reads for a column title that is shortened
// or broken over two lines (its /ActualText), so "Fire- places" reads as
// one word and "AV" as what it stands for (#184).
var spoken = map[string]string{
	"Nbhd":             "Neighborhood",
	"Bldg\nsq ft":      "Building square feet",
	"Fire-\nplaces":    "Fireplaces",
	"Land\nsq ft":      "Land square feet",
	"Building\nAV":     "Building assessed value",
	"Land\nAV":         "Land assessed value",
	"Total\nAV":        "Total assessed value",
	"Bldg AV\n/ sq ft": "Building assessed value per square foot",
}

const (
	cellSize    = 6.8
	rowH        = 11.5
	compactRowH = 8.4 // still clears 6.8 pt type with its descenders
	cellPad     = 3.0
	gridMargin  = 30.0 // under 0.5 in on the landscape grid page, so 20 columns fit
)

func (p *pager) grid() {
	r := p.r
	// Up to 30 comps must fit on the one landscape page, so a long grid uses
	// shorter rows; the type size stays the same.
	p.rowH = rowH
	if len(r.Comps) > 20 {
		p.rowH = compactRowH
	}
	p.newPageSized("Similar homes, side by side", pageH, pageW, gridMargin) // landscape
	m, cw := p.m, p.cur.w-2*p.m
	intro := fmt.Sprintf(
		"Tax year %d assessed values from the Cook County Assessor, %s stage; building characteristics are the "+
			"Assessor's records. Homes are compared on building AV per square foot (building AV ÷ building square feet), "+
			"because the Assessor values land separately at a neighborhood rate. Every home is in the property's Assessor "+
			"neighborhood (Nbhd). The first rows are the homes most similar to the property, whether assessed lower or higher. "+
			"\"vs property\" says whether a home's building is assessed lower, higher or the same per square foot as the property's. "+
			"Away = straight-line distance from the property.", r.Year, r.AVStage)
	if p.county != nil {
		intro = p.county.GridIntro
	}
	p.para(m, cw, regular, 8, intro)

	tableW := 0.0
	for _, c := range columns {
		tableW += c.w
	}
	x0 := m + (cw-tableW)/2

	top := p.y
	closest := Closest(r)
	// A table: the column titles in THead, and each group of rows, under its
	// label row, a TBody (#184).
	p.tag("Table", func() {
		p.tag("THead", func() { p.header(x0) })
		p.tag("TBody", func() {
			p.section(x0, tableW, "The property")
			p.row(x0, comps.Comp{Home: *r.Subject, Miles: -1}, bold, 0.92)
		})
		p.tag("TBody", func() {
			p.section(x0, tableW, fmt.Sprintf("The %d most similar homes, most similar first, whether assessed lower or higher", len(closest)))
			for _, c := range closest {
				p.row(x0, c, regular, -1)
			}
		})
		if rest := r.Comps[len(closest):]; len(rest) > 0 {
			p.tag("TBody", func() {
				p.section(x0, tableW, fmt.Sprintf("Other similar homes (%d), in order of similarity; the median below includes all %d", len(rest), len(r.Comps)))
				for _, c := range rest {
					p.row(x0, c, regular, -1)
				}
			})
		}
	})
	p.strokeRect(x0, top, tableW, p.y-top, 0.8)

	p.y += 10
	st := r.Stats
	// The subject's rate unrounded, as page 1 and the grid's subject row print
	// it: st.SubjectBldgAVPerSF is rounded to the cent first, so at a half cent
	// it printed one cent more than those two.
	p.para(m, cw, bold, 8, fmt.Sprintf("Median building AV / sq ft of the %d similar homes: $%.2f.  The property: $%.2f (%s the median).",
		st.NumComps, st.MedianBldgAVPerSF, r.Subject.BldgAVPerSF, gapPhrase(st.PctAboveMedian)))
	p.y -= 2
	p.para(m, cw, bold, 8, spanOf(r).sentence())
	p.y -= 3
	p.tag("P", func() {
		p.text(m, p.y, bold, 7.5, "Differences of each of the most similar homes from the property (theirs vs the property's):")
	})
	p.y += 9
	p.list(func() { p.differences(m, cw, closest) })
}

// differences writes, for each of the most similar homes, how it differs
// from the property: a list whose items carry their own numbers.
func (p *pager) differences(m, cw float64, closest []comps.Comp) {
	r := p.r
	for i, c := range closest {
		addr := format.TitleCase(c.Address)
		if addr == "" {
			addr = "PIN " + p.pin(c.PIN)
		}
		diff := comps.Differences(*r.Subject, c)
		if p.county != nil {
			diff = comps.DifferencesIn(p.county.Scheme, *r.Subject, c)
		}
		if diff == "" {
			diff = "none in the features compared"
		}
		if format.TitleCase(c.Address) != "" {
			addr += " (" + p.pin(c.PIN) + ")" // two homes can share an address (#90)
		}
		p.numbered(m, cw, fmt.Sprintf("%d.", i+1), addr+": "+diff)
		p.y -= 4
		if p.rowH < rowH {
			p.y-- // a long grid leaves less room below it
		}
	}
}

// numbered writes "lbl s" in 7 pt type wrapped as one paragraph, as a list
// item: lbl (the number) is the item's label and the rest its body. The label
// is drawn on its own, where it sits in the wrapped line.
func (p *pager) numbered(x, w float64, lbl, s string) {
	const size = 7.0
	lines := wrap(regular, size, w, lbl+" "+s)
	p.tag("LI", func() {
		p.tag("Lbl", func() { p.text(x, p.y, regular, size, lbl) })
		p.tag("LBody", func() {
			p.tag("P", func() {
				for i, ln := range lines {
					if i == 0 {
						if rest := strings.TrimPrefix(strings.TrimPrefix(ln, lbl), " "); rest != "" {
							p.text(x+textWidth(regular, size, lbl+" "), p.y, regular, size, rest)
						}
					} else {
						p.text(x, p.y, regular, size, ln)
					}
					p.y += size * 1.38
				}
			})
		})
	})
	p.y += 4
}

// vsSubject says how a home's building rate compares with the subject's,
// to the cent as printed.
func vsSubject(subject, c comps.Home) string {
	switch a, b := cents(c.BldgAVPerSF), cents(subject.BldgAVPerSF); {
	case a < b:
		return "Lower"
	case a > b:
		return "Higher"
	default:
		return "Same"
	}
}

// header draws the column titles, each on one or two lines.
func (p *pager) header(x0 float64) {
	const h = rowH + 7
	x := x0
	p.tag("TR", func() {
		for i, c := range columns {
			p.fillRect(x, p.y, c.w, h, 0.82)
			if i > 0 {
				p.line(x, p.y, x, p.y+h, 0.4)
			}
			// A title's two lines are one header cell.
			extra := "/A << /O /Table /Scope /Column >>"
			if s, ok := spoken[c.title]; ok {
				extra += " /ActualText (" + pdfString(s) + ")"
			}
			p.tagWith("TH", extra, func() {
				lines := strings.Split(c.title, "\n")
				base := p.y + h - 4.5 - float64(len(lines)-1)*(cellSize+1)
				for j, ln := range lines {
					y := base + float64(j)*(cellSize+1)
					if c.right {
						p.textRight(x+c.w-cellPad, y, bold, cellSize, ln)
					} else {
						p.text(x+cellPad, y, bold, cellSize, ln)
					}
				}
			})
			x += c.w
		}
	})
	p.y += h
	p.line(x0, p.y, x, p.y, 0.4)
}

func (p *pager) row(x0 float64, c comps.Comp, f font, gray float64) {
	g := gridRow{Comp: c, pin: p.pin(c.PIN), nbhd: p.r.Nbhd}
	if c.PIN != p.r.Subject.PIN {
		g.vs = vsSubject(*p.r.Subject, c.Home)
	}
	p.cells(x0, p.rowH, f, gray, func(col column) string { return col.val(g) })
}

// cells draws one table row of height h with column rules and a bottom rule;
// gray < 0 means no fill.
func (p *pager) cells(x0, h float64, f font, gray float64, val func(column) string) {
	x := x0
	p.tag("TR", func() {
		for i, c := range columns {
			if gray >= 0 {
				p.fillRect(x, p.y, c.w, h, gray)
			}
			role, extra := "TD", ""
			if i == 0 { // the PIN names the row
				role, extra = "TH", "/A << /O /Table /Scope /Row >>"
			} else {
				p.line(x, p.y, x, p.y+h, 0.4)
			}
			v, cut := val(c), c.title == "Address"
			if s, _ := cellText(f, c.w-2*cellPad, v, cut); s != v {
				extra = "/ActualText (" + pdfString(v) + ")" // a shortened address reads in full
			}
			p.tagWith(role, extra, func() { p.cell(x, p.y, c.w, h, f, v, c.right, cut) })
			x += c.w
		}
	})
	p.y += h
	p.line(x0, p.y, x, p.y, 0.4)
}

// section draws a full-width label row: one cell spanning every column.
func (p *pager) section(x0, w float64, title string) {
	p.fillRect(x0, p.y, w, p.rowH, 0.96)
	p.tag("TR", func() {
		p.tagWith("TD", fmt.Sprintf("/A << /O /Table /ColSpan %d >>", len(columns)), func() {
			p.text(x0+cellPad, p.y+baseline(p.rowH), bold, cellSize, title)
		})
	})
	p.y += p.rowH
	p.line(x0, p.y, x0+w, p.y, 0.4)
}

// cell writes s in a cell. Only a column marked truncate (the address) is
// cut to fit; any other value is drawn smaller instead, so a figure is never
// shortened into a different number.
func (p *pager) cell(x, y, w, h float64, f font, s string, right, truncate bool) {
	s, size := cellText(f, w-2*cellPad, s, truncate)
	base := y + baseline(h)
	if right {
		p.textRight(x+w-cellPad, base, f, size, s)
	} else {
		p.text(x+cellPad, base, f, size, s)
	}
}

// baseline is where text sits in a row of height h: 4.5 pt above the bottom
// in a full row. A compact row centers the type between its cap height and
// descenders (Helvetica: 0.718 and 0.207 of the size), so caps don't touch
// the rule above.
func baseline(h float64) float64 {
	if h >= rowH {
		return h - 4.5
	}
	return (h + (0.718-0.207)*cellSize) / 2
}

// cellText returns s as drawn in a cell of inner width w, and its font size.
func cellText(f font, w float64, s string, truncate bool) (string, float64) {
	if truncate {
		return fit(f, cellSize, w, s), cellSize
	}
	size := cellSize
	if tw := textWidth(f, cellSize, s); tw > w {
		size = cellSize * w / tw
	}
	return s, size
}

func fit(f font, size, w float64, s string) string {
	if textWidth(f, size, s) <= w {
		return s
	}
	for len(s) > 0 && textWidth(f, size, s+"...") > w {
		s = s[:len(s)-1]
	}
	return strings.TrimSpace(s) + "..."
}

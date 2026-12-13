package packet

import (
	"bytes"
	"compress/zlib"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/format"
)

func TestMain(m *testing.M) { os.Exit(fixture.Main(m)) }

// when is Nov 24, 2026 in Chicago (midnight UTC would still be Nov 23 there).
var when = time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)

// TestRenderEveryHome renders the evidence report for every supported home in
// the fixture: each must be a complete 3-page PDF whose content never runs
// into the footer (build returns an error if it does), with every comparable
// home in the grid exactly once. The text of three reports is in the goldens.
func TestRenderEveryHome(t *testing.T) {
	db := fixture.Open(t)
	eng := comps.New(db)
	eng.CachePools = true
	rendered := 0
	for _, pin := range supportedPINs(t, db) {
		r, err := eng.Report(context.Background(), pin, 0)
		if err != nil {
			t.Fatalf("%s: %v", pin, err)
		}
		var buf bytes.Buffer
		err = Render(&buf, r, when)
		if pin == tooFewPIN {
			if !errors.Is(err, ErrUnsupported) {
				t.Errorf("%s (1 similar home): err = %v, want ErrUnsupported", pin, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", pin, err)
			continue
		}
		rendered++
		out := buf.Bytes()
		if !bytes.HasPrefix(out, []byte("%PDF-1.7")) || !bytes.HasSuffix(out, []byte("%%EOF\n")) {
			t.Errorf("%s: not a complete PDF", pin)
		}
		if got := countPages(out); got != Pages {
			t.Errorf("%s: %d page objects, want %d", pin, got, Pages)
		}
		txt, err := Text(r, when)
		if err != nil {
			t.Fatal(err)
		}
		// Every comp is in the grid once; the most similar homes are named
		// again, with their PIN, in the differences list under it (#90).
		for i, c := range r.Comps {
			want := 1
			if i < len(Closest(r)) && c.Address != "" {
				want = 2
			}
			if n := strings.Count(txt, format.PIN(c.PIN)); n != want {
				t.Errorf("%s: comp %s appears %d times, want %d", pin, c.PIN, n, want)
			}
		}
		// The grid truncates a value that doesn't fit its cell. Only an
		// address may be shortened; a cut figure would be a wrong number.
		rows := append([]comps.Comp{{Home: *r.Subject, Miles: -1}}, r.Comps...)
		for i, c := range rows {
			f := regular
			if i == 0 {
				f = bold
			}
			for _, col := range columns {
				if v := col.val(gridRow{Comp: c, pin: format.PIN(c.PIN), nbhd: r.Nbhd, vs: vsSubject(*r.Subject, c.Home)}); col.title != "Address" && textWidth(f, cellSize, v) > col.w-2*cellPad {
					t.Errorf("%s: %s column cuts %q", pin, col.title, v)
				}
			}
		}
	}
	// The frozen fixture has 2,102 supported homes, one of them with too few
	// similar homes; this keeps the loop honest.
	if rendered != 2101 {
		t.Errorf("rendered %d reports, want 2101", rendered)
	}
}

// tooFewPIN is the fixture's only supported home with fewer than 3 similar
// homes (golden case too-few-comps: 1).
const tooFewPIN = "13332280060000"

// TestGridFitsEveryValue covers what the fixture may not: every value the
// Assessor publishes for the decoded columns (docs/data-inventory.md), in
// bold (the subject row), and the widest figures, must fit without cutting.
func TestGridFitsEveryValue(t *testing.T) {
	var homes []comps.Home
	for _, typ := range []string{"1 Story", "1.5 Story", "2 Story", "3 Story +", "Split Level"} {
		for _, wall := range []string{"Frame", "Masonry", "Frame + Masonry", "Stucco"} {
			for _, b := range []string{"Full", "Partial", "Slab", "Crawl"} {
				for _, fin := range []string{"Formal Rec Room", "Unfinished", "Apartment"} {
					homes = append(homes, comps.Home{TypeResd: typ, ExtWall: wall, Basement: b, BsmtFin: fin})
				}
			}
		}
	}
	for _, g := range []string{"0 cars", "1 cars", "1.5 cars", "2 cars", "2.5 cars", "3 cars", "3.5 cars", "4 cars"} {
		for _, air := range []string{"Central A/C", "No Central A/C"} {
			homes = append(homes, comps.Home{Garage: g, Air: air})
		}
	}
	homes = append(homes, comps.Home{}) // nothing on record
	for _, h := range homes {
		c := comps.Comp{Home: h, Miles: 0.05}
		for _, col := range columns {
			if v := col.val(gridRow{Comp: c, pin: format.PIN(c.PIN), nbhd: "99999", vs: "Higher"}); col.title != "Address" && textWidth(bold, cellSize, v) > col.w-2*cellPad {
				t.Errorf("%s column cuts %q", col.title, v)
			}
		}
	}
	// Beyond the largest values in the county's 2026 records (AV $5.5M, 87,865
	// building sq ft, 8.8M land sq ft, 17 beds, 42 full and 71 half baths, 22
	// fireplaces): drawn whole, smaller if need be, but still legible.
	huge := comps.Comp{Miles: 88.8, Home: comps.Home{PIN: "88888888888888", BldgSF: 99999, LandSF: 9999999,
		YearBuilt: 2026, Beds: 18, FullBaths: 88, HalfBaths: 88, Fireplaces: 88,
		AV: 9999999, BldgAV: 9999999, LandAV: 9999999, BldgAVPerSF: 8888.88}}
	for _, col := range columns {
		v := col.val(gridRow{Comp: huge, pin: format.PIN(huge.PIN), nbhd: "99999", vs: "Higher"})
		if col.title == "Address" {
			continue
		}
		w := col.w - 2*cellPad
		s, size := cellText(bold, w, v, false)
		if size < 5 {
			t.Errorf("%s column draws %q at %.1f pt, want 5 pt or more", col.title, v, size)
		}
		// Shrunk enough to fit, or it runs into the next column's figure.
		if got := textWidth(bold, size, s); got > w+0.01 {
			t.Errorf("%s column draws %q %.1f pt wide in a %.1f pt cell", col.title, s, got, w)
		}
	}
}

// TestRenderWorstCaseGrid fills page 2 as far as a real report can: 30 comps,
// 6 evidence comps, each differing on every feature, with long addresses.
func TestRenderWorstCaseGrid(t *testing.T) {
	subject := comps.Home{PIN: "13331030130000", Address: "12345 W NORTHWEST HIGHWAY AVE", Class: "203",
		AV: 30000, BldgAV: 24000, LandAV: 6000, BldgAVPerSF: 20, BldgSF: 1200, LandSF: 4000, YearBuilt: 1950,
		FullBaths: 1, TypeResd: "1 Story", ExtWall: "Masonry", Basement: "Full", BsmtFin: "Unfinished",
		Air: "Central A/C", Garage: "0 cars", NumCards: 1, HasSplit: true}
	far := comps.Home{Class: "204", BldgSF: 1500, YearBuilt: 1990, FullBaths: 3, HalfBaths: 2,
		TypeResd: "Split Level", ExtWall: "Frame + Masonry", Basement: "Full", BsmtFin: "Formal Rec Room",
		Air: "No Central A/C", Fireplaces: 2, Garage: "2.5 cars"}
	r := &comps.Report{PIN: subject.PIN, Year: 2026, AVStage: "mailed", Class: "203", Nbhd: "71280",
		Township: "Jefferson", Subject: &subject, Disclaimer: comps.Disclaimer,
		Search: &comps.Search{Level: 3, Description: "same neighborhood, one-story homes, building sqft within ±50%, built within ±40 years"},
		Stats:  &comps.Stats{NumComps: 30, SubjectBldgAVPerSF: 20, MedianBldgAVPerSF: 18, PctAboveMedian: 0.1111}}
	for i := range 30 {
		h := far
		h.PIN = fmt.Sprintf("1333103%03d0000", i)
		h.Address, h.AV, h.BldgAV, h.LandAV, h.BldgAVPerSF = "12345 W NORTHWEST HIGHWAY AVE", 30000, 24000, 6000, 16
		c := comps.Comp{Home: h, Miles: 0.95}
		if i < 6 {
			c.Differences = comps.Differences(subject, c)
			r.Evidence = append(r.Evidence, c)
		}
		r.Comps = append(r.Comps, c)
	}
	if n := len(r.Evidence[0].Differences); n < 200 {
		t.Fatalf("differences line is only %d characters; the test needs a long one", n)
	}
	if err := Render(io.Discard, r, when); err != nil {
		t.Fatal(err)
	}
}

// TestSubjectRateOneRounding: a subject rate on a half cent must print the
// same on every page. 19,305 / 1,000 sq ft = $19.305, which prints as $19.30;
// Stats carries it rounded to the cent first, $19.31 (comps rounds half away
// from zero), so printing that on page 2 put two rates on one report.
func TestSubjectRateOneRounding(t *testing.T) {
	txt, err := Text(threeComps(), when)
	if err != nil {
		t.Fatal(err)
	}
	// Lines wrap anywhere, so match across them.
	txt = strings.Join(strings.Fields(txt), " ")
	if strings.Contains(txt, "19.31") || !strings.Contains(txt, "The property: $19.30") {
		t.Errorf("subject rate printed inconsistently; want $19.30 everywhere:\n%s", txt)
	}
}

// TestPercentileRounded: page 1's percentile is rounded, as the website
// shows it (66.7 is the 67th); the goldens' percentiles are all whole.
func TestPercentileRounded(t *testing.T) {
	r := threeComps()
	r.Stats.SubjectPercentile = 66.7
	txt, err := Text(r, when)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(txt), " "), "at the 67th percentile") {
		t.Errorf("want the 67th percentile for 66.7:\n%s", txt)
	}
}

// threeComps is a supported report with 3 comps, for figures the fixture
// doesn't reach: a subject rate of $19.305 per sq ft against a median of $18.
func threeComps() *comps.Report {
	subject := comps.Home{PIN: "13331030130000", Address: "1 MAIN ST", Class: "203", AV: 25305, BldgAV: 19305,
		LandAV: 6000, BldgAVPerSF: 19.305, BldgSF: 1000, NumCards: 1, HasSplit: true}
	r := &comps.Report{PIN: subject.PIN, Year: 2026, AVStage: "mailed", Class: "203", Nbhd: "71280",
		Township: "Jefferson", Subject: &subject, Disclaimer: comps.Disclaimer,
		Search: &comps.Search{Description: "same neighborhood"},
		Stats:  &comps.Stats{NumComps: 3, SubjectBldgAVPerSF: 19.31, MedianBldgAVPerSF: 18, PctAboveMedian: 0.0725}}
	for i := range 3 {
		h := comps.Home{PIN: fmt.Sprintf("1333103%03d0000", i), Class: "203", BldgSF: 1000, BldgAVPerSF: 18}
		r.Comps = append(r.Comps, comps.Comp{Home: h, Miles: 0.1})
	}
	return r
}

// TestWindowStep pins the dates page 3 gives in each state of Hyde Park's
// 2026 window (November 9 – December 8, evidence by December 18). The
// goldens are prepared on a day when no fixture township is open or about
// to open. Update the dates with bor.Schedule.
func TestWindowStep(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 15, 0, 0, 0, chicago) }
	tests := []struct {
		name string
		now  time.Time
		want []string
	}{
		{"open", at(time.November, 24), []string{"File by December 8, 2026.", "Evidence is due by December 18, 2026."}},
		{"upcoming", at(time.November, 8), []string{"on November 9, 2026 and closes on December 8, 2026.", "Evidence is due by December 18, 2026."}},
		// Closed: evidence for appeals filed in time, through its day (#187).
		{"closed, evidence due", at(time.December, 18), []string{"window closed on December 8, 2026. If you filed before it closed, evidence is due by December 18, 2026. Check "}},
		{"closed, evidence past", at(time.December, 19), []string{"window closed on December 8, 2026. Check "}},
	}
	for _, tt := range tests {
		got := windowStep("Hyde Park", tt.now)
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q lacks %q", tt.name, got, w)
			}
		}
	}
}

// supportedPINs lists the fixture's homes that get a comparison.
func supportedPINs(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`SELECT a.pin FROM assessment a JOIN res_char r USING (pin)
		WHERE a.year = 2026 AND r.num_cards = 1 AND r.bldg_sf > 0
		  AND a.class IN ('202','203','204','205','206','207','208','209','210','234','278','295')
		ORDER BY a.pin`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var pins []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		pins = append(pins, p)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return pins
}

func countPages(pdf []byte) int {
	return len(regexp.MustCompile(`/Type /Page /`).FindAll(pdf, -1))
}

// TestPreparedDateInChicago: the server runs in UTC, so a report downloaded
// at 9 pm in Chicago on Nov 24 is generated at 03:00 UTC on Nov 25.
func TestPreparedDateInChicago(t *testing.T) {
	r, err := comps.New(fixture.Open(t)).Report(context.Background(), "13331030130000", 0)
	if err != nil {
		t.Fatal(err)
	}
	txt, err := Text(r, time.Date(2026, 11, 25, 3, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(txt, "Prepared November 24, 2026") {
		t.Errorf("want the Chicago date, Prepared November 24, 2026:\n%.300s", txt)
	}
}

// TestBoardChecked: page 3's "checked" date is the website's re-check date
// when it's later than bor.ScheduleAsOf, and the constant otherwise.
func TestBoardChecked(t *testing.T) {
	r, err := comps.New(fixture.Open(t)).Report(context.Background(), "13331030130000", 0)
	if err != nil {
		t.Fatal(err)
	}
	// Half a year after the constant, so a calendar PR doesn't break the test.
	c, err := time.Parse(time.DateOnly, bor.ScheduleAsOf)
	if err != nil {
		t.Fatal(err)
	}
	later := c.AddDate(0, 0, 183)
	constant := "(checked " + format.LongISODate(bor.ScheduleAsOf) + ")"
	for checked, want := range map[string]string{
		later.Format(time.DateOnly): "(checked " + format.LongDate(later) + ")",
		"2026-01-01":                constant, // earlier than the constant
		"9999-99-99":                constant, // not a date
		"":                          constant,
	} {
		txt, err := TextFor(r, later.AddDate(0, 0, 1), Owner{BoardChecked: checked})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.ReplaceAll(txt, "\n", " "), want) {
			t.Errorf("BoardChecked %q: want %q in page 3", checked, want)
		}
	}
}

func TestUnsupported(t *testing.T) {
	condo, err := comps.New(fixture.Open(t)).Report(context.Background(), "13331120411001", 0)
	if err != nil {
		t.Fatal(err)
	}
	s := comps.Home{PIN: "S"}
	tests := []struct {
		name string
		r    *comps.Report
	}{
		{"no report", nil},
		{"condo", condo},
		{"subject but no statistics", &comps.Report{PIN: "S", Subject: &s}},
		// Without the guard, page 1 says "the median of 0 similar homes ... is $0.00".
		{"no similar homes", &comps.Report{PIN: "S", Subject: &s, Stats: &comps.Stats{}}},
		{"2 similar homes", &comps.Report{PIN: "S", Subject: &s, Stats: &comps.Stats{NumComps: 2}}},
	}
	for _, tt := range tests {
		if err := Render(&bytes.Buffer{}, tt.r, when); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: err = %v, want ErrUnsupported", tt.name, err)
		}
		// The site offers the PDF by Available, so it must agree with Render (#57).
		if Available(tt.r) {
			t.Errorf("%s: Available, but Render has nothing to print", tt.name)
		}
	}
	if r := (&comps.Report{PIN: "S", Subject: &s, Stats: &comps.Stats{NumComps: 3}}); !Available(r) {
		t.Errorf("3 similar homes: not Available, but every surface compares them")
	}
}

func TestPDFString(t *testing.T) {
	tests := []struct{ in, want string }{
		{`a (b) \c`, `a \(b\) \\c`},     // escaping
		{"1–2 • ÷", "1\x962 \x95 \xf7"}, // WinAnsi map, then Latin-1
		{"≥5%", ">=5%"},                 // ASCII fallback
		{"日本", "??"},                    // unknown
	}
	for _, tt := range tests {
		if got := pdfString(tt.in); got != tt.want {
			t.Errorf("pdfString(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// TestRenderStreams reads the PDF bytes back: each content stream's /Length
// is its exact size, and the drawn text is escaped WinAnsi. The goldens pin
// the text before it's encoded (Text), so neither would show there; a
// lenient viewer repairs a wrong length, but a printer or a strict reader
// may refuse the page.
func TestRenderStreams(t *testing.T) {
	r := threeComps()
	r.Subject.Address = "1 MAIN ST (REAR)" // a ( that must be escaped
	var buf bytes.Buffer
	if err := Render(&buf, r, when); err != nil {
		t.Fatal(err)
	}
	pdf := buf.Bytes()
	head := regexp.MustCompile(`<< /Length (\d+) /Filter /FlateDecode >>\nstream\n`)
	var content []byte
	for _, m := range head.FindAllSubmatchIndex(pdf, -1) {
		n, err := strconv.Atoi(string(pdf[m[2]:m[3]]))
		if err != nil {
			t.Fatal(err)
		}
		start := m[1]
		if start+n > len(pdf) || !bytes.HasPrefix(pdf[start+n:], []byte("\nendstream")) {
			t.Fatalf("stream at byte %d: /Length %d doesn't end at endstream", start, n)
		}
		zr, err := zlib.NewReader(bytes.NewReader(pdf[start : start+n]))
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		content = append(content, b...)
	}
	if got := countPages(pdf); got == 0 || len(head.FindAll(pdf, -1)) != got {
		t.Fatalf("%d content streams for %d pages", len(head.FindAll(pdf, -1)), got)
	}
	if !bytes.Contains(content, []byte(`\(`)) {
		t.Error("the address's ( isn't escaped in any content stream")
	}
	// Every drawn string goes through pdfString, so no UTF-8 multibyte
	// sequence (such as an en dash's E2 80 93) reaches a stream.
	if i := bytes.IndexFunc(content, func(r rune) bool { return r > 0x7f && r != utf8.RuneError }); i >= 0 {
		t.Errorf("content stream has UTF-8 text at byte %d: %q", i, content[i:min(i+20, len(content))])
	}
}

func TestTextWidth(t *testing.T) {
	tests := []struct {
		f    font
		s    string
		want float64
	}{
		{regular, "Hello", 22.78}, // Helvetica 722+556+222+222+556 = 2278 at 10 pt
		{bold, "Hello", 24.45},    // Helvetica-Bold 722+556+278+278+611 = 2445
		{regular, "•", 3.5},       // a WinAnsi character outside ASCII (350)
	}
	for _, tt := range tests {
		if got := textWidth(tt.f, 10, tt.s); got < tt.want-0.001 || got > tt.want+0.001 {
			t.Errorf("textWidth(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestWrap(t *testing.T) {
	// At 10 pt, "Hello Hello" is 22.78 + 2.78 + 22.78 = 48.34 wide.
	tests := []struct {
		name string
		maxW float64
		s    string
		want []string
	}{
		{"two fit", 48.4, "Hello Hello Hello", []string{"Hello Hello", "Hello"}},
		{"just too narrow for two", 48.3, "Hello Hello Hello", []string{"Hello", "Hello", "Hello"}},
		{"newlines kept, blank line too", 100, "Hello\n\nHello", []string{"Hello", "", "Hello"}},
	}
	for _, tt := range tests {
		if got := wrap(regular, 10, tt.maxW, tt.s); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: wrap = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestOrdinal(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{1, "1st"}, {2, "2nd"}, {3, "3rd"}, {11, "11th"}, {13, "13th"}, {21, "21st"}, {100, "100th"},
	}
	for _, tt := range tests {
		if got := ordinal(tt.n); got != tt.want {
			t.Errorf("ordinal(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

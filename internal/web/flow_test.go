package web

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/i18n"
)

// TestFlow pins the guided check where a mistake would send a homeowner the
// wrong way: which screens each kind of home gets, the date to file by and
// the evidence date, the PDF for every home we can compare and no other
// (#57), and one email form on the file screen with every list the home can
// join (#88). Hyde Park's 2026 window is November 9 –
// December 8, evidence due December 18; Jefferson's dates aren't posted.
// Update with bor.Schedule.
func TestFlow(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 15, 0, 0, 0, chicago) }
	home := &comps.Home{PIN: "1", BldgSF: 1080, YearBuilt: 1908, Beds: 3, FullBaths: 1, HalfBaths: 1}
	above := func(town string) *comps.Report {
		return &comps.Report{PIN: "1", Township: town, Verdict: comps.Strong, Subject: home,
			Stats: &comps.Stats{NumComps: 30, PctAboveMedian: 0.2, CompsLower: 28}, Evidence: make([]comps.Comp, 6)}
	}
	below := &comps.Report{PIN: "1", Township: "Hyde Park", Verdict: comps.Weak, Subject: home,
		Stats: &comps.Stats{NumComps: 30, PctAboveMedian: -0.2}}
	tooFew := &comps.Report{PIN: "1", Township: "Hyde Park", Verdict: comps.Weak, Subject: home,
		Stats: &comps.Stats{NumComps: 2, PctAboveMedian: 0.2}}
	condo := &comps.Report{PIN: "2", Township: "Jefferson", Class: "299", Unsupported: "We can't check condos yet."}

	tests := []struct {
		name    string
		r       *comps.Report
		now     time.Time
		screens []string
		has     []string // in the packet and file screens' text and links
		hasNot  []string
		notify  []string // the file screen's email form: its lists
	}{
		{"above, open: file by the close, evidence by its date", above("Hyde Park"), at(time.November, 24),
			[]string{"", "checks", "packet", "file", "after"},
			[]string{"until December 8", "by December 18, 2026", "/il/cook/check/1/report.pdf", bor.PortalURL, bor.AppealType},
			[]string{"pre-register"}, []string{"township-opens"}},
		{"above, upcoming: both dates", above("Hyde Park"), at(time.November, 8),
			[]string{"", "checks", "packet", "file", "after"},
			[]string{"November 9", "December 8", "by December 18, 2026", "/il/cook/check/1/report.pdf"}, nil, []string{"township-opens"}},
		{"above, just closed: evidence still due for appeals filed in time", above("Hyde Park"), at(time.December, 9),
			[]string{"", "checks", "packet", "file", "after"},
			[]string{"closed on December 8", "If you filed before it closed, evidence is due by December 18, 2026."},
			[]string{"posts each township's evidence deadline"}, []string{"township-opens"}},
		{"above, closed, evidence deadline passed: no date to meet", above("Hyde Park"), at(time.December, 19),
			[]string{"", "checks", "packet", "file", "after"},
			[]string{"closed on December 8", "posts each township's evidence deadline", "Our email with your township's dates includes it."},
			[]string{"December 18"}, []string{"township-opens"}},
		{"above, not posted: pre-register", above("Jefferson"), at(time.November, 24),
			[]string{"", "checks", "packet", "file", "after"},
			[]string{"Pre-registering is optional", bor.PortalURL, "/il/cook/check/1/report.pdf"}, nil, []string{"township-opens"}},
		{"below, open: the PDF offered, filing off the path", below, at(time.November, 24),
			[]string{"", "checks", "packet"},
			[]string{"/il/cook/check/1/file", "until December 8", "/il/cook/check/1/report.pdf"}, nil, []string{"township-opens"}},
		{"too few: no PDF", tooFew, at(time.November, 24),
			[]string{"", "checks", "packet"},
			[]string{"/il/cook/check/1/file"}, []string{"report.pdf"}, []string{"township-opens"}},
		{"condo: no checks without a question, no PDF", condo, at(time.November, 24),
			[]string{"", "packet"},
			[]string{"in your own name"}, []string{"report.pdf"}, []string{"township-opens", "condo-support"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlow(i18n.En, tt.r, tt.now, answers{})
			if got := f.screens(); !slices.Equal(got, tt.screens) {
				t.Errorf("screens = %q, want %q", got, tt.screens)
			}
			p, fl := f.packet(), f.file()
			var b strings.Builder
			for _, td := range p.Todos {
				b.WriteString(td.Title + "\n" + td.Text + "\n" + td.LinkURL + "\n")
			}
			b.WriteString(p.Window + "\n" + p.FileText + "\n" + p.FileURL + "\n" + p.Report.LinkURL + "\n")
			b.WriteString(fl.Window + "\n" + fl.Due + "\n" + fl.Wait + "\n" + fl.PortalText + "\n" + fl.PortalURL + "\n")
			for _, s := range fl.Steps {
				b.WriteString(s.Text + " " + s.Value + "\n" + s.After + "\n")
			}
			text := b.String()
			for _, h := range tt.has {
				if !strings.Contains(text, h) {
					t.Errorf("lacks %q:\n%s", h, text)
				}
			}
			for _, h := range tt.hasNot {
				if strings.Contains(text, h) {
					t.Errorf("has %q:\n%s", h, text)
				}
			}
			if !slices.Equal(fl.NotifyReasons, tt.notify) {
				t.Errorf("file screen email form = %q, want %q", fl.NotifyReasons, tt.notify)
			}
			if tt.r.Verdict == comps.Weak && fl.Step != 0 {
				t.Errorf("filing is step %d of %d for a home without an evidence report; want off the path", fl.Step, fl.Total)
			}
			// Off the path, File and After still say where they are (#56).
			if off := fl.Step == 0; off && (fl.Progress(context.Background()) == "" || f.after().Progress(context.Background()) == "") {
				t.Errorf("file or after screen off the path has no progress line")
			}
		})
	}
}

// TestFileRemind: while the township is open with its "7 days left" email
// still to come (mail.Reminds), File it's email form names the reminder,
// whose dates are already on the page; otherwise the usual words (#206).
// Hyde Park's 2026 window closes December 8, so December 1 is 8 days left
// counting today (mail.Last7Days): that email is due then, not still to come.
func TestFileRemind(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 15, 0, 0, 0, chicago) }
	home := &comps.Home{PIN: "1", BldgSF: 1080}
	above := func(town string) *comps.Report {
		return &comps.Report{PIN: "1", Township: town, Verdict: comps.Strong, Subject: home,
			Stats: &comps.Stats{NumComps: 30, PctAboveMedian: 0.2}}
	}
	condo := &comps.Report{PIN: "2", Township: "Hyde Park", Class: "299", Unsupported: "We can't check condos yet."}
	for _, tt := range []struct {
		name string
		r    *comps.Report
		now  time.Time
		want string
	}{
		{"open, 9 days left: the reminder", above("Hyde Park"), at(time.November, 30), "Hyde Park"},
		{"open, 8 days left: the reminder is due now, so the dates", above("Hyde Park"), at(time.December, 1), ""},
		{"upcoming: the dates", above("Hyde Park"), at(time.November, 8), ""},
		{"closed: the dates", above("Hyde Park"), at(time.December, 9), ""},
		{"not posted: the dates", above("Jefferson"), at(time.November, 24), ""},
		{"a condo's two lists, open: the reminder", condo, at(time.November, 24), "Hyde Park"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := newFlow(i18n.En, tt.r, tt.now, answers{}).file().NotifyRemind; got != tt.want {
				t.Errorf("NotifyRemind = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFileRemindShown: File it's email form, as served, for the fixture's
// Worth home. Worth's 2026 window is December 1–30, so on December 12 its
// "7 days left" email (December 23, 8 days left counting the day) is still
// to come, and on December 23 it isn't. The form shown again after a bad
// address keeps the same label (#206). Update with bor.Schedule.
func TestFileRemindShown(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	const pin = "24294030030000"
	for _, tt := range []struct {
		day   int
		label string
	}{
		{12, "Email me a reminder before Worth Township closes"},
		{23, "Email me my township's appeal dates"},
	} {
		t.Run(fmt.Sprint("December ", tt.day), func(t *testing.T) {
			site, ts := newSite(t, true)
			site.now = func() time.Time { return time.Date(2026, time.December, tt.day, 12, 0, 0, 0, chicago) }
			want := ">" + tt.label + "</label>"
			_, _, body := get(t, ts.URL+"/il/cook/check/"+pin+"/file?rec=yes")
			if !strings.Contains(html.UnescapeString(string(body)), want) {
				t.Errorf("File it: no label %q", tt.label)
			}
			code, again := postNotify(t, ts, url.Values{"pin": {pin}, "reason": {"township-opens"}, "email": {"not-an-address"}}, nil)
			if code != 200 || !strings.Contains(html.UnescapeString(again), want) {
				t.Errorf("the form shown again: %d, no label %q", code, tt.label)
			}
		})
	}
}

// TestDetailsLinkEveryScreen: every screen of the guided check links its
// details page, Quick checks included (#190), with from= that screen.
func TestDetailsLinkEveryScreen(t *testing.T) {
	ts := newTestServer(t)
	const pin = "13331030130000" // above: all five screens
	for _, screen := range []string{"", "/checks", "/packet", "/file", "/after"} {
		p := "/il/cook/check/" + pin + screen
		status, _, body := get(t, ts.URL+p)
		want := `href="/il/cook/check/` + pin + `/details?from=` + url.QueryEscape(p) + `"`
		if status != 200 || !strings.Contains(string(body), want) {
			t.Errorf("%s: status %d; want a link %s", p, status, want)
		}
	}
}

// TestExemptStepOneOnly: a property the county lists as tax-exempt (the
// fixture's 13331000020000, class EX) gets step 1 alone, with one way on and
// no link to filing or an email form; every other screen sends it back to
// step 1 (#192).
func TestExemptStepOneOnly(t *testing.T) {
	ts := newTestServer(t)
	const p = "/il/cook/check/13331000020000"
	status, _, body := get(t, ts.URL+p)
	if status != 200 {
		t.Fatalf("%s: status %d", p, status)
	}
	for _, bad := range []string{`href="` + p + `/checks`, `href="` + p + `/packet`, `href="` + p + `/file`, `/notify"`, `name="reason"`} {
		if strings.Contains(string(body), bad) {
			t.Errorf("%s has %s", p, bad)
		}
	}
	if !strings.Contains(string(body), `href="`+p+`/details?from=`) {
		t.Errorf("%s: no details link", p)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for screen, want := range map[string]string{"/checks": p, "/packet": p, "/file?rec=no": p + "?rec=no", "/after": p} {
		resp, err := client.Get(ts.URL + p + screen)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != want {
			t.Errorf("%s%s: %d to %q, want 303 to %s", p, screen, resp.StatusCode, resp.Header.Get("Location"), want)
		}
	}
	// The details page: no "yet" heading and no card leading to filing
	// steps; its Back link still goes to step 1.
	_, _, body = get(t, ts.URL+p+"/details?from="+url.QueryEscape(p))
	details := html.UnescapeString(string(body))
	for _, bad := range []string{"We can't check this property yet", `id="next-h"`, "filing steps"} {
		if strings.Contains(details, bad) {
			t.Errorf("details has %q", bad)
		}
	}
	if !strings.Contains(details, "data-flow-back") || !strings.Contains(details, `href="`+p+`"`) {
		t.Errorf("details: no Back link to %s", p)
	}
	// The PDF's 404 page says why, with a plain link back, nothing on appealing.
	status, _, body = get(t, ts.URL+p+"/report.pdf")
	pdf := html.UnescapeString(string(body))
	if status != http.StatusNotFound || strings.Contains(pdf, "You can still appeal") || !strings.Contains(pdf, `href="`+p+`"`) {
		t.Errorf("report.pdf: status %d, mentions appealing or lacks the link back to %s", status, p)
	}
}

// TestPurchaseRule: Board Rule 18 is stated, once, for a home whose recorded
// sale falls within 3 years of the session's lien date (January 1 of
// bor.SessionYear), on Your evidence on the full path and on File it off it,
// and not for a sale outside the window or a date that doesn't parse (#183).
// The sale's date is the marker: no other line on either screen has it.
func TestPurchaseRule(t *testing.T) {
	now := time.Date(bor.SessionYear, time.November, 24, 15, 0, 0, 0, time.UTC)
	home := &comps.Home{PIN: "1", BldgSF: 1080, YearBuilt: 1908, Beds: 3, FullBaths: 1}
	report := func(verdict string, sales ...string) *comps.Report {
		r := &comps.Report{PIN: "1", Township: "Hyde Park", Verdict: verdict, Subject: home,
			Stats: &comps.Stats{NumComps: 30, PctAboveMedian: 0.2, CompsLower: 28}, Evidence: make([]comps.Comp, 6)}
		for _, s := range sales {
			r.Sales = append(r.Sales, comps.Sale{Date: s, Price: 300000})
		}
		return r
	}
	condo := func(sale string) *comps.Report {
		return &comps.Report{PIN: "2", Township: "Hyde Park", Class: "299", Unsupported: "We can't check condos yet.",
			Sales: []comps.Sale{{Date: sale, Price: 200000}}}
	}
	y := bor.SessionYear
	edge := fmt.Sprintf("%d-01-01", y-3)   // exactly 3 years before the lien date: inside
	before := fmt.Sprintf("%d-12-31", y-4) // a day earlier: outside
	tests := []struct {
		name         string
		r            *comps.Report
		packet, file int    // times the sale date shows on each screen
		date         string // the sale date as shown
	}{
		{"above, sale on the window's first day: on Your evidence", report(comps.Strong, edge), 1, 0, fmt.Sprintf("January 1, %d", y-3)},
		{"above, sale a day before the window: nowhere", report(comps.Strong, before), 0, 0, fmt.Sprintf("December 31, %d", y-4)},
		{"above, newest sale in the window wins", report(comps.Strong, fmt.Sprintf("%d-05-01", y-2), before), 1, 0, fmt.Sprintf("May 1, %d", y-2)},
		// With no sale date to show, the lien date is the marker.
		{"above, undated or unparsable sale: nowhere", report(comps.Strong, "", fmt.Sprintf("%d-5-1", y-2)), 0, 0, fmt.Sprintf("January 1, %d", y)},
		{"below, sale in the window: on File it", report(comps.Weak, edge), 0, 1, fmt.Sprintf("January 1, %d", y-3)},
		{"below, sale a day before the window: nowhere", report(comps.Weak, before), 0, 0, fmt.Sprintf("December 31, %d", y-4)},
		{"condo, sale in the window: on File it", condo(edge), 0, 1, fmt.Sprintf("January 1, %d", y-3)},
		{"condo, sale a day before the window: nowhere", condo(before), 0, 0, fmt.Sprintf("December 31, %d", y-4)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlow(i18n.En, tt.r, now, answers{})
			var p, fl strings.Builder
			for _, td := range f.packet().Todos {
				p.WriteString(td.Title + "\n" + td.Text + "\n")
			}
			for _, s := range f.file().Steps {
				fl.WriteString(s.Text + " " + s.Value + "\n" + s.After + "\n")
			}
			if got := strings.Count(p.String(), tt.date); got != tt.packet {
				t.Errorf("Your evidence shows %q %d times, want %d:\n%s", tt.date, got, tt.packet, p.String())
			}
			if got := strings.Count(fl.String(), tt.date); got != tt.file {
				t.Errorf("File it shows %q %d times, want %d:\n%s", tt.date, got, tt.file, fl.String())
			}
		})
	}
}

// TestPurchaseRuleCantCheck: a property the engine can't compare still gets
// its recorded sales from the database, so File it states Rule 18 for the
// fixture's condo 16171310251001, sold 2024-06-11, inside the 2026 window
// (#183 review). The sale's date is the marker.
func TestPurchaseRuleCantCheck(t *testing.T) {
	ts := newTestServer(t)
	_, _, body := get(t, ts.URL+"/il/cook/check/16171310251001/file")
	if got := strings.Count(string(body), "June 11, 2024"); got != 1 {
		t.Errorf("condo's File it shows its sale date %d times, want 1", got)
	}
}

// TestFlowAnswers: answers survive the trip through the URL, junk is
// dropped, and each "no" (or "yes, I lived here") adds its one published
// route to the checklist and reaches the PDF link.
func TestFlowAnswers(t *testing.T) {
	q, _ := url.ParseQuery("rec=no&wrong=sqft&wrong=garage&wrong=baths&home=yes&evil=1")
	a := parseAnswers(q)
	if got, want := a.query(), "?home=yes&rec=no&wrong=sqft&wrong=baths"; got != want {
		t.Errorf("query = %q, want %q", got, want)
	}
	if a := parseAnswers(url.Values{"rec": {"yes"}, "wrong": {"sqft"}, "home": {"maybe"}}); a.query() != "?rec=yes" {
		t.Errorf("details named under a yes, or a bad answer, were kept: %q", a.query())
	}

	x := &comps.Exemptions{FirstYear: 2022, LastYear: 2025, URL: "https://coe", Years: []comps.ExemptionYear{
		{Year: 2024, OnRecord: true}, {Year: 2025, OnRecord: true, Homeowner: true}}}
	r := &comps.Report{PIN: "1", Township: "Hyde Park", Verdict: comps.Strong, Subject: &comps.Home{BldgSF: 1080},
		Stats: &comps.Stats{NumComps: 30, PctAboveMedian: 0.2}, Exemptions: x}
	f := newFlow(i18n.En, r, time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC), a)
	c := f.checks()
	if c.ExemptLead != "Your 2024 tax bill shows no homeowner exemption." || !c.HomeYes || !c.RecordNo || c.RecordYes {
		t.Errorf("checks = %+v", c)
	}
	p := f.packet()
	var links []string
	for _, td := range append(p.Todos, p.Also...) {
		links = append(links, td.LinkURL)
	}
	// The photo has no link; the statement links its guide (#81).
	want := []string{"/il/cook/check/1/report.pdf?home=yes&rec=no&wrong=sqft&wrong=baths", "", "/il/cook/guides/written-statement",
		bor.CorrectionRoutes[0].URL, "https://coe"}
	if !slices.Equal(links, want) {
		t.Errorf("checklist links = %q, want %q", links, want)
	}
	// The routes are separate from the appeal's own checklist.
	if len(p.Todos) != 3 || len(p.Also) != 2 {
		t.Errorf("packet has %d appeal items and %d separate ones, want 3 and 2", len(p.Todos), len(p.Also))
	}
	// Before any answer, nothing is preselected: a skim can't confirm the record.
	if c := newFlow(i18n.En, r, time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC), answers{}).checks(); c.RecordYes || c.RecordNo || c.HomeYes || c.HomeNo {
		t.Errorf("an answer is preselected: %+v", c)
	}
	// Back on each screen keeps the answers.
	if got := f.file().Back; got != "/il/cook/check/1/packet?home=yes&rec=no&wrong=sqft&wrong=baths" {
		t.Errorf("file screen's Back = %q", got)
	}
}

// TestPacketNothingToTick: the packet screen has no tick boxes, which saved
// and gated nothing and read as a task the site was waiting on, and always
// offers the next screen. A home with an evidence report, above or below,
// gets the PDF as a download button (#57). Every kind of path, with every answer that adds an item.
// downloadButton is the packet's PDF link that flow.js marks "Downloaded".
var downloadButton = regexp.MustCompile(`<a [^>]*\sdata-download[\s>]`)

// TestPacketCantCheck: a home we can't check never reads as having passed a
// check (#108). The fixture condo's 2024 bill has no homeowner exemption, so
// "every bill shows it" would be false too, whatever the answer.
func TestPacketCantCheck(t *testing.T) {
	ts := newTestServer(t)
	// A condo, and a home with too few similar homes (whose 2022–2024 bills
	// show no exemption): neither says the checks found nothing.
	for _, pin := range []string{"13331120411001", "13332280060000"} {
		for _, q := range []string{"", "?home=no", "?rec=yes&home=no"} {
			_, _, body := get(t, ts.URL+"/il/cook/check/"+pin+"/packet"+q)
			for _, bad := range []string{"Nothing to fix", "Every tax bill we have"} {
				if strings.Contains(string(body), bad) {
					t.Errorf("%s packet%s says %q", pin, q, bad)
				}
			}
		}
	}
	// A home we can compare says it once every question is answered, not before.
	for q, want := range map[string]bool{"": false, "?rec=yes": true} {
		_, _, body := get(t, ts.URL+"/il/cook/check/13331110210000/packet"+q)
		if got := strings.Contains(string(body), "Nothing to fix"); got != want {
			t.Errorf("in-line packet%s: 'Nothing to fix' = %v, want %v", q, got, want)
		}
	}
}

func TestPacketNothingToTick(t *testing.T) {
	ts := newTestServer(t)
	for _, tc := range []struct{ pin, next string }{
		{"24294030030000", "/il/cook/check/24294030030000/file?"}, // above, a bill without the exemption
		{"13331020180000", `href="/"`},                            // below
		{"13331120411001", `href="/"`},                            // condo
	} {
		status, _, body := get(t, ts.URL+"/il/cook/check/"+tc.pin+"/packet?rec=no&wrong=sqft&home=yes")
		page := string(body)
		if status != 200 {
			t.Fatalf("%s: status %d", tc.pin, status)
		}
		if strings.Contains(page, `type="checkbox"`) {
			t.Errorf("%s: the packet has a tick box", tc.pin)
		}
		if !strings.Contains(page, tc.next) {
			t.Errorf("%s: the packet doesn't link onward to %s", tc.pin, tc.next)
		}
		if pdf := downloadButton.MatchString(page); pdf != (tc.pin != "13331120411001") {
			t.Errorf("%s: PDF download button = %v", tc.pin, pdf)
		}
	}
}

// TestFilingFacts: the guided check states the Board's re-review rule as
// checked (#86) and links its dates, links the brief's guide where the upload
// is, and tells a condo owner the Board doesn't say which front to photograph
// (#81). Templates escape apostrophes, so compare unescaped text.
func TestFilingFacts(t *testing.T) {
	ts := newTestServer(t)
	page := func(path string) string {
		_, _, body := get(t, ts.URL+path)
		return html.UnescapeString(string(body))
	}
	after := page("/il/cook/check/13331030130000/after")
	for _, want := range []string{bor.ReReview, bor.ReReviewDatesURL} {
		if !strings.Contains(after, want) {
			t.Errorf("after you file lacks %q", want)
		}
	}
	for pin, condo := range map[string]bool{"13331120411001": true, "13331030130000": false} {
		file := page("/il/cook/check/" + pin + "/file")
		if !strings.Contains(file, `href="/il/cook/guides/written-statement"`) {
			t.Errorf("%s: the file screen doesn't link the written-statement guide", pin)
		}
		if got := strings.Contains(file, bor.CondoPhoto); got != condo {
			t.Errorf("%s: condo photo note shown = %v, want %v", pin, got, condo)
		}
	}
}

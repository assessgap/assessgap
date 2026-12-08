package golden_test

// The legal scope line, in one place (docs/testing.md, "compliance wording").
// AssessGap compares assessed values. It never states a market value, calls
// anything an appraisal, labels a home with a verdict or tells anyone to
// appeal, and never shows a price for itself. These tests scan everything a
// homeowner sees for every golden case: the report JSON's text, the evidence
// report's text and the website's pages.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/cli"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/golden"
	"github.com/assessgap/assessgap/internal/packet"
	"github.com/assessgap/assessgap/internal/store"
	"github.com/assessgap/assessgap/internal/web"
	"github.com/assessgap/assessgap/internal/web/views"

	"github.com/a-h/templ"
)

// banned are phrases that must never appear. Each is matched case-insensitively
// unless it says otherwise.
var banned = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bmarket value`),
	regexp.MustCompile(`(?i)\bfair market\b`),
	regexp.MustCompile(`(?i)\b(would|will|could) sell for \$`),
	regexp.MustCompile(`(?i)\b(strong|weak|good|winning|solid) case\b`),
	regexp.MustCompile(`(?i)\b(you|homeowners?) should (appeal|file)\b`),
	regexp.MustCompile(`(?i)\bwe (recommend|advise)\b`),
	regexp.MustCompile(`(?i)\b(likely|sure|certain) to win\b`),
	// A price for AssessGap itself.
	regexp.MustCompile(`(?i)\bcoming soon\b`),
	regexp.MustCompile(`(?i)\bpaid us\b`),
	regexp.MustCompile(`(?i)\b(one-time|flat|our) fee\b`),
	regexp.MustCompile(`(?i)\$\d+(\.\d\d)? (report|packet|per report)\b`),
	// Exemptions (roadmap item 1): state what the bill records and what the
	// published procedure is, never that a refund is due or likely.
	regexp.MustCompile(`(?i)\b(you|homeowners?)(['’]re| are| were)? owed\b`),
	regexp.MustCompile(`(?i)\b(you|homeowners?|this home) (may |might |would |could |probably |likely )?qualif(y|ies)\b`),
	regexp.MustCompile(`(?i)\b(you|homeowners?|this home)(['’]re| are| is| may be| might be| would be)? (likely |probably )?eligible\b`),
	regexp.MustCompile(`(?i)\bchances? (of|to|that)\b`),
	regexp.MustCompile(`(?i)\b(entitled to|owed) a refund\b`),
	// The methodology page (2026-12-01): backtest results describe groups of
	// past appeals. Never a personal probability, a win rate or an accuracy
	// claim about a home.
	regexp.MustCompile(`(?i)\b(your|the) (odds|probability)\b`),
	regexp.MustCompile(`(?i)\b(win|success) rate\b`),
	regexp.MustCompile(`(?i)\b\d+(\.\d+)?% accurate\b`),
	regexp.MustCompile(`(?i)\b(you|your home|this home) (will|would) (get|receive|win) a reduction\b`),
	regexp.MustCompile(`(?i)\bpredicts? (whether|that|if) (you|your)\b`),
	// What the Assessor has on file (roadmap item 2): state the record and the
	// peers' records, and ask the owner to verify. Never say a record is wrong
	// (asserted, not "if the record is wrong"), that the Assessor erred, what a
	// correction would do to the assessment, or what the owner should do
	// beyond the published routes.
	regexp.MustCompile(`(?i)(^|[.;:!?]\s+|\b(so|and|but|because)\s+)(your|the|this|their) (assessor's )?records? (is|are|was|were|looks?|seems?|appears?) (to be )?(wrong|incorrect|inaccurate|in error|mistaken|an error|a mistake)\b`),
	regexp.MustCompile(`(?i)\b(is|are|was|were) (wrong|incorrect|inaccurate|mis-?recorded) (on|in) (your|the|this) (record|assessor's record)`),
	regexp.MustCompile(`(?i)\b(the )?assessor (made|has made) (an? )?(error|mistake)\b`),
	regexp.MustCompile(`(?i)\b(the )?assessor (has|got) (it|this|your \w+) wrong\b`),
	regexp.MustCompile(`(?i)\boverstat(e|es|ed|ing)\b`),
	regexp.MustCompile(`(?i)\bcorrect(ing|ion|ed)?\b[^.]{0,60}\b(will|would|should) (lower|reduce|cut)\b`),
	regexp.MustCompile(`(?i)\b(you|homeowners?) (should|must|need to) (correct|fix|change|update) (the|your|this) (record|characteristics?)\b`),
	// The report's next steps (2026-12-03): the steps are the published
	// procedure, framed "if you decide to appeal". Never a call on whether an
	// appeal would help, or a saving, which the usability study's agents asked for.
	regexp.MustCompile(`(?i)\b(un)?likely to (help|succeed|work|lower)\b`),
	regexp.MustCompile(`(?i)\b(an |your )?appeal (is|looks|seems) (un)?likely\b`),
	regexp.MustCompile(`(?i)\byou(['’]ll| will| would| could| can| may| might) save\b`),
	regexp.MustCompile(`(?i)\b(no|little|nothing) (point|reason) (in|to) (appeal|filing)`),
	// The guided check (2026-12-04): its personas asked for a verdict on a
	// home's value, a refund figure for a missed exemption, and "money you may
	// be owed". The check states the bills and the published route instead.
	regexp.MustCompile(`(?i)\b(you|homeowners?)(['’]re| are)? (may|might|could|probably|likely) (be )?owed\b`),
	regexp.MustCompile(`(?i)\b(fairly|correctly|properly|accurately) assessed\b`),
	regexp.MustCompile(`(?i)\b(your|the|this) (assessment|value) (is|looks|seems) (fair|right|correct|too high|too low)\b`),
	regexp.MustCompile(`(?i)\bget (about |roughly )?\$[\d,]+ back\b`),
	// Flow UX (2026-12-04): "Build my appeal" read as the site preparing or
	// filing it, and a wrong size as a sure win. The site never files, and a
	// changed record only changes the comparison.
	regexp.MustCompile(`(?i)\b(we|we['’]ll|AssessGap) (will )?(build|file|submit|prepare) (your|the) appeal\b`),
	regexp.MustCompile(`(?i)\b(build|file|submit) my appeal\b`),
	regexp.MustCompile(`(?i)\b(your|the) appeal is ready\b`),
	regexp.MustCompile(`(?i)\b(fixing|correcting) (the|your) (size|record)\b[^.]{0,40}\b(will|would) (put|make) you (above|over)\b`),
	// Emails (2026-12-06): the reminders state the Board's dates. No urgency
	// pitch, no saving, no nudge to appeal.
	regexp.MustCompile(`(?i)\b(don['’]t|do not) miss\b`),
	regexp.MustCompile(`(?i)\b(last|final) chance\b`),
	regexp.MustCompile(`(?i)\bact (now|today)\b`),
	regexp.MustCompile(`(?i)\bhurry\b`),
	regexp.MustCompile(`(?i)\b(lower|cut|reduce) your (tax(es)?|tax bill|bill)\b`),
	regexp.MustCompile(`(?i)\bsave (money|on your|hundreds|thousands)\b`),
	regexp.MustCompile(`(?i)\b(it['’]s|now is) (time|your turn) to (appeal|file)\b`),
	// The Assessor stage (2026-12-06): state the order of the offices and each
	// window, never which office to file at or in what order to try them.
	regexp.MustCompile(`(?i)\b(file|appeal)(ing)? (at|with|to) the (assessor|board of review|board)( first| instead)\b`),
	regexp.MustCompile(`(?i)\b(should|better to|best to|it's best to|we suggest you) (file|appeal|start|go) (at|with|to) the (assessor|board)\b`),
	regexp.MustCompile(`(?i)\b(start|begin) (with|at) the assessor\b`),
	regexp.MustCompile(`(?i)\b(skip|don['’]t bother with) the (assessor|board)\b`),
	// /data (2026-12-08): self-filed and attorney-filed rates side by side
	// describe the appeals filed. Never that one filer does better, or that a
	// group's rate is a home's.
	regexp.MustCompile(`(?i)\b(attorneys?|lawyers?|owners?|homeowners?|self-filers?) (do|does|did|get|gets|got|win|wins|won|fare|fares|fared) (better|worse|more|less)\b`),
	regexp.MustCompile(`(?i)\b(better|worse) off (with|without) an? (attorney|lawyer)\b`),
	regexp.MustCompile(`(?i)\b(your|this) home['’]s (reduction )?rate\b`),
	// The assessed-value difference (#139): a homeowner read "$6,385 less" as
	// money saved. It's assessed value, never a saving or a tax cut.
	regexp.MustCompile(`(?i)\$[\d,]+ (in )?(savings?|saved|off your (tax(es)?|bill))\b`),
	regexp.MustCompile(`(?i)\bsav(e|es|ing|ings) (of |about |up to )?\$[\d,]+`),
	// Lowercase "worth" (the capitalized Worth Township and city are fine).
	regexp.MustCompile(`\bworth\b`),
}

// allowedWorth are the uses of "worth" that say nothing about value.
var allowedWorth = []string{"worth double-checking", "worth a second look", "worth your time", "what my home is worth?"}

// negatable words may appear only right after a denial ("it is not an
// appraisal", "nothing here is an appraisal", "never guaranteed").
var negatable = regexp.MustCompile(`(?i)\b(apprais\w*|guarantee[ds]?)\b`)
var negation = regexp.MustCompile(`(?i)\b(not|never|isn't|nothing here is)\s+(an?\s+|be\s+)?$`)

// scan is every text check: banned phrases, rates without the caveat and
// dollar differences without the assessed-value label.
func scan(text string) []string {
	return slices.Concat(violations(text), uncaveated(text), unlabeled(text))
}

// violations lists banned phrases in text, with some context.
func violations(text string) []string {
	text = strings.Join(strings.Fields(text), " ")
	lower := strings.ToLower(text)
	clean := text
	for _, a := range allowedWorth {
		for i := strings.Index(strings.ToLower(clean), a); i >= 0; i = strings.Index(strings.ToLower(clean), a) {
			clean = clean[:i] + strings.Repeat("_", len(a)) + clean[i+len(a):]
		}
	}
	var out []string
	ctx := func(i, j int) string { return "…" + text[max(0, i-40):min(len(text), j+40)] + "…" }
	for _, re := range banned {
		for _, m := range re.FindAllStringIndex(clean, -1) {
			out = append(out, ctx(m[0], m[1]))
		}
	}
	for _, m := range negatable.FindAllStringIndex(lower, -1) {
		if !negation.MatchString(lower[max(0, m[0]-40):m[0]]) {
			out = append(out, ctx(m[0], m[1]))
		}
	}
	return out
}

// A quoted reduction rate ("61% got a reduction", "got a reduction about 92%
// of the time") must carry the caveat close by: it is what happened to past
// appeals, never a prediction for the homeowner reading it.
var (
	rateQuote = regexp.MustCompile(`(?i)\bgot a reduction\b`)
	caveat    = regexp.MustCompile(`(?i)\b(not|aren't|isn't) a prediction for any one home\b`)
)

// caveatReach is how far after a quoted rate, in characters of visible text,
// the caveat may be: far enough for the rows of a small table, short of the
// next section.
const caveatReach = 600

// uncaveated lists quoted reduction rates in text with no caveat after them.
func uncaveated(text string) []string {
	text = strings.Join(strings.Fields(text), " ")
	var out []string
	for _, m := range rateQuote.FindAllStringIndex(text, -1) {
		if !caveat.MatchString(text[m[0]:min(len(text), m[1]+caveatReach)]) {
			out = append(out, "rate without the caveat: …"+text[max(0, m[0]-60):min(len(text), m[1]+60)]+"…")
		}
	}
	return out
}

// A stated difference in dollars ("$6,385 less", "a difference of $6,385")
// must say it's assessed value before the number, close enough to be read
// first (#139). Said after it, a reader has already taken it as a saving.
var (
	dollarDiff = regexp.MustCompile(`(?i)\$[\d,]+ (less|lower|below|higher|above|more)\b|\bdifference of \$[\d,]+`)
	avLabel    = regexp.MustCompile(`(?i)\bassessed values?\b|\bAV\b`)
)

// labelReach is how far before a difference, in characters of visible text,
// the label may be: the sentence it's in and the one before.
const labelReach = 200

// unlabeled lists dollar differences in text with no assessed-value label
// before them.
func unlabeled(text string) []string {
	text = strings.Join(strings.Fields(text), " ")
	var out []string
	for _, m := range dollarDiff.FindAllStringIndex(text, -1) {
		if !avLabel.MatchString(text[max(0, m[0]-labelReach):m[0]]) {
			out = append(out, "difference without \"assessed value\" before it: …"+text[max(0, m[0]-80):min(len(text), m[1]+20)]+"…")
		}
	}
	return out
}

// headlined lists dollar figures set in bold or in a heading in a page's
// HTML: a bold figure is the one a busy reader remembers, without the words
// around it that say what kind of figure it is (#139).
var boldMoney = regexp.MustCompile(`(?is)<(strong|b|h[1-6])\b[^>]*>[^<]*\$[\d,]+[^<]*</`)

func headlined(page string) []string {
	var out []string
	for _, m := range boldMoney.FindAllString(page, -1) {
		out = append(out, "dollar figure in bold or a heading: "+m)
	}
	return out
}

func TestUnlabeled(t *testing.T) {
	tests := []struct {
		text string
		bad  bool
	}{
		{"These are assessed values, not your tax bill. Your home is assessed at $27,000. At their median rate, it would be $20,615, a difference of $6,385 in assessed value.", false},
		{"Applying the median gives an assessed value of $20,615. That is $6,385 less than the current assessed value of $27,000.", false},
		{"At the median rate $20,615 assessed value (median × this home's sq ft + its land AV $6,294; $6,385 below this home's)", false},
		{"Assessed at the median rate, plus your land ($6,294), your home would be at $20,615, or $6,385 less than now.", true},
		{"Your home could be $6,385 lower.", true},
		{"$6,385 less. That's assessed value, not your tax bill.", true},
		{"Similar homes: $13.26 per sq ft.", false},
	}
	for _, tt := range tests {
		if got := len(unlabeled(tt.text)) > 0; got != tt.bad {
			t.Errorf("unlabeled(%q) = %v, want bad=%v", tt.text, unlabeled(tt.text), tt.bad)
		}
	}
}

func TestHeadlined(t *testing.T) {
	tests := []struct {
		page string
		bad  bool
	}{
		{`would be $20,615, not $27,000: <strong class="font-semibold text-slate-900">$6,385 less</strong>.`, true},
		{`<h2 id="x">You could save $6,385</h2>`, true},
		{`<b>$6,385</b>`, true},
		{`<strong>Board of Review</strong> closes. A difference of $6,385 in assessed value.`, false},
		{`<p>a difference of $6,385.</p>`, false},
	}
	for _, tt := range tests {
		if got := len(headlined(tt.page)) > 0; got != tt.bad {
			t.Errorf("headlined(%q) = %v, want bad=%v", tt.page, headlined(tt.page), tt.bad)
		}
	}
}

func TestUncaveated(t *testing.T) {
	tests := []struct {
		text string
		bad  bool
	}{
		{"Homeowners like this got a reduction about 92% of the time. This is what happened to past appeals like this one; it is not a prediction for any one home.", false},
		{"61% got a reduction (170 appeals). These are outcomes for people who chose to appeal. They aren't a prediction for any one home.", false},
		{"Homeowners like this got a reduction about 92% of the time.", true},
		{"61% got a reduction. They aren't a prediction for your home.", true},
		{"It is not a prediction for any one home. 61% got a reduction.", true},
		{"Nothing quoted here.", false},
	}
	for _, tt := range tests {
		if got := len(uncaveated(tt.text)) > 0; got != tt.bad {
			t.Errorf("uncaveated(%q) = %v, want bad=%v", tt.text, uncaveated(tt.text), tt.bad)
		}
	}
}

// TestComplianceCLIText scans the terminal report ("check", no -json) for every case.
func TestComplianceCLIText(t *testing.T) {
	db := fixture.Path(t)
	for _, c := range golden.Cases {
		var out bytes.Buffer
		env := &cli.Env{Stdout: &out, Stderr: io.Discard, Getenv: func(string) string { return "" }}
		cli.Run(context.Background(), env, append([]string{"check", "-db", db}, c.Args...))
		for _, bad := range scan(out.String()) {
			t.Errorf("%s (%s): terminal report: %s", c.Name, c.Args[0], bad)
		}
	}
}

// TestComplianceEmails scans every email the sender writes, as its golden
// file has it (internal/mail renders them: the text and the HTML).
func TestComplianceEmails(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(golden.Dir, "mail", "*.txt"))
	if err != nil || len(files) < 3 {
		t.Fatalf("email goldens: %v %v", files, err)
	}
	tags := regexp.MustCompile(`<[^>]*>`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := html.UnescapeString(tags.ReplaceAllString(string(b), " "))
		for _, bad := range scan(text) {
			t.Errorf("%s: %s", filepath.Base(f), bad)
		}
	}
}

func TestViolations(t *testing.T) {
	tests := []struct {
		text string
		bad  bool
	}{
		{"It is not an appraisal and does not estimate what any property would sell for.", false},
		{"Worth double-checking: the record shows no full bathrooms.", false},
		{"Oak Lawn · Worth Township", false},
		{"Appeal outcomes are never guaranteed.", false},
		{"This appraisal shows your home is over-assessed.", true},
		{"Your home's market value is $300,000.", true},
		{"You have a strong case.", true},
		{"You should appeal before the deadline.", true},
		{"Your home is worth more than similar homes.", true},
		{"Results are guaranteed.", true},
		{"Download the report for $29 one-time fee", true},
		{"We don't estimate what your home would sell for, and nothing here is an appraisal.", false},
		{"is not an appraisal or an opinion of any kind", false},
		{"This is not only an appraisal but a plan.", true},
		{"No fee. This appraisal shows the gap.", true},
		{"Not sure? Results guaranteed.", true},
		{"You're owed $703.90 for 2022.", true},
		{"File at the Assessor first, then the Board.", true},
		{"You should appeal to the Assessor before December 17.", true},
		{"Start with the Assessor.", true},
		{"Each year the Assessor's window comes first, then the Board of Review's.", false},
		{"Bloom Township is open for appeals at the Cook County Assessor, a separate office from the Board of Review, until December 17, 2026.", false},
		{"You qualify for the homeowner exemption.", true},
		{"You may qualify for a refund.", true},
		{"You're eligible for a refund.", true},
		{"This home is likely eligible.", true},
		{"There's a good chance of a refund.", true},
		{"You are entitled to a refund.", true},
		{"No homeowner exemption is recorded for tax year 2023. If this was your main home on January 1, 2023, the Assessor's Certificate of Error process covers missed exemptions for that year.", false},
		{"Homeowners 65 or older by the end of the tax year can apply for the senior exemption.", false},
		{"Please verify your building square footage. If the record is wrong, correcting it may matter more than comparables.", false},
		{"Please verify central air. The Assessor records central air conditioning; 28 of the 30 similar homes have none on record.", false},
		{"Your record is wrong: you have 2 full baths.", true},
		{"The record shows 3 baths. The record appears to be incorrect.", true},
		{"Central air is wrong on your record.", true},
		{"The Assessor made a mistake with your basement.", true},
		{"Your square footage is overstated.", true},
		{"Correcting the basement finish would lower your assessment.", true},
		{"You should correct the record before you appeal.", true},
		{"Don't miss the deadline: Lake Township closes December 30.", true},
		{"Last chance to appeal.", true},
		{"Act now and lower your taxes.", true},
		{"Filing for Lake Township at the Cook County Board of Review closes on Wednesday, December 30, 2026.", false},
		{"Homeowners do better without a lawyer.", true},
		{"Attorneys get more reductions.", true},
		{"You're better off with an attorney.", true},
		{"Your home's rate is 59%.", true},
		{"Of the 205,305 Cook County Board of Review appeals that owners filed on their own for homes other than condos in tax years 2023–2025, 59% got a reduction; of the 516,000 filed by attorneys, 44% did.", false},
	}
	for _, tt := range tests {
		if got := len(violations(tt.text)) > 0; got != tt.bad {
			t.Errorf("violations(%q) = %v, want banned=%v", tt.text, violations(tt.text), tt.bad)
		}
	}
}

// TestComplianceReportJSON scans every string in "check -json" for every case.
func TestComplianceReportJSON(t *testing.T) {
	db := fixture.Path(t)
	for _, c := range golden.Cases {
		var out bytes.Buffer
		env := &cli.Env{Stdout: &out, Stderr: io.Discard, Getenv: func(string) string { return "" }}
		code := cli.Run(context.Background(), env, append([]string{"check", "-json", "-db", db}, c.Args...))
		if out.Len() == 0 {
			if code == 0 {
				t.Errorf("%s: exit 0 with no report to scan", c.Name)
			}
			continue
		}
		var v any
		if err := json.Unmarshal(out.Bytes(), &v); err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		for _, s := range stringsIn(v) {
			// Each string stands alone (the CLI and others quote reasons one at a time).
			for _, bad := range scan(s) {
				t.Errorf("%s (%s): report text: %s", c.Name, c.Args[0], bad)
			}
		}
	}
}

// TestCompliancePacket scans the evidence report text for every supported case.
func TestCompliancePacket(t *testing.T) {
	e := comps.New(fixture.Open(t))
	for _, c := range golden.Cases {
		r, err := e.Report(context.Background(), c.Args[0], 0)
		if err != nil {
			continue // unknown PINs: covered by the goldens
		}
		// With every answer from the guided check, so the sentences they add
		// are scanned too.
		txt, err := packet.TextFor(r, generated, packet.Owner{RecordWrong: true, Mismatched: []string{"sqft", "year", "beds", "baths"}, LivedHere: true})
		if errors.Is(err, packet.ErrUnsupported) {
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		for _, bad := range scan(txt) {
			t.Errorf("%s (%s): evidence report: %s", c.Name, c.Args[0], bad)
		}
	}
}

// TestComplianceWebsite scans the site's pages and the report page for every case.
func TestComplianceWebsite(t *testing.T) {
	app, err := store.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	site, err := web.New(fixture.Open(t), app, false, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	<-site.Ready() // township pages with their Assessor outcomes
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)

	// Every indexed page (the sitemap: the static pages, /townships and each
	// township's page), plus the report page for every case.
	// A redirect (followed to the page), both 404 pages and the search page.
	paths := []string{"/townships/lakeview", "/townships/springfield", "/no-such-page", "/search?q=2329+n+lock"}
	notFound := map[string]bool{"/townships/springfield": true, "/no-such-page": true}
	resp, err := http.Get(ts.URL + "/sitemap.xml")
	if err != nil {
		t.Fatal(err)
	}
	sitemap, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`<loc>([^<]*)</loc>`).FindAllStringSubmatch(string(sitemap), -1) {
		paths = append(paths, strings.TrimPrefix(m[1], ts.URL))
	}
	if len(paths) < 2 {
		t.Fatalf("no pages in the sitemap:\n%s", sitemap)
	}
	for _, c := range golden.Cases {
		// The guided check's screens, with the answers that add the most text,
		// and the full report.
		base := "/check/" + c.Args[0]
		const no = "?rec=no&wrong=sqft&wrong=year&home=yes"
		paths = append(paths, base, base+"/checks"+no, base+"/packet", base+"/packet"+no,
			base+"/file"+no, base+"/after"+no, base+"/details")
	}
	tags := regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]*>`)
	// Attribute text a person can see or hear: meta descriptions, tooltips, alt text, labels.
	attrs := regexp.MustCompile(`\b(?:content|title|alt|aria-label|placeholder)="([^"]*)"`)
	for _, p := range paths {
		resp, err := http.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		// Every case's page exists (unknown PINs get the 404 page, which is scanned too).
		wantStatus := 200
		if strings.HasPrefix(p, "/check/99999") || notFound[p] {
			wantStatus = 404
		}
		if resp.StatusCode != wantStatus {
			t.Errorf("%s: status %d", p, resp.StatusCode)
		}
		for _, bad := range headlined(string(body)) {
			t.Errorf("%s: page: %s", p, bad)
		}
		text := tags.ReplaceAllString(string(body), " ")
		for _, m := range attrs.FindAllStringSubmatch(string(body), -1) {
			if strings.HasPrefix(m[1], "https://") || strings.HasPrefix(m[1], "http://") {
				continue // og:url and og:image are URLs, not prose ("/townships/worth")
			}
			text += " " + m[1]
		}
		text = html.UnescapeString(text)
		for _, bad := range scan(text) {
			t.Errorf("%s: page: %s", p, bad)
		}
	}
}

// TestComplianceTownshipStates scans the township pages' copy for every window
// state. TestComplianceWebsite sees only the states the schedule has on the
// day it runs, so this renders each one, plus the signup result page a
// browser without JavaScript gets.
func TestComplianceTownshipStates(t *testing.T) {
	ctx := views.WithShare(context.Background(), views.Share{Origin: "https://assessgap.com", URL: "https://assessgap.com/townships/x"})
	appeals := &views.TownshipAppeals{Appeals: "1,000", Reduced: "60%", AvgCut: "8%", Years: "2023–2025"}
	var pages []templ.Component
	for _, st := range []string{"open", "upcoming", "closed", "unscheduled"} {
		w := views.TownshipWindow{State: st, Label: st, DaysLeft: "3 days left"}
		if st != "unscheduled" {
			w.Group, w.Open, w.Close, w.EvidenceDue = "1", "August 3, 2026", "September 1, 2026", "September 11, 2026"
		}
		d := views.TownshipData{Name: "Worth", Slug: "worth", Window: w, ScheduleAsOf: "November 24, 2026", Homes: "41,487", ProSe: appeals, Attorney: appeals}
		pages = append(pages, views.Township(views.Site{}, d))
		d.ProSe, d.Attorney = nil, nil
		pages = append(pages, views.Township(views.Site{}, d))
	}
	// The Assessor stage in each state, with a stated and a derived next year.
	for _, st := range []string{"open", "upcoming", "closed", "not-posted"} {
		a := views.TownshipAssessor{State: st, Triad: "the City of Chicago", Reassessed: "2024 and 2027", Next: "2027", AsOf: "December 6, 2026"}
		if st != "not-posted" {
			a.Year, a.Open, a.LastFile, a.DaysLeft = "2026", "November 3, 2026", "December 17, 2026", "3 days left"
		}
		if st == "closed" {
			a.Triad, a.Reassessed, a.Next, a.NextDerived = "the north suburbs", "2022 and 2025", "2028", true
		}
		pages = append(pages, views.Township(views.Site{}, views.TownshipData{Name: "Worth", Slug: "worth", Assessor: a}))
	}
	links := []views.TownshipLink{{Name: "Worth", Slug: "worth", Dates: "Closes September 1, 2026 (3 days left)"}}
	pages = append(pages,
		views.Townships(views.Site{}, views.TownshipIndex{Groups: []views.TownshipGroup{
			{State: "open", Heading: "Open now", Townships: links}, {State: "upcoming", Heading: "Opening soon", Townships: links},
			{State: "unscheduled", Heading: "Dates not posted yet", Townships: links}, {State: "closed", Heading: "Closed", Townships: links},
		}}),
		views.NotifyPage(views.Site{}, views.NotifyThanks()),
		views.NotifyPage(views.Site{}, views.NotifyFormFor("", "worth", []string{"township-opens"}, nil, "That email address doesn't look right.")),
		views.NotifyPage(views.Site{}, views.NotifyFormFor("", "", []string{"condo-support"}, nil, "")),
		views.NotifyPage(views.Site{}, views.NotifyFormFor("1", "", []string{"township-opens", "unsupported"}, []string{"unsupported"}, "Choose at least one of the emails.")),
		views.NoReport(views.Site{}, "PIN 13-33-112-041-1001", "We can't check condos yet.", "/check/13331120411001"),
		views.ConfirmAsk(views.Site{}, []string{"Worth Township: an email when the Board of Review opens it for appeals, and one 7 days before it closes."}, "/confirm?t=x"),
		views.Confirmed(views.Site{}, []string{"Worth Township opens for appeals on December 1, 2026. We'll email you that day and 7 days before it closes."}),
		views.UnsubscribeAsk(views.Site{}, "/unsubscribe?t=x"),
		views.Unsubscribed(views.Site{}),
		views.MailLinkInvalid(views.Site{}),
	)
	tags := regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]*>`)
	for i, p := range pages {
		var b strings.Builder
		if err := p.Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		text := html.UnescapeString(tags.ReplaceAllString(b.String(), " "))
		for _, bad := range scan(text) {
			t.Errorf("township page %d: %s", i, bad)
		}
	}
}

func stringsIn(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, e := range x {
			out = append(out, stringsIn(e)...)
		}
		return out
	case map[string]any:
		var out []string
		for _, e := range x {
			out = append(out, stringsIn(e)...)
		}
		return out
	}
	return nil
}

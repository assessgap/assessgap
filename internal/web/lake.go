package web

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/assessgap/assessgap/core/comps"
	"github.com/assessgap/assessgap/core/county"
	"github.com/assessgap/assessgap/core/format"
	"github.com/assessgap/assessgap/core/illinois"
	"github.com/assessgap/assessgap/core/packet"
	"github.com/assessgap/assessgap/core/search"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// Lake County, Illinois's pages (docs/design/multi-county.md): built hidden.
// They exist only when the server is given Lake's database (EnableLake, the
// one switch); without it every /lake path is the site's 404 and nothing
// links to them. With it they are still noindex and out of the sitemap,
// nav and search until the maintainer launches Lake.

// lakeSite is Lake's half of the server.
type lakeSite struct {
	db  *sql.DB
	eng *comps.Engine
}

// EnableLake turns Lake's pages on, reading db (lake.db, read-only). Call it
// before Handler. It refuses a database without Lake's serving tables or its
// roll year; the caller keeps Lake off then (LakeUnavailable).
func (s *Server) EnableLake(db *sql.DB) error {
	missing, err := MissingLakeTables(context.Background(), db)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf("the Lake database lacks %s", strings.Join(missing, ", "))
	}
	var roll int
	if err := db.QueryRow(`SELECT roll_year FROM lake_meta LIMIT 1`).Scan(&roll); err != nil {
		return fmt.Errorf("the Lake database has no roll year: %w", err)
	}
	s.lake = &lakeSite{db: db, eng: comps.NewFor(db, comps.Lake)}
	s.builds[county.Lake.Key()] = readBuild(db, s.Log)
	s.site.Lake = views.LakeSources{DatesURL: county.LakeDatesURL, RulesURL: county.LakeRulesURL, RulesYear: county.LakeRulesYear}
	return nil
}

// LakeUnavailable records that Lake was asked for (-lake, ASSESSGAP_LAKE_DB)
// and can't be served: Lake stays off, and /healthz answers 503 with the
// reason, while Cook serves as usual.
func (s *Server) LakeUnavailable(reason string) { s.unhealthy("lake: " + reason) }

// lakeRoutes are Lake County's pages: its landing page and search, its
// townships, and its check, steps and PDF (servedCounty).
func (s *Server) lakeRoutes(mux *http.ServeMux, heavy *busy) {
	c := county.Lake.Path
	mux.HandleFunc("GET "+c(""), s.handleLakeHome)
	mux.HandleFunc("GET "+c("/search"), heavy.limit(s.handleLakeSearch))
	mux.HandleFunc("GET "+c("/townships"), s.handleLakeTownships)
	mux.HandleFunc("GET "+c("/townships/{slug}"), s.handleLakeTownship)
	mux.HandleFunc("GET "+c("/check/{pin}"), heavy.limit(s.handleLakeStand))
	mux.HandleFunc("GET "+c("/check/{pin}/file"), heavy.limit(s.handleLakeFile))
	mux.HandleFunc("GET "+c("/check/{pin}/report.pdf"), heavy.limit(s.handleLakePDF))
}

func (s *Server) handleLakeHome(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, views.LakeHome(s.site, lakeTownshipLinks(), lakeDatesLine(i18n.From(r.Context()))))
}

// lakeDatesLine says where the coming session's dates are: on each
// township's page once the county has posted any, and until then that none
// are, with the township pages' email signup (#201).
func lakeDatesLine(l i18n.Lang) string {
	y := i18n.A("year", county.LakeSession)
	for _, t := range county.LakeTownships {
		if _, ok := county.LakePosted(t, county.LakeSession); ok {
			return i18n.T(l, "lake.home.dates_some", y)
		}
	}
	return i18n.T(l, "lake.home.dates_none", y)
}

func lakeTownshipLinks() []views.TownshipLink {
	out := make([]views.TownshipLink, len(county.LakeTownships))
	for i, t := range county.LakeTownships {
		out[i] = views.TownshipLink{Name: t, Slug: county.Slug(t)}
	}
	return out
}

// handleLakeSearch finds a Lake home by its 10-digit PIN or address. One
// match goes straight to its check.
func (s *Server) handleLakeSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 200 {
		q = q[:200]
	}
	ms, err := s.lakeFind(r.Context(), q)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(ms) == 1 {
		http.Redirect(w, r, county.Lake.Path("/check/")+ms[0].PIN, http.StatusSeeOther)
		return
	}
	out, err := s.lakeMatches(r.Context(), ms)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, views.LakeSearch(s.site, q, out, cookCheckURL(q)))
}

// cookCheckURL is the Cook check for q when q is a 14-digit (Cook) PIN, or
// "": a Cook PIN typed in Lake's search or put in a Lake check's URL is
// Cook's, never a Lake home (design: the shared search box).
func cookCheckURL(q string) string {
	if p, ok := search.ParsePIN(q); ok && len(strings.Map(digitsOnly, q)) == 14 {
		return county.Cook.Path("/check/") + p
	}
	return ""
}

// lakeFind finds Lake homes by a 10-digit PIN or by address. A 14-digit
// (Cook) PIN finds none.
func (s *Server) lakeFind(ctx context.Context, q string) ([]search.Match, error) {
	if pin, ok := county.Lake.PIN.Parse(q); ok {
		var addr, city, class sql.NullString
		err := s.lake.db.QueryRowContext(ctx, `SELECT address, city, class FROM parcel WHERE pin = ?`, pin).Scan(&addr, &city, &class)
		switch {
		case err == nil:
			return []search.Match{{PIN: pin, Address: addr.String, City: city.String, Class: class.String}}, nil
		case errors.Is(err, sql.ErrNoRows):
			return nil, nil
		}
		return nil, err
	}
	if _, ok := search.ParsePIN(q); ok || q == "" {
		return nil, nil
	}
	return search.Find(ctx, s.lake.db, q)
}

// lakeMatches are Lake search results as the list shows them: the street
// and unit from the situs address, and the home's size and year built from
// res_char. Lake's classes aren't Cook's, so no type is named.
func (s *Server) lakeMatches(ctx context.Context, ms []search.Match) ([]views.Match, error) {
	l := i18n.From(ctx)
	out := make([]views.Match, 0, len(ms))
	for _, m := range ms {
		var f matchFact
		err := s.lake.db.QueryRowContext(ctx, `SELECT COALESCE(bldg_sf, 0), COALESCE(yrblt, 0) FROM res_char WHERE pin = ?`, m.PIN).
			Scan(&f.bldgSF, &f.yrblt)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		street, unit := homeStreet(l, m.Address, lakeUnits(m.Class), "")
		v := views.Match{URL: county.Lake.Path("/check/") + m.PIN, PIN: m.PIN, PINFmt: county.Lake.PIN.Format(m.PIN),
			Address: street, City: format.TitleCase(m.City), Facts: matchFactsText(l, "", f), Unit: unit}
		out = append(out, v)
	}
	return out, nil
}

func digitsOnly(r rune) rune {
	if r >= '0' && r <= '9' {
		return r
	}
	return -1
}

// loadLakeReport validates the {pin} path value (dashes allowed) and builds
// its Lake report; on failure it has written the response.
func (s *Server) loadLakeReport(w http.ResponseWriter, r *http.Request) *comps.Report {
	// Digits and dashes only, as Cook's paths: the request log masks the
	// segment, and one PIN has one URL (canonical redirects a dashed PIN
	// before it gets here).
	pin := strings.ReplaceAll(r.PathValue("pin"), "-", "")
	if !county.Lake.PIN.Valid(pin) {
		// A Cook PIN gets Lake's 404 with the way to its Cook check, as
		// Lake's search offers (#203).
		if cook := cookCheckURL(r.PathValue("pin")); cook != "" {
			s.renderNotFound(w, r, views.LakeNotFound(s.site, cook), cook)
			return nil
		}
		s.notFound(w, r)
		return nil
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	rep, err := s.lake.eng.Report(ctx, pin, 0)
	if errors.Is(err, comps.ErrNotFound) {
		s.notFound(w, r)
		return nil
	}
	if err != nil {
		s.fail(w, r, err)
		return nil
	}
	return rep
}

func lakeName(l i18n.Lang, r *comps.Report) string {
	if n := homeAddress(l, r.Address, lakeUnits(r.Class), ""); n != "" {
		return n
	}
	return i18n.T(l, "lake.pin", i18n.A("pin", county.Lake.PIN.Format(r.PIN)))
}

// lakeHead is a Lake check screen's step bar. The check's screens: where the
// home stands, then how to appeal.
func lakeHead(l i18n.Lang, r *comps.Report, step int, back string) views.FlowHead {
	steps := []string{i18n.T(l, "lake.check.stand"), i18n.T(l, "lake.check.file")}
	return views.FlowHead{PIN: r.PIN, Name: lakeName(l, r), Step: step, Total: 2, Back: back,
		Label: steps[step-1], Steps: steps}
}

func (s *Server) handleLakeStand(w http.ResponseWriter, r *http.Request) {
	rep := s.loadLakeReport(w, r)
	if rep == nil {
		return
	}
	s.render(w, r, views.LakeStandPage(s.site, lakeStandView(i18n.From(r.Context()), rep, time.Now())))
}

func lakeStandView(l i18n.Lang, rep *comps.Report, now time.Time) views.LakeStand {
	v := views.LakeStand{FlowHead: lakeHead(l, rep, 1, county.Lake.Path("")), Next: county.Lake.Path("/check/") + rep.PIN + "/file",
		NextText: i18n.T(l, "lake.check.next"), Window: lakeWindow(l, rep.Township, now)}
	// Only a home above similar homes is led on to the steps; any other is
	// told how appeals work, if it wants to look (as Cook's check does).
	if rep.Verdict == comps.Weak || rep.Stats == nil || rep.Stats.TooFewToCompare() {
		v.NextText = i18n.T(l, "lake.check.see_how")
	}
	v.BackText = i18n.T(l, "lake.check.another")
	// The link names its page: under the dates box, a bare township name
	// didn't say what it led to (#201).
	v.Township, v.TownshipURL = i18n.T(l, "lake.check.township_page", i18n.A("township", rep.Township)), county.Lake.Path("/townships/")+county.Slug(rep.Township)
	switch {
	case rep.Unsupported != "":
		// The first sentence is the heading ("We can't compare this home.");
		// the reason after it, which can run to three sentences, is the
		// paragraph under it.
		v.Pre = phraseText(l, rep.UnsupportedPhrase)
		if i := strings.Index(v.Pre, ". "); i > 0 {
			v.Pre, v.Detail = v.Pre[:i+1], v.Pre[i+2:]
		}
		v.NextText = i18n.T(l, "lake.check.see_how")
		return v
	case rep.Stats.TooFewToCompare():
		v.Pre = tooFewSentence(l)
		if len(rep.Reasons) > 0 {
			v.Detail = reasonText(l, rep, 0)
		}
	default:
		st := rep.Stats
		v.Pre, v.Gap, v.Post = headlineParts(l, st)
		v.Fact = badge(l, rep) + "."
		gap := !comps.InLine(st.PctAboveMedian) && st.PctAboveMedian > 0
		v.HasChart = true
		v.Chart = newChart(l, *rep.Subject, rep.Comps, nil, st.MedianBldgAVPerSF, st.PctAboveMedian, gap, narrowChart)
		for i := range v.Chart.Dots {
			v.Chart.Dots[i].Title = lakePINText.ReplaceAllString(v.Chart.Dots[i].Title, "$1-$2-$3-$4")
		}
		s := rep.Subject
		v.Record = i18n.T(l, "lake.check.record", i18n.A("av", i18n.Money(l, s.AV)), i18n.A("building", i18n.Money(l, s.BldgAV)),
			i18n.A("land", i18n.Money(l, s.LandAV)), i18n.A("sqft", i18n.Num(l, s.BldgSF)))
	}
	v.Year = lakeYearLine(l, rep)
	v.Sale = lakeSaleText(l, rep)
	return v
}

// lakePINText is a 10-digit PIN in the shared chart's labels, which write
// PINs Cook's way; matched by its digits alone, since the word "PIN" around
// it is the catalog's (flow.chart.dot_*) and may be translated.
var lakePINText = regexp.MustCompile(`\b(\d{2})(\d{2})(\d{3})(\d{3})\b`)

// lakeYearLine says which values the page compares, and which year's appeal
// comes next: the values are a year the appeals for have been filed, and the
// next appeal is of the next year's assessments (both persona reads asked).
func lakeYearLine(l i18n.Lang, rep *comps.Report) string {
	which := i18n.T(l, "lake.check.year_published", i18n.A("year", rep.Year))
	if rep.AVStage == comps.Lake.Stage.UseName { // the Board's final values
		which = i18n.T(l, "lake.check.year_board", i18n.A("year", rep.Year))
	}
	if rep.Year < county.LakeSession {
		which += " " + i18n.T(l, "lake.check.year_next", i18n.A("year", rep.Year), i18n.A("next", county.LakeSession))
	}
	return which
}

// lakeSaleText states the home's recent qualified sale as a fact, with the
// Board's rule on sales (2026 Rules, p. 6): a sale "within twelve (12)
// months of the January 1" assessment date. Nothing is computed from it, and
// the level of assessment isn't put beside it (docs/design/multi-county.md).
// The rule's year is the appeal the page points to (#199): the roll year's,
// or the coming session's when the values are older (lakeYearLine). Then a
// sale in the session's window is stated with the rule for that year; a sale
// in the roll year's window only is still stated, as a fact on the record,
// with the plain fact that it falls outside the session's window (a sale
// before that window is always more than 12 months before its January 1).
// The page says it in its language, the evidence report in English.
func lakeSaleText(l i18n.Lang, rep *comps.Report) string {
	s, year, key := rep.RecentSale, rep.Year, "lake.check.sale"
	if rep.Year < county.LakeSession {
		year = county.LakeSession
		if next := comps.RecentSaleIn(rep.Sales, year); next != nil {
			s = next
		} else {
			key = "lake.check.sale_outside"
		}
	}
	if s == nil {
		return ""
	}
	date := s.Date
	if t, err := time.Parse(time.DateOnly, s.Date); err == nil {
		date = i18n.LongDate(l, t)
	}
	return i18n.T(l, key, i18n.A("price", i18n.Money(l, s.Price)), i18n.A("date", date), i18n.A("year", year))
}

// lakeWindow is the township's filing window, from posted dates only.
func lakeWindow(l i18n.Lang, township string, now time.Time) views.FlowStatus {
	w, ok := county.LakePosted(township, county.LakeSession)
	t := i18n.A("township", township)
	if !ok {
		return views.FlowStatus{State: "unscheduled", Text: i18n.T(l, "lake.window.unposted", t, i18n.A("year", county.LakeSession)),
			LinkText: i18n.T(l, "lake.window.notify"), LinkURL: county.Lake.Path("/townships/") + county.Slug(township) + "#notify"}
	}
	today := now.In(w.Deadline.Location()).Format(time.DateOnly)
	deadline := i18n.A("deadline", i18n.LongDate(l, w.Deadline))
	switch {
	case today < w.Published.Format(time.DateOnly):
		return views.FlowStatus{State: "upcoming", Text: i18n.T(l, "lake.window.upcoming", t,
			i18n.A("published", i18n.LongDate(l, w.Published)), deadline)}
	case today <= w.Deadline.Format(time.DateOnly):
		return views.FlowStatus{State: "open", Text: i18n.T(l, "lake.window.open", t, deadline)}
	}
	return views.FlowStatus{State: "closed", Text: i18n.T(l, "lake.window.closed", t, i18n.A("year", county.LakeSession), deadline)}
}

func (s *Server) handleLakeFile(w http.ResponseWriter, r *http.Request) {
	rep := s.loadLakeReport(w, r)
	if rep == nil {
		return
	}
	s.render(w, r, views.LakeFilePage(s.site, lakeFileView(i18n.From(r.Context()), rep, time.Now())))
}

func lakeFileView(l i18n.Lang, rep *comps.Report, now time.Time) views.LakeFile {
	v := views.LakeFile{FlowHead: lakeHead(l, rep, 2, county.Lake.Path("/check/")+rep.PIN), Window: lakeWindow(l, rep.Township, now)}
	v.Steps = lakeSteps(l, rep)
	// The same homes, in the same order, as the evidence report's page 2:
	// the most similar, whether lower or higher (both persona reads found a
	// lower-only list read as a different, stronger case than the PDF).
	if packet.Available(rep) {
		for _, c := range packet.Closest(rep) {
			vs := "lake.file.home_higher"
			switch {
			case c.BldgAVPerSF < rep.Subject.BldgAVPerSF:
				vs = "lake.file.home_lower"
			case c.BldgAVPerSF == rep.Subject.BldgAVPerSF:
				vs = "lake.file.home_same"
			}
			v.Homes = append(v.Homes, views.LakeMatch{PIN: county.Lake.PIN.Format(c.PIN), Address: homeAddress(l, c.Address, lakeUnits(c.Class), ""),
				City: i18n.T(l, vs, i18n.A("rate", i18n.PerSF(l, c.BldgAVPerSF)))})
		}
	}
	if rep.Subject != nil && rep.Stats != nil && !rep.Stats.TooFewToCompare() && !comps.AboveMedian(rep.Stats.PctAboveMedian) {
		v.Intro = i18n.T(l, "lake.file.intro")
	}
	if packet.Available(rep) {
		v.Report = views.Todo{Title: i18n.T(l, "lake.file.report"),
			Text:     i18n.T(l, "lake.file.report_text", i18n.A("closest", closest(l, len(packet.Closest(rep)))), i18n.A("lower", closestLower(l, rep))),
			LinkText: i18n.T(l, "lake.file.download"), LinkURL: county.Lake.Path("/check/") + rep.PIN + "/report.pdf", Download: true}
	}
	return v
}

// lakeSteps are Lake's published procedure, in order, from the Board of
// Review's 2026 Rules (page numbers in each comment).
func lakeSteps(l i18n.Lang, rep *comps.Report) []views.Todo {
	t := i18n.A("township", i18n.T(l, "lake.check.township", i18n.A("township", rep.Township)))
	grid := views.Todo{Title: i18n.T(l, "lake.steps.grid"),
		// Rules p. 3 (II.B), pp. 7, 9 (IV.C.4, IV.D.3): the Lake County
		// Comparable Property Grid in Smartfile, at least 3 comparables, the
		// grid allows 5, filled from the county's validated database.
		Text: i18n.T(l, "lake.steps.grid_text")}
	if county.NonReporting(rep.Township) {
		grid.Text = lakeGridNonReporting(l, rep)
	}
	if packet.Available(rep) {
		grid.Notes = append(grid.Notes, i18n.T(l, "lake.steps.grid_ours"))
	}
	return []views.Todo{
		{Title: i18n.T(l, "lake.steps.talk"),
			// Rules p. 1.
			Text: i18n.T(l, "lake.steps.talk_text")},
		{Title: i18n.T(l, "lake.steps.file"),
			// Rules pp. 3-4 (II.B: a property with several PINs is one case); 35 ILCS 200/16-55.
			Text:     i18n.T(l, "lake.steps.file_text", t),
			LinkText: i18n.T(l, "lake.steps.smartfile"), LinkURL: county.LakeSmartfileURL, External: true},
		grid,
		{Title: i18n.T(l, "lake.steps.after"),
			// Rules pp. 1, 4-5; 35 ILCS 200/16-160.
			Text:     i18n.T(l, "lake.steps.after_text", i18n.A("days", illinois.PTABDays)),
			LinkText: i18n.T(l, "lake.steps.rules"), LinkURL: county.LakeRulesURL, External: true},
	}
}

// lakeGridNonReporting is the comparable-grid step in the six townships the
// Rules set apart (p. 3, the Important Note in II): their appeals "rely on
// preparing a comparable property grid found at the respective township
// assessor website", for which the Rules give no address. It says that once,
// in place of the county grid's text, on the page and in the evidence report
// (#186). Help with e-filing: the Chief County Assessment Office and the
// local Assessor's Office (II.B, p. 3).
func lakeGridNonReporting(l i18n.Lang, rep *comps.Report) string {
	return i18n.T(l, "lake.steps.grid_text_nonreporting",
		i18n.A("township", i18n.T(l, "lake.check.township", i18n.A("township", rep.Township))))
}

func (s *Server) handleLakePDF(w http.ResponseWriter, r *http.Request) {
	rep := s.loadLakeReport(w, r)
	if rep == nil {
		return
	}
	var buf bytes.Buffer
	err := packet.RenderCounty(&buf, rep, time.Now(), LakePacket(rep))
	if errors.Is(err, packet.ErrUnsupported) {
		w.WriteHeader(http.StatusNotFound)
		l := i18n.From(r.Context())
		steps := county.Lake.Path("/check/") + rep.PIN + "/file"
		s.renderSwitch(w, r, views.LakeNoReport(s.site, lakeName(l, rep), noReportWhy(l, rep), steps), steps) // the PDF's URL has no language
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/pdf")
	h.Set("Content-Disposition", `attachment; filename="assessgap-lake-`+rep.PIN+`.pdf"`)
	h.Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Write(buf.Bytes())
}

func (s *Server) handleLakeTownships(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, views.LakeTownships(s.site, lakeTownshipLinks(), lakeDatesLine(i18n.From(r.Context()))))
}

func (s *Server) handleLakeTownship(w http.ResponseWriter, r *http.Request) {
	t, ok := county.LakeTownship(r.PathValue("slug"))
	if !ok {
		s.notFound(w, r)
		return
	}
	l := i18n.From(r.Context())
	s.render(w, r, views.LakeTownshipPage(s.site, views.LakeTownship{
		Name: t, Slug: county.Slug(t), Window: lakeWindow(l, t, time.Now()), Session: county.LakeSession,
		// The level is stated here, where the page explains how Lake assesses,
		// and never beside a sale (docs/design/multi-county.md).
		Level: i18n.T(l, "lake.township.level"), LevelURL: county.LakeAppealURL,
		NonReporting: county.NonReporting(t), NotCompared: t == comps.LakeStaleTownship,
		DatesURL: county.LakeDatesURL, RulesURL: county.LakeRulesURL,
	}))
}

// lakeHidden: Lake's pages are noindex until launch, whatever the mode.
func lakeHidden(path string) bool {
	return path == county.Lake.Path("") || strings.HasPrefix(path, county.Lake.Path("/"))
}

// lakePage2 ends the evidence report's grid step: page 2's closest homes are
// the most similar, whatever their side; all of them can be lower, or all
// higher (#200).
const lakePage2 = "Page 2 lists your home's most similar homes, whether assessed lower or higher."

// LakePacket is the Lake evidence report's own words: its sources, the
// published steps (fact-checked against the 2026 Rules, pages in comments)
// and the recent sale as a fact.
func LakePacket(rep *comps.Report) packet.County {
	t := rep.Township + " Township"
	steps := []string{
		// Rules p. 1.
		"Before you file, the Board's rules advise talking with your Township Assessor's Office. The filing deadline doesn't move for it.",
		// Rules pp. 3-4; 35 ILCS 200/16-55.
		"File online on the Board of Review's Smartfile portal (" + county.LakeSmartfileURL + "), one case per property (a property with several PINs is one case), by " + t +
			"'s deadline: 30 days after its assessments are published. The county posts each township's dates (" + county.LakeDatesURL + ").",
		// Rules p. 4.
		"The Board requires your evidence when you file. More evidence is due 5 business days before a hearing, and rebuttal 48 hours before.",
		// Rules p. 3 (II.B), pp. 7, 9 (IV.C.4, IV.D.3).
		"Build the Lake County Comparable Property Grid in Smartfile with at least 3 comparable homes (the grid takes 5). Type each home's PIN and the grid fills in its details from the county's records. " + lakePage2,
	}
	if county.NonReporting(rep.Township) {
		// The page's words, in English (the report is English only).
		steps[len(steps)-1] = lakeGridNonReporting(i18n.En, rep) + " " + lakePage2
	}
	steps = append(steps,
		// Rules p. 4.
		"Case documents are published on the county's Public Access website, so remove personal details (email addresses, phone numbers) before you upload.",
		// Rules pp. 4-5.
		"Choose a decision on the evidence alone, or a hearing by phone, video or in person. Hearings can't be rescheduled.",
		// Rules p. 5; 35 ILCS 200/16-160.
		fmt.Sprintf("The Board decides at the hearing and sends its written decision after the township's hearings end. "+
			"You can appeal to the state Property Tax Appeal Board within %d days of that written decision.", illinois.PTABDays),
	)
	stage := "Township assessor's roll as published, before any Board of Review change"
	if rep.AVStage == comps.Lake.Stage.UseName {
		stage = "Final, after the Board of Review"
	}
	return packet.County{
		Name: "Lake County", Scheme: comps.Lake, PIN: county.Lake.PIN.Format, Stage: stage, Nbhd: "assessment neighborhood",
		Source: "public Lake County data: the county GIS layer's assessed values and building records, and the county's Data Extract. " +
			"Figures are assessed values (AV) as the county publishes them",
		Sale: lakeSaleText(i18n.En, rep),
		GridIntro: fmt.Sprintf("%d assessed values from Lake County's public data; building characteristics are the county's records. "+
			"Homes are compared on building AV per square foot of above-ground living area. Every home is in the property's "+
			"assessment neighborhood (Nbhd). The first rows are the homes most similar to the property, whether assessed lower or higher. "+
			"\"vs property\" says whether a home's building is assessed lower, higher or the same per square foot as the property's. "+
			"Class is the county's house type code. Away = straight-line distance from the property.", rep.Year),
		StepsTitle: "Filing steps: Lake County Board of Review",
		StepsIntro: "How a homeowner files their own appeal, from the Lake County Board of Review's 2026 Rules (" + county.LakeRulesURL +
			"). Rules and dates change; the Board is the final word. This is general information, not legal advice. You file, sign and present your own appeal.",
		Steps: steps,
	}
}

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

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/illinois"
	"github.com/assessgap/assessgap/internal/packet"
	"github.com/assessgap/assessgap/internal/search"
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
	s.site.Lake = views.LakeSources{DatesURL: county.LakeDatesURL, RulesURL: county.LakeRulesURL, RulesYear: county.LakeRulesYear}
	return nil
}

// LakeUnavailable records that Lake was asked for (-lake, ASSESSGAP_LAKE_DB)
// and can't be served: Lake stays off, and /healthz answers 503 with the
// reason, while Cook serves as usual.
func (s *Server) LakeUnavailable(reason string) { s.unhealthy("lake: " + reason) }

// lakeRoutes adds Lake's routes, sharing the heavy-request limiter with
// Cook's so both counties together run at most its count at once.
func (s *Server) lakeRoutes(mux *http.ServeMux, heavy *busy) {
	if s.lake == nil {
		return
	}
	mux.HandleFunc("GET /lake", s.handleLakeHome)
	mux.HandleFunc("GET /lake/search", heavy.limit(s.handleLakeSearch))
	mux.HandleFunc("GET /lake/townships", s.handleLakeTownships)
	mux.HandleFunc("GET /lake/townships/{slug}", s.handleLakeTownship)
	mux.HandleFunc("GET /lake/check/{pin}", heavy.limit(s.handleLakeStand))
	mux.HandleFunc("GET /lake/check/{pin}/file", heavy.limit(s.handleLakeFile))
	mux.HandleFunc("GET /lake/check/{pin}/report.pdf", heavy.limit(s.handleLakePDF))
}

func (s *Server) handleLakeHome(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, views.LakeHome(s.site, lakeTownshipLinks()))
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
	var ms []search.Match
	if pin, ok := county.Lake.PIN.Parse(q); ok {
		var addr, city, class sql.NullString
		err := s.lake.db.QueryRowContext(r.Context(), `SELECT address, city, class FROM parcel WHERE pin = ?`, pin).Scan(&addr, &city, &class)
		switch {
		case err == nil:
			ms = []search.Match{{PIN: pin, Address: addr.String, City: city.String, Class: class.String}}
		case !errors.Is(err, sql.ErrNoRows):
			s.fail(w, r, err)
			return
		}
	} else if q != "" {
		var err error
		if ms, err = search.Find(r.Context(), s.lake.db, q); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if len(ms) == 1 {
		http.Redirect(w, r, "/lake/check/"+ms[0].PIN, http.StatusSeeOther)
		return
	}
	var out []views.LakeMatch
	for _, m := range ms {
		out = append(out, views.LakeMatch{URL: "/lake/check/" + m.PIN, Address: format.TitleCase(m.Address),
			City: format.TitleCase(m.City), PIN: county.Lake.PIN.Format(m.PIN)})
	}
	// A Cook PIN typed here is Cook's, never a Lake home (design: the shared
	// search box).
	cook := ""
	if p, ok := search.ParsePIN(q); ok && len(strings.Map(digitsOnly, q)) == 14 {
		cook = "/check/" + p
	}
	s.render(w, r, views.LakeSearch(s.site, q, out, cook))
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
	// segment, and one PIN has one URL.
	pin := strings.ReplaceAll(r.PathValue("pin"), "-", "")
	if !county.Lake.PIN.Valid(pin) {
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

// The Lake check's screens: where the home stands, then how to appeal.
const (
	lakeStand = "Where you stand"
	lakeFile  = "How to appeal"
)

func lakeName(r *comps.Report) string {
	if n := format.TitleCase(r.Address); n != "" {
		return n
	}
	return "PIN " + county.Lake.PIN.Format(r.PIN)
}

func lakeHead(r *comps.Report, step int, back string) views.FlowHead {
	return views.FlowHead{PIN: r.PIN, Name: lakeName(r), Step: step, Total: 2, Back: back,
		Label: []string{lakeStand, lakeFile}[step-1], Steps: []string{lakeStand, lakeFile}}
}

func (s *Server) handleLakeStand(w http.ResponseWriter, r *http.Request) {
	rep := s.loadLakeReport(w, r)
	if rep == nil {
		return
	}
	s.render(w, r, views.LakeStandPage(s.site, lakeStandView(rep, time.Now())))
}

func lakeStandView(rep *comps.Report, now time.Time) views.LakeStand {
	v := views.LakeStand{FlowHead: lakeHead(rep, 1, "/lake"), Next: "/lake/check/" + rep.PIN + "/file",
		NextText: "Next: how to appeal in Lake County", Window: lakeWindow(rep.Township, now)}
	// Only a home above similar homes is led on to the steps; any other is
	// told how appeals work, if it wants to look (as Cook's check does).
	if rep.Verdict == comps.Weak || rep.Stats == nil || rep.Stats.TooFewToCompare() {
		v.NextText = "See how appeals work in Lake County"
	}
	v.BackText = "Check another home"
	v.Township, v.TownshipURL = rep.Township+" Township", "/lake/townships/"+county.Slug(rep.Township)
	switch {
	case rep.Unsupported != "":
		v.Pre = rep.Unsupported
		v.NextText = "See how appeals work in Lake County"
		return v
	case rep.Stats.TooFewToCompare():
		v.Pre = tooFewSentence(i18n.En)
		if len(rep.Reasons) > 0 {
			v.Detail = reasonText(i18n.En, rep, 0)
		}
	default:
		st := rep.Stats
		v.Pre, v.Gap, v.Post = headlineParts(i18n.En, st)
		v.Fact = badge(i18n.En, rep) + "."
		gap := !comps.InLine(st.PctAboveMedian) && st.PctAboveMedian > 0
		v.HasChart = true
		v.Chart = newChart(i18n.En, *rep.Subject, rep.Comps, nil, st.MedianBldgAVPerSF, st.PctAboveMedian, gap, narrowChart)
		for i := range v.Chart.Dots {
			v.Chart.Dots[i].Title = lakePINText.ReplaceAllString(v.Chart.Dots[i].Title, "PIN $1-$2-$3-$4")
		}
		s := rep.Subject
		v.Record = fmt.Sprintf("Assessed at %s (building %s, land %s). %s sq ft of living area above ground.",
			format.Money(s.AV), format.Money(s.BldgAV), format.Money(s.LandAV), format.Num(s.BldgSF))
	}
	v.Year = lakeYearLine(rep)
	v.Sale = lakeSaleLine(rep)
	return v
}

// lakePINText is a 10-digit PIN in the shared chart's labels, which write
// PINs Cook's way.
var lakePINText = regexp.MustCompile(`PIN (\d{2})(\d{2})(\d{3})(\d{3})\b`)

// lakeYearLine says which values the page compares, and which year's appeal
// comes next: the values are a year the appeals for have been filed, and the
// next appeal is of the next year's assessments (both persona reads asked).
func lakeYearLine(rep *comps.Report) string {
	which := fmt.Sprintf("These are the %d assessed values the township assessor published, before any Board of Review change.", rep.Year)
	if rep.AVStage == comps.Lake.Stage.UseName { // the Board's final values
		which = fmt.Sprintf("These are the %d assessed values after the Board of Review.", rep.Year)
	}
	if rep.Year < county.LakeSession {
		which += fmt.Sprintf(" Appeals of %d values were due in %d. The next appeal is of the %d assessments, once each township's are published, and these figures will change then.",
			rep.Year, rep.Year, county.LakeSession)
	}
	return which
}

// lakeSaleLine states the home's recent qualified sale as a fact, with the
// Board's rule on sales (2026 Rules, p. 6). Nothing is computed from it, and
// the level of assessment isn't put beside it (docs/design/multi-county.md).
func lakeSaleLine(rep *comps.Report) string {
	s := rep.RecentSale
	if s == nil {
		return ""
	}
	return fmt.Sprintf("This home sold for %s on %s, a sale the county's records mark as qualified. "+
		"The Board of Review considers an arm's-length sale within 12 months of January 1, %d, as possible evidence of a home's value.",
		format.Money(s.Price), format.LongISODate(s.Date), rep.Year)
}

// lakeWindow is the township's filing window, from posted dates only.
func lakeWindow(township string, now time.Time) views.FlowStatus {
	w, ok := county.LakePosted(township, county.LakeSession)
	if !ok {
		return views.FlowStatus{State: "unscheduled", Text: fmt.Sprintf(
			"The Board of Review hasn't posted %s Township's %d filing dates.", township, county.LakeSession),
			LinkText: "Get an email when they're posted", LinkURL: "/lake/townships/" + county.Slug(township) + "#notify"}
	}
	today := now.In(w.Deadline.Location()).Format(time.DateOnly)
	switch {
	case today < w.Published.Format(time.DateOnly):
		return views.FlowStatus{State: "upcoming", Text: fmt.Sprintf("%s Township's assessments are to be published on %s; the last day to file is %s.",
			township, format.LongDate(w.Published), format.LongDate(w.Deadline))}
	case today <= w.Deadline.Format(time.DateOnly):
		return views.FlowStatus{State: "open", Text: fmt.Sprintf("%s Township is open for Board of Review appeals until %s.", township, format.LongDate(w.Deadline))}
	}
	return views.FlowStatus{State: "closed", Text: fmt.Sprintf("%s Township's %d filing window closed on %s.", township, county.LakeSession, format.LongDate(w.Deadline))}
}

func (s *Server) handleLakeFile(w http.ResponseWriter, r *http.Request) {
	rep := s.loadLakeReport(w, r)
	if rep == nil {
		return
	}
	s.render(w, r, views.LakeFilePage(s.site, lakeFileView(rep, time.Now())))
}

func lakeFileView(rep *comps.Report, now time.Time) views.LakeFile {
	v := views.LakeFile{FlowHead: lakeHead(rep, 2, "/lake/check/"+rep.PIN), Window: lakeWindow(rep.Township, now)}
	v.Steps = lakeSteps(rep)
	// The same homes, in the same order, as the evidence report's page 2:
	// the most similar, lower and higher alike (both persona reads found a
	// lower-only list read as a different, stronger case than the PDF).
	if packet.Available(rep) {
		for _, c := range packet.Closest(rep) {
			vs := "assessed higher per sq ft"
			switch {
			case c.BldgAVPerSF < rep.Subject.BldgAVPerSF:
				vs = "assessed lower per sq ft"
			case c.BldgAVPerSF == rep.Subject.BldgAVPerSF:
				vs = "assessed the same per sq ft"
			}
			v.Homes = append(v.Homes, views.LakeMatch{PIN: county.Lake.PIN.Format(c.PIN), Address: format.TitleCase(c.Address),
				City: format.PerSF(c.BldgAVPerSF) + ", " + vs})
		}
	}
	if rep.Subject != nil && rep.Stats != nil && !rep.Stats.TooFewToCompare() && !comps.AboveMedian(rep.Stats.PctAboveMedian) {
		v.Intro = "Your home isn't assessed higher per square foot than most similar homes, so this comparison doesn't show it assessed above them."
	}
	if packet.Available(rep) {
		v.Report = views.Todo{Title: "Your evidence report",
			Text:     fmt.Sprintf("A PDF setting your home beside its %s (%s), with these steps.", closest(i18n.En, len(packet.Closest(rep))), closestLower(i18n.En, rep)),
			LinkText: "Download the PDF", LinkURL: "/lake/check/" + rep.PIN + "/report.pdf", Download: true}
	}
	return v
}

// lakeSteps are Lake's published procedure, in order, from the Board of
// Review's 2026 Rules (page numbers in each comment).
func lakeSteps(rep *comps.Report) []views.Todo {
	t := rep.Township + " Township"
	grid := views.Todo{Title: "Choose your comparable homes",
		// Rules pp. 3, 9: the Lake County Comparable Property Grid in
		// Smartfile, at least 3 comparables, the grid allows 5, filled from
		// the county's validated database.
		Text: "In Smartfile you build the Lake County Comparable Property Grid: the Board asks for at least 3 comparable homes, and the grid takes 5. " +
			"You type each home's PIN, and the grid fills in its details from the county's records."}
	if packet.Available(rep) {
		grid.Notes = append(grid.Notes, "What we add is the choice of homes: below are the homes in your neighborhood "+
			"most similar to yours, the same ones as in your evidence report, assessed lower and higher alike. You choose which to enter.")
	}
	if county.NonReporting(rep.Township) {
		// Rules p. 3.
		grid.Notes = append(grid.Notes, t+" is one of six townships whose appeals rely on a comparable property grid from the township assessor's website, the Board's rules say.")
	}
	return []views.Todo{
		{Title: "Talk with your township assessor",
			// Rules p. 1.
			Text: "The Board's rules advise talking with your Township Assessor's Office before you file. The deadline doesn't move for it."},
		{Title: "File on Smartfile by your township's deadline",
			// Rules pp. 3-4 (II.B: a property with several PINs is one case); 35 ILCS 200/16-55.
			Text: "Appeals are filed online on the Board's Smartfile portal, one case per property: a property with several PINs is one case. The deadline is 30 days after " + t + "'s assessments are published. " +
				"The Board requires your evidence when you file.",
			LinkText: "Smartfile", LinkURL: county.LakeSmartfileURL, External: true},
		grid,
		{Title: "After you file",
			// Rules pp. 1, 4-5; 35 ILCS 200/16-160.
			Text: "You can ask for a decision on the evidence alone, or a hearing by phone, video or in person. The Board can confirm, lower or raise an assessment. " +
				"It decides at the hearing and sends its written decision after the township's hearings end. " +
				fmt.Sprintf("If you disagree, you can appeal to the state Property Tax Appeal Board within %d days of that written decision.", illinois.PTABDays),
			LinkText: "The Board's 2026 rules (PDF)", LinkURL: county.LakeRulesURL, External: true},
	}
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
		s.render(w, r, views.LakeNoReport(s.site, lakeName(rep), noReportWhy(i18n.En, rep), "/lake/check/"+rep.PIN+"/file"))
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
	s.render(w, r, views.LakeTownships(s.site, lakeTownshipLinks()))
}

func (s *Server) handleLakeTownship(w http.ResponseWriter, r *http.Request) {
	t, ok := county.LakeTownship(r.PathValue("slug"))
	if !ok {
		s.notFound(w, r)
		return
	}
	s.render(w, r, views.LakeTownshipPage(s.site, views.LakeTownship{
		Name: t, Slug: county.Slug(t), Window: lakeWindow(t, time.Now()), Session: county.LakeSession,
		// The level is stated here, where the page explains how Lake assesses,
		// and never beside a sale (docs/design/multi-county.md).
		Level: "Lake County assesses homes at one-third of their fair cash value (35 ILCS 200/9-145).", LevelURL: county.LakeAppealURL,
		NonReporting: county.NonReporting(t), DatesURL: county.LakeDatesURL, RulesURL: county.LakeRulesURL,
	}))
}

// lakeHidden: Lake's pages are noindex until launch, whatever the mode.
func lakeHidden(path string) bool { return path == "/lake" || strings.HasPrefix(path, "/lake/") }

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
		// Rules pp. 3, 9.
		"Build the Lake County Comparable Property Grid in Smartfile with at least 3 comparable homes (the grid takes 5). Type each home's PIN and the grid fills in its details from the county's records. Page 2 lists your home's most similar homes, lower and higher alike.",
	}
	if county.NonReporting(rep.Township) {
		// Rules p. 3.
		steps = append(steps, t+" is one of six townships whose appeals rely on a comparable property grid from the township assessor's website, the Board's rules say.")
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
		Sale: lakeSaleLine(rep),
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

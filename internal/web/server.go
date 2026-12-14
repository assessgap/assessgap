// Package web is the AssessGap website: address search, the free appeal
// check, and the static pages.
package web

//go:generate go tool templ generate -path views
//go:generate ../../bin/tailwindcss -i styles/input.css -o static/app.css --minify

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/core/bor"
	"github.com/assessgap/assessgap/core/comps"
	"github.com/assessgap/assessgap/core/county"
	"github.com/assessgap/assessgap/core/packet"
	"github.com/assessgap/assessgap/core/store"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/mail"
	"github.com/assessgap/assessgap/internal/signup"
	"github.com/assessgap/assessgap/internal/web/views"
)

//go:embed static
var staticFS embed.FS

// Server serves the site. Cook is the read-only county data; App holds signups.
type Server struct {
	Cook *sql.DB
	App  *sql.DB
	Dev  bool
	Log  *slog.Logger

	eng     *comps.Engine
	site    views.Site
	towns   map[string]townshipFacts
	nbhds   map[string]*nbhdFacts // by neighborhood code
	method  views.Methodology     // the /methodology page's data
	how     views.HowFigures      // the figures /how-it-works quotes
	ogImage string                // share image path with a cache-busting hash
	search  searchData            // search results' optional data in the database

	mailKeys *mail.Keys // signs and checks email links; nil when not configured
	mailJob  *mail.Job  // sends confirmations; nil when not configured
	mailSem  chan struct{}
	mailWG   sync.WaitGroup
	// ccao are the Assessor appeal outcomes by township, loaded in the
	// background (loadAssessorOutcomes scans every appeal); nil until then,
	// and for good if the load fails. ccaoDone closes when it ends.
	ccao     atomic.Pointer[map[string][]assessorYear]
	ccaoDone chan struct{}
	// board is /data's tables and CSVs, loaded in the same background work
	// after ccao (loadBoardData scans three years of Board appeals); nil
	// until then, and for good if the load fails. boardDone closes when it ends.
	board     atomic.Pointer[boardData]
	boardDone chan struct{}

	// langs are the languages enabled besides English (EnableLangs); none
	// by default, and then no page changes (docs/design/i18n.md).
	langs []i18n.Lang

	// lake is Lake County's half, nil unless EnableLake turned it on: then
	// every /lake path is the site's 404 (docs/design/multi-county.md).
	lake *lakeSite
	// lakePublic puts Lake in the site-wide search (PublishLake); off by
	// default, and then the search is Cook's alone, as before.
	lakePublic bool

	// checked is the schedules' re-check file (WatchScheduleChecked); nil
	// shows the compiled dates.
	checked *scheduleCheck

	// problems are what /healthz reports (unhealthy, health).
	healthMu sync.Mutex
	problems []string

	// builds are the served databases' build records by county key, read at
	// startup for /version; nil for a database built before builds
	// recorded one.
	builds map[string]*store.BuildInfo

	// now is the clock the guided check and the signup form read the
	// township's window by: time.Now, or a fixed day in tests.
	now func() time.Time
}

// New prepares a server. It reads a few site-wide numbers once at startup.
//
// It first checks that the database has every ServingTables table. If one is
// missing it logs an error, /healthz answers 503 naming it, and the startup
// reads that fail on it are reported the same way instead of stopping the
// server, so the deploy's health check says which table to ship.
func New(cook, app *sql.DB, dev bool, log *slog.Logger) (*Server, error) {
	s := &Server{Cook: cook, App: app, Dev: dev, Log: log, eng: comps.NewFor(cook, county.Cook.Scheme), mailSem: make(chan struct{}, 2), now: time.Now}
	s.site = views.Site{Dev: dev, CSS: "/static/app.css?v=" + fileHash("static/app.css"),
		Favicon: "/static/favicon.svg?v=" + fileHash("static/favicon.svg")}
	missing, err := MissingTables(context.Background(), cook)
	if err != nil {
		return nil, err
	}
	s.builds = map[string]*store.BuildInfo{county.Cook.Key(): readBuild(cook, log)}
	if len(missing) > 0 {
		log.Error("the county database lacks tables the site reads; /healthz answers 503", "missing", strings.Join(missing, ", "))
		s.unhealthy("missing tables: " + strings.Join(missing, ", "))
	}
	// startup is a startup read's error: fatal on a complete database, and
	// on one with tables missing, reported by /healthz.
	startup := func(what string, err error) error {
		if err == nil || len(missing) == 0 {
			return err
		}
		log.Error(what+" not loaded", "err", err)
		s.unhealthy(what + " not loaded: " + err.Error())
		return nil
	}
	err = cook.QueryRow(`
		SELECT SUM(n_decrease) * 1.0 / SUM(n_appeals), SUM(n_appeals), MIN(first_year), MAX(last_year)
		FROM nbhd_bor_stats WHERE pro_se = 1`).
		Scan(&s.site.ProSeWinRate, &s.site.ProSeAppeals, &s.site.FirstYear, &s.site.LastYear)
	if err := startup("site-wide appeal figures", err); err != nil {
		return nil, err
	}
	// A database synced before parcel.unit or condo_char shipped gives
	// search results less, and no error.
	if s.search, err = loadSearchData(context.Background(), cook); err != nil {
		return nil, err
	}
	s.ogImage = "/static/og.png?v=" + fileHash("static/og.png")
	if s.method, err = loadMethodology(); err != nil {
		return nil, err
	}
	if s.how, err = loadHow(); err != nil {
		return nil, err
	}
	s.towns, err = loadTownshipFacts(context.Background(), cook)
	if err := startup("township figures", err); err != nil {
		return nil, err
	}
	s.nbhds, err = loadNbhdFacts(context.Background(), cook)
	if err := startup("neighborhood pages", err); err != nil {
		return nil, err
	}
	s.ccaoDone, s.boardDone = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(s.ccaoDone)
		t := time.Now()
		m, err := loadAssessorOutcomes(context.Background(), cook)
		if err != nil {
			log.Error("Assessor appeal outcomes not loaded; township pages show none", "err", err)
			s.unhealthy("Assessor appeal outcomes not loaded: " + err.Error())
			return
		}
		s.ccao.Store(&m)
		log.Info("Assessor appeal outcomes loaded", "townships", len(m), "took", time.Since(t).Round(time.Millisecond))
	}()
	go func() {
		<-s.ccaoDone // one scan at a time on the small server
		defer close(s.boardDone)
		t := time.Now()
		d, err := loadBoardData(context.Background(), cook)
		if err != nil {
			log.Error("Board appeal tables not loaded; /data says so", "err", err)
			s.unhealthy("Board appeal tables (/data) not loaded: " + err.Error())
			return
		}
		s.board.Store(d)
		log.Info("Board appeal tables loaded", "took", time.Since(t).Round(time.Millisecond))
	}()
	for _, t := range bor.Townships {
		if !s.towns[t].found {
			log.Warn("township not in the parcel data; its page shows no figures", "township", t)
		}
	}
	return s, nil
}

// Ready closes once the background startup work (the Assessor appeal
// outcomes, then /data's tables) has finished or failed. Tests wait on it so
// pages are complete.
func (s *Server) Ready() <-chan struct{} { return s.boardDone }

func fileHash(name string) string {
	b, err := staticFS.ReadFile(name)
	if err != nil {
		return "0"
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:4])
}

// Handler returns the site's routes wrapped in middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", cacheForever(http.StripPrefix("/static/", http.FileServerFS(static))))
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	mux.HandleFunc("GET "+IndexNowKeyPath, handleIndexNowKey)
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /version", s.handleVersion)
	mux.HandleFunc("GET /{$}", s.page(func(r *http.Request) templ.Component { return views.Home(s.site) }))
	mux.HandleFunc("GET /how-it-works", s.page(func(r *http.Request) templ.Component { return views.HowItWorks(s.site, s.how) }))
	mux.HandleFunc("GET /methodology", s.page(func(r *http.Request) templ.Component {
		return views.MethodologyPage(s.site, s.methodIn(i18n.From(r.Context())))
	}))
	mux.HandleFunc("GET /about", s.page(func(r *http.Request) templ.Component { return views.About(s.site) }))
	mux.HandleFunc("GET /terms", s.page(func(r *http.Request) templ.Component { return views.Terms(s.site) }))
	mux.HandleFunc("GET /privacy", s.page(func(r *http.Request) templ.Component { return views.Privacy(s.site) }))
	heavy := newBusy(4)
	mux.HandleFunc("GET /search", heavy.limit(s.handleSearch))
	// Each county's pages under its prefix (docs/dev/county-urls.md). The
	// counties share the heavy limiter, so together they run at most its
	// count at once.
	for _, c := range s.counties() {
		c.routes(mux, heavy)
	}
	// Ten signups per client in 10 minutes, 30 a day.
	mux.HandleFunc("POST /notify", newPerIP(30, 24*time.Hour).limit(newPerIP(10, 10*time.Minute).limit(s.handleNotify)))
	mux.HandleFunc("GET /confirm", s.handleConfirmAsk)
	mux.HandleFunc("POST /confirm", newPerIP(30, 10*time.Minute).limit(s.handleConfirm))
	mux.HandleFunc("GET /unsubscribe", s.handleUnsubscribeAsk)
	mux.HandleFunc("POST /unsubscribe", s.handleUnsubscribe)
	mux.HandleFunc("/", s.notFound)

	cop := http.NewCrossOriginProtection()
	// A mail client's one-click unsubscribe (RFC 8058) may post from its own
	// origin. The signed token is the authority, and unsubscribing is safe
	// to repeat.
	cop.AddInsecureBypassPattern("POST /unsubscribe")
	h := cop.Handler(mux)
	h = s.canonical(h) // moved pages, trailing slashes and dashed PINs (#73)
	h = s.headers(h)
	h = s.language(h) // "/es/…": the language into the context, the plain path on
	h = s.logRequests(h)
	return h
}

func (s *Server) page(c func(*http.Request) templ.Component) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.render(w, r, c(r)) }
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	s.renderSwitch(w, r, c, "")
}

// renderSwitch is render for a page whose language links must lead
// elsewhere than its own URL (views.Share.SwitchPath): one that has no
// version in another language, such as a POST's result or the page a PDF's
// URL shows when there is no PDF.
func (s *Server) renderSwitch(w http.ResponseWriter, r *http.Request, c templ.Component, to string) {
	sh := s.share(r)
	sh.SwitchPath = to
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := c.Render(views.WithShare(r.Context(), sh), w); err != nil {
		s.Log.Error("render", "path", maskPIN(r.URL.Path), "err", err)
	}
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	s.Log.Error("request", "path", maskPIN(r.URL.Path), "err", err)
	w.WriteHeader(http.StatusInternalServerError)
	// A failed GET can be tried again in another language; a failed POST's
	// URL has no page to switch to, so its links lead to where it came from.
	to := ""
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		to = "/"
		if r.URL.Path == "/notify" {
			to = s.notifyFrom(r)
		}
	}
	if s.lake != nil && lakeHidden(r.URL.Path) {
		s.renderSwitch(w, r, views.LakeError(s.site), to)
		return
	}
	s.renderSwitch(w, r, views.Error(s.site), to)
}

// loadReport validates the {pin} path value and builds its report, with the
// unit the build stored for it (storedUnit), which names the home on its
// pages as in its search result. On failure it writes the response (404 for
// a malformed or unknown PIN) and returns nil.
func (s *Server) loadReport(w http.ResponseWriter, r *http.Request) (*comps.Report, string) {
	rep := s.buildReport(w, r)
	if rep == nil {
		return nil, ""
	}
	unit, err := s.storedUnit(r.Context(), rep)
	if err != nil {
		s.fail(w, r, err)
		return nil, ""
	}
	return rep, unit
}

func (s *Server) buildReport(w http.ResponseWriter, r *http.Request) *comps.Report {
	pin := strings.ReplaceAll(r.PathValue("pin"), "-", "")
	// 10 digits are never a Cook parcel: say so, and with Lake on, offer
	// the Lake home it names.
	if county.Lake.PIN.Valid(pin) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		sp, err := s.shortPIN(ctx, pin, views.ForHome)
		if err != nil {
			s.fail(w, r, err)
			return nil
		}
		to := "" // the 404's own target: a Lake home the 10 digits name, else home
		if sp.Lake != nil {
			to = sp.Lake.URL
		}
		s.renderNotFound(w, r, views.CheckShortPIN(s.site, sp), to)
		return nil
	}
	if !county.Cook.PIN.Valid(pin) {
		s.notFound(w, r)
		return nil
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	rep, err := s.eng.Report(ctx, pin, 0)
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

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	// Under /lake, with Lake on, the 404 is Lake's; with Lake off, nothing
	// about Lake shows, so it is the site's own.
	if s.lake != nil && lakeHidden(r.URL.Path) {
		s.renderNotFound(w, r, views.LakeNotFound(s.site, ""), "")
		return
	}
	s.renderNotFound(w, r, views.NotFound(s.site), "")
}

// renderNotFound writes a 404 page, whose header marks no page current (#69).
// The missing page is missing in every language, so its language links lead
// to the page the 404 itself points to (to: a Lake home, the townships), or
// with to "" to each language's home (Lake's under /il/lake).
func (s *Server) renderNotFound(w http.ResponseWriter, r *http.Request, c templ.Component, to string) {
	sh := s.share(r)
	sh.NotFound = true
	sh.SwitchPath = to
	if to == "" {
		sh.SwitchPath = "/"
		if s.lake != nil && lakeHidden(r.URL.Path) {
			sh.SwitchPath = county.Lake.Path("")
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	if err := c.Render(views.WithShare(r.Context(), sh), w); err != nil {
		s.Log.Error("render", "path", maskPIN(r.URL.Path), "err", err)
	}
}

// handleDetails is the full report: every figure, the chart, the record, the
// exemptions, past appeals and every similar home, for the few who want it.
func (s *Server) handleDetails(w http.ResponseWriter, r *http.Request) {
	if rep, unit := s.loadReport(w, r); rep != nil {
		l := i18n.From(r.Context())
		v := toView(l, rep, unit)
		if t, ok := bor.LookupTownship(rep.Township); ok {
			v.Window.TownshipName, v.Window.TownshipURL = t, townshipPath(t)
		}
		v.BackTo, v.FromFlow = backTo(rep.PIN, r.URL.Query().Get("from"))
		// The quick check's answer about the main home rides in from's query
		// (#138); backTo has checked from is this home's own steps.
		if u, err := url.Parse(v.BackTo); v.FromFlow && err == nil && parseAnswers(u.Query()).home == "no" {
			v.Exemptions = exemptionsView(l, rep.Exemptions, true)
		}
		s.render(w, r, views.Report(s.site, v))
	}
}

// handleReportPDF serves the free evidence report as a download, with the
// answers from the guided check (in the query) added as sentences. A home
// with no report (packet.Available: unsupported, or too few similar homes)
// gets a page saying so, with a link to its check, not "PIN not found" (#57).
func (s *Server) handleReportPDF(w http.ResponseWriter, r *http.Request) {
	rep, unit := s.loadReport(w, r)
	if rep == nil {
		return
	}
	var buf bytes.Buffer // render fully first so an error never sends half a PDF
	now := time.Now()
	o := parseAnswers(r.URL.Query()).owner()
	o.BoardChecked = s.checked.dates(now).bor
	err := packet.RenderFor(&buf, rep, now, o)
	if errors.Is(err, packet.ErrUnsupported) {
		w.WriteHeader(http.StatusNotFound)
		// The PDF's URL is the same in every language, so the page's
		// language links lead to the check it links back to.
		check := county.Cook.Path("/check/") + rep.PIN
		s.renderSwitch(w, r, views.NoReport(s.site, flowName(i18n.From(r.Context()), rep, unit), noReportWhy(i18n.From(r.Context()), rep), check, taxExempt(rep)), check)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/pdf")
	h.Set("Content-Disposition", `attachment; filename="assessgap-`+rep.PIN+`.pdf"`)
	h.Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Write(buf.Bytes())
}

// maxEmailBytes is the longest email address (RFC 5321) the signup form
// shows again after an error.
const maxEmailBytes = 254

func (s *Server) handleNotify(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	pin := r.PostForm.Get("pin")
	if !county.Cook.PIN.Valid(pin) {
		pin = ""
	}
	// A form offers one list (a hidden reason) or two (checkboxes, with the
	// offered lists in "offer" so an error can show the same form again, #88).
	offered, chosen := reasonsOf(r.PostForm["offer"]), reasonsOf(r.PostForm["reason"])
	if len(offered) == 0 {
		// A one-list form; without a reason it is the township's, as before.
		if len(chosen) == 0 {
			chosen = []string{signup.TownshipOpens}
		}
		offered = chosen
	}
	// A township page's form has no PIN, only the township's slug.
	var township, slug string
	if t, _, ok := resolveTownship(r.PostForm.Get("township")); ok {
		township, slug = t, townshipSlug(t)
	}
	// Lake's list names a Lake township, from its own page, and exists only
	// while Lake is on.
	if slices.Contains(offered, signup.LakeTownshipOpens) && s.lake == nil {
		s.notFound(w, r)
		return
	}
	if slices.Contains(chosen, signup.LakeTownshipOpens) {
		township, slug = "", ""
		if t, ok := county.LakeTownship(r.PostForm.Get("township")); ok && s.lake != nil && pin == "" {
			township, slug = t, county.Slug(t)
		}
		if township == "" || len(chosen) != 1 {
			s.notFound(w, r)
			return
		}
	}
	// A report's form sends its PIN only to find the township here. The PIN
	// is never stored with the address.
	remind := ""
	if pin != "" {
		err := s.Cook.QueryRowContext(r.Context(), `SELECT COALESCE(township_name,'') FROM parcel WHERE pin = ?`, pin).Scan(&township)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			// Logged without the PIN or the address: this route is never logged.
			s.Log.Error("notify: the home's township", "err", err)
		}
		// File it's form, shown again, names what it named (#206).
		if t, ok := bor.LookupTownship(township); ok {
			remind = notifyRemind(bor.StatusOf(t, s.now()))
		}
	}
	// The form again, with the address as typed: it goes back only to the
	// browser that sent it, and is never logged or stored, nor kept by the
	// browser for Back on a shared computer.
	w.Header().Set("Cache-Control", "no-store")
	again := func(msg string) {
		typed := truncate(strings.TrimSpace(r.PostForm.Get("email")), maxEmailBytes)
		s.renderNotify(w, r, views.NotifyFormFor(pin, slug, offered, chosen, msg, typed, remind))
	}
	if len(chosen) == 0 {
		chosen = []string{} // not nil: the form shows the boxes as they were, unticked
		again(i18n.T(i18n.From(r.Context()), views.NotifyChooseOne))
		return
	}
	email, err := signup.Address(r.PostForm.Get("email"))
	if err != nil {
		again(i18n.T(i18n.From(r.Context()), "notify.error.address"))
		return
	}
	if slices.Contains(chosen, signup.TownshipOpens) && !slices.Contains(chosen, signup.LakeTownshipOpens) {
		if _, ok := bor.LookupTownship(township); !ok {
			// Nothing could ever be sent for it.
			again(i18n.T(i18n.From(r.Context()), "notify.error.no_township"))
			return
		}
	}
	// An address that unsubscribed isn't stored again (Privacy says so). The
	// reply is the same, so the form doesn't tell who unsubscribed.
	if s.mailKeys != nil {
		gone, err := signup.Suppressed(r.Context(), s.App, s.mailKeys.AddressKey(email))
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if gone {
			s.renderNotify(w, r, views.NotifyThanks())
			return
		}
	}
	// One row per list; one confirmation lists them all.
	for _, reason := range chosen {
		id, added, err := signup.Add(r.Context(), s.App, email, township, reason, string(i18n.From(r.Context())), time.Now())
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if !added { // asked again while unconfirmed: a new confirmation if the last one never went out
			if err := signup.Unbatch(r.Context(), s.App, id); err != nil {
				s.fail(w, r, err)
				return
			}
		}
	}
	s.confirmSoon(email)
	// The same reply whether the address was new or already signed up, so the
	// form can't be used to learn who is on the list. Nothing is logged.
	s.renderNotify(w, r, views.NotifyThanks())
}

// reasonsOf maps form values to signup reasons, each once, in form order.
// signup.Reason turns anything unknown into TownshipOpens, as before.
func reasonsOf(vs []string) []string {
	var out []string
	for _, v := range vs {
		if r := signup.Reason(v); !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

// ---- middleware

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; "+
			"form-action 'self'; frame-ancestors 'none'; base-uri 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		switch {
		case s.Dev:
			h.Set("X-Robots-Tag", "noindex, nofollow")
		case lakeHidden(r.URL.Path):
			// Lake is built hidden until launch.
			h.Set("X-Robots-Tag", "noindex, nofollow")
		case county.IsCheckPath(r.URL.Path):
			// A report names its address and about 30 neighbors'. Keep shared
			// links out of search results. This is a header, not a robots.txt
			// Disallow, because a crawler that may not fetch the page never
			// sees the noindex and can still list the bare URL.
			h.Set("X-Robots-Tag", "noindex")
		}
		next.ServeHTTP(w, r)
	})
}

func cacheForever(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		defer func() {
			if p := recover(); p != nil {
				s.Log.Error("panic", "path", maskPIN(r.URL.Path), "panic", p)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(sw, r)
		if !strings.HasPrefix(r.URL.Path, "/static/") && !unlogged(r.URL.Path) {
			s.Log.Info("http", "method", r.Method, "path", maskPIN(r.URL.Path), "status", sw.status, "dur", time.Since(start).Round(time.Millisecond))
		}
	})
}

// pinInPath is the whole segment after a check's /check/, however the PIN
// was written: under any state and county prefix ("/il/cook/check/…"), and
// at the old paths that now redirect ("/check/…", "/lake/check/…"), which
// are logged too.
var pinInPath = regexp.MustCompile(`^(/[a-z]{2}/[a-z-]+|/lake)?/check/[^/]+`)

// maskPIN keeps PINs out of the server's log: a log line with a PIN, an IP's
// time and a signup's hour could be lined up. Behind a language prefix
// ("/es/il/cook/check/…", even a repeated one) the PIN is masked the same
// way and the prefix is kept as typed.
func maskPIN(path string) string {
	pre, p := langPrefix(path)
	return pre + pinInPath.ReplaceAllString(p, "${1}/check/{pin}")
}

// langPrefix splits every leading language prefix off path, whether or not
// the language is enabled: "/es/es/check/1" is "/es/es" and "/check/1".
// For the log only; requests are routed by i18n.Split.
func langPrefix(path string) (string, string) {
	pre := ""
	for {
		l, rest := i18n.Split(path, i18n.All[1:])
		if l == i18n.En || rest == "/" && !strings.HasSuffix(path, "/") {
			return pre, path
		}
		pre += "/" + string(l)
		path = rest
	}
}

// unlogged are the email routes. A signup's time in a request log, next to
// the page views from the same address, could tie an email to a PIN, so
// neither this log nor Caddy's (ops/deploy/Caddyfile) records them.
func unlogged(path string) bool {
	_, path = langPrefix(path) // "/es/notify" too
	return path == "/notify" || path == "/confirm" || path == "/unsubscribe"
}

// backTo is where the details page's "Back" goes: the guided-check screen the
// reader came from (carried in ?from=, with their answers), or the check's
// first screen. Only this home's own check paths are accepted, so the
// parameter can't send anyone off the site.
func backTo(pin, from string) (string, bool) {
	start := county.Cook.Path("/check/") + pin
	// A details link from before the move carries the old path.
	if rest, ok := strings.CutPrefix(from, "/check/"); ok {
		from = county.Cook.Path("/check/") + rest
	}
	if from == start || strings.HasPrefix(from, start+"/") || strings.HasPrefix(from, start+"?") {
		if !strings.ContainsAny(from, "\\\r\n") && !strings.Contains(from, "//") && !strings.HasPrefix(from, start+"/details") {
			return from, true
		}
	}
	return start, false
}

package web

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/assessgap/assessgap/internal/county"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// townshipSlug is a township's URL path segment: "Lake View" → "lake-view".
func townshipSlug(name string) string { return bor.Slug(name) }

func townshipPath(name string) string { return county.Cook.Path("/townships/") + townshipSlug(name) }

// resolveTownship maps a path segment to a township. canonical is false when
// the segment is a variant ("lakeview", "Lake_View", "lake-view-township")
// that should redirect to the township's slug.
func resolveTownship(seg string) (name string, canonical, ok bool) {
	for _, t := range bor.Townships {
		if townshipSlug(t) == seg {
			return t, true, true
		}
	}
	typed := strings.NewReplacer("-", " ", "_", " ", "+", " ").Replace(seg)
	name, ok = bor.LookupTownship(typed)
	return name, false, ok
}

// appealTotals sums one filer type's neighborhood appeal statistics.
type appealTotals struct {
	appeals, reduced int
	cutWeighted      float64 // sum of avg_cut_pct × reductions, for a reduction-weighted mean
	cutReduced       int     // reductions in neighborhoods with an avg_cut_pct
	first, last      int
}

// townshipFacts are a township's numbers from the county data, read once at
// startup (the data changes only when the database is rebuilt).
type townshipFacts struct {
	found            bool // the township is in the parcel data
	homes            int
	proSe, attorney  appealTotals
	hasProSe, hasAtt bool
}

// loadTownshipFacts aggregates nbhd_bor_stats (the neighborhood appeal
// statistics the reports show) to townships, and counts the homes in the
// classes AssessGap checks. A neighborhood belongs to the township whose
// Assessor township code is its first two digits; the 99999 catch-all
// neighborhood belongs to none.
func loadTownshipFacts(ctx context.Context, db *sql.DB) (map[string]townshipFacts, error) {
	classes := comps.ScopeClasses()
	args := make([]any, len(classes))
	for i, c := range classes {
		args[i] = c
	}
	rows, err := db.QueryContext(ctx, `
		SELECT township_code, township_name, COALESCE(SUM(class IN (?`+strings.Repeat(",?", len(classes)-1)+`)), 0)
		FROM parcel WHERE township_code <> '' AND township_name <> ''
		GROUP BY township_code, township_name`, args...)
	if err != nil {
		return nil, fmt.Errorf("township homes: %w", err)
	}
	defer rows.Close()
	facts := map[string]townshipFacts{}
	byCode := map[string]string{}
	for rows.Next() {
		var code, name string
		var homes int
		if err := rows.Scan(&code, &name, &homes); err != nil {
			return nil, err
		}
		if canon, ok := bor.LookupTownship(name); ok {
			name = canon // the county's spelling may differ from bor.Townships ("Lakeview")
		}
		byCode[code] = name
		f := facts[name]
		f.found = true
		f.homes += homes
		facts[name] = f
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = db.QueryContext(ctx, `
		SELECT substr(nbhd, 1, 2), pro_se, n_appeals, n_decrease, avg_cut_pct, first_year, last_year
		FROM nbhd_bor_stats`)
	if err != nil {
		return nil, fmt.Errorf("township appeals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		var proSe bool
		var n, reduced, first, last int
		var cut sql.NullFloat64
		if err := rows.Scan(&code, &proSe, &n, &reduced, &cut, &first, &last); err != nil {
			return nil, err
		}
		name, ok := byCode[code]
		if !ok {
			continue
		}
		f := facts[name]
		tot, has := &f.attorney, &f.hasAtt
		if proSe {
			tot, has = &f.proSe, &f.hasProSe
		}
		if !*has {
			tot.first, tot.last = first, last
		}
		*has = true
		tot.appeals += n
		tot.reduced += reduced
		if cut.Valid {
			tot.cutWeighted += cut.Float64 * float64(reduced)
			tot.cutReduced += reduced
		}
		tot.first, tot.last = min(tot.first, first), max(tot.last, last)
		facts[name] = f
	}
	return facts, rows.Err()
}

func appealsView(l i18n.Lang, t appealTotals, has bool) *views.TownshipAppeals {
	if !has || t.appeals == 0 {
		return nil
	}
	v := &views.TownshipAppeals{
		Appeals: i18n.Num(l, float64(t.appeals)),
		Reduced: i18n.Pct(l, float64(t.reduced)/float64(t.appeals)),
		Years:   fmt.Sprintf("%d–%d", t.first, t.last),
	}
	if t.cutReduced > 0 {
		v.AvgCut = i18n.Pct(l, t.cutWeighted/float64(t.cutReduced))
	}
	return v
}

func townshipView(l i18n.Lang, name string, f townshipFacts, now time.Time, checked scheduleDates) views.TownshipData {
	v := views.TownshipData{
		Name: name, Slug: townshipSlug(name),
		Window:        townshipWindow(l, name, now),
		ScheduleAsOf:  longISODateIn(l, checked.bor),
		Assessor:      assessorView(l, name, now, checked),
		CalendarAhead: hasUpcoming(name, now),
		ProSe:         appealsView(l, f.proSe, f.hasProSe),
		Attorney:      appealsView(l, f.attorney, f.hasAtt),
	}
	v.Title, v.Desc, v.Lead = townshipMeta(l, name, now, checked)
	v.ResultsRev, v.ResultsAsOf = longISODateIn(l, bor.ResultsRev), longISODateIn(l, bor.ResultsAsOf)
	if f.found { // otherwise show no count rather than a confident 0
		v.Homes = i18n.Num(l, float64(f.homes))
	}
	all := townshipLinks()
	for i, l := range all {
		if l.Name == name {
			v.Prev, v.Next = all[(i+len(all)-1)%len(all)], all[(i+1)%len(all)]
		}
	}
	return v
}

// townshipLinks is every township's link, A–Z (bor.Townships' order).
func townshipLinks() []views.TownshipLink {
	ls := make([]views.TownshipLink, len(bor.Townships))
	for i, t := range bor.Townships {
		ls[i] = views.TownshipLink{Name: t, Slug: townshipSlug(t)}
	}
	return ls
}

// townshipIndex groups every township by its window's state at now.
func townshipIndex(l i18n.Lang, now time.Time, checked scheduleDates) views.TownshipIndex {
	groups := []views.TownshipGroup{
		{State: bor.Open.Slug(), Heading: i18n.T(l, "township.group.open")},
		{State: bor.Upcoming.Slug(), Heading: i18n.T(l, "township.group.upcoming")},
		{State: bor.Unscheduled.Slug(), Heading: i18n.T(l, "township.group.unscheduled")},
		{State: bor.Closed.Slug(), Heading: i18n.T(l, "township.group.closed", i18n.A("year", bor.SessionYear))},
	}
	for _, t := range bor.Townships {
		w := townshipWindow(l, t, now)
		tl := views.TownshipLink{Name: t, Slug: townshipSlug(t)}
		switch w.State {
		case bor.Open.Slug():
			tl.Dates = i18n.T(l, "township.row.open", i18n.A("date", w.Close), i18n.A("days_left", w.DaysLeft))
		case bor.Upcoming.Slug():
			tl.Dates = i18n.T(l, "township.row.upcoming", i18n.A("open", w.Open), i18n.A("close", w.Close))
		case bor.Closed.Slug():
			tl.Dates = i18n.T(l, "township.row.closed", i18n.A("date", w.Close))
		default:
			tl.Dates = i18n.T(l, "township.row.unscheduled")
		}
		for i := range groups {
			if groups[i].State == w.State {
				groups[i].Townships = append(groups[i].Townships, tl)
			}
		}
	}
	return views.TownshipIndex{All: townshipLinks(), Groups: groups, ScheduleAsOf: longISODateIn(l, checked.bor), Lead: townshipsLead(l, now), Desc: townshipsDesc(l, now)}
}

func (s *Server) handleTownships(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	s.render(w, r, views.Townships(s.site, townshipIndex(i18n.From(r.Context()), now, s.checked.dates(now))))
}

func (s *Server) handleTownship(w http.ResponseWriter, r *http.Request) {
	if seg, ok := trimICS(r.PathValue("slug")); ok {
		s.handleTownshipICS(w, r, seg)
		return
	}
	l := i18n.From(r.Context())
	name, canonical, ok := resolveTownship(r.PathValue("slug"))
	if !ok {
		s.renderNotFound(w, r, views.NotFoundTownship(s.site, townshipLinks()), county.Cook.Path("/townships"))
		return
	}
	if !canonical {
		http.Redirect(w, r, i18n.Path(l, (&url.URL{Path: townshipPath(name)}).String()), http.StatusMovedPermanently)
		return
	}
	now := time.Now()
	v := townshipView(l, name, s.towns[name], now, s.checked.dates(now))
	v.Nbhds = s.nbhdLinks(l, name)
	if m := s.ccao.Load(); m != nil {
		v.AssessorOutcomes = assessorOutcomesView(l, name, (*m)[name])
	}
	s.render(w, r, views.Township(s.site, v))
}

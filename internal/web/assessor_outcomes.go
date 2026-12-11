package web

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/assessgap/assessgap/internal/assessor"
	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/web/views"
)

// Assessor-stage outcomes: what happened to Assessor appeals of the homes
// AssessGap checks, by township and year, from ccao_appeal (the Assessor's
// "Appeals" dataset, already in the serving database). Group rates only: no
// split by who filed (the agent field is free text and mostly blank) and
// never a name.

const (
	// minCell is the smallest count a cell is shown for.
	minCell = 10
	// minDecided is the share of a year's appeals that must have a decision
	// and a certified value before the year is shown. In the data a year is
	// either all but a handful decided or not at all (the township is still
	// open or uncertified), so this only drops years in progress.
	minDecided = 0.98
)

// assessorYear is one township's Assessor appeals in one assessment year.
type assessorYear struct {
	year             int
	appeals, decided int     // all appeals; those with a decision and a certified value
	reduced          int     // decided appeals whose certified value is below the mailed value
	cutSum           float64 // sum of (mailed − certified) / mailed over reduced
}

// loadAssessorOutcomes aggregates ccao_appeal to township and year for the
// classes AssessGap checks. A home's township is its parcel's. It is a scan
// of every appeal (seconds on the full data), so the server runs it in the
// background at startup.
func loadAssessorOutcomes(ctx context.Context, db *sql.DB) (map[string][]assessorYear, error) {
	classes := comps.ScopeClasses()
	args := make([]any, len(classes))
	for i, c := range classes {
		args[i] = c
	}
	rows, err := db.QueryContext(ctx, `
		SELECT p.township_name, a.year, COUNT(*),
		       COALESCE(SUM(a.change IN ('change', 'no change') AND a.av_after IS NOT NULL), 0),
		       COALESCE(SUM(a.change = 'change' AND a.av_after < a.av_before AND a.av_before > 0), 0),
		       COALESCE(SUM(CASE WHEN a.change = 'change' AND a.av_after < a.av_before AND a.av_before > 0
		                         THEN (a.av_before - a.av_after) / a.av_before END), 0)
		FROM ccao_appeal a JOIN parcel p ON p.pin = a.pin
		WHERE substr(a.class, 1, 3) IN (?`+strings.Repeat(",?", len(classes)-1)+`) AND p.township_name <> ''
		GROUP BY p.township_name, a.year`, args...)
	if err != nil {
		return nil, fmt.Errorf("assessor appeals: %w", err)
	}
	defer rows.Close()
	out := map[string][]assessorYear{}
	for rows.Next() {
		var name string
		var y assessorYear
		if err := rows.Scan(&name, &y.year, &y.appeals, &y.decided, &y.reduced, &y.cutSum); err != nil {
			return nil, err
		}
		if canon, ok := bor.LookupTownship(name); ok {
			name = canon
		}
		out[name] = append(out[name], y)
	}
	for _, ys := range out {
		slices.SortFunc(ys, func(a, b assessorYear) int { return b.year - a.year })
	}
	return out, rows.Err()
}

// assessorOutcomesView formats a township's years, newest first. It is nil
// when there are none, so the section is simply absent.
func assessorOutcomesView(l i18n.Lang, township string, ys []assessorYear) *views.AssessorOutcomes {
	if len(ys) == 0 {
		return nil
	}
	tr := assessor.TriadOf(township)
	v := &views.AssessorOutcomes{}
	for _, y := range ys {
		r := views.AssessorYear{Year: fmt.Sprint(y.year), Reassessment: tr.Reassessed(y.year)}
		switch {
		case float64(y.decided) < minDecided*float64(y.appeals):
			r.Note = i18n.T(l, "township.outcomes.note_undecided")
		case y.decided < minCell:
			r.Note = i18n.T(l, "township.outcomes.note_few", i18n.A("n", minCell))
		default:
			r.Appeals = i18n.Num(l, float64(y.decided))
			r.Reduced = i18n.Pct(l, float64(y.reduced)/float64(y.decided))
			if y.reduced >= minCell {
				r.AvgCut = i18n.Pct(l, y.cutSum/float64(y.reduced))
			}
		}
		v.Years = append(v.Years, r)
	}
	return v
}

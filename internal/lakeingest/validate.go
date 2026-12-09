package lakeingest

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Snapshot is what Validate compares between a new lake.db and the one in
// service.
type Snapshot struct {
	Rows     map[string]int
	RollYear int
	// Homes are single-building parcels in the engine's scope (a house type
	// code) or with no house type on record; Usable those
	// with above-grade sq ft and a building and land split for the roll year.
	Homes, Usable int
	// Extract: rows with an extract value for the year before, and how many of
	// them agree with GIS's final total for that year within $1.
	ExtractYear            int
	ExtractRows, ExtractOK int
}

// MinUsable is the least share of homes a build may have with sq ft and a
// building/land split: the spike's coverage kill criterion (85%; it measured
// 96.8% from GIS on 2026-12-08).
const MinUsable = 0.85

// Take reads a snapshot of a built lake.db.
func Take(ctx context.Context, db *sql.DB) (Snapshot, error) {
	s := Snapshot{Rows: map[string]int{}}
	for _, t := range Tables {
		var n int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+t).Scan(&n); err != nil {
			return s, err
		}
		s.Rows[t] = n
	}
	var ey sql.NullInt64
	if err := db.QueryRowContext(ctx, `SELECT roll_year, extract_year FROM lake_meta`).Scan(&s.RollYear, &ey); err != nil {
		return s, fmt.Errorf("lake_meta: %w", err)
	}
	s.ExtractYear = int(ey.Int64)
	err := db.QueryRowContext(ctx, `
SELECT COUNT(*), COALESCE(SUM(r.bldg_sf > 0 AND a.mailed_bldg > 0 AND a.mailed_land IS NOT NULL
                     AND abs(a.mailed_bldg + a.mailed_land - a.mailed) <= 1), 0)
FROM parcel p
JOIN res_char r ON r.pin = p.pin
LEFT JOIN assessment a ON a.pin = p.pin AND a.year = ?
WHERE (p.class GLOB '[0-9]*' OR p.class = '') AND r.num_cards = 1`, s.RollYear).Scan(&s.Homes, &s.Usable)
	if err != nil {
		return s, err
	}
	if s.ExtractYear > 0 {
		err = db.QueryRowContext(ctx, `
SELECT COUNT(*), COALESCE(SUM(abs(CAST(x.assess_total_assyr AS REAL) - a.board) <= 1), 0)
FROM raw_lake_extract x JOIN assessment a ON a.pin = replace(x.pin, '-', '') AND a.year = CAST(CAST(x.asmt_year AS REAL) AS INTEGER)
WHERE a.board > 0 AND CAST(x.assess_total_assyr AS REAL) > 0`).Scan(&s.ExtractRows, &s.ExtractOK)
		if err != nil {
			return s, err
		}
	}
	return s, nil
}

// Check lists why cur must not replace old (nil when it may). old is nil for
// a first build.
func Check(old *Snapshot, cur Snapshot, maxShrink float64) []string {
	var out []string
	for _, t := range []string{"parcel", "assessment", "res_char", "lake_meta"} {
		if cur.Rows[t] == 0 {
			out = append(out, t+" is empty")
		}
	}
	if cur.Homes == 0 || float64(cur.Usable) < MinUsable*float64(cur.Homes) {
		out = append(out, fmt.Sprintf("%d of %d homes have sq ft and a building/land split for %d, under %.0f%%",
			cur.Usable, cur.Homes, cur.RollYear, 100*MinUsable))
	}
	if cur.ExtractYear > 0 && cur.ExtractYear != cur.RollYear-1 {
		out = append(out, fmt.Sprintf("the Data Extract is for %d, not %d (the year before the GIS roll year %d): "+
			"load the newer extract or check the roll year", cur.ExtractYear, cur.RollYear-1, cur.RollYear))
	}
	// GIS's _taxyr and the extract's _assyr are the same final values (99.7%
	// in the spike): a low match means one of them isn't the year we think.
	if cur.ExtractRows > 0 && float64(cur.ExtractOK) < 0.95*float64(cur.ExtractRows) {
		out = append(out, fmt.Sprintf("only %d of %d extract values for %d match GIS's final values; is the roll year right?",
			cur.ExtractOK, cur.ExtractRows, cur.ExtractYear))
	}
	if old == nil {
		return out
	}
	if cur.RollYear < old.RollYear {
		out = append(out, fmt.Sprintf("roll year went back from %d to %d", old.RollYear, cur.RollYear))
	}
	for _, t := range []string{"parcel", "assessment", "res_char", "sale", "bor_appeal"} {
		if o := old.Rows[t]; o > 0 && float64(cur.Rows[t]) < (1-maxShrink)*float64(o) {
			out = append(out, fmt.Sprintf("%s shrank from %d to %d rows", t, o, cur.Rows[t]))
		}
	}
	return out
}

// Summary is a few lines for the operator.
func Summary(old *Snapshot, cur Snapshot) string {
	var b strings.Builder
	fmt.Fprintf(&b, "roll year %d; %d of %d homes usable (%.1f%%)\n", cur.RollYear, cur.Usable, cur.Homes,
		100*float64(cur.Usable)/float64(max(1, cur.Homes)))
	if cur.ExtractYear > 0 {
		fmt.Fprintf(&b, "Data Extract %d: %d of %d final values match GIS\n", cur.ExtractYear, cur.ExtractOK, cur.ExtractRows)
	} else {
		b.WriteString("no Data Extract loaded: no style, qualified sales or pre-Board values\n")
	}
	for _, t := range Tables {
		if old != nil {
			fmt.Fprintf(&b, "%-12s %9d -> %d\n", t, old.Rows[t], cur.Rows[t])
		} else {
			fmt.Fprintf(&b, "%-12s %9d\n", t, cur.Rows[t])
		}
	}
	return b.String()
}

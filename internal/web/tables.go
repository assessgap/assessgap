package web

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// ServingTables are the county tables the website reads, directly or through
// comps and search: the whole serving database. ops/deploy/sync-data.sh ships
// exactly these (assessgap db serving-tables), New checks them at startup,
// and TestServingDB serves a database holding only these. A new query on
// another table fails that test until the table is added here.
var ServingTables = []string{
	"parcel",         // search, township and neighborhood pages, the report
	"assessment",     // the report's values
	"res_char",       // the report's characteristics
	"sale",           // the report's sales
	"nbhd_bor_stats", // neighborhood appeal outcomes: report, township and neighborhood pages
	"exemption",      // the report's homeowner exemptions (comps.Exemptions)
	"tax_rate",       // with exemption
	"tax_year",       // with exemption
	"data_source",    // the exemptions' source and years
	"bor_appeal",     // /data's tables and CSVs
	"ccao_appeal",    // township pages' Assessor appeal outcomes
}

// OptionalServingTables are shipped with ServingTables, but a database
// without them still serves, and is healthy: what reads them shows less. A
// table read by code that must also run on a database synced before the
// table was shipped goes here.
var OptionalServingTables = []string{
	"condo_char", // search results' condo sizes and bedrooms (matchFacts)
}

// LakeServingTables are the tables Lake County's pages read, from lake.db
// (docs/design/multi-county.md); a Lake sync ships exactly these.
var LakeServingTables = []string{
	"parcel",     // search and the check's address
	"assessment", // the values
	"res_char",   // the characteristics
	"sale",       // the recent qualified sale
	"lake_meta",  // the roll year
}

// MissingTables lists the ServingTables db doesn't have, in ServingTables'
// order.
func MissingTables(ctx context.Context, db *sql.DB) ([]string, error) {
	return missingFrom(ctx, db, ServingTables)
}

// MissingLakeTables lists the LakeServingTables db doesn't have.
func MissingLakeTables(ctx context.Context, db *sql.DB) ([]string, error) {
	return missingFrom(ctx, db, LakeServingTables)
}

// missingFrom lists the tables of want that db doesn't have, in want's order.
func missingFrom(ctx context.Context, db *sql.DB, want []string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return nil, fmt.Errorf("listing tables: %w", err)
	}
	defer rows.Close()
	var have []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		have = append(have, n)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var missing []string
	for _, t := range want {
		if !slices.Contains(have, t) {
			missing = append(missing, t)
		}
	}
	return missing, nil
}

// unhealthy records a problem /healthz reports until the server restarts: a
// missing table, or startup work that failed.
func (s *Server) unhealthy(problem string) {
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	s.problems = append(s.problems, problem)
}

// health is /healthz's answer, from what startup recorded: no database work,
// so it stays fast. Background loading still in progress is healthy.
func (s *Server) health() []string {
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	return slices.Clone(s.problems)
}

// handleHealthz answers "ok", or 503 with one problem per line, so the
// deploy scripts' health check and scripts/smoke.sh stop on either.
func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if ps := s.health(); len(ps) > 0 {
		http.Error(w, strings.Join(ps, "\n"), http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok"))
}

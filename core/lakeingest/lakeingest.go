// Package lakeingest is Lake County, Illinois's data adapter: it fetches the
// county GIS parcel layer, optionally reads the county's Data Extract and the
// Board of Review's docket books, and builds lake.db's typed tables, the same
// ones core/ingest builds for Cook (docs/design/multi-county.md).
//
// Personal data never enters: the GIS fetch names its fields (no taxpayer
// name or mailing address, legal description or document number), the
// extract import keeps an allow-list of columns, and the docket parser reads
// no appellant or agent names.
package lakeingest

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/csv"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/assessgap/assessgap/core/ingest"
	"github.com/assessgap/assessgap/core/internal/arcgis"
	"github.com/assessgap/assessgap/core/store"
)

// Layer is the county GIS "Tax Parcel Information" layer.
const Layer = "https://maps.lakecountyil.gov/arcgis/rest/services/GISMapping/WABParcels/MapServer/12"

// Where selects land use 40, "Residential Improvements": the homes.
const Where = "land_use_code LIKE '40%'"

// RollYear is the year of the layer's current roll (its _assyr fields) as of
// RollYearAsOf; _taxyr is the year before. The layer names no year, so this
// is set by hand when the county rolls the layer forward (each summer), and
// Validate checks it against the Data Extract when one is loaded.
const (
	RollYear     = 2026
	RollYearAsOf = "2026-12-08"
)

// Fields are the only fields the fetch asks for. The situs (property)
// address is for search and display, as Cook's property addresses are. The
// layer's taxpayer name and address, legal description, document numbers
// and sale fields (unqualified: qualified sales come from the extract) are
// never requested.
var Fields = []string{
	"OBJECTID", "PIN", "TOWNSHIPNAME", "situs_addr_line_1", "situs_addr_city", "situs_addr_zip_legdat",
	"prop_class_pardat", "land_use_code", "nghbr_num",
	"assess_bldg_assyr", "assess_land_assyr", "assess_total_assyr",
	"assess_bldg_taxyr", "assess_land_taxyr", "assess_total_taxyr",
	"liv_sq_ft", "improve_year_built", "stories", "housetypecode", "bedroom_count", "full_baths", "half_baths",
	"const_type", "central_air", "qual_grade", "condition", "multi_bldg", "lot_area_sf",
	"INSIDE_X", "INSIDE_Y",
}

// Raw page directories under a raw dir, loaded into raw_<name>.
const (
	GIS     = "lake_gis"
	Meta    = "lake_meta"
	Extract = "lake_extract"
	Docket  = "lake_docket"
)

// County is Lake's key in the build record (store.BuildInfo).
const County = "il/lake"

// Tables are the typed tables Build creates. It also records the build in
// store.BuildInfoTable, which isn't a county table.
var Tables = []string{"parcel", "assessment", "res_char", "sale", "bor_appeal", "lake_meta"}

//go:embed lake.sql
var buildSQL string

// FetchOptions bound a fetch: the county asks for no limits, but the layer is
// a shared public service.
type FetchOptions struct {
	RollYear    int
	MaxRequests int
	Delay       time.Duration
	Log         func(string, ...any)
}

// Fetch downloads the layer's homes into rawDir/lake_gis and records the
// fetch in rawDir/lake_meta. It returns the requests made.
func Fetch(ctx context.Context, rawDir string, o FetchOptions) (int, error) {
	c := &arcgis.Client{
		Layer: Layer, HTTP: &http.Client{Timeout: 2 * time.Minute}, UserAgent: "assessgap (github.com/assessgap/assessgap)",
		PageSize: 1000, Delay: o.Delay, MaxRequests: o.MaxRequests, Log: o.Log,
	}
	dir := filepath.Join(rawDir, GIS)
	if _, err := os.Stat(dir); err == nil {
		return 0, fmt.Errorf("%s exists: fetch into a fresh raw directory", dir)
	}
	n, err := c.Fetch(ctx, Where, Fields, "OBJECTID", dir)
	if err != nil {
		return c.Requests(), err
	}
	o.Log("%s: %d rows in %d requests", GIS, n, c.Requests())
	return c.Requests(), writeCSV(filepath.Join(rawDir, Meta, "page-0000.csv"), []string{"roll_year", "fetched", "requests"},
		[][]string{{strconv.Itoa(o.RollYear), time.Now().UTC().Format(time.DateOnly), strconv.Itoa(c.Requests())}})
}

// Load replaces raw_lake_* in db with the pages under rawDir. The GIS pages
// and the fetch record are required; the extract and docket pages (the test
// fixture's) are loaded when present.
func Load(db *sql.DB, rawDir string, log func(string, ...any)) error {
	for _, name := range []string{GIS, Meta, Extract, Docket} {
		dir := filepath.Join(rawDir, name)
		if _, err := os.Stat(dir); err != nil && (name == Extract || name == Docket) {
			continue
		}
		if _, err := store.LoadRaw(db, name, dir, log); err != nil {
			return fmt.Errorf("load %s: %w", name, err)
		}
	}
	return nil
}

// Build turns the raw_lake_* tables into the typed tables, then records the
// build (store.StampBuild). Idempotent.
func Build(ctx context.Context, db *sql.DB, log func(string, ...any)) error {
	// An extract imported before the column list grew gets the new columns
	// (empty), so lake.sql can read them.
	ok, err := addExtractColumns(ctx, db)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("raw_lake_extract's columns aren't the ones the build reads: import the Data Extracts again (db import-lake-extract)")
	}
	for _, stmt := range ingest.SplitSQL(buildSQL) {
		t := time.Now()
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("%w\n--- statement ---\n%s", err, stmt)
		}
		if d := time.Since(t); d > time.Second {
			log("%-60.60s %s", firstLine(stmt), d.Round(time.Millisecond))
		}
	}
	b, err := store.StampBuild(ctx, db, County)
	if err != nil {
		return err
	}
	log("build %s: %s, %d–%d", b.ID, b.County, b.FirstYear, b.LastYear)
	return nil
}

func firstLine(s string) string {
	for i, r := range s {
		if r == '\n' {
			return s[:i]
		}
	}
	return s
}

func writeCSV(path string, header []string, rows [][]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	if err := w.Write(header); err != nil {
		f.Close()
		return err
	}
	if err := w.WriteAll(rows); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

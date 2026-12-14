package ingest

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/assessgap/assessgap/core/internal/socrata"
)

// PTAXSIM is the Assessor's tax-bill database (github.com/ccao-data/ptaxsim),
// one SQLite file on the Assessor's public S3 bucket, updated once a year
// after bills go out. It isn't a Socrata dataset: ImportPTAXSIM copies the
// few columns we use from a downloaded file into raw_ptaxsim_* tables, and
// build.sql types them like any other raw table. The fixture keeps the same
// raw tables as CSV pages.
//
// Only the homeowner exemption is copied. The senior, senior freeze,
// disabled persons and veterans exemptions reveal a household's age,
// disability or service, so they never enter our database
// (docs/dev/2026-11-28-exemptions.md).
var PTAXSIM = []socrata.Dataset{
	{Name: "ptaxsim_pin"},
	{Name: "ptaxsim_tax_code"},
	{Name: "ptaxsim_eq_factor"},
	{Name: "ptaxsim_source"},
}

// PTAXSIMURL is where the database is downloaded from; the version is part of
// the file name (ptaxsim-2025.0.0.db.bz2). The current link is in the README.
const PTAXSIMURL = "https://github.com/ccao-data/ptaxsim#database-installation"

// PTAXSIMFirstYear is the first tax year copied: the Certificate of Error
// window starts at 2022 (comps.CertificateOfError), and 2021 is kept because
// the Assessor's application forms still list it.
const PTAXSIMFirstYear = 2021

// ptaxsimCopy fills the raw tables from the attached database "src". Rows are
// residential (class 2xx) PINs from PTAXSIMFirstYear on; the homeowner
// exemption applies only to residences.
var ptaxsimCopy = []string{
	`DROP TABLE IF EXISTS raw_ptaxsim_pin`,
	`CREATE TABLE raw_ptaxsim_pin AS
	 SELECT pin, year, tax_code_num, av_clerk, exe_homeowner FROM src.pin
	 WHERE year >= ? AND class LIKE '2%'`,
	`DROP TABLE IF EXISTS raw_ptaxsim_tax_code`,
	`CREATE TABLE raw_ptaxsim_tax_code AS
	 SELECT DISTINCT year, tax_code_num, tax_code_rate FROM src.tax_code WHERE year >= ?`,
	`DROP TABLE IF EXISTS raw_ptaxsim_eq_factor`,
	`CREATE TABLE raw_ptaxsim_eq_factor AS SELECT year, eq_factor_final FROM src.eq_factor WHERE year >= ?`,
}

// ImportPTAXSIM copies what we use from the PTAXSIM database at path (opened
// read-only) into db's raw_ptaxsim_* tables, recording its version, the
// download date (YYYY-MM-DD) and how many rows PTAXSIM itself has for our
// filter. It fails if the copy's row count or year range differs from that.
func ImportPTAXSIM(ctx context.Context, db *sql.DB, path, downloaded string, log func(string, ...any)) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	// One connection, so ATTACH applies to every statement below.
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, `ATTACH ? AS src`, "file:"+abs+"?mode=ro"); err != nil {
		return fmt.Errorf("ptaxsim: open %s: %w", path, err)
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), `DETACH src`) }()

	var version, created, url string
	var lastYear int
	if err := conn.QueryRowContext(ctx, `SELECT db_version, created_at, source_url_database, data_year_max FROM src.metadata`).
		Scan(&version, &created, &url, &lastYear); err != nil {
		return fmt.Errorf("ptaxsim: metadata: %w", err)
	}
	var want, wantFirst, wantLast int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(MIN(year), 0), COALESCE(MAX(year), 0) FROM src.pin
		WHERE year >= ? AND class LIKE '2%'`, PTAXSIMFirstYear).Scan(&want, &wantFirst, &wantLast); err != nil {
		return fmt.Errorf("ptaxsim: count: %w", err)
	}
	if wantFirst != PTAXSIMFirstYear || wantLast != lastYear {
		return fmt.Errorf("ptaxsim %s: pin rows cover %d–%d, want %d–%d (metadata data_year_max)",
			version, wantFirst, wantLast, PTAXSIMFirstYear, lastYear)
	}
	for _, stmt := range ptaxsimCopy {
		var args []any
		if strings.Contains(stmt, "?") {
			args = append(args, PTAXSIMFirstYear)
		}
		if _, err := conn.ExecContext(ctx, stmt, args...); err != nil {
			return fmt.Errorf("ptaxsim: %w\n%s", err, stmt)
		}
	}
	var got, first, last int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*), MIN(year), MAX(year) FROM raw_ptaxsim_pin`).Scan(&got, &first, &last); err != nil {
		return err
	}
	if got != want || first != wantFirst || last != wantLast {
		return fmt.Errorf("ptaxsim %s: copied %d rows for %d–%d, PTAXSIM has %d for %d–%d", version, got, first, last, want, wantFirst, wantLast)
	}
	for _, stmt := range []string{
		`DROP TABLE IF EXISTS raw_ptaxsim_source`,
		`CREATE TABLE raw_ptaxsim_source (db_version, created_at, downloaded, url, first_year, last_year, pin_rows)`,
	} {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO raw_ptaxsim_source VALUES (?, ?, ?, ?, ?, ?, ?)`,
		version, created, downloaded, url, first, last, got); err != nil {
		return err
	}
	log("ptaxsim %s (created %s, downloaded %s): %d rows for %d–%d", version, created, downloaded, got, first, last)
	return nil
}

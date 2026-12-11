// Command fixture extracts the frozen test fixture in testdata/fixture from a
// full county database built by "assessgap db sync".
//
// It opens the source database read-only and, for every ingested dataset,
// writes the columns build.sql reads (ingest.Columns) for every PIN in the
// chosen Assessor neighborhoods, sorted, as one CSV page per dataset. Tests
// load those pages with the same code as a real build (store.LoadRaw, then
// ingest.Build), so the fixture exercises build.sql too.
//
//	go run ./tools/fixture -src data/cook.db -out testdata/fixture -nbhd 27080,39082,71280
//
// With -ptaxsim, it also writes the PTAXSIM raw tables (ingest.PTAXSIM) for
// the same PINs from a database "assessgap db ptaxsim" loaded; -only limits
// the output to the named datasets, so adding one leaves the others as they are:
//
//	go run ./tools/fixture -src data/cook.db -ptaxsim data/ptaxsim/raw.db -only ptaxsim_pin,ptaxsim_tax_code,ptaxsim_eq_factor,ptaxsim_source
//
// A rebuild changes the goldens; see testdata/README.md.
package main

import (
	"database/sql"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/assessgap/assessgap/internal/address"
	"github.com/assessgap/assessgap/internal/ingest"
	"github.com/assessgap/assessgap/internal/store"
)

// scrub replaces columns that can hold a person's name. Nothing in build.sql
// or the engine reads their content, so a placeholder keeps the row shape.
var scrub = map[string]map[string]string{
	"ccao_appeals": {"agent_name": "AGENT"}, // attorney or agent names
}

// mailColumns are the addresses dataset's mailing columns, which ingest.Units
// reads from a full download (ingest.Columns leaves them out, for live mode).
var mailColumns = []string{"mail_address_full", "mail_address_city_name"}

// fixtureColumns are the columns the fixture keeps of a dataset:
// ingest.Columns, and for addresses the mailing columns, rewritten by
// mailOnlyUnit.
func fixtureColumns(name string) []string {
	cols := ingest.Columns[name]
	if name == "addresses" {
		cols = append(cols[:len(cols):len(cols)], mailColumns...)
	}
	return cols
}

// condoPINs are the source's condo PINs (class 299, ingest.Units' class),
// read by main: only their mailing units are kept.
var condoPINs = map[string]bool{}

// mailOnlyUnit rewrites an address row's mailing columns (cols) so the
// fixture holds no owner's mailing address: for a condo whose mailing address
// is the property's own street and city plus a unit (address.MailUnit), the
// property street and "UNIT" and that unit, which builds the same
// parcel.unit; otherwise empty.
func mailOnlyUnit(cols, rec []string) {
	at := map[string]int{}
	for i, c := range cols {
		at[c] = i
	}
	mail, mailCity := at["mail_address_full"], at["mail_address_city_name"]
	if mail == 0 || mailCity == 0 {
		return
	}
	street, own := address.Split(rec[at["prop_address_full"]])
	city := rec[at["prop_address_city_name"]]
	u := ""
	if own == "" && condoPINs[rec[at["pin"]]] {
		u = address.MailUnit(street, city, rec[mail], rec[mailCity])
	}
	rec[mail], rec[mailCity] = "", ""
	if u != "" {
		rec[mail], rec[mailCity] = street+" UNIT "+u, city
	}
}

// loadCondoPINs fills condoPINs with the fixture PINs (pinsSQL) of class 299.
func loadCondoPINs(db *sql.DB, pinsSQL string) error {
	rows, err := db.Query(`SELECT DISTINCT pin FROM raw_parcel_universe WHERE class = '299' AND pin IN (` + pinsSQL + `)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return err
		}
		condoPINs[p] = true
	}
	return rows.Err()
}

var nbhdRe = regexp.MustCompile(`^[0-9]{5}$`)

func main() {
	src := flag.String("src", "data/cook.db", "full county database (opened read-only)")
	out := flag.String("out", "testdata/fixture", "output directory")
	nbhds := flag.String("nbhd", "27080,39082,71280", "comma-separated Assessor neighborhood codes")
	ptaxsim := flag.String("ptaxsim", "", "database holding raw_ptaxsim_* tables (from assessgap db ptaxsim), opened read-only")
	only := flag.String("only", "", "comma-separated datasets to write (default: all)")
	flag.Parse()
	log.SetFlags(0)

	codes := strings.Split(*nbhds, ",")
	for _, c := range codes {
		if !nbhdRe.MatchString(c) {
			log.Fatalf("fixture: neighborhood %q is not 5 digits", c)
		}
	}
	db, err := store.OpenReadOnly(*src)
	if err != nil {
		log.Fatalf("fixture: %v", err)
	}
	defer db.Close()

	in := "('" + strings.Join(codes, "','") + "')"
	pins := "SELECT pin FROM raw_parcel_universe WHERE nbhd_code IN " + in +
		" UNION SELECT pin FROM raw_assessed_values WHERE nbhd IN " + in

	if err := loadCondoPINs(db, pins); err != nil {
		log.Fatalf("fixture: %v", err)
	}

	sets := ingest.Datasets
	if *ptaxsim != "" {
		db.SetMaxOpenConns(1) // ATTACH is per connection
		if _, err := db.Exec(`ATTACH ? AS pt`, "file:"+*ptaxsim+"?mode=ro"); err != nil {
			log.Fatalf("fixture: %v", err)
		}
		sets = append(sets[:len(sets):len(sets)], ingest.PTAXSIM...)
	}
	want := map[string]bool{}
	for _, n := range strings.Split(*only, ",") {
		if n != "" {
			want[n] = true
		}
	}
	names := make([]string, 0, len(sets))
	for _, d := range sets {
		if len(want) == 0 || want[d.Name] {
			names = append(names, d.Name)
		}
	}
	if len(names) < len(want) {
		log.Fatalf("fixture: -only names a dataset that isn't available: %s", *only)
	}
	sort.Strings(names)
	for _, name := range names {
		q, err := query(name, pins)
		if err != nil {
			log.Fatalf("fixture: %s: %v", name, err)
		}
		n, err := extract(db, name, q, filepath.Join(*out, name))
		if err != nil {
			log.Fatalf("fixture: %s: %v", name, err)
		}
		log.Printf("%-16s %7d rows", name, n)
	}
}

// query selects a dataset's rows for the fixture PINs (pinsSQL), ordered by
// every column so the output is stable. PTAXSIM's tax codes and equalizers
// aren't per PIN: the fixture keeps the codes its PINs use and every year.
// Its source row keeps PTAXSIM's version and dates, with the row count of the
// fixture's slice, so refresh's drift check holds on the fixture too.
func query(name, pinsSQL string) (string, error) {
	cols := fixtureColumns(name)
	order := make([]string, len(cols))
	for i := range cols {
		order[i] = fmt.Sprint(i + 1)
	}
	sel := `"` + strings.Join(cols, `", "`) + `"`
	by := " ORDER BY " + strings.Join(order, ", ")
	pinRows := `SELECT * FROM pt.raw_ptaxsim_pin WHERE pin IN (` + pinsSQL + `)`
	switch name {
	case "ptaxsim_pin":
		return `SELECT ` + sel + ` FROM (` + pinRows + `)` + by, nil
	case "ptaxsim_tax_code":
		return `SELECT ` + sel + ` FROM pt.raw_ptaxsim_tax_code WHERE (year, tax_code_num) IN (SELECT year, tax_code_num FROM (` +
			pinRows + `))` + by, nil
	case "ptaxsim_eq_factor":
		return `SELECT ` + sel + ` FROM pt.raw_ptaxsim_eq_factor` + by, nil
	case "ptaxsim_source":
		return `SELECT db_version, created_at, downloaded, url, first_year, last_year, (SELECT COUNT(*) FROM (` + pinRows +
			`)) FROM pt.raw_ptaxsim_source`, nil
	}
	if _, ok := ingest.Columns[name]; !ok {
		return "", fmt.Errorf("no columns for %s", name)
	}
	return fmt.Sprintf(`SELECT %s FROM raw_%s WHERE pin IN (%s)%s`, sel, name, pinsSQL, by), nil
}

// extract writes dir/page-00000.csv with the rows query q returns, under
// the dataset's column names.
func extract(db *sql.DB, name, q, dir string) (int, error) {
	cols := fixtureColumns(name)
	rows, err := db.Query(q)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	f, err := os.Create(filepath.Join(dir, "page-00000.csv"))
	if err != nil {
		return 0, err
	}
	w := csv.NewWriter(f)
	if err := w.Write(cols); err != nil {
		f.Close()
		return 0, err
	}
	vals := make([]sql.NullString, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	rec := make([]string, len(cols))
	n := 0
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			f.Close()
			return n, err
		}
		for i, v := range vals {
			rec[i] = v.String
			if r, ok := scrub[name][cols[i]]; ok && v.String != "" {
				rec[i] = r
			}
		}
		if name == "addresses" {
			mailOnlyUnit(cols, rec)
		}
		if err := w.Write(rec); err != nil {
			f.Close()
			return n, err
		}
		n++
	}
	if err := rows.Err(); err != nil {
		f.Close()
		return n, err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return n, err
	}
	return n, f.Close()
}

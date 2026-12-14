// Command consumer is a second app built on AssessGap's core packages alone:
// it opens a county database, compares one home with similar homes and can
// write the home's evidence report. It imports nothing from the site
// (internal/, the website, its languages or email), and scripts/check.sh
// builds and tests it to keep that true (docs/dev/core-package.md).
//
//	go run . -db ../../data/cook.db -pdf report.pdf 13331030130000
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/assessgap/assessgap/core/comps"
	"github.com/assessgap/assessgap/core/county"
	"github.com/assessgap/assessgap/core/format"
	"github.com/assessgap/assessgap/core/packet"
	"github.com/assessgap/assessgap/core/store"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "consumer:", err)
		os.Exit(1)
	}
}

func run(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("consumer", flag.ContinueOnError)
	dbPath := fs.String("db", "data/cook.db", "county database, built by the assessgap command")
	countyID := fs.String("county", "cook", "the database's county: "+countyIDs())
	pdf := fs.String("pdf", "", "write the home's evidence report (Cook County) to this file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	c := profile(*countyID)
	if c == nil {
		return fmt.Errorf("unknown county %q (want %s)", *countyID, countyIDs())
	}
	pin, ok := c.PIN.Parse(fs.Arg(0))
	if !ok {
		return fmt.Errorf("%q isn't a %s PIN", fs.Arg(0), c.Name)
	}
	db, err := store.OpenReadOnly(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	r, err := compare(context.Background(), db, c, pin)
	if err != nil {
		return err
	}
	summarize(w, c, r)
	if *pdf == "" {
		return nil
	}
	if c.ID != county.Cook.ID {
		return errors.New("-pdf: the core renders Cook County's evidence report; other counties need their own packet.County")
	}
	if !packet.Available(r) {
		return errors.New("-pdf: no evidence report for this home")
	}
	f, err := os.Create(*pdf)
	if err != nil {
		return err
	}
	if err := packet.Render(f, r, time.Now()); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// compare is the whole comparison: the county's scheme on its database.
func compare(ctx context.Context, db *sql.DB, c *county.Profile, pin string) (*comps.Report, error) {
	return comps.NewFor(db, c.Scheme).Report(ctx, pin, 0)
}

// summarize writes the figures a second app would show: the home's building
// AV per sq ft, the similar homes' median and the closest of them.
func summarize(w io.Writer, c *county.Profile, r *comps.Report) {
	fmt.Fprintf(w, "PIN %s, %s, tax year %d\n", c.PIN.Format(r.PIN), c.Name, r.Year)
	if r.Unsupported != "" || r.Stats == nil {
		fmt.Fprintln(w, "not compared:", r.Unsupported)
		return
	}
	fmt.Fprintf(w, "building AV per sq ft: %s; median of %d similar homes: %s\n",
		format.PerSF(r.Stats.SubjectBldgAVPerSF), r.Stats.NumComps, format.PerSF(r.Stats.MedianBldgAVPerSF))
	for _, h := range packet.Closest(r) {
		fmt.Fprintf(w, "  %s  %s\n", c.PIN.Format(h.PIN), format.PerSF(h.BldgAVPerSF))
	}
}

func profile(id string) *county.Profile {
	for _, c := range county.Counties {
		if c.ID == id {
			return c
		}
	}
	return nil
}

func countyIDs() string {
	s := ""
	for i, c := range county.Counties {
		if i > 0 {
			s += ", "
		}
		s += c.ID
	}
	return s
}

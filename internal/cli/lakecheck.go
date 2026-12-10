package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/county"
	"github.com/assessgap/assessgap/internal/format"
	"github.com/assessgap/assessgap/internal/search"
)

// runLakeCheck is "check" for Lake County: its own database and scheme. Lake
// is hidden until launch (docs/design/multi-county.md), so it has its own
// command rather than a flag on Cook's.
func runLakeCheck(ctx context.Context, env *Env, args []string) error {
	fs := newFlags(env, "lake-check", "[-db path] [-year N] [-json] <PIN-or-address>")
	db := fs.String("db", DefaultLakeDB, "Lake County database")
	year := fs.Int("year", 0, "assessment year (default: the latest with an assessed value)")
	asJSON := fs.Bool("json", false, "print the full report as JSON")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	q := joinArgs(pos)
	if q == "" {
		fs.Usage()
		return errUsage
	}
	conn, err := openCounty(*db)
	if err != nil {
		return err
	}
	defer conn.Close()
	pin, ok := county.Lake.PIN.Parse(q)
	if !ok {
		ms, err := search.Find(ctx, conn, q)
		switch {
		case err != nil:
			return err
		case len(ms) == 1:
			pin = ms[0].PIN
		default:
			if m, ok := search.Exact(q, ms); ok {
				pin = m.PIN
			} else {
				return &exitError{1, fmt.Sprintf("%d Lake County properties match %q; run again with a 10-digit PIN", len(ms), q)}
			}
		}
	}
	r, err := comps.NewFor(conn, comps.Lake).Report(ctx, pin, *year)
	if errors.Is(err, comps.ErrNotFound) {
		return fmt.Errorf("PIN %s has no assessed value on record", county.Lake.PIN.Format(pin))
	}
	if err != nil {
		return err
	}
	if *asJSON {
		enc := json.NewEncoder(env.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	return writeLakeText(env.Stdout, r)
}

// writeLakeText prints a short Lake report for a terminal: the figures, the
// engine's sentences and the homes to cite, nothing Cook-only.
func writeLakeText(w io.Writer, r *comps.Report) error {
	p := &printer{w: w}
	p.line("%s, %s", format.TitleCase(r.Address), format.TitleCase(r.City))
	p.line("PIN %s · %s Township · %d assessment (%s)", county.Lake.PIN.Format(r.PIN), r.Township, r.Year, r.AVStage)
	if r.Unsupported != "" {
		p.line(r.Unsupported)
		p.line(r.Disclaimer)
		return p.err
	}
	for _, s := range r.Reasons {
		p.line("%s", s)
	}
	if len(r.Evidence) > 0 {
		p.line("")
		p.line("Similar homes assessed lower per sq ft:")
		for _, c := range r.Evidence {
			p.line("  %s  %s  %s/sq ft  %s", county.Lake.PIN.Format(c.PIN), format.TitleCase(c.Address), format.PerSF(c.BldgAVPerSF), c.Differences)
		}
	}
	if s := r.RecentSale; s != nil {
		p.line("")
		p.line("Sold for %s on %s (a sale the county marks qualified).", format.Money(s.Price), format.LongISODate(s.Date))
	}
	p.line("")
	p.line("%s", comps.LakeLandNote)
	p.line("%s", r.Disclaimer)
	return p.err
}

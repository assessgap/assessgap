// Command methodfigs reads the committed backtest outputs under docs/dev and
// writes the figures the /methodology page shows, as one JSON file the
// website embeds. No figure on that page is typed by hand: after a new
// backtest is committed, point the paths below at it and rerun this. Its test
// fails if the JSON and the outputs disagree.
//
//	go run ./tools/methodfigs           # writes internal/web/methodology.json
//	go run ./tools/methodfigs -check    # exits 1 if that file is stale
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Sources are the committed outputs, relative to the repository root.
type Sources struct {
	HoldoutBacktest string `json:"holdout_backtest"` // assessgap backtest -years 2025
	TuningBacktest  string `json:"tuning_backtest"`  // assessgap backtest -years 2023,2024
	HoldoutAUC      string `json:"holdout_auc"`      // tools/tune holdout: today's rule on the holdout year's records and on today's
	PreviousAUC     string `json:"previous_auc"`     // tools/tune holdout of 2026-11-26: today's rule against the one before
	FlagsTuning     string `json:"flags_tuning"`     // tools/tune onfile
	FlagsHoldout    string `json:"flags_holdout"`    // tools/tune onfile -holdout
}

var sources = Sources{
	HoldoutBacktest: "docs/dev/tune-2026-12-02/backtest-2025.txt",
	TuningBacktest:  "docs/dev/tune-2026-12-02/backtest-2023-24.txt",
	HoldoutAUC:      "docs/dev/tune-2026-12-02/holdout/holdout.md",
	PreviousAUC:     "docs/dev/tune-2026-11-26/holdout.md",
	FlagsTuning:     "docs/dev/onfile-2026-11-30/tune-2023-24.md",
	FlagsHoldout:    "docs/dev/onfile-2026-11-30/holdout-2025.md",
}

const outFile = "internal/web/methodology.json"

func main() {
	check := flag.Bool("check", false, "compare with the committed file instead of writing it")
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if err := run(*root, *check); err != nil {
		fmt.Fprintln(os.Stderr, "methodfigs:", err)
		os.Exit(1)
	}
}

func run(root string, check bool) error {
	f, err := load(root, sources)
	if err != nil {
		return err
	}
	b, err := encode(f)
	if err != nil {
		return err
	}
	path := filepath.Join(root, outFile)
	if !check {
		return os.WriteFile(path, b, 0o644)
	}
	old, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(old, b) {
		return fmt.Errorf("%s is stale: run go run ./tools/methodfigs", outFile)
	}
	return nil
}

// Figures is the JSON the website embeds (internal/web/methodology.go reads
// the same fields). Rates are percents as the outputs print them, to one
// decimal; AUCs to four decimals.
type Figures struct {
	Note        string     `json:"_note"`
	Sources     Sources    `json:"sources"`
	TuningYears []int      `json:"tuning_years"`
	HoldoutYear int        `json:"holdout_year"`
	TuningPINs  int        `json:"tuning_pin_years"`  // in-scope appeals (PIN-years), tuning years
	HoldoutPINs int        `json:"holdout_pin_years"` // and the holdout year
	AUC         []AUC      `json:"auc"`
	Groups      []Group    `json:"groups"`
	Offered     Offered    `json:"evidence_offered"`
	FlagBase    [2]float64 `json:"flag_base_rate"` // self-filed reduction rate, tuning and holdout
	Flags       []Flag     `json:"flags"`
}

// AUC is one filer type's AUC for today's rule. Rank is the holdout year
// scored on that year's characteristic records, with its 95% interval: the
// figure the site states. Latest is the same appeals scored on today's
// records, as published before 2026-12-02. Previous and the gain's interval
// are the 2026-11-26 comparison with the method used before (on today's
// records). TuningRank is the tuning years, each on its own records.
type AUC struct {
	Filer      string  `json:"filer"` // "pro se" or "attorney"
	N          int     `json:"n"`
	Rank       float64 `json:"rank"`
	RankLow    float64 `json:"rank_ci_low"`
	RankHigh   float64 `json:"rank_ci_high"`
	Latest     float64 `json:"latest_records"`
	Previous   float64 `json:"previous"`
	GainLow    float64 `json:"gain_ci_low"`
	GainHigh   float64 `json:"gain_ci_high"`
	TuningN    int     `json:"tuning_n"`
	TuningRank float64 `json:"tuning_rank"`
}

// Group is one of the five groups the reports quote, in comps.Group order.
type Group struct {
	Label          string  `json:"label"` // the row label in the backtest output
	ProSeN         int     `json:"pro_se_n"`
	ProSeWin       float64 `json:"pro_se_win"`
	AttorneyN      int     `json:"attorney_n"`
	AttorneyWin    float64 `json:"attorney_win"`
	TuningProSeN   int     `json:"tuning_pro_se_n"`
	TuningProSeWin float64 `json:"tuning_pro_se_win"`
}

// Offered counts the holdout year's self-filed appeals and those whose
// guided check goes on to the filing steps (the two upper tiers).
type Offered struct {
	ProSeN   int `json:"pro_se_n"`
	OfferedN int `json:"offered_n"`
}

// Flag is one of the report's please-verify checks, self-filed appeals.
type Flag struct {
	Key     string     `json:"key"` // comps.Flag.Field
	Tuning  FlagResult `json:"tuning"`
	Holdout FlagResult `json:"holdout"`
}

// FlagResult is one row of a flag table.
type FlagResult struct {
	Flagged     int     `json:"flagged"`
	FlaggedRate float64 `json:"flagged_rate"`
	OtherRate   float64 `json:"unflagged_rate"`
	Lift        float64 `json:"lift"`
}

// groupLabels are the backtest's row labels for comps.Group 0–4.
var groupLabels = []string{
	">= +1%, >= 3/4 lower",
	">= +1%, < 3/4 lower",
	"in line (±1%)",
	"< -1%, >= 1/4 lower",
	"< -1%, < 1/4 lower",
}

// flagRows maps the flag tables' rows for the checks reports run to
// comps.Flag.Field: "now:" are the checks before 2026-11-30, "shipped:" the
// ones that run added (the engine's own comps.DataFlags in both cases).
var flagRows = []struct{ row, key string }{
	{"now: bldg_sf", "bldg_sf"},
	{"now: beds > rooms", "beds"},
	{"now: no full bath", "fbath"},
	{"now: year built", "yrblt"},
	{"now: land rate", "land"},
	{"shipped: baths", "baths"},
	{"shipped: bsmt_fin", "bsmt_fin"},
	{"shipped: air", "air"},
}

func load(root string, src Sources) (Figures, error) {
	read := func(p string) (string, error) {
		b, err := os.ReadFile(filepath.Join(root, p))
		return string(b), err
	}
	f := Figures{Note: "Generated by go run ./tools/methodfigs from the files in sources. Do not edit by hand.", Sources: src}
	var errs []error
	fail := func(file string, err error) {
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", file, err))
		}
	}

	hold, err := read(src.HoldoutBacktest)
	fail(src.HoldoutBacktest, err)
	tune, err := read(src.TuningBacktest)
	fail(src.TuningBacktest, err)
	auc, err := read(src.HoldoutAUC)
	fail(src.HoldoutAUC, err)
	prev, err := read(src.PreviousAUC)
	fail(src.PreviousAUC, err)
	ft, err := read(src.FlagsTuning)
	fail(src.FlagsTuning, err)
	fh, err := read(src.FlagsHoldout)
	fail(src.FlagsHoldout, err)
	if len(errs) > 0 {
		return f, errors.Join(errs...)
	}

	var years []int
	years, f.HoldoutPINs, err = inScope(hold)
	fail(src.HoldoutBacktest, err)
	if len(years) == 1 {
		f.HoldoutYear = years[0]
	} else if err == nil {
		fail(src.HoldoutBacktest, fmt.Errorf("holdout covers %v, want one year", years))
	}
	f.TuningYears, f.TuningPINs, err = inScope(tune)
	fail(src.TuningBacktest, err)

	f.Groups, err = groups(hold, tune)
	fail(src.HoldoutBacktest+", "+src.TuningBacktest, err)
	f.Offered, err = offered(hold, f.HoldoutYear)
	fail(src.HoldoutBacktest, err)
	f.AUC, err = aucs(hold, tune, auc, prev)
	fail(src.HoldoutAUC+", "+src.PreviousAUC, err)

	var tr, hr map[string]FlagResult
	f.FlagBase[0], tr, err = flagTable(ft)
	fail(src.FlagsTuning, err)
	f.FlagBase[1], hr, err = flagTable(fh)
	fail(src.FlagsHoldout, err)
	for _, r := range flagRows {
		t, ok1 := tr[r.row]
		h, ok2 := hr[r.row]
		if !ok1 || !ok2 {
			fail(src.FlagsTuning+", "+src.FlagsHoldout, fmt.Errorf("row %q missing", r.row))
			continue
		}
		f.Flags = append(f.Flags, Flag{Key: r.key, Tuning: t, Holdout: h})
	}
	return f, errors.Join(errs...)
}

func encode(f Figures) ([]byte, error) {
	// Unescaped, so the row labels read as they do in the outputs ("< -1%").
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// inScope reads "in-scope BOR appeals (PIN-years) 2023,2024: 368881".
func inScope(s string) ([]int, int, error) {
	const prefix = "in-scope BOR appeals (PIN-years) "
	for _, line := range strings.Split(s, "\n") {
		rest, ok := strings.CutPrefix(line, prefix)
		if !ok {
			continue
		}
		ys, n, ok := strings.Cut(rest, ": ")
		if !ok {
			break
		}
		var years []int
		for _, y := range strings.Split(ys, ",") {
			v, err := strconv.Atoi(y)
			if err != nil {
				return nil, 0, fmt.Errorf("years %q: %w", ys, err)
			}
			years = append(years, v)
		}
		total, err := strconv.Atoi(n)
		return years, total, err
	}
	return nil, 0, errors.New("no in-scope count line")
}

// table returns the cells of the first markdown table after the line that
// starts with heading, without its header and separator rows.
func table(s, heading string) ([][]string, error) {
	lines := strings.Split(s, "\n")
	start := -1
	for i, l := range lines {
		if strings.HasPrefix(l, heading) {
			start = i
			break
		}
	}
	if start < 0 {
		return nil, fmt.Errorf("heading %q not found", heading)
	}
	var rows [][]string
	seen := 0
	for _, l := range lines[start+1:] {
		if !strings.HasPrefix(l, "|") {
			if seen > 0 {
				break
			}
			continue
		}
		seen++
		if seen <= 2 { // header and separator
			continue
		}
		cells := strings.Split(strings.Trim(l, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		rows = append(rows, cells)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no table after %q", heading)
	}
	return rows, nil
}

// cells parses a row's cells: d an integer, p a percent ("92.2%"), f a
// number, and n an integer before a space ("3064 (2.7%)"); "-" skips one.
func cells(row []string, kinds string, out ...any) error {
	if len(row) < len(kinds) {
		return fmt.Errorf("row %v: want %d cells", row, len(kinds))
	}
	j := 0
	for i, k := range kinds {
		c := row[i]
		var err error
		switch k {
		case '-':
			continue
		case 'd':
			*out[j].(*int), err = strconv.Atoi(c)
		case 'n':
			first, _, _ := strings.Cut(c, " ")
			*out[j].(*int), err = strconv.Atoi(first)
		case 'p':
			*out[j].(*float64), err = strconv.ParseFloat(strings.TrimSuffix(c, "%"), 64)
			if err == nil && !strings.HasSuffix(c, "%") {
				err = fmt.Errorf("%q is not a percent", c)
			}
		case 'f':
			*out[j].(*float64), err = strconv.ParseFloat(c, 64)
		}
		if err != nil {
			return fmt.Errorf("row %q, cell %d: %w", row[0], i+1, err)
		}
		j++
	}
	return nil
}

const groupsHeading = "**By the report's groups"

func groups(hold, tune string) ([]Group, error) {
	h, err := table(hold, groupsHeading)
	if err != nil {
		return nil, err
	}
	t, err := table(tune, groupsHeading)
	if err != nil {
		return nil, err
	}
	byLabel := func(rows [][]string, label string) []string {
		for _, r := range rows {
			if r[0] == label {
				return r
			}
		}
		return nil
	}
	var out []Group
	for _, label := range groupLabels {
		hr, tr := byLabel(h, label), byLabel(t, label)
		if hr == nil || tr == nil {
			return nil, fmt.Errorf("group row %q missing", label)
		}
		g := Group{Label: label}
		// group | pro se n | win | avg cut | attorney n | win | ...
		if err := cells(hr, "-dp-dp", &g.ProSeN, &g.ProSeWin, &g.AttorneyN, &g.AttorneyWin); err != nil {
			return nil, err
		}
		if err := cells(tr, "-dp", &g.TuningProSeN, &g.TuningProSeWin); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

// offered reads the year's tier table: strong and possible offer the
// evidence report, weak doesn't.
func offered(hold string, year int) (Offered, error) {
	rows, err := table(hold, fmt.Sprintf("**Tax year %d**", year))
	if err != nil {
		return Offered{}, err
	}
	var o Offered
	found := 0
	for _, r := range rows {
		var n int
		if err := cells(r, "-d", &n); err != nil {
			return o, err
		}
		switch r[0] {
		case "strong", "possible":
			o.OfferedN += n
		case "weak":
		default:
			return o, fmt.Errorf("unknown tier %q", r[0])
		}
		o.ProSeN += n
		found++
	}
	if found != 3 {
		return o, fmt.Errorf("%d tiers, want 3", found)
	}
	return o, nil
}

// The holdout comparison's rows for today's rule (docs/dev/tune-2026-12-02).
const (
	rowYearRecords   = "shipped rule, 2025 records (honest baseline)"
	rowLatestRecords = "shipped rule, 2026 records (as in 2026-11-26)"
)

// aucs reads the rank AUC from both backtests and the holdout comparison,
// which must agree: the backtest on the holdout year's records gives the same
// AUC as the comparison's row for those records, and the comparison's row for
// today's records is the AUC 2026-11-26 measured for the rule it chose.
// That run's comparison gives the previous method and the gain's interval.
func aucs(hold, tune, holdout, previous string) ([]AUC, error) {
	const aucHeading = "**How well each score separates"
	h, err := table(hold, aucHeading)
	if err != nil {
		return nil, err
	}
	t, err := table(tune, aucHeading)
	if err != nil {
		return nil, err
	}
	var out []AUC
	for _, filer := range []string{"pro se", "attorney"} {
		a := AUC{Filer: filer}
		var backtest float64
		var backtestN int
		for _, r := range h {
			if r[0] == filer {
				if err := cells(r, "-d-f", &backtestN, &backtest); err != nil {
					return nil, err
				}
			}
		}
		for _, r := range t {
			if r[0] == filer {
				if err := cells(r, "-d-f", &a.TuningN, &a.TuningRank); err != nil {
					return nil, err
				}
			}
		}
		heading := "## AUC, " + filer + " (n "
		rows, err := table(holdout, heading)
		if err != nil {
			return nil, err
		}
		if a.N, err = headingN(holdout, heading); err != nil {
			return nil, err
		}
		for _, r := range rows {
			switch r[0] {
			case rowYearRecords:
				if err := cells(r, "--f", &a.Rank); err != nil {
					return nil, err
				}
				if a.RankLow, a.RankHigh, err = interval(r[3]); err != nil {
					return nil, err
				}
			case rowLatestRecords:
				if err := cells(r, "--f", &a.Latest); err != nil {
					return nil, err
				}
			}
		}
		rows, err = table(previous, "**AUC, "+filer+" (n ")
		if err != nil {
			return nil, err
		}
		var chosen float64
		for _, r := range rows {
			switch {
			case r[0] == "current":
				if err := cells(r, "-f", &a.Previous); err != nil {
					return nil, err
				}
			case strings.HasPrefix(r[0], "F1_"):
				if err := cells(r, "-f", &chosen); err != nil {
					return nil, err
				}
				if a.GainLow, a.GainHigh, err = interval(r[4]); err != nil {
					return nil, err
				}
			}
		}
		switch {
		case a.N == 0 || a.Rank == 0 || a.Latest == 0 || a.TuningN == 0 || a.Previous == 0 || chosen == 0 || backtestN == 0:
			return nil, fmt.Errorf("%s: AUC rows missing", filer)
		case backtest != a.Rank:
			return nil, fmt.Errorf("%s: the holdout comparison has AUC %.4f on the year's records, the backtest %.4f", filer, a.Rank, backtest)
		case chosen != a.Latest:
			return nil, fmt.Errorf("%s: 2026-11-26 measured %.4f for today's rule, the holdout comparison %.4f on today's records", filer, chosen, a.Latest)
		}
		out = append(out, a)
	}
	return out, nil
}

// interval reads a cell like "0.8134 – 0.8243".
func interval(c string) (float64, float64, error) {
	lo, hi, ok := strings.Cut(c, " – ")
	if !ok {
		return 0, 0, fmt.Errorf("interval %q", c)
	}
	l, err := strconv.ParseFloat(lo, 64)
	if err != nil {
		return 0, 0, err
	}
	h, err := strconv.ParseFloat(hi, 64)
	return l, h, err
}

// headingN reads n from a heading line like "## AUC, pro se (n 68092)".
func headingN(s, heading string) (int, error) {
	for _, l := range strings.Split(s, "\n") {
		if rest, ok := strings.CutPrefix(l, heading); ok {
			return strconv.Atoi(strings.TrimSuffix(rest, ")"))
		}
	}
	return 0, fmt.Errorf("heading %q not found", heading)
}

// flagTable reads the self-filed table of a flag backtest: the base rate and
// each row by its label.
func flagTable(s string) (float64, map[string]FlagResult, error) {
	rows, err := table(s, "self-filed")
	if err != nil {
		return 0, nil, err
	}
	out := map[string]FlagResult{}
	var base float64
	for _, r := range rows {
		var fr FlagResult
		var b float64
		// Candidate | Flagged | Base rate | Flagged rate | Unflagged rate | Lift | ...
		if err := cells(r, "-npppf", &fr.Flagged, &b, &fr.FlaggedRate, &fr.OtherRate, &fr.Lift); err != nil {
			return 0, nil, err
		}
		if base != 0 && b != base {
			return 0, nil, fmt.Errorf("row %q: base rate %.1f, others %.1f", r[0], b, base)
		}
		base = b
		out[r[0]] = fr
	}
	return base, out, nil
}

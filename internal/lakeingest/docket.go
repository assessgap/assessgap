package lakeingest

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/assessgap/assessgap/internal/pdftext"
)

// DocketLine is one line of a Lake County Board of Review docket book: the
// Board's published list of a year's appeals and outcomes. The book also
// prints the appellant's and the agent's names; those are read only to see
// whether the agent column is filled, and are never kept.
type DocketLine struct {
	Year                  int
	Township, PIN, Case   string
	Type                  string // C: a complaint (an owner's appeal); B: a Board of Review request (the assessor's)
	Agent                 bool   // an agent (an attorney) is listed
	Before, Change, After int64  // assessed value before the Board, the change, after
	LandUse               string
}

// DocketStats say how a book parsed.
type DocketStats struct {
	Pages, Lines, Dropped, Mismatched int
}

// docketHead are the docket's column headings, in order.
var docketHead = []string{"Twp", "PIN", "Case", "Appellant", "Agent", "Appeal", "Pre-BOR", "Change", "Post-BOR", "Land"}

var (
	twpRe  = regexp.MustCompile(`^T\d\d[A-Z]{2,3}$`)
	pinRe  = regexp.MustCompile(`^\d{10}$`)
	caseRe = regexp.MustCompile(`^\d{6,10}$`)
	numRe  = regexp.MustCompile(`^-?\d+$`)
	luRe   = regexp.MustCompile(`^\d{1,3}$`)
)

// ParseDocket reads a docket book PDF.
func ParseDocket(b []byte, year int) ([]DocketLine, DocketStats, error) {
	pages, err := pdftext.Pages(b)
	if err != nil {
		return nil, DocketStats{}, err
	}
	return parseDocketPages(pages, year)
}

func parseDocketPages(pages [][]pdftext.Glyph, year int) ([]DocketLine, DocketStats, error) {
	st := DocketStats{Pages: len(pages)}
	var head map[string]float64
	var out []DocketLine
	for _, pg := range pages {
		lines := map[float64][]pdftext.Glyph{}
		for _, g := range pg {
			lines[g.Line] = append(lines[g.Line], g)
		}
		keys := make([]float64, 0, len(lines))
		for k := range lines {
			keys = append(keys, k)
		}
		sort.Float64s(keys)
		for _, k := range keys {
			gs := lines[k]
			sort.SliceStable(gs, func(i, j int) bool { return gs[i].Pos < gs[j].Pos })
			ws := words(gs)
			if len(ws) == 0 {
				continue
			}
			if ws[0].text == "Twp" && len(ws) > 2 && ws[1].text == "PIN" {
				head = headings(ws)
				continue
			}
			if !twpRe.MatchString(ws[0].text) {
				continue
			}
			if head == nil {
				continue // the book's first page lists the townships and land uses
			}
			l, ok := docketLine(gs, head, ws[0].text, year)
			if !ok {
				st.Dropped++
				continue
			}
			if l.Before+l.Change != l.After {
				st.Mismatched++
			}
			st.Lines++
			out = append(out, l)
		}
	}
	if head == nil {
		return nil, st, fmt.Errorf("lakeingest: no docket heading row (Twp, PIN, Case, …) found")
	}
	return out, st, nil
}

type word struct {
	start float64
	text  string
}

// words splits a row's glyphs at spaces and at gaps wider than about two
// characters.
func words(gs []pdftext.Glyph) []word {
	var out []word
	var cur strings.Builder
	start, prev := 0.0, -1e9
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			out = append(out, word{start, s})
		}
		cur.Reset()
	}
	for _, g := range gs {
		if g.R == " " || g.Pos-prev > 10 {
			flush()
		}
		if g.R != " " {
			if cur.Len() == 0 {
				start = g.Pos
			}
			cur.WriteString(g.R)
		}
		prev = g.Pos
	}
	flush()
	return out
}

// headings maps each column heading to where it starts.
func headings(ws []word) map[string]float64 {
	h := map[string]float64{}
	for _, w := range ws {
		for _, name := range docketHead {
			if _, seen := h[name]; !seen && strings.HasPrefix(w.text, name) {
				h[name] = w.start
			}
		}
	}
	return h
}

// docketLine reads one row. A glyph belongs to the last column whose heading
// starts at or before it (3 units of slack). The agent column counts as
// filled only when a word starts at its left edge (within half a unit): a spreadsheet lets a long
// appellant name run on into an empty agent cell, and that text starts
// further left (the 2026-12-08 spike's parse audit found no other case).
func docketLine(gs []pdftext.Glyph, head map[string]float64, twp string, year int) (DocketLine, bool) {
	cols := map[string][]pdftext.Glyph{}
	for _, g := range gs {
		col := ""
		for _, name := range docketHead {
			if x, ok := head[name]; ok && g.Pos >= x-3 {
				col = name
			}
		}
		cols[col] = append(cols[col], g)
	}
	text := func(name string) string {
		var b strings.Builder
		for _, g := range cols[name] {
			b.WriteString(g.R)
		}
		return strings.TrimSpace(b.String())
	}
	num := func(name string) (int64, bool) {
		s := strings.ReplaceAll(text(name), " ", "")
		if s == "-" {
			return 0, true
		}
		neg := strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")")
		s = strings.ReplaceAll(strings.Trim(s, "()"), ",", "")
		if !numRe.MatchString(s) {
			return 0, false
		}
		v, _ := strconv.ParseInt(s, 10, 64)
		if neg {
			v = -v
		}
		return v, true
	}
	l := DocketLine{Year: year, Township: twp, PIN: text("PIN"), Case: text("Case"), Type: text("Appeal")}
	if !pinRe.MatchString(l.PIN) || !caseRe.MatchString(l.Case) || (l.Type != "B" && l.Type != "C") {
		return l, false
	}
	var ok1, ok2, ok3 bool
	l.Before, ok1 = num("Pre-BOR")
	l.Change, ok2 = num("Change")
	l.After, ok3 = num("Post-BOR")
	if !ok1 || !ok2 || !ok3 {
		return l, false
	}
	for _, w := range words(cols["Agent"]) {
		if w.start-head["Agent"] < 0.5 && head["Agent"]-w.start < 0.5 {
			l.Agent = true
		}
	}
	// A land use code is digits; anything else (a layout change putting
	// other text here) drops the line rather than store it.
	if ws := words(cols["Land"]); len(ws) > 0 {
		if !luRe.MatchString(ws[0].text) {
			return l, false
		}
		l.LandUse = ws[0].text
	}
	return l, true
}

// ImportDocket reads a docket book into raw_lake_docket, replacing the year's
// lines and keeping other years'. Run "db lake-build" after it. A book whose
// lines don't add up (before + change = after) on more than 1% is refused.
func ImportDocket(ctx context.Context, db *sql.DB, path string, year int, log func(string, ...any)) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	lines, st, err := ParseDocket(b, year)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", path, err)
	}
	if st.Lines == 0 {
		return 0, fmt.Errorf("%s: no docket lines", path)
	}
	if st.Mismatched*100 > st.Lines || st.Dropped*100 > st.Lines {
		return 0, fmt.Errorf("%s: of %d lines, %d don't add up and %d couldn't be read; has the book's layout changed?",
			path, st.Lines, st.Mismatched, st.Dropped)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS raw_lake_docket (year, township, pin, case_no, agent, appeal_type, av_before, av_change, av_after, land_use);
		DELETE FROM raw_lake_docket WHERE CAST(year AS INTEGER) = ?`, year); err != nil {
		return 0, err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO raw_lake_docket VALUES (?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	for _, l := range lines {
		agent := 0
		if l.Agent {
			agent = 1
		}
		if _, err := stmt.ExecContext(ctx, l.Year, l.Township, l.PIN, l.Case, agent, l.Type, l.Before, l.Change, l.After, l.LandUse); err != nil {
			return 0, err
		}
	}
	log("%s: %d lines from %d pages (%d dropped without a PIN, case or type; %d don't add up)", Docket, st.Lines, st.Pages, st.Dropped, st.Mismatched)
	return st.Lines, tx.Commit()
}

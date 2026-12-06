package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/store"
)

func requestLog(dir string) string { return filepath.Join(dir, "requests.log") }

func listPath(dir string, year int) string {
	return filepath.Join(dir, fmt.Sprintf("dockets-%d.tsv", year))
}

// runList pages through the closed Cook County dockets for each tax year and
// writes dockets-YEAR.tsv. A year already listed is skipped.
func runList(dir string, years []int) error {
	c, err := newClient(requestLog(dir))
	if err != nil {
		return err
	}
	for _, y := range years {
		path := listPath(dir, y)
		if _, err := os.Stat(path); err == nil {
			log.Printf("%d: already listed (%s)", y, path)
			continue
		}
		var rows []listing
		total := -1
		for off := 0; total < 0 || off < total; off += asiPage {
			_, body, err := c.get(asiQuery("Cook", y, off))
			if err != nil {
				return err
			}
			page, n, err := parseASI(string(body), y)
			if err != nil {
				return fmt.Errorf("%d offset %d: %w", y, off, err)
			}
			if total < 0 {
				total = n
				log.Printf("%d: %d records", y, total)
			}
			if len(page) == 0 {
				break
			}
			rows = append(rows, page...)
		}
		if err := writeListing(path, rows); err != nil {
			return err
		}
		log.Printf("%d: wrote %d rows (requests used: %d)", y, len(rows), c.used)
	}
	return nil
}

func writeListing(path string, rows []listing) error {
	var b strings.Builder
	b.WriteString("docket\tpin\tattorney\ttownship\tclose_date\ttax_year\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "%s\t%s\t%t\t%s\t%s\t%d\n", r.Docket, r.PIN, r.Attorney, r.Township, r.CloseDate, r.TaxYear)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func readListing(path string) ([]listing, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []listing
	for i, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if i == 0 {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 6 {
			return nil, fmt.Errorf("%s line %d: %d fields", path, i+1, len(f))
		}
		y, _ := strconv.Atoi(f[5])
		out = append(out, listing{Docket: f[0], PIN: f[1], Attorney: f[2] == "true", Township: f[3], CloseDate: f[4], TaxYear: y})
	}
	return out, nil
}

// singlePIN returns the dockets that cover exactly one PIN, by docket.
func singlePIN(rows []listing) map[string]listing {
	pins := map[string]map[string]bool{}
	first := map[string]listing{}
	for _, r := range rows {
		if pins[r.Docket] == nil {
			pins[r.Docket] = map[string]bool{}
			first[r.Docket] = r
		}
		pins[r.Docket][r.PIN] = true
	}
	out := map[string]listing{}
	for d, ps := range pins {
		if len(ps) == 1 && len(first[d].PIN) == 14 {
			out[d] = first[d]
		}
	}
	return out
}

// inScopeSQL: the PIN's class that year is one the comparison supports and it
// has one building on record (the 2023 records stand in for 2022, the first
// year kept).
const inScopeSQL = `
SELECT a.class, COALESCE(r.num_cards, 0)
FROM assessment a
LEFT JOIN res_char_year r ON r.pin = a.pin AND r.year = MAX(a.year, 2023)
WHERE a.pin = ? AND a.year = ?`

func pdfPath(dir, docket string) string { return filepath.Join(dir, "pdf", docket+".pdf") }

func fetchLog(dir string) string { return filepath.Join(dir, "fetch.tsv") }

// runFetch downloads the decisions of single-PIN dockets on in-scope homes,
// in a seeded random order that alternates between years, skipping any
// docket tried before. It stops after max downloads or at the budget.
func runFetch(ctx context.Context, dir, dbPath string, years []int, max int, seed int64) error {
	db, err := store.OpenReadOnly(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	tried, err := readFetchLog(dir)
	if err != nil {
		return err
	}
	byYear := map[int][]listing{}
	for _, y := range years {
		rows, err := readListing(listPath(dir, y))
		if err != nil {
			return err
		}
		singles := singlePIN(rows)
		keys := make([]string, 0, len(singles))
		for d := range singles {
			keys = append(keys, d)
		}
		sort.Strings(keys)
		rand.New(rand.NewSource(seed+int64(y))).Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
		in, out := 0, 0
		for _, d := range keys {
			l := singles[d]
			var class string
			var cards int
			err := db.QueryRowContext(ctx, inScopeSQL, l.PIN, l.TaxYear).Scan(&class, &cards)
			if err != nil || !comps.InScope(class) || cards != 1 {
				out++
				continue
			}
			in++
			if _, done := tried[d]; !done {
				byYear[y] = append(byYear[y], l)
			}
		}
		log.Printf("%d: %d single-PIN dockets, %d in scope, %d not; %d left to fetch", y, len(singles), in, out, len(byYear[y]))
	}
	c, err := newClient(requestLog(dir))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "pdf"), 0o755); err != nil {
		return err
	}
	got := 0
	for i := 0; got < max; i++ {
		any := false
		for _, y := range years {
			if i >= len(byYear[y]) {
				continue
			}
			any = true
			l := byYear[y][i]
			yy := l.Docket[:4]
			status, body, err := c.get("https://ptab.illinois.gov/web/Decisions/" + yy + "/" + l.Docket + ".pdf")
			if err != nil {
				if errors.Is(err, errBlocked) || errors.Is(err, errBudget) {
					return err
				}
				log.Printf("%s: %v", l.Docket, err)
				continue
			}
			ok := status == 200 && strings.HasPrefix(string(body), "%PDF")
			if ok {
				if err := os.WriteFile(pdfPath(dir, l.Docket), body, 0o644); err != nil {
					return err
				}
				got++
			}
			if err := appendFetch(dir, l.Docket, status, ok); err != nil {
				return err
			}
			if got >= max {
				break
			}
		}
		if !any {
			break
		}
		if i%100 == 99 {
			log.Printf("round %d: %d PDFs this run, %d requests used", i+1, got, c.used)
		}
	}
	log.Printf("fetched %d PDFs; %d requests used of %d", got, c.used, maxRequests)
	return nil
}

func readFetchLog(dir string) (map[string]bool, error) {
	out := map[string]bool{}
	f, err := os.Open(fetchLog(dir))
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		fs := strings.Split(s.Text(), "\t")
		if len(fs) == 3 {
			out[fs[0]] = fs[2] == "true"
		}
	}
	return out, s.Err()
}

func appendFetch(dir, docket string, status int, ok bool) error {
	f, err := os.OpenFile(fetchLog(dir), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%s\t%d\t%t\n", docket, status, ok)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

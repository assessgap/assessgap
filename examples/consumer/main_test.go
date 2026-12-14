package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/core/county"
	"github.com/assessgap/assessgap/core/fixture"
	"github.com/assessgap/assessgap/core/format"
	"github.com/assessgap/assessgap/core/packet"
)

func TestMain(m *testing.M) { os.Exit(fixture.Main(m)) }

// TestCookReport compares a golden home on the frozen fixture through the
// core alone. Its evidence report must be the golden word for word: the core
// gives a second app exactly the site's report.
func TestCookReport(t *testing.T) {
	r, err := compare(context.Background(), fixture.Open(t), &county.Cook, "13331030130000")
	if err != nil {
		t.Fatal(err)
	}
	// The goldens' date (internal/golden).
	txt, err := packet.Text(r, time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Join(golden(t, "pdf", "well-above-mailed.txt"), "\n"); txt != want {
		t.Errorf("evidence report text differs from testdata/golden/pdf/well-above-mailed.txt:\n%s", txt)
	}
}

// TestRun runs the command on the Cook fixture: the summary must give the
// golden's figures, and the PDF must be written.
func TestRun(t *testing.T) {
	pdf := filepath.Join(t.TempDir(), "report.pdf")
	var out bytes.Buffer
	if err := run([]string{"-db", fixture.Path(t), "-pdf", pdf, "13-33-103-013-0000"}, &out); err != nil {
		t.Fatal(err)
	}
	want := "PIN 13-33-103-013-0000, Cook County, " + figures(t, "check", "well-above-mailed.txt")
	if got := out.String(); !strings.HasPrefix(got, want) || strings.Count(got, "\n  ") != packet.MostSimilar {
		t.Errorf("summary:\n%s\nwant it to start:\n%s", got, want)
	}
	b, err := os.ReadFile(pdf)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Errorf("%s isn't a PDF", pdf)
	}
}

// TestLake compares a golden Lake County home through its profile's scheme.
func TestLake(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-db", fixture.LakePath(t), "-county", "lake", "0207401105"}, &out); err != nil {
		t.Fatal(err)
	}
	want := "PIN 02-07-401-105, Lake County, " + figures(t, "lake", "check", "lake-above.txt")
	if got := out.String(); !strings.HasPrefix(got, want) {
		t.Errorf("summary:\n%s\nwant it to start:\n%s", got, want)
	}
}

// figures is the rest of the summary's first two lines, from a check golden's
// report fields (year, stats.*).
func figures(t *testing.T, path ...string) string {
	t.Helper()
	f := map[string]string{}
	for _, l := range golden(t, path...) {
		if k, v, ok := strings.Cut(l, " = "); ok {
			f[k] = v
		}
	}
	rate := func(k string) string {
		v, err := strconv.ParseFloat(f[k], 64)
		if err != nil {
			t.Fatalf("%s: %s: %v", filepath.Join(path...), k, err)
		}
		return format.PerSF(v)
	}
	return fmt.Sprintf("tax year %s\nbuilding AV per sq ft: %s; median of %s similar homes: %s\n",
		f["year"], rate("stats.subject_bldg_av_per_sf"), f["stats.num_comps"], rate("stats.median_comp_bldg_av_per_sf"))
}

// golden reads a file under testdata/golden (found from the fixture's own
// directory, testdata/fixture) without its "# " header lines.
func golden(t *testing.T, path ...string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{fixture.Dir, "..", "golden"}, path...)...))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	for len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
		lines = lines[1:]
	}
	return lines
}

package golden_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/cli"
	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/golden"
)

// TestGoldenLakeCheck runs "assessgap lake-check -json" on the Lake fixture
// for every Lake case and compares the report, field by field, with
// testdata/golden/lake/check.
func TestGoldenLakeCheck(t *testing.T) {
	db := fixture.LakePath(t)
	for _, c := range golden.LakeCases {
		t.Run(c.Name, func(t *testing.T) {
			var out, errb bytes.Buffer
			env := &cli.Env{Stdout: &out, Stderr: &errb, Getenv: func(string) string { return "" }}
			code := cli.Run(context.Background(), env, append([]string{"lake-check", "-json", "-db", db}, c.Args...))
			got := []string{"exit = " + strconv.Itoa(code)}
			if s := strings.TrimSpace(errb.String()); s != "" {
				got = append(got, "stderr = "+strconv.Quote(s))
			}
			fields, err := golden.Flatten(out.Bytes())
			if err != nil {
				t.Fatalf("stdout is not JSON: %v\n%s", err, out.String())
			}
			header := "assessgap lake-check -json " + strings.Join(c.Args, " ") + "\n" + regenerate
			golden.CheckFields(t, "lake/check/"+c.Name+".txt", c.Name+" ("+c.Args[0]+")", header, append(got, fields...))
		})
	}
}

// lakeBanned are phrases a Lake report must never carry, beyond banned:
// Lake quotes no reduction rates at all (it has no published backtest, and
// Cook's never apply), names no Cook office, and states a recent sale only as
// a fact, never as what the assessment should be (docs/design/multi-county.md).
var lakeBanned = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bgot a reduction\b`),
	regexp.MustCompile(`(?i)\breduction (rate|about)\b`),
	regexp.MustCompile(`(?i)\bcook county\b`),
	regexp.MustCompile(`(?i)\bcertificate of error\b`),
	regexp.MustCompile(`(?i)\bhomeowner exemption\b`),
	regexp.MustCompile(`(?i)\bover-?assessed\b`),
	regexp.MustCompile(`(?i)\b(one-third|a third|1/3|33(\.3+)?%|33 ?1/3)[^.]{0,40}\b(sale|sold|purchase|price)\b`),
	regexp.MustCompile(`(?i)\b(sale|sold|purchase|price)\b[^.]{0,60}(\b(one-third|a third|1/3|divided by (3|three))\b|÷ ?3|33(\.3+)?%|33 ?1/3)`),
	regexp.MustCompile(`(?i)\b(sale|sold|purchase|price)\b[^.]{0,60}\b(should|would|ought to) be assessed\b`),
	regexp.MustCompile(`(?i)\b(sale|price) (shows|proves|means|suggests)\b`),
}

func lakeViolations(text string) []string {
	out := violations(text)
	text = strings.Join(strings.Fields(text), " ")
	for _, re := range lakeBanned {
		for _, m := range re.FindAllStringIndex(text, -1) {
			out = append(out, "…"+text[max(0, m[0]-40):min(len(text), m[1]+40)]+"…")
		}
	}
	return out
}

// TestComplianceLake scans Lake's terminal report and every string of its
// JSON report for every home in the Lake fixture, not only the golden ones.
func TestComplianceLake(t *testing.T) {
	path := fixture.LakePath(t)
	pins := lakePINs(t)
	if len(pins) < 100 {
		t.Fatalf("only %d Lake fixture PINs", len(pins))
	}
	for _, pin := range pins {
		var text, js bytes.Buffer
		cli.Run(context.Background(), &cli.Env{Stdout: &text, Stderr: io.Discard, Getenv: func(string) string { return "" }},
			[]string{"lake-check", "-db", path, pin})
		for _, bad := range lakeViolations(text.String()) {
			t.Errorf("%s: terminal report: %s", pin, bad)
		}
		cli.Run(context.Background(), &cli.Env{Stdout: &js, Stderr: io.Discard, Getenv: func(string) string { return "" }},
			[]string{"lake-check", "-json", "-db", path, pin})
		var v any
		if err := json.Unmarshal(js.Bytes(), &v); err != nil {
			t.Fatalf("%s: %v", pin, err)
		}
		for _, s := range stringsIn(v) {
			for _, bad := range lakeViolations(s) {
				t.Errorf("%s: report text: %s", pin, bad)
			}
		}
	}
}

// lakePINs are every PIN in the Lake fixture.
func lakePINs(t *testing.T) []string {
	t.Helper()
	rows, err := fixture.OpenLake(t).Query(`SELECT pin FROM parcel ORDER BY pin`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var pins []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		pins = append(pins, p)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return pins
}

// The Lake-only phrases catch what they should, and Lake's own sentences pass.
func TestLakeViolations(t *testing.T) {
	tests := []struct {
		text string
		bad  bool
	}{
		{"In 2025, homeowners who appealed on their own got a reduction about 92% of the time.", true},
		{"One-third of the sale price is $116,667.", true},
		{"The sale price shows your home is over-assessed.", true},
		{"Based on the sale, your home should be assessed at $116,667.", true},
		{"The Cook County Board of Review", true},
		{"Sold for $350,000 on January 17, 2025 (a sale the county marks qualified).", false},
		{"Sold for $335,000 on January 17, 2025 (a sale the county marks qualified).", false},
		{"The $350,000 sale price times one-third is $116,667.", true},
		{"33 1/3% of the sale price is $116,667.", true},
		{"1200 Cook Ave, Waukegan", false},
		{"Lake County assesses homes at one-third of their fair cash value.", false},
	}
	for _, tt := range tests {
		if got := len(lakeViolations(tt.text)) > 0; got != tt.bad {
			t.Errorf("lakeViolations(%q) = %v, want bad=%v", tt.text, lakeViolations(tt.text), tt.bad)
		}
	}
}

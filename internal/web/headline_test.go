package web

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

// TestSameResultSameWords: step 1 and the details page (which the details
// panel shows) state the headline in the same sentence and quote the same one
// rate (#58, #83), and every page with a rate says the caveat once (#59).
func TestSameResultSameWords(t *testing.T) {
	ts := newTestServer(t)
	tags := regexp.MustCompile(`<[^>]*>`)
	text := func(path string) string {
		_, _, body := get(t, ts.URL+path)
		return strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(string(body), " "))), " ")
	}
	headline := regexp.MustCompile(`Your home is assessed [^.]* similar homes nearby\.`)
	rate := regexp.MustCompile(`Of homeowners who appealed on their own in \d{4} with a home [^.]*got a reduction\.`)
	// Above, slightly above, in line and below.
	for _, pin := range []string{"13331030130000", "13331030180000", "13331110210000", "13331020180000"} {
		stand, details := text("/il/cook/check/"+pin), text("/il/cook/check/"+pin+"/details")
		for _, re := range []*regexp.Regexp{headline, rate} {
			a, b := re.FindString(stand), re.FindString(details)
			if a == "" || a != b {
				t.Errorf("%s: step 1 says %q, the details page %q", pin, a, b)
			}
		}
		if n := strings.Count(details, "got a reduction"); n != 1 {
			t.Errorf("%s: the details page quotes %d rates, want the group rate only", pin, n)
		}
	}
	// Too few similar homes: no headline gap, no rate, no caveat to hang.
	for _, p := range []string{"/il/cook/check/13332280060000", "/il/cook/check/13332280060000/details"} {
		if s := text(p); strings.Contains(s, "got a reduction") || strings.Contains(s, "Past appeals") {
			t.Errorf("%s quotes a rate for a home with too few similar homes", p)
		}
	}
	pages := map[string]int{"/": 1, "/how-it-works": 1, "/methodology": 1, "/il/cook/townships/worth/39082": 1,
		"/il/cook/check/13331030130000": 1, "/il/cook/check/13331030130000/details": 1,
		// The Board's table and the Assessor's folded one each get it
		// (docs/writing.md, "Required lines").
		"/il/cook/townships/worth": 2}
	for p, want := range pages {
		if n := strings.Count(text(p), "not a prediction for any one home"); n != want {
			t.Errorf("%s: the caveat appears %d times, want %d", p, n, want)
		}
	}
	// The home page's rate names its group and years (#83).
	if !regexp.MustCompile(`of homeowners who appealed on their own at the Board of Review, \d{4}–\d{4}, got a reduction`).MatchString(text("/")) {
		t.Errorf("the home page's rate doesn't name its group and years")
	}
}

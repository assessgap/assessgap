package web

import (
	"net/url"
	"strings"
	"testing"
)

// TestDetailsFollowMainHomeAnswer: the details page, opened from the guided
// check, follows the quick check's answer about the main home (#138). After
// "No", a year without the exemption says what they told us, with no "you
// can apply", no tax figure and no Certificate of Error link; otherwise the
// engine's words stand. A year with no bill explains itself either way.
func TestDetailsFollowMainHomeAnswer(t *testing.T) {
	ts := newTestServer(t)
	const pin = "13331120411001" // the condo golden: bills without the exemption, and years with none
	details := func(answers string) string {
		t.Helper()
		from := "/il/cook/check/" + pin + "/packet" + answers
		_, _, b := get(t, ts.URL+"/il/cook/check/"+pin+"/details?from="+url.QueryEscape(from))
		return string(b)
	}
	no, yes, plain := details("?home=no"), details("?home=yes"), details("")
	for _, s := range []string{"you can apply", "of tax.", "Certificate of Error page", "can still be claimed"} {
		if strings.Contains(no, s) {
			t.Errorf("home=no: still says %q", s)
		}
		if !strings.Contains(yes, s) || !strings.Contains(plain, s) {
			t.Errorf("home=yes or no answer: lacks %q", s)
		}
	}
	if !strings.Contains(no, "You told us this wasn") {
		t.Errorf("home=no: doesn't say what they told us")
	}
	for _, page := range []string{no, plain} {
		if !strings.Contains(page, "A year with no bill on record can be one before this PIN existed") {
			t.Errorf("no explanation for a year with no bill")
		}
	}
}

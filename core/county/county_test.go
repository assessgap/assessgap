package county

import (
	"testing"

	"github.com/assessgap/assessgap/core/format"
	"github.com/assessgap/assessgap/core/ingest"
	"github.com/assessgap/assessgap/core/lakeingest"
	"github.com/assessgap/assessgap/core/search"
)

// Each county's build records itself under the key its profile answers to,
// so a database's build record names the county the site serves it as.
func TestBuildCountyKeys(t *testing.T) {
	if ingest.County != Cook.Key() || ingest.County != "il/cook" {
		t.Errorf("ingest.County %q, Cook.Key() %q, want il/cook", ingest.County, Cook.Key())
	}
	if lakeingest.County != Lake.Key() || lakeingest.County != "il/lake" {
		t.Errorf("lakeingest.County %q, Lake.Key() %q, want il/lake", lakeingest.County, Lake.Key())
	}
}

// Cook's PIN format must read and write PINs exactly as search.ParsePIN and
// format.PIN always have, since Cook's URLs and pages use those.
func TestCookPINMatchesSearch(t *testing.T) {
	for _, q := range []string{
		"13331030130000", "13-33-103-013-0000", "13 33 103 013 0000", "1333103013",
		"13-33-103-013", "133310301300", "1333103013000a", "", "abc", "133310301300000",
	} {
		wantPIN, wantOK := search.ParsePIN(q)
		gotPIN, gotOK := Cook.PIN.Parse(q)
		if gotOK != wantOK || (wantOK && gotPIN != wantPIN) {
			t.Errorf("Parse(%q) = %q, %v; search.ParsePIN = %q, %v", q, gotPIN, gotOK, wantPIN, wantOK)
		}
		if wantOK && Cook.PIN.Format(gotPIN) != format.PIN(gotPIN) {
			t.Errorf("Format(%q) = %q, format.PIN = %q", gotPIN, Cook.PIN.Format(gotPIN), format.PIN(gotPIN))
		}
	}
}

func TestLakePIN(t *testing.T) {
	for q, want := range map[string]string{"0207401105": "02-07-401-105", "02-07-401-105": "02-07-401-105", " 02 07 401 105 ": "02-07-401-105"} {
		p, ok := Lake.PIN.Parse(q)
		if !ok || Lake.PIN.Format(p) != want {
			t.Errorf("Lake.PIN.Parse(%q) = %q, %v", q, p, ok)
		}
	}
	// A Cook PIN, and anything not 10 digits, is never a Lake one.
	for _, q := range []string{"13331030130000", "020740110", "02074011050"} {
		if p, ok := Lake.PIN.Parse(q); ok {
			t.Errorf("Lake.PIN.Parse(%q) = %q, want no PIN", q, p)
		}
	}
}

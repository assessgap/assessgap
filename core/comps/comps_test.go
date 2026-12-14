package comps

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
)

func TestMain(m *testing.M) { os.Exit(fixture.Main(m)) }

// TestInvariantsEveryHome builds the report for every supported home in the
// fixture (about 2,100) and checks the rules every comparison must follow.
// The goldens pin exact numbers for a few homes; this catches a broken rule
// anywhere in real data, without a reviewer having to spot it in a diff.
func TestInvariantsEveryHome(t *testing.T) {
	db := fixture.Open(t)
	pins := allPINs(t, db)
	e := New(db)
	e.CachePools = true
	supported := 0
	for _, pin := range pins {
		r, err := e.Report(context.Background(), pin, 0)
		if err != nil {
			t.Fatalf("%s: %v", pin, err)
		}
		if r.Unsupported != "" {
			if r.Subject != nil || r.Stats != nil || r.Comps != nil || r.Verdict != "" {
				t.Errorf("%s: unsupported report has a comparison", pin)
			}
			continue
		}
		supported++
		checkInvariants(t, r)
	}
	// The fixture is frozen at 2,102 supported homes; this keeps the loop from
	// passing because it checked nothing.
	if supported != 2102 {
		t.Errorf("%d supported homes, want 2102", supported)
	}
}

func allPINs(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`SELECT DISTINCT pin FROM assessment ORDER BY pin`)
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

// checkInvariants asserts the rules in docs/methodology.md that hold for
// every supported report.
func checkInvariants(t *testing.T, r *Report) {
	t.Helper()
	s, st := r.Subject, r.Stats
	if len(r.Comps) > 30 || st.NumComps != len(r.Comps) {
		t.Errorf("%s: %d comps, NumComps %d", r.PIN, len(r.Comps), st.NumComps)
	}
	if len(r.Comps) != min(r.Search.Candidates, 30) {
		t.Errorf("%s: %d candidates for %d comps", r.PIN, r.Search.Candidates, len(r.Comps))
	}
	for i, c := range r.Comps {
		if c.PIN == s.PIN {
			t.Errorf("%s: subject listed as its own comp", r.PIN)
		}
		if c.NumCards != 1 || c.BldgSF <= 0 || c.AV <= 0 {
			t.Errorf("%s: comp %s has cards=%d sf=%v av=%v", r.PIN, c.PIN, c.NumCards, c.BldgSF, c.AV)
		}
		if classGroup[c.Class] != classGroup[s.Class] {
			t.Errorf("%s: comp %s class %s is outside the subject's group", r.PIN, c.PIN, c.Class)
		}
		if r.Search.SameClass && c.Class != s.Class {
			t.Errorf("%s: same-class search admitted class %s", r.PIN, c.Class)
		}
		if d := c.BldgSF - s.BldgSF; d > r.Search.SFTolerance*s.BldgSF || -d > r.Search.SFTolerance*s.BldgSF {
			t.Errorf("%s: comp %s sqft %v outside ±%v of %v", r.PIN, c.PIN, c.BldgSF, r.Search.SFTolerance, s.BldgSF)
		}
		if i > 0 {
			p := r.Comps[i-1]
			// Similarity first; then the nearer home (an unknown location, -1, last); then PIN.
			pm, cm := p.Miles, c.Miles
			if pm < 0 {
				pm = 1e9
			}
			if cm < 0 {
				cm = 1e9
			}
			if p.Distance > c.Distance || (p.Distance == c.Distance && (pm > cm || (pm == cm && p.PIN > c.PIN))) {
				t.Errorf("%s: comps not ordered by similarity, then miles, then PIN, at %d", r.PIN, i)
			}
		}
	}
	if len(r.Evidence) > 6 {
		t.Errorf("%s: %d lower-assessed homes listed, max 6", r.PIN, len(r.Evidence))
	}
	for _, c := range r.Evidence {
		if c.BldgAVPerSF >= s.BldgAVPerSF {
			t.Errorf("%s: listed %s as lower-assessed at %v ≥ %v", r.PIN, c.PIN, c.BldgAVPerSF, s.BldgAVPerSF)
		}
	}
	if st.PotentialAVReduction < 0 || st.SubjectPercentile < 0 || st.SubjectPercentile > 100 {
		t.Errorf("%s: reduction %v, percentile %v", r.PIN, st.PotentialAVReduction, st.SubjectPercentile)
	}
	switch r.Verdict {
	case Strong, Possible, Weak:
	default:
		t.Errorf("%s: verdict %q", r.PIN, r.Verdict)
	}
}

// home builds a test home built in 1950; sf is building sqft, av is total AV.
func home(pin, class string, sf, av float64) Home {
	return Home{PIN: pin, Class: class, BldgSF: sf, AV: av, BldgAV: av, HasSplit: true, BldgAVPerSF: av / sf, YearBuilt: 1950,
		NumCards: 1, FullBaths: 1, Rooms: 5, Beds: 2, LandSF: 3750,
		TypeResd: "1 Story", ExtWall: "Masonry", Basement: "Full"}
}

func TestSelectCompsWidening(t *testing.T) {
	subject := home("S", "203", 1200, 30000)
	tests := []struct {
		name      string
		pool      []Home
		wantLevel int
		wantN     int
		wantLast  string // PIN of the last comp kept, when it matters
	}{
		{
			name:      "enough same-class comps",
			pool:      repeat(10, func(i int) Home { return home(pin(i), "203", 1200+float64(i), 30000) }),
			wantLevel: 0, wantN: 10,
		},
		{
			name:      "falls back to class group",
			pool:      repeat(10, func(i int) Home { return home(pin(i), "202", 1100, 30000) }),
			wantLevel: 1, wantN: 10,
		},
		{
			name:      "widens sqft to ±35%",
			pool:      repeat(9, func(i int) Home { return home(pin(i), "203", 1550, 30000) }),
			wantLevel: 2, wantN: 9,
		},
		{
			name:      "never crosses class group",
			pool:      repeat(10, func(i int) Home { return home(pin(i), "205", 1200, 30000) }),
			wantLevel: 3, wantN: 0,
		},
		{
			// Distances are 1·i/1200 (plus the same 4 for an unknown
			// location), so the 30 most similar are c00–c29.
			name:      "keeps the 30 most similar",
			pool:      repeat(40, func(i int) Home { return home(pin(39-i), "203", 1200+float64(39-i), 30000) }),
			wantLevel: 0, wantN: 30, wantLast: "c29",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, s := selectComps(subject, tt.pool)
			if s.Level != tt.wantLevel || len(got) != tt.wantN {
				t.Fatalf("level %d, %d comps; want level %d, %d comps", s.Level, len(got), tt.wantLevel, tt.wantN)
			}
			if tt.wantLast != "" && got[len(got)-1].PIN != tt.wantLast {
				t.Errorf("last comp %s, want %s", got[len(got)-1].PIN, tt.wantLast)
			}
		})
	}
}

// TestOptionalParams covers the rules that are off by default but were
// measured by tools/tune: hard matches and the distance limit hold at every
// step but the last, and a mismatch weight reorders comps.
func TestOptionalParams(t *testing.T) {
	subject := home("S", "203", 1200, 30000)
	withBsmt := func(pin, b string) Home { h := home(pin, "203", 1200, 30000); h.Basement = b; return h }
	var eightFullFourCrawl, twoFullTenCrawl []Home
	for i := range 12 {
		b := "Crawl"
		if i < 8 {
			b = "Full"
		}
		eightFullFourCrawl = append(eightFullFourCrawl, withBsmt(pin(i), b))
		b = "Crawl"
		if i < 2 {
			b = "Full"
		}
		twoFullTenCrawl = append(twoFullTenCrawl, withBsmt(pin(i), b))
	}
	noAir := home("c00", "203", 1200, 30000)
	noAir.Air = "No Central A/C"
	air := home("c01", "203", 1200, 30000)
	air.Air, subject.Air = "Central A/C", "Central A/C"
	tests := []struct {
		name      string
		p         func(*Params)
		pool      []Home
		wantLevel int
		wantPINs  string
	}{
		{"same basement holds while 8 match", func(p *Params) { p.SameBasement = true }, eightFullFourCrawl, 0,
			"c00,c01,c02,c03,c04,c05,c06,c07"},
		{"same basement gives way at the last step", func(p *Params) { p.SameBasement = true }, twoFullTenCrawl, 3,
			"c00,c01,c02,c03,c04,c05,c06,c07,c08,c09,c10,c11"},
		// home() has no location, so a distance limit admits nobody until the last step.
		{"distance limit excludes unknown locations", func(p *Params) { p.MaxMiles = 0.5 }, eightFullFourCrawl[:8], 3,
			"c00,c01,c02,c03,c04,c05,c06,c07"},
		// Otherwise identical: the PIN breaks the tie (c00 first) unless air counts.
		{"no air weight: PIN order", func(*Params) {}, []Home{noAir, air}, 3, "c00,c01"},
		{"air weight: the matching home first", func(p *Params) { p.WAir = 1 }, []Home{noAir, air}, 3, "c01,c00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := DefaultParams()
			p.WBasement = 0 // so only the hard rule, not the weight, sorts by basement
			tt.p(&p)
			got, s := p.SelectComps(subject, tt.pool)
			if s.Level != tt.wantLevel || pins(got) != tt.wantPINs {
				t.Errorf("level %d, comps %s; want level %d, %s", s.Level, pins(got), tt.wantLevel, tt.wantPINs)
			}
		})
	}
}

func TestVerdict(t *testing.T) {
	// Subject at $30/sf; comps at the given AV/sf values. The tier needs the
	// gap (30/median − 1) at +1% or more, then the share of comps strictly
	// below $30.
	at := func(n int, v float64) []float64 { return fill(n, v) }
	join := func(a, b []float64) []float64 { return append(append([]float64(nil), a...), b...) }
	tests := []struct {
		name  string
		comps []float64
		want  string
	}{
		{"strong: +20%, 8 of 10 lower", join(at(8, 25), at(2, 35)), Strong},
		{"strong: exactly three quarters lower (9 of 12)", join(at(9, 25), at(3, 35)), Strong},
		{"possible: +20% but 7 of 10 lower", join(at(7, 25), at(3, 35)), Possible},
		{"possible: most lower but only 6 comps", join(at(5, 25), at(1, 35)), Possible},
		// Median (20+31)/2 = 25.5: +17.6%, half lower.
		{"possible: +17.6% with half lower", join(at(5, 20), at(5, 31)), Possible},
		// Median 29.9: +0.33%, in line, though 29 of 30 are lower.
		{"weak: nearly all lower but in line with the median", join(at(29, 29.9), at(1, 31)), Weak},
		// Median (29.9+30.1)/2 = 30: in line with half lower.
		{"weak: half lower, in line", join(at(5, 29.9), at(5, 30.1)), Weak},
		{"weak: assessed the same as every comp", at(10, 30), Weak},
		{"weak: below the median", at(10, 33), Weak},
		{"weak: too few comps", at(2, 20), Weak},
		{"weak: above the median but < 3 lower-assessed", []float64{20, 20, 31, 31}, Weak},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := home("S", "203", 1000, 30000)
			var cs []Comp
			for i, v := range tt.comps {
				cs = append(cs, Comp{Home: home(pin(i), "203", 1000, v*1000), Distance: float64(i)})
			}
			r := &Report{Subject: &s, Comps: cs, Search: &Search{}}
			st := computeStats(s, cs)
			r.Stats, r.Evidence = &st, evidenceComps(Cook, s, cs)
			got, why, _ := decide(Cook, r)
			if got != tt.want {
				t.Errorf("verdict %s, want %s (gap %.4f, evidence %d)\n%s",
					got, tt.want, st.PctAboveMedian, len(r.Evidence), strings.Join(why, "\n"))
			}
		})
	}
}

func TestCharacteristicFlags(t *testing.T) {
	peers := repeat(12, func(i int) Home { return home(pin(i), "203", 1100, 30000) })
	tests := []struct {
		name   string
		peers  []Home
		mutate func(*Home)
		want   []string
	}{
		{"typical home", peers, func(*Home) {}, nil},
		{"sqft far above peers", peers, func(h *Home) { h.BldgSF = 2400 }, []string{"bldg_sf"}},
		{"sqft far below peers", peers, func(h *Home) { h.BldgSF = 600 }, []string{"bldg_sf"}},
		{"sqft outlier but under 10 peers", peers[:9], func(h *Home) { h.BldgSF = 2400 }, nil},
		{"more beds than rooms", peers, func(h *Home) { h.Beds = 6 }, []string{"beds"}},
		{"as many beds as rooms", peers, func(h *Home) { h.Beds = h.Rooms }, nil}, // a studio-like layout, not a data error
		{"no full baths", peers, func(h *Home) { h.FullBaths = 0 }, []string{"fbath"}},
		{"missing year built", peers, func(h *Home) { h.YearBuilt = 0 }, []string{"yrblt"}},
		// The report is for tax year 2024 (whatever today's date is).
		{"built in the tax year", peers, func(h *Home) { h.YearBuilt = 2024 }, nil},
		{"built the year after the tax year", peers, func(h *Home) { h.YearBuilt = 2025 }, []string{"yrblt"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := home("S", "203", 1100, 30000)
			tt.mutate(&s)
			var got []string
			for _, f := range characteristicFlags(s, tt.peers, 2024) {
				got = append(got, f.Field)
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("flags %v, want %v", got, tt.want)
			}
		})
	}
}

func repeat(n int, f func(int) Home) []Home {
	out := make([]Home, n)
	for i := range out {
		out[i] = f(i)
	}
	return out
}

func fill(n int, v float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func pin(i int) string { return fmt.Sprintf("c%02d", i) }

// TestPeerFlags covers each check against peers at its boundary
// (docs/dev/2026-11-30-onfile.md). The default test home has 5 rooms, 2
// bedrooms, 1 full bath, a full basement and nothing recorded for finish or
// air, so only the check a row sets up can fire.
func TestPeerFlags(t *testing.T) {
	layout := func(n int) []Home { return repeat(n, func(i int) Home { return home(pin(i), "203", 1100, 30000) }) }
	with := func(n int, set func(*Home)) []Home {
		return repeat(n, func(i int) Home { h := home(fmt.Sprintf("x%02d", i), "203", 1100, 30000); set(&h); return h })
	}
	fin := func(b, f string) func(*Home) { return func(h *Home) { h.Basement, h.BsmtFin = b, f } }
	air := func(a string) func(*Home) { return func(h *Home) { h.Air = a } }
	cat := func(hs ...[]Home) []Home {
		var out []Home
		for _, h := range hs {
			out = append(out, h...)
		}
		return out
	}
	tests := []struct {
		name    string
		pool    []Home // layout peers
		similar []Home // the report's similar homes
		mutate  func(*Home)
		want    []string
	}{
		// Peers have 1 full bath (1.0). 2 full + 1 half = 2.5: 1.5 above.
		{"baths 1.5 above the layout median", layout(10), nil, func(h *Home) { h.FullBaths, h.HalfBaths = 2, 1 }, []string{"baths"}},
		{"baths 1 above the layout median", layout(10), nil, func(h *Home) { h.FullBaths = 2 }, nil},
		{"baths 1.5 above but 9 layout peers", layout(9), nil, func(h *Home) { h.FullBaths, h.HalfBaths = 2, 1 }, nil},
		// 9 of 12 = 75% unfinished.
		{"finished, 75% of similar unfinished", nil, cat(with(9, fin("Full", "Unfinished")), with(3, fin("Partial", "Formal Rec Room"))),
			fin("Full", "Formal Rec Room"), []string{"bsmt_fin"}},
		// 8 of 12 = 67%.
		{"finished, 67% of similar unfinished", nil, cat(with(8, fin("Full", "Unfinished")), with(4, fin("Full", "Formal Rec Room"))),
			fin("Full", "Formal Rec Room"), nil},
		{"finished, all 9 similar unfinished", nil, with(9, fin("Full", "Unfinished")), fin("Full", "Formal Rec Room"), nil},
		{"unfinished where similar are finished", nil, with(12, fin("Full", "Formal Rec Room")), fin("Full", "Unfinished"), nil},
		// Slab homes have no basement to finish: 7 of the 10 with one are
		// unfinished (70%); counting the 10 slabs would make it 17 of 20.
		{"homes without a basement aren't peers for finish", nil,
			cat(with(7, fin("Full", "Unfinished")), with(3, fin("Full", "Formal Rec Room")), with(10, fin("Slab", "Unfinished"))),
			fin("Full", "Formal Rec Room"), nil},
		{"central air, 75% of similar without", nil, cat(with(9, air("No Central A/C")), with(3, air("Central A/C"))),
			air("Central A/C"), []string{"air"}},
		{"central air, 67% of similar without", nil, cat(with(8, air("No Central A/C")), with(4, air("Central A/C"))),
			air("Central A/C"), nil},
		{"central air, all 9 similar without", nil, with(9, air("No Central A/C")), air("Central A/C"), nil},
		{"no central air where similar have it", nil, with(12, air("Central A/C")), air("No Central A/C"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := home("S", "203", 1100, 30000)
			tt.mutate(&s)
			var cs []Comp
			for _, h := range tt.similar {
				cs = append(cs, Comp{Home: h})
			}
			var got []string
			for _, f := range peerFlags(s, tt.pool, cs) {
				got = append(got, f.Field)
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("flags %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOnFile(t *testing.T) {
	s := home("S", "203", 1150, 30000)
	s.Basement = "Slab"
	// Layout peers (5 rooms, 2 bedrooms, like the subject).
	var pool []Home
	for i, v := range []struct {
		sf float64
		fb int
	}{{1000, 1}, {1100, 1}, {1201, 2}, {1300, 2}} {
		h := home(pin(i), "203", v.sf, 30000)
		h.FullBaths = v.fb
		pool = append(pool, h)
	}
	// Similar homes, not layout peers (6 or 7 rooms).
	var cs []Comp
	for i, v := range []struct {
		rooms                 int
		land                  float64
		bsmt, fin, garage, ac string
		fireplaces            int
	}{
		{6, 3000, "Full", "Unfinished", "2 cars", "Central A/C", 0},
		{6, 5000, "Full", "Formal Rec Room", "2 cars", "Central A/C", 1},
		{7, 4000, "Slab", "", "", "No Central A/C", -1},
	} {
		h := home(fmt.Sprintf("x%d", i), "203", 1150, 30000)
		h.Rooms, h.LandSF, h.Basement, h.BsmtFin = v.rooms, v.land, v.bsmt, v.fin
		h.Garage, h.Air, h.Fireplaces = v.garage, v.ac, v.fireplaces
		cs = append(cs, Comp{Home: h})
	}
	flags := []Flag{{Field: "land", Message: "L"}, {Field: "fbath", Message: "F1"}, {Field: "baths", Message: "F2"}}
	got := map[string]Characteristic{}
	var comps0 Phrase
	for _, c := range onFile(s, pool, cs, flags) {
		// The phrases are checked against the English in internal/web.
		c.RecordedPhrase, c.TypicalPhrase, c.VerifyPhrases = comps0, comps0, nil
		got[c.Field] = c
	}
	want := []Characteristic{
		// Median of 1,000, 1,100, 1,201 and 1,300 = 1,150.5, shown rounded.
		{Field: "bldg_sf", Recorded: "1,150 sq ft", Typical: "1,151 sq ft", Basis: Median, PeerGroup: SameLayout, Peers: 4},
		{Field: "land_sf", Recorded: "3,750 sq ft", Typical: "4,000 sq ft", Basis: Median, PeerGroup: Similar, Peers: 3, Verify: []string{"L"}},
		{Field: "rooms", Recorded: "5", Typical: "6", Basis: MostCommon, PeerGroup: Similar, Peers: 3, Matching: 2},
		// A tie, 2 and 2: the fewer baths is shown.
		{Field: "baths", Recorded: "1 full", Typical: "1 full", Basis: MostCommon, PeerGroup: SameLayout, Peers: 4, Matching: 2, Verify: []string{"F1", "F2"}},
		{Field: "bsmt", Recorded: "Slab", Typical: "Full basement", Basis: MostCommon, PeerGroup: Similar, Peers: 3, Matching: 2},
		{Field: "bsmt_fin", Recorded: "No basement", Basis: MostCommon, PeerGroup: Similar},
		// Two similar homes have a garage on record: too few for a typical value.
		{Field: "garage", Basis: MostCommon, PeerGroup: Similar, Peers: 2},
		{Field: "air", Typical: "Yes", Basis: MostCommon, PeerGroup: Similar, Peers: 3, Matching: 2},
		{Field: "frpl", Recorded: "0", Basis: MostCommon, PeerGroup: Similar, Peers: 2},
	}
	for _, w := range want {
		if g := got[w.Field]; fmt.Sprintf("%+v", g) != fmt.Sprintf("%+v", w) {
			t.Errorf("%s:\n got %+v\nwant %+v", w.Field, g, w)
		}
	}
}

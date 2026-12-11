package comps

import (
	"context"
	"reflect"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
)

// TestExemptionsHandChecked is the hand-checked case: PIN 13331030130000
// (Jefferson Township, class 203, tax code 71080), from PTAXSIM 2025.0.0's own
// tables (testdata/fixture/ptaxsim_*).
//
// Tax year 2023, no homeowner exemption on the bill:
//
//	clerk AV 17,000 × final equalizer 3.0163 = EAV 51,277.1 → 51,277
//	bill as billed:          51,277 × 6.999% = $3,588.88 (PTAXSIM's tax_bill_total: $3,588.88)
//	with $10,000 off:        41,277 × 6.999% = $2,888.98
//	difference:      $3,588.88 − $2,888.98   = $699.90 = $10,000 × 6.999%
//
// Tax year 2022: AV 17,000 × 2.9237 = EAV 49,702.9 → 49,703; × 7.039% = $3,498.59,
// the bill on record; $10,000 × 7.039% = $703.90. In 2024 and 2025 the bill
// had the $10,000 exemption. $10,000 is the most common amount on 2022 and
// 2023 bills in the fixture, as countywide.
func TestExemptionsHandChecked(t *testing.T) {
	x, err := New(fixture.Open(t)).Exemptions(context.Background(), "13331030130000", CertificateOfError)
	if err != nil {
		t.Fatal(err)
	}
	want := []ExemptionYear{
		{Year: 2022, OnRecord: true, TypicalEAV: 10000, TaxRate: 7.039, TaxOnTypical: 703.90},
		{Year: 2023, OnRecord: true, TypicalEAV: 10000, TaxRate: 6.999, TaxOnTypical: 699.90},
		{Year: 2024, OnRecord: true, Homeowner: true, HomeownerEAV: 10000},
		{Year: 2025, OnRecord: true, Homeowner: true, HomeownerEAV: 10000},
	}
	if x == nil || !reflect.DeepEqual(figures(x.Years), want) {
		t.Fatalf("years = %+v\nwant    %+v", x, want)
	}
	if x.Source != "PTAXSIM 2025.0.0" || x.LatestYear != 2025 || x.Missing() != 2 {
		t.Errorf("source %q, latest %d, missing %d; want PTAXSIM 2025.0.0, 2025, 2", x.Source, x.LatestYear, x.Missing())
	}
}

// figures drops the wording, which the goldens cover.
func figures(ys []ExemptionYear) []ExemptionYear {
	out := append([]ExemptionYear(nil), ys...)
	for i := range out {
		out[i].Note, out[i].TaxNote = "", ""
		out[i].NotePhrase, out[i].TaxNotePhrase = Phrase{}, Phrase{}
	}
	return out
}

// TestExemptionsEdges covers what real data doesn't reach cleanly. Rows go
// straight into the typed tables of an otherwise empty build.
func TestExemptionsEdges(t *testing.T) {
	s := newSynth(t)
	exec := func(q string) {
		t.Helper()
		if _, err := s.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	e := New(s.db)
	w := CoEWindow{First: 2024, Last: 2026}

	// No PTAXSIM in the database (live mode): nothing to say, not "none".
	if x, err := e.Exemptions(context.Background(), "A", w); err != nil || x != nil {
		t.Fatalf("without PTAXSIM: %+v, %v; want nil, nil", x, err)
	}

	exec(`INSERT INTO data_source (name, version, last_year) VALUES ('ptaxsim', '1.0', 2025)`)
	exec(`INSERT INTO tax_year VALUES (2024, 3.0, 10000), (2025, 3.0, 10000)`)
	exec(`INSERT INTO tax_rate VALUES (2024, '1', 7.5), (2025, '1', 11.205238)`)
	exec(`INSERT INTO exemption VALUES
		('A', 2024, '1', 3383, 0),     -- EAV 10,149: $10,000 off would leave $149, under the $150 floor
		('A', 2025, '1', 30000, 0),    -- EAV 90,000, a six-decimal rate
		('B', 2024, '9', 30000, 0),    -- a tax code with no rate on record
		('B', 2025, '1', 30000, 5000)  -- a partial exemption is still an exemption`)

	tests := []struct {
		pin  string
		want []ExemptionYear
	}{
		{"A", []ExemptionYear{
			{Year: 2024, OnRecord: true, TypicalEAV: 10000, TaxRate: 7.5},
			// $10,000 × 11.205238% = $1,120.5238 → $1,120.52.
			{Year: 2025, OnRecord: true, TypicalEAV: 10000, TaxRate: 11.205238, TaxOnTypical: 1120.52},
			{Year: 2026}, // after the source's latest year
		}},
		{"B", []ExemptionYear{
			{Year: 2024, OnRecord: true, TypicalEAV: 10000},
			{Year: 2025, OnRecord: true, Homeowner: true, HomeownerEAV: 5000},
			{Year: 2026},
		}},
		{"C", []ExemptionYear{{Year: 2024}, {Year: 2025}, {Year: 2026}}}, // no bills at all
	}
	for _, tt := range tests {
		x, err := e.Exemptions(context.Background(), tt.pin, w)
		if err != nil {
			t.Fatal(err)
		}
		if got := figures(x.Years); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: %+v\nwant %+v", tt.pin, got, tt.want)
		}
	}
}

// TestReportExemptionsUnsupported: the section doesn't depend on the
// comparison, so a condo (unsupported) still gets it. 13331120411001 is the
// unsupported-condo golden: a new unit with bills only for 2024 (no
// homeowner exemption) and 2025 ($10,000).
func TestReportExemptionsUnsupported(t *testing.T) {
	r, err := New(fixture.Open(t)).Report(context.Background(), "13331120411001", 0)
	if err != nil {
		t.Fatal(err)
	}
	if r.Unsupported == "" || r.Exemptions == nil {
		t.Fatalf("unsupported %q, exemptions %+v", r.Unsupported, r.Exemptions)
	}
	got := r.Exemptions.Years
	if len(got) != 4 || got[0].OnRecord || got[1].OnRecord || got[2].Homeowner || !got[3].Homeowner {
		t.Errorf("years = %+v; want 2022–23 not on record, 2024 without, 2025 with", got)
	}
}

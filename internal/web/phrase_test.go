package web

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/golden"
	"github.com/assessgap/assessgap/internal/i18n"
)

// TestPhrasesMatchEngine renders every golden home's phrases in English
// (Cook's goldens and Lake's) and requires the engine's own strings: the
// reasons, why a property can't be compared, the search, the please-verify
// checks, the record next to similar homes, the exemption notes, and each
// similar home's features and differences. The website words them from
// i18n/en_engine.go and the CLI and the PDF from comps, so a sentence
// changed in one place and not the other fails here.
func TestPhrasesMatchEngine(t *testing.T) {
	counties := []struct {
		name  string
		e     *comps.Engine
		sc    comps.Scheme
		cases []golden.Case
	}{
		{"cook", comps.New(fixture.Open(t)), comps.Cook, golden.Cases},
		{"lake", comps.NewFor(fixture.OpenLake(t), comps.Lake), comps.Lake, golden.LakeCases},
	}
	checked := 0
	for _, county := range counties {
		for _, c := range county.cases {
			t.Run(county.name+"/"+c.Name, func(t *testing.T) {
				year := 0
				if len(c.Args) == 3 && c.Args[1] == "-year" {
					year, _ = strconv.Atoi(c.Args[2])
				}
				r, err := county.e.Report(context.Background(), c.Args[0], year)
				if errors.Is(err, comps.ErrNotFound) {
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				same := func(what, engine string, p comps.Phrase) {
					t.Helper()
					checked++
					if got := phraseText(i18n.En, p); got != engine {
						t.Errorf("%s:\n page   %q\n engine %q\n phrase %+v", what, got, engine, p)
					}
				}
				same("unsupported", r.Unsupported, r.UnsupportedPhrase)
				if len(r.ReasonPhrases) != len(r.Reasons) {
					t.Fatalf("%d reasons, %d phrases", len(r.Reasons), len(r.ReasonPhrases))
				}
				for i, why := range r.Reasons {
					same("reason "+strconv.Itoa(i), why, r.ReasonPhrases[i])
				}
				if r.Search != nil {
					same("search", r.Search.Description, r.Search.DescriptionPhrase)
				}
				for _, f := range r.Flags {
					same("flag "+f.Field, f.Message, f.Phrase)
				}
				for _, row := range r.OnFile {
					if got := i18n.T(i18n.En, "engine.onfile.label."+row.Field); got != row.Label() {
						t.Errorf("label %s: %q, engine %q", row.Field, got, row.Label())
					}
					same(row.Field+" recorded", row.Recorded, row.RecordedPhrase)
					same(row.Field+" typical", row.Typical, row.TypicalPhrase)
					same(row.Field+" compared", row.Compared(*r.Subject), row.ComparedPhrase(*r.Subject))
					for i, m := range row.Verify {
						same(row.Field+" verify", m, row.VerifyPhrases[i])
					}
				}
				if x := r.Exemptions; x != nil {
					for _, y := range x.Years {
						same("exemption note "+strconv.Itoa(y.Year), y.Note, y.NotePhrase)
						same("exemption tax "+strconv.Itoa(y.Year), y.TaxNote, y.TaxNotePhrase)
					}
				}
				if r.Subject == nil {
					return
				}
				features := func(who string, h comps.Home) {
					f, p := h.Features(), h.FeaturePhrases()
					same(who+" stories", f.Stories, p.Stories)
					same(who+" construction", f.Construction, p.Construction)
					same(who+" basement", f.Basement, p.Basement)
					same(who+" air", f.Air, p.Air)
					same(who+" fireplaces", f.Fireplaces, p.Fireplaces)
					same(who+" garage", f.Garage, p.Garage)
				}
				features("subject", *r.Subject)
				for _, cp := range r.Comps {
					features(cp.PIN, cp.Home)
					diff := comps.DifferencesIn(county.sc, *r.Subject, cp)
					if got := strings.Join(phraseTexts(i18n.En, comps.DifferencesPhrasesIn(county.sc, *r.Subject, cp)), " · "); got != diff {
						t.Errorf("differences %s:\n page   %q\n engine %q", cp.PIN, got, diff)
					}
				}
			})
		}
	}
	if checked < 1000 {
		t.Errorf("only %d phrases checked; did the goldens move?", checked)
	}
}

// TestEngineConstantsInCatalog: the engine's fixed sentences that the
// details page words from the catalog, and the Board's correction routes.
func TestEngineConstantsInCatalog(t *testing.T) {
	want := map[string]string{
		"engine.disclaimer":      comps.Disclaimer,
		"engine.lake_disclaimer": comps.LakeDisclaimer,
		"engine.exemptions.note": comps.ExemptionsNote,
	}
	for i, o := range comps.OtherExemptions {
		want[otherExemptionKeys[i]+".name"], want[otherExemptionKeys[i]+".who"] = o.Name, o.Who
	}
	for i, c := range bor.CorrectionRoutes {
		k := correctionKeys[i]
		want[k+".name"], want[k+".text"], want[k+".link"] = c.Name, c.Text, c.LinkText
	}
	for k, v := range want {
		if got := i18n.T(i18n.En, k); got != v {
			t.Errorf("%s:\n catalog %q\n source  %q", k, got, v)
		}
	}
	if len(otherExemptionKeys) != len(comps.OtherExemptions) || len(correctionKeys) != len(bor.CorrectionRoutes) {
		t.Error("a new exemption or correction route needs its catalog keys")
	}
}

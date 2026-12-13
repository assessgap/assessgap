package views

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
)

// TestPortalStepFollowsState checks that a township page's filing step 2
// reads as open only while the township is open (#111): before, a closed or
// unposted township's page said "While the Board has X open".
func TestPortalStepFollowsState(t *testing.T) {
	tests := []struct {
		state, open, want string
	}{
		{"open", "", "While the Board has Worth open,"},
		{"closed", "", "When the Board opens Worth again,"},
		{"upcoming", "December 1, 2026", "Once the Board opens Worth on December 1, 2026,"},
		{"unscheduled", "", "Once the Board opens Worth,"},
	}
	for _, tt := range tests {
		got := portalStep(context.Background(), TownshipData{Name: "Worth", Window: TownshipWindow{State: tt.state, Open: tt.open}})
		if !strings.HasPrefix(got, tt.want+" go to the Board's appeals portal") {
			t.Errorf("%s: %q, want it to start %q", tt.state, got, tt.want)
		}
	}
}

// TestEvidenceStep checks that step 3 names the evidence deadline whenever it
// applies, including a closed township's days before it (#187): before, a
// closed page left it out while appeals filed in time still had to upload.
func TestEvidenceStep(t *testing.T) {
	tests := []struct {
		name  string
		w     TownshipWindow
		dated bool
	}{
		{"open", TownshipWindow{State: "open", EvidenceDue: "December 18, 2026"}, true},
		{"upcoming", TownshipWindow{State: "upcoming", EvidenceDue: "December 18, 2026"}, true},
		{"closed, evidence ahead", TownshipWindow{State: "closed", EvidenceDue: "December 18, 2026", EvidenceAhead: true}, true},
		{"closed, evidence past", TownshipWindow{State: "closed", EvidenceDue: "December 18, 2026"}, false},
		{"not posted", TownshipWindow{State: "unscheduled"}, false},
	}
	for _, tt := range tests {
		got := evidenceStep(context.Background(), TownshipData{Name: "Hyde Park", Window: tt.w})
		if strings.Contains(got, "December 18, 2026") != tt.dated {
			t.Errorf("%s: %q; want the date in it: %v", tt.name, got, tt.dated)
		}
	}
}

// TestNbhdClosedEvidence: a neighborhood page's closed sentence adds the
// evidence deadline while it's ahead, and only then (#187).
func TestNbhdClosedEvidence(t *testing.T) {
	closed := "Hyde Park Township's 2026 Board of Review window closed on December 8, 2026. The Board opens it again next session."
	tests := []struct {
		ahead bool
		want  string
	}{
		{true, closed + " If you filed before it closed, evidence is due by December 18, 2026."},
		{false, closed},
	}
	for _, tt := range tests {
		w := TownshipWindow{State: "closed", Close: "December 8, 2026", EvidenceDue: "December 18, 2026", EvidenceAhead: tt.ahead}
		if got := nbhdWindowSentence(context.Background(), NbhdData{Township: "Hyde Park", Window: w}); got != tt.want {
			t.Errorf("ahead %v: %q\nwant %q", tt.ahead, got, tt.want)
		}
	}
}

// TestFileStepsMatchBor: the English catalog's filing steps say what bor's
// shared constants say, so a change to a rule there can't leave the township
// pages behind.
func TestFileStepsMatchBor(t *testing.T) {
	ctx := context.Background()
	step2 := portalStep(ctx, TownshipData{Name: "Worth", Window: TownshipWindow{State: "open"}})
	if want := "then the appeal type “" + bor.AppealType + "”."; !strings.Contains(step2, want) {
		t.Errorf("step 2 %q doesn't contain %q", step2, want)
	}
	step5 := T(ctx, "township.file.step5", i18n.A("days", bor.ReReviewDays), i18n.A("ptab_days", bor.PTABDays))
	want := fmt.Sprintf("%s Or you can appeal to the state Property Tax Appeal Board within %d days of the Board's written decision.", bor.ReReview, bor.PTABDays)
	if step5 != want {
		t.Errorf("step 5\n%q\nwant\n%q", step5, want)
	}
	if got := T(ctx, "frame.past_results"); got != PastResults {
		t.Errorf("frame.past_results = %q, want PastResults %q", got, PastResults)
	}
	if got := T(ctx, "data.caveat"); got != DataCaveat {
		t.Errorf("data.caveat = %q, want DataCaveat %q", got, DataCaveat)
	}
}

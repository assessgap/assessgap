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

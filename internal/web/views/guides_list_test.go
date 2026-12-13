package views

import (
	"testing"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
)

// TestGuideReReview: the guides state Board Rule 26 as bor.ReReview does
// (the guided check and the report use that), so the catalog's copy can't
// drift from it.
func TestGuideReReview(t *testing.T) {
	if got := i18n.T(i18n.En, "guide.after_you_file.rereview", i18n.A("days", bor.ReReviewDays)); got != bor.ReReview {
		t.Errorf("guide.after_you_file.rereview = %q\nbor.ReReview = %q", got, bor.ReReview)
	}
}

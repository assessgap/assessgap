package web

import (
	"testing"

	"github.com/assessgap/assessgap/internal/bor"
	"github.com/assessgap/assessgap/internal/i18n"
)

// TestFlowBorWords: the guided check's English catalog repeats bor's
// published wording (the PDF and the CLI use bor's), so the two can't drift.
func TestFlowBorWords(t *testing.T) {
	for key, want := range map[string]string{
		"flow.route.assessor.text":  bor.CorrectionRoutes[0].Text,
		"flow.route.assessor.link":  bor.CorrectionRoutes[0].LinkText,
		"flow.route.board.text":     bor.CorrectionRoutes[1].Text,
		"flow.bor.condo_photo":      bor.CondoPhoto,
		"flow.bor.tax_bill":         bor.TaxBill,
		"flow.file.step.type_value": bor.AppealType,
	} {
		if got := i18n.T(i18n.En, key); got != want {
			t.Errorf("%s = %q; bor has %q", key, got, want)
		}
	}
	if got := i18n.T(i18n.En, "flow.bor.rereview", i18n.A("days", bor.ReReviewDays)); got != bor.ReReview {
		t.Errorf("flow.bor.rereview = %q; bor has %q", got, bor.ReReview)
	}
}

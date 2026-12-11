package views

import (
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/bor"
)

// TestGuideReReview: the guide answer that quotes Board Rule 26 says it as
// bor.ReReview does (the guided check and the report use that), so the
// catalog's copy can't drift from it.
func TestGuideReReview(t *testing.T) {
	found := false
	for _, g := range Guides {
		for _, q := range g.FAQ {
			if strings.Contains(q.A, "re-review within") {
				found = true
				if !strings.HasPrefix(q.A, bor.ReReview+" ") {
					t.Errorf("%s: %q\ndoesn't start with bor.ReReview %q", g.Slug, q.A, bor.ReReview)
				}
			}
		}
	}
	if !found {
		t.Error("no guide answer quotes the re-review rule")
	}
}

package views

import "testing"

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
		got := portalStep(TownshipData{Name: "Worth", Window: TownshipWindow{State: tt.state, Open: tt.open}})
		if got != tt.want {
			t.Errorf("%s: %q, want %q", tt.state, got, tt.want)
		}
	}
}

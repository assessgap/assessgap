package format

import "testing"

// TestFigures pins the rounding and sign of the figures every surface prints.
// The goldens see these only on whole-dollar inputs, so truncating instead of
// rounding (Money(1234.5) = "$1,234") would pass them.
func TestFigures(t *testing.T) {
	tests := []struct{ call, got, want string }{
		{"Money(1234.5)", Money(1234.5), "$1,235"},
		{"Money(1234.49)", Money(1234.49), "$1,234"},
		{"Money(0.5)", Money(0.5), "$1"},
		{"Num(1079.5)", Num(1079.5), "1,080"},
		{"PerSF(13.2551)", PerSF(13.2551), "$13.26"},
		{"Gap(0.123, false)", Gap(0.123, false), "12% above"},
		{"Gap(-0.05, false)", Gap(-0.05, false), "5% below"},
		{"Gap(0.005, true)", Gap(0.005, true), "about equal to"},
		{"Miles(-1)", Miles(-1, "?"), "?"},
		{"Miles(0.099)", Miles(0.099, "?"), "<0.1 mi"},
		{"Miles(0.1)", Miles(0.1, "?"), "0.1 mi"},
		{"Baths(1.5)", Baths(1.5), "1.5"},
		{"Baths(2)", Baths(2), "2"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.call, tt.got, tt.want)
		}
	}
}

func TestPIN(t *testing.T) {
	tests := []struct{ in, want string }{
		{"13281000270000", "13-28-100-027-0000"},
		{"1328", "1328"},
	}
	for _, tt := range tests {
		if got := PIN(tt.in); got != tt.want {
			t.Errorf("PIN(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

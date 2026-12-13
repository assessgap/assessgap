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

// TestAddress: how a county address reads on every surface (#205).
func TestAddress(t *testing.T) {
	tests := []struct{ in, want string }{
		{"5555 W BELMONT AVE", "5555 W Belmont Ave"},
		{"5503 W CAL-SAG RD", "5503 W Cal-Sag Rd"},                 // after a hyphen
		{"12553 PARKSIDE AVE HSE", "12553 Parkside Ave"},           // the house marker
		{"12 168TH PL G-2", "12 168th Pl G-2"},                     // a unit stays as written
		{"2045 N LA CROSSE AVE 1-A", "2045 N La Crosse Ave 1-A"},   // was "1-a"
		{"12 N O'BRIEN ST", "12 N O'Brien St"},                     // was "O'brien"
		{"12 ST JOHN'S PL", "12 St John's Pl"},                     // a possessive isn't a prefix
		{"2100 N LOCKWOOD AVE HOUSE", "2100 N Lockwood Ave House"}, // only HSE
		{"12 HSE", "12 Hse"},                                       // no street left without it
		{"12 HSE RD", "12 Hse Rd"},                                 // only as the last word
		{"100 N - ST", "100 N - St"},                               // a lone hyphen
		{"608 S HIGHLAND AVE 2S", "608 S Highland Ave 2S"},         // a unit ending in a letter
		{"12 OAK ST 2N", "12 Oak St 2N"},                           // not the direction "n"
		{"5102 W BELDEN AVE 1ST F", "5102 W Belden Ave 1st F"},     // an ordinal floor
		{"12 CAFÉ-ÉLAN ST", "12 Café-Élan St"},                     // letters past ASCII
		{"12 N O’BRIEN ST", "12 N O’Brien St"},                     // a curly apostrophe
	}
	for _, tt := range tests {
		if got := Address(tt.in); got != tt.want {
			t.Errorf("Address(%q) = %q, want %q", tt.in, got, tt.want)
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

package address

import "testing"

func TestSplit(t *testing.T) {
	for _, tt := range []struct{ in, street, unit string }{
		{"100 W SAMPLE AVE 203", "100 W SAMPLE AVE", "203"},
		{"9 ST. EXAMPLE DR 201", "9 ST. EXAMPLE DR", "201"},
		{"5555 W BELMONT AVE UNIT 2", "5555 W BELMONT AVE", "2"},
		{"100 MAIN ST #3", "100 MAIN ST", "3"},
		{"100 MAIN ST # 3B", "100 MAIN ST", "3B"},
		{"2106 N LARAMIE AVE 1", "2106 N LARAMIE AVE", "1"}, // #205
		{"12 168TH PL G-2", "12 168TH PL", "G-2"},
		{"10 E OAK ST B", "10 E OAK ST", "B"},
		// Not units.
		{"12 119TH ST", "12 119TH ST", ""},
		{"12553 PARKSIDE AVE HSE", "12553 PARKSIDE AVE HSE", ""},
		{"12 N LAKE VIEW DR N", "12 N LAKE VIEW DR N", ""},
		{"10000 S AVENUE O", "10000 S AVENUE O", ""},
		{"1234 N HWY 41", "1234 N HWY 41", ""},
		{"12 ISLE CIR 4 2", "12 ISLE CIR 4 2", ""},
		{"100 MAIN ST 1234567", "100 MAIN ST 1234567", ""},
		{"12 OAK AVE 45873", "12 OAK AVE 45873", ""}, // a ZIP code, not a unit
		{"12 ELM CT 0", "12 ELM CT 0", ""},
		{"12 E PINE DR 4713", "12 E PINE DR", "4713"},
		{"ST 5", "ST 5", ""},
		{"100 MAIN ST 1ST", "100 MAIN ST 1ST", ""}, // a floor
		{"100 MAIN ST 2ND", "100 MAIN ST 2ND", ""},
		{"", "", ""},
	} {
		if s, u := Split(tt.in); s != tt.street || u != tt.unit {
			t.Errorf("Split(%q) = %q, %q; want %q, %q", tt.in, s, u, tt.street, tt.unit)
		}
	}
}

// TestMailUnit: a unit comes from the mailing address only when the rest of
// it is the property's own street and city. Addresses are made up.
func TestMailUnit(t *testing.T) {
	for _, tt := range []struct{ prop, city, mail, mailCity, want string }{
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE 203", "SAMPLEVILLE", "203"},
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 WEST SAMPLE AVENUE APT 203", "Sampleville", "203"},
		{"9 ST. EXAMPLE DR", "TESTON", "9 SAINT EXAMPLE DRIVE #2B", "TESTON", "2B"},
		{"9 ST. EXAMPLE DR", "TESTON", "9  ST EXAMPLE DR  UNIT 4", "TESTON ", "4"},
		// Never a guess.
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE", "SAMPLEVILLE", ""},              // no unit
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "102 W SAMPLE AVE 203", "SAMPLEVILLE", ""},          // another number
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE 203", "CHICAGO", ""},              // another city
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE 203", "SAMPLEVILLE", "203"},           // street type left out
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE203", "SAMPLEVILLE", "203"},        // run together
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE ST 203", "SAMPLEVILLE", ""},           // another street type
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE 45873", "SAMPLEVILLE", ""},            // a ZIP code
		{"100 AVE", "SAMPLEVILLE", "100 203", "SAMPLEVILLE", ""},                                // no street name
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE 2 REAR", "SAMPLEVILLE", ""},       // two tokens
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE REAR", "SAMPLEVILLE", ""},         // a word
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE N", "SAMPLEVILLE", ""},            // a direction
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE CT", "SAMPLEVILLE", ""},           // a street type
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE 1234567", "SAMPLEVILLE", ""},      // too long
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "PO BOX 203", "SAMPLEVILLE", ""},                    // a box
		{"100 W SAMPLE AVE", "", "100 W SAMPLE AVE 203", "", ""},                                // no city
		{"100 W SAMPLE", "SAMPLEVILLE", "100 W SAMPLE AVE", "SAMPLEVILLE", ""},                  // AVE isn't a unit
		{"100 W SAMPLE AVE", "SAMPLEVILLE", "100 W SAMPLE AVE STE 203 FL 2", "SAMPLEVILLE", ""}, // more after
	} {
		if got := MailUnit(tt.prop, tt.city, tt.mail, tt.mailCity); got != tt.want {
			t.Errorf("MailUnit(%q, %q, %q, %q) = %q, want %q", tt.prop, tt.city, tt.mail, tt.mailCity, got, tt.want)
		}
	}
}

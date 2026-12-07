package signup

import (
	"strings"
	"testing"
)

// TestAddress: only a bare, printable address reaches a header or a link.
func TestAddress(t *testing.T) {
	tests := []struct {
		in, want string // want "" for rejected
	}{
		{"Ann@Example.com", "ann@example.com"},
		{"  bo.smith+tax@mail.example.org ", "bo.smith+tax@mail.example.org"},
		{"Cy <cy@example.com>", ""},
		{"cy@example.com (Cy)", ""},
		{"a@example.com\r\nBcc: b@example.com", ""},
		{"a@example.com\nBcc: b@example.com", ""},
		{"a b@example.com", ""},
		{`"a b"@example.com`, ""},
		{"a@localhost", ""},
		{"a@[127.0.0.1]", ""},
		{"a@example.com.", ""},
		{"a@-.com", ""},
		{"x@b.c%d.com", ""},
		{"a@example.c0m", ""},
		{"a@ex-ample.co.uk", "a@ex-ample.co.uk"},
		{"@example.com", ""},
		{"añ@example.com", ""},
		{strings.Repeat("a", 250) + "@example.com", ""},
		{"", ""},
	}
	for _, tt := range tests {
		got, err := Address(tt.in)
		if got != tt.want || (err == nil) != (tt.want != "") {
			t.Errorf("Address(%q) = %q, %v; want %q", tt.in, got, err, tt.want)
		}
	}
}

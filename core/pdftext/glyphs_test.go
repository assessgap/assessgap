package pdftext

import (
	"fmt"
	"strings"
	"testing"
)

// onePage is a minimal PDF: one page whose content stream is content, with a
// simple font F1 whose glyphs are all 500/1000 wide.
func onePage(content string) []byte {
	widths := strings.TrimSpace(strings.Repeat("500 ", 95))
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 32 /Widths [" + widths + "] >>",
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	for i, o := range objs {
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	b.WriteString("trailer << /Root 1 0 R >>\n%%EOF\n")
	return []byte(b.String())
}

// Glyphs land where the text matrix puts them: along the line by the font's
// widths and the TJ adjustments, and for text turned a quarter turn, with
// the line and the position along it swapped.
func TestPages(t *testing.T) {
	for _, tc := range []struct {
		name, content string
		want          string
	}{
		{"upright", "BT /F1 10 Tf 1 0 0 1 100 700 Tm (AB) Tj [(C) -1000 (D)] TJ ET", "A@700/100 B@700/105 C@700/110 D@700/125"},
		{"turned", "BT /F1 10 Tf 0 1 -1 0 50 200 Tm (AB) Tj ET", "A@50/200 B@50/205"},
		{"Td moves the line", "BT /F1 10 Tf 1 0 0 1 100 700 Tm (A) Tj 0 -12 Td (B) Tj ET", "A@700/100 B@688/100"},
	} {
		pages, err := Pages(onePage(tc.content))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, g := range pages[0] {
			got = append(got, fmt.Sprintf("%s@%g/%g", g.R, g.Line, g.Pos))
		}
		if s := strings.Join(got, " "); s != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, s, tc.want)
		}
	}
}

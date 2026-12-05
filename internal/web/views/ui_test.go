package views

import (
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// allowedRaw are the real exceptions to TestNoRawStyles: a file and the
// exact string literal (or tag) that may use a raw style, and why. Keep it
// short; a page that needs a new look needs a new component in ui.templ.
var allowedRaw = []struct{ file, literal, why string }{
	// The charts' legends draw the chart's own marks (the home's ringed dot,
	// the hollow and filled dots), so they match the SVG rather than a
	// component.
	{"flow.templ", "size-3 rounded-full bg-ink ring-2 ring-white outline-2 outline-ink", "chart legend: your home"},
	{"flow.templ", "size-2.5 rounded-full bg-white ring-[1.5px] ring-slate-500 ring-inset", "chart legend: similar homes"},
	{"report.templ", "size-3 rounded-full bg-ink ring-2 ring-white outline-2 outline-ink", "chart legend: your home"},
	{"report.templ", "size-2.5 rounded-full bg-slate-600", "chart legend: homes assessed lower"},
	{"report.templ", "size-2.5 rounded-full bg-white ring-[1.5px] ring-slate-500 ring-inset", "chart legend: similar homes"},
	// The phone menu is a disclosure menu that floats over the page, not a
	// Fold in the page's flow.
	{"nav.templ", "<details", "phone menu"},
	{"nav.templ", "<summary", "phone menu"},
}

// TestNoRawStyles keeps the site's look in one place: no template or view
// code outside ui.templ and ui.go may write its own width (max-w-*), corner
// radius, shadow, ring, outline or focus style, link underline, or a bare
// <button>, <details>, <summary> or <h1>. Those come from the components
// (Page, Reading, Card, Button, LinkButton, TextLink, ActionLink, BackLink,
// Fold, Heading, Badge…), so two pages can't drift apart again.
func TestNoRawStyles(t *testing.T) {
	files, err := filepath.Glob("*.templ")
	if err != nil {
		t.Fatal(err)
	}
	goFiles, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, goFiles...)
	used := make([]bool, len(allowedRaw))
	for _, f := range files {
		if f == "ui.templ" || f == "ui.go" || strings.HasSuffix(f, "_templ.go") || strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range rawStyles(t, f, string(src)) {
			ok := false
			for i, a := range allowedRaw {
				if a.file == f && a.literal == h.literal {
					ok, used[i] = true, true
				}
			}
			if !ok {
				t.Errorf("%s:%d: %s in %q: use the components in ui.templ (or, for a real exception, add it to allowedRaw with a reason)", f, h.line, h.what, h.literal)
			}
		}
	}
	for i, a := range allowedRaw {
		if !used[i] {
			t.Errorf("allowedRaw: %s %q no longer appears; remove it", a.file, a.literal)
		}
	}
}

type rawStyle struct {
	line          int
	what, literal string
}

var (
	quoted  = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
	rawTags = regexp.MustCompile(`<(button|details|summary|h1)[\s>]`)
)

// rawStyles finds the raw styles in one file: in a .templ file, the banned
// tags and every quoted string (class values, templ.KV arguments); in a .go
// file, every string literal.
func rawStyles(t *testing.T, name, src string) []rawStyle {
	var out []rawStyle
	check := func(line int, lit string) {
		for _, tok := range strings.Fields(lit) {
			if what := rawClass(tok); what != "" {
				out = append(out, rawStyle{line, what + " (" + tok + ")", lit})
			}
		}
	}
	if strings.HasSuffix(name, ".go") {
		fset := token.NewFileSet()
		file := fset.AddFile(name, -1, len(src))
		var s scanner.Scanner
		s.Init(file, []byte(src), nil, 0)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok == token.STRING {
				v, err := strconv.Unquote(lit)
				if err != nil {
					t.Fatalf("%s: %v", fset.Position(pos), err)
				}
				check(fset.Position(pos).Line, v)
			}
		}
		return out
	}
	for i, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		for _, m := range rawTags.FindAllStringSubmatch(line, -1) {
			out = append(out, rawStyle{i + 1, "a bare <" + m[1] + ">", "<" + m[1]})
		}
		for _, q := range quoted.FindAllString(line, -1) {
			check(i+1, q[1:len(q)-1])
		}
	}
	return out
}

// rawClass names what a Tailwind class sets if it's one the components own,
// else "".
func rawClass(c string) string {
	base := c
	// The variant prefixes end at the last ':' outside brackets.
	depth := 0
	for i, r := range c {
		switch r {
		case '[':
			depth++
		case ']':
			depth--
		case ':':
			if depth == 0 {
				variant := c[:i+1]
				if strings.Contains(variant, "focus") {
					return "a focus style"
				}
				base = c[i+1:]
			}
		}
	}
	base = strings.TrimSuffix(base, "!")
	is := func(name string) bool { return base == name || strings.HasPrefix(base, name+"-") }
	switch {
	case strings.HasPrefix(base, "max-w-"):
		return "a width"
	case is("rounded"):
		return "a corner radius"
	case is("shadow"):
		return "a shadow"
	case is("ring"):
		return "a ring"
	case is("outline"):
		return "an outline"
	case is("underline") || is("decoration"):
		return "a link underline"
	}
	return ""
}

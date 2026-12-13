package views

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// TestTodoListMarkup: numbered cards are an ordered list whose visible
// numerals are hidden from screen readers, which say the position
// themselves; other cards are a plain list without numerals (#195).
func TestTodoListMarkup(t *testing.T) {
	todos := []Todo{{Title: "A", Text: "a"}, {Title: "B", Text: "b"}}
	numeral := regexp.MustCompile(`<span[^>]*>(\d)</span>`)
	hidden := regexp.MustCompile(`<span aria-hidden="true"[^>]*>(\d)</span>`)
	// role=list keeps an <ol> a list in WebKit, which drops the role when
	// list-style is none (Tailwind's base).
	tests := []struct {
		name     string
		numbered bool
		open     string
		list     string
		numerals int // all of them aria-hidden
	}{
		{"numbered", true, `<ol role="list" `, "ol", 2},
		{"plain", false, "<ul ", "ul", 0},
	}
	for _, tt := range tests {
		got := render(t, todoList(todos, tt.numbered))
		if !strings.HasPrefix(got, tt.open) || !strings.HasSuffix(got, "</"+tt.list+">") {
			t.Errorf("%s: doesn't open with %s: %s", tt.name, tt.open, got)
		}
		if n, h := len(numeral.FindAllString(got, -1)), len(hidden.FindAllString(got, -1)); n != tt.numerals || h != tt.numerals {
			t.Errorf("%s: %d numerals, %d hidden; want %d, all hidden", tt.name, n, h, tt.numerals)
		}
		if strings.Contains(got, "sr-only") {
			t.Errorf("%s: has screen-reader-only text: %s", tt.name, got)
		}
	}
}

// TestStepNavNarrowDesktop: on a desktop the labeled step bar is shown only
// in a container at least 56 rem wide, measured in the root's rem, and
// "Step 2 of 3" over a bar takes its place below that, so text enlarged by
// the root font size doesn't push the bar off the screen; the labels may
// wrap (#189). Only a browser shows the layout; this pins the markup that
// makes it.
func TestStepNavNarrowDesktop(t *testing.T) {
	got := render(t, StepNav(FlowHead{Name: "1 Main St", Step: 2, Total: 3, Label: "Quick checks",
		Steps: []string{"Where you stand", "Quick checks", "Your evidence"}}))
	_, desktop, ok := strings.Cut(got, `<div class="hidden lg:block">`)
	if !ok {
		t.Fatalf("no desktop bar: %s", got)
	}
	for _, want := range []string{`<div class="mt-4 @container"><div class="@4xl:hidden"><p class="text-sm font-medium text-slate-800">`,
		`<ol role="list" aria-label="Progress" class="hidden items-center gap-3 @4xl:flex"`} {
		if !strings.Contains(desktop, want) {
			t.Errorf("desktop bar lacks %s:\n%s", want, desktop)
		}
	}
	if strings.Contains(desktop, "whitespace-nowrap") {
		t.Errorf("desktop bar's labels can't wrap:\n%s", desktop)
	}
}

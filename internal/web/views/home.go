package views

import (
	"context"
	"io"
	"strings"

	"github.com/a-h/templ"
)

// attrText escapes s for a double-quoted attribute the way the page always
// wrote the sample chart's label: an apostrophe stays as is (templ would
// write &#39;), so the English page's bytes don't move.
var attrText = strings.NewReplacer(`&`, "&amp;", `<`, "&lt;", `>`, "&gt;", `"`, "&#34;")

// sampleDots are the sample chart's similar homes: a row of dots, and three
// stacked above it. Written here, not in a templ loop, which inside
// sampleSVG would drop the spaces between them the page always had.
func sampleDots() string {
	var b strings.Builder
	b.WriteString(" ")
	for _, x := range []int{22, 44, 62, 76, 90, 100, 110, 128, 142, 152, 162, 174, 186, 200, 274, 300} {
		b.WriteString(`<circle cx="` + px(float64(x)) + `" cy="110" r="5" class="fill-slate-400"></circle> `)
	}
	for _, x := range []int{120, 134, 148} {
		b.WriteString(`<circle cx="` + px(float64(x)) + `" cy="97" r="5" class="fill-slate-400"></circle> `)
	}
	return b.String()
}

// sampleSVG is the home page's sample chart's <svg>, named by label for
// screen readers, around its children (the drawing).
func sampleSVG(label string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, `<svg viewBox="0 0 360 150" class="mt-3 h-auto w-full" role="img" aria-label="`+attrText.Replace(label)+`">`); err != nil {
			return err
		}
		kids := templ.GetChildren(ctx)
		if err := kids.Render(templ.ClearChildren(ctx), w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</svg>")
		return err
	})
}

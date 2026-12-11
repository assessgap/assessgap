package views

import (
	"context"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/i18n"
)

// TestMsgRender: a message's text is written as template text, its values
// escaped, its wrappers rendered by the components given (or as the literal
// tag), as templ would write the same markup.
func TestMsgRender(t *testing.T) {
	var b strings.Builder
	m := "We couldn't find <q>{q}</q>. See <link>dates for {town}</link>, or <strong>call</strong>."
	err := renderParts(context.Background(), &b, i18n.Parse(m), []i18n.Arg{
		i18n.A("q", `<script>"x"`),
		i18n.A("town", "O'Hare & Co"),
		i18n.A("link", TextLink("/townships", "", nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `We couldn't find <q>&lt;script&gt;&#34;x&#34;</q>. See <a href="/townships" class="`
	if got := b.String(); !strings.HasPrefix(got, want) || !strings.Contains(got, `>dates for O&#39;Hare &amp; Co</a>, or <strong>call</strong>.`) {
		t.Errorf("got %s", got)
	}
}

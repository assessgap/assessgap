package views

import (
	"context"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/i18n"
)

// TestMsgEnglish: English words in a translation, and a message English
// stands in for, are marked lang="en" so a screen reader reads them in
// English (WCAG 3.1.2).
func TestMsgEnglish(t *testing.T) {
	var b strings.Builder
	es := i18n.With(context.Background(), i18n.Es)
	if err := renderParts(es, &b, i18n.Parse("La <en>Board of Review</en> (Junta de Revisión) y <link><en>Assessor</en></link>"), []i18n.Arg{i18n.A("link", TextLink("/il/cook/townships", "", nil))}); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); !strings.HasPrefix(got, `La <span lang="en">Board of Review</span> (Junta de Revisión) y <a href="/es/il/cook/townships"`) || !strings.HasSuffix(got, `<span lang="en">Assessor</span></a>`) {
		t.Errorf("got %s", got)
	}
	// A language with no catalog: every message is English's, marked so.
	b.Reset()
	if err := Msg("frame.languages").Render(i18n.With(context.Background(), i18n.Lang("xx")), &b); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); got != `<span lang="en">Language</span>` {
		t.Errorf("an English fallback: %s", got)
	}
	b.Reset()
	if err := Msg("frame.languages").Render(es, &b); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); got != "Idioma" {
		t.Errorf("a Spanish message: %s", got)
	}
}

// TestMsgRender: a message's text is written as template text, its values
// escaped, its wrappers rendered by the components given (or as the literal
// tag), as templ would write the same markup.
func TestMsgRender(t *testing.T) {
	var b strings.Builder
	m := "We couldn't find <q>{q}</q>. See <link>dates for {town}</link>, or <strong>call</strong>."
	err := renderParts(context.Background(), &b, i18n.Parse(m), []i18n.Arg{
		i18n.A("q", `<script>"x"`),
		i18n.A("town", "O'Hare & Co"),
		i18n.A("link", TextLink("/il/cook/townships", "", nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `We couldn't find <q>&lt;script&gt;&#34;x&#34;</q>. See <a href="/il/cook/townships" class="`
	if got := b.String(); !strings.HasPrefix(got, want) || !strings.Contains(got, `>dates for O&#39;Hare &amp; Co</a>, or <strong>call</strong>.`) {
		t.Errorf("got %s", got)
	}
	// On a Spanish page the link inside the message keeps the language.
	b.Reset()
	err = renderParts(i18n.With(context.Background(), i18n.Es), &b, i18n.Parse("see <link>dates</link>"), []i18n.Arg{i18n.A("link", TextLink("/il/cook/townships", "", nil))})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `href="/es/il/cook/townships"`) {
		t.Errorf("a link in a Spanish message: %s", b.String())
	}
}

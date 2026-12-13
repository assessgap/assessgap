package views

import (
	"context"
	"fmt"
	"io"
	"maps"

	"github.com/a-h/templ"
	"github.com/assessgap/assessgap/internal/i18n"
)

// The page's language comes from the render context (package web puts it
// there for each request), so no component's signature carries it.

// lang is the language the page is rendered in.
func lang(ctx context.Context) i18n.Lang { return i18n.From(ctx) }

// Msg renders the catalog message key in the page's language: its text as
// written (it is template text), each {slot} HTML-escaped (or rendered, when
// its value is a component), and each <name>…</name> wrapped by the
// component args give name (a component that renders its children, such
// as TextLink), or written as that literal tag when none is given.
func Msg(key string, args ...i18n.Arg) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		m, in := i18n.Find(lang(ctx), key)
		return renderIn(ctx, w, m, in, args)
	})
}

// MsgN renders the plural form of key for count n, with n as its {n} slot
// unless args give one.
func MsgN(key string, n int, args ...i18n.Arg) templ.Component {
	if _, ok := i18n.Value(args, "n"); !ok {
		args = append(args[:len(args):len(args)], i18n.A("n", n)) // a copy: never the caller's array
	}
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		m, in := i18n.FindN(lang(ctx), key, n)
		return renderIn(ctx, w, m, in, args)
	})
}

// renderIn renders message m, which is in language in. When that isn't the
// page's language (a translation lacks the key and English stands in), the
// message is wrapped in <span lang="en"> so a screen reader reads it in
// English (WCAG 3.1.2).
func renderIn(ctx context.Context, w io.Writer, m string, in i18n.Lang, args []i18n.Arg) error {
	if in == lang(ctx) {
		return renderParts(ctx, w, i18n.Parse(m), args)
	}
	if _, err := io.WriteString(w, `<span lang="`+string(in)+`">`); err != nil {
		return err
	}
	if err := renderParts(ctx, w, i18n.Parse(m), args); err != nil {
		return err
	}
	_, err := io.WriteString(w, "</span>")
	return err
}

func renderParts(ctx context.Context, w io.Writer, ps []i18n.Part, args []i18n.Arg) error {
	for _, p := range ps {
		var err error
		switch {
		case p.Slot != "":
			err = renderValue(ctx, w, args, p.Slot)
		case p.Wrap != "":
			kids := p.Children
			inner := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				return renderParts(ctx, w, kids, args)
			})
			if p.Wrap == i18n.EnglishWrap {
				// English words in a translation: an office's or a form's name.
				if _, err = io.WriteString(w, `<span lang="en">`); err == nil {
					if err = inner.Render(ctx, w); err == nil {
						_, err = io.WriteString(w, "</span>")
					}
				}
				break
			}
			if c, ok := argComponent(args, p.Wrap); ok {
				err = c.Render(templ.WithChildren(ctx, inner), w)
				break
			}
			if _, err = io.WriteString(w, "<"+p.Wrap+">"); err == nil {
				if err = inner.Render(ctx, w); err == nil {
					_, err = io.WriteString(w, "</"+p.Wrap+">")
				}
			}
		default:
			_, err = io.WriteString(w, p.Text)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func argComponent(args []i18n.Arg, name string) (templ.Component, bool) {
	v, ok := i18n.Value(args, name)
	if !ok {
		return nil, false
	}
	c, ok := v.(templ.Component)
	return c, ok
}

func renderValue(ctx context.Context, w io.Writer, args []i18n.Arg, name string) error {
	v, ok := i18n.Value(args, name)
	if !ok {
		return nil
	}
	if c, ok := v.(templ.Component); ok {
		return c.Render(ctx, w)
	}
	_, err := io.WriteString(w, templ.EscapeString(fmt.Sprint(v)))
	return err
}

// T is the message key in the page's language as plain text, for an
// attribute or a Go string the template escapes itself.
func T(ctx context.Context, key string, args ...i18n.Arg) string {
	return i18n.T(lang(ctx), key, args...)
}

// TN is T's plural form for count n, with n as its {n} slot unless args
// give one.
func TN(ctx context.Context, key string, n int, args ...i18n.Arg) string {
	return i18n.TN(lang(ctx), key, n, args...)
}

// Href is the site path p in the page's language ("/il/cook/townships" on a
// Spanish page is "/es/il/cook/townships"). External links, fragments and files
// that are the same in every language come back unchanged.
func Href(ctx context.Context, p string) templ.SafeURL {
	return templ.SafeURL(i18n.Path(lang(ctx), p))
}

// HrefString is Href as a string, for attributes that aren't URLs to templ
// (hx-get, action).
func HrefString(ctx context.Context, p string) string { return i18n.Path(lang(ctx), p) }

// translated reports whether the page is in a language other than English.
func translated(ctx context.Context) bool { return lang(ctx) != i18n.En }

// jsWords is a's attributes plus, on a translated page, the words flow.js
// shows after a click, in the page's language: pairs of an attribute and a
// catalog key. flow.js has the English words itself, so an English page
// carries none and its markup stays as it was.
func jsWords(ctx context.Context, a templ.Attributes, pairs ...string) templ.Attributes {
	if !translated(ctx) {
		return a
	}
	out := maps.Clone(a)
	for i := 0; i+1 < len(pairs); i += 2 {
		out[pairs[i]] = T(ctx, pairs[i+1])
	}
	return out
}

// englishFile is a's attributes plus, on a translated page, hreflang="en"
// and the file's type: for the evidence report's PDF, which is English in
// every language. An English page's link stays as it was.
func englishFile(ctx context.Context, a templ.Attributes, typ string) templ.Attributes {
	if !translated(ctx) {
		return a
	}
	out := maps.Clone(a)
	out["hreflang"], out["type"] = "en", typ
	return out
}

// externalEnglish says a link on a translated page leads to another site,
// all of which (the county's and the state's offices, the source code) are
// in English: the link gets hreflang="en", and newTab says so in words.
func externalEnglish(ctx context.Context, href string) bool {
	return translated(ctx) && external(href)
}

// otherLangs are ls without the page's own language.
func otherLangs(ls []langItem) []langItem {
	var out []langItem
	for _, l := range ls {
		if !l.Current {
			out = append(out, l)
		}
	}
	return out
}

// englishURL is the page's English version, as the language strip links to
// it; "" when no other language is on.
func englishURL(ctx context.Context) string {
	for _, l := range langItems(ctx) {
		if l.Lang == i18n.En {
			return l.URL
		}
	}
	return ""
}

// langItem is one of the site's languages in the language strip: its name,
// in itself, whether the page is in it, and the same page in it.
type langItem struct {
	Lang    i18n.Lang
	Current bool
	URL     string
}

// langItems are every enabled language, English first and always in the
// same order, the page's own marked Current; none when the server enables
// no other language. Each leads to the share's SwitchPath (the page itself,
// or where a handler says the switch should go) in that language.
func langItems(ctx context.Context) []langItem {
	sh := shareFrom(ctx)
	if len(sh.Langs) == 0 {
		return nil
	}
	cur := lang(ctx)
	to := sh.SwitchPath
	if to == "" {
		to = sh.PathQuery
	}
	var out []langItem
	for _, l := range append([]i18n.Lang{i18n.En}, sh.Langs...) {
		out = append(out, langItem{l, l == cur, i18n.Path(l, to)})
	}
	return out
}

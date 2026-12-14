package i18n

import (
	"fmt"
	"html"
	"log/slog"
	"strings"
	"sync"
)

// Catalog maps a message key ("home.lead") to its text in one language.
//
// A message is an HTML fragment written like template text (an apostrophe
// stays as is; an entity such as &nbsp; may appear) with two kinds of slot:
//   - {name}: a value, HTML-escaped when the message is rendered;
//   - <name>…</name>: words wrapped by a component the template passes,
//     such as a link or <strong>. Translators move the tags with the words.
//   - <en>…</en>, in a translation only: English words in it, such as an
//     office's or a form's official name ("<en>Board of Review</en> (Junta
//     de Revisión)"). A page renders them as <span lang="en">, so a screen
//     reader says them in English; plain text drops the tag.
//
// Plural forms are separate keys: "x#one", "x#few", "x#many", "x#other"
// (see N).
type Catalog map[string]string

// catalogs holds every language's messages, filled by each area's file
// (en_frame.go, es_frame.go, …) at init.
var catalogs = map[Lang]Catalog{}

// duplicates are keys two of a language's files define: a programming
// error that TestCatalogs reports.
var duplicates []string

// add merges c into language l's catalog.
func add(l Lang, c Catalog) { //nolint:unparam // only English's files call it until es_*.go and pl_*.go exist
	m := catalogs[l]
	if m == nil {
		m = Catalog{}
		catalogs[l] = m
	}
	for k, v := range c {
		if _, dup := m[k]; dup {
			duplicates = append(duplicates, fmt.Sprintf("%s %s", l, k))
		}
		m[k] = v
	}
}

// Keys is a copy of language l's catalog, for tests and the translation
// tools.
func Keys(l Lang) Catalog {
	out := Catalog{}
	for k, v := range catalogs[l] {
		out[k] = v
	}
	return out
}

var missing sync.Map // "lang key" → struct{}: logged once each

// Lookup is key's message in l, falling back to English (logged once) when
// l lacks it. A key English lacks returns the key itself, so a typo shows
// on the page and in tests rather than as a blank.
func Lookup(l Lang, key string) string {
	m, _ := Find(l, key)
	return m
}

// Find is Lookup that also says which language the message is in: l, or
// English when it fell back, so a page can mark the English words as
// English for a screen reader.
func Find(l Lang, key string) (string, Lang) {
	if m, ok := catalogs[l][key]; ok {
		return m, l
	}
	if l != En {
		if _, seen := missing.LoadOrStore(string(l)+" "+key, struct{}{}); !seen {
			slog.Warn("i18n: missing message; showing English", "lang", l, "key", key)
		}
	}
	if m, ok := catalogs[En][key]; ok {
		return m, En
	}
	return key, En
}

// Arg is a value for a message's {name} slot, or a wrapper for its
// <name>…</name> tags (a templ component, which package views renders).
type Arg struct {
	Name  string
	Value any
}

// A is an Arg.
func A(name string, v any) Arg { return Arg{Name: name, Value: v} }

// LookupN is the plural form of key for count n in l. When l lacks that
// form, it falls back to English's form for n, as Lookup falls back to
// English (English has only #one and #other).
func LookupN(l Lang, key string, n int) string {
	m, _ := FindN(l, key, n)
	return m
}

// FindN is LookupN that also says which language the message is in.
func FindN(l Lang, key string, n int) (string, Lang) {
	if m, ok := catalogs[l][N(l, key, n)]; ok {
		return m, l
	}
	return Find(l, N(En, key, n))
}

// T is key's message in l as plain text, for an attribute or Go code that
// the template escapes itself: {slots} filled with fmt.Sprint of their
// values, wrapper tags dropped (their words kept), the message's own
// entities decoded (never a value's).
func T(l Lang, key string, args ...Arg) string {
	return Text(Lookup(l, key), args...)
}

// TN is T for the plural form of key for count n, with n as its {n} slot
// unless args give one.
func TN(l Lang, key string, n int, args ...Arg) string {
	if _, ok := lookupArg(args, "n"); !ok {
		args = append(args[:len(args):len(args)], A("n", n))
	}
	return Text(LookupN(l, key, n), args...)
}

// Text fills message m as T does.
func Text(m string, args ...Arg) string {
	var b strings.Builder
	for _, p := range Parse(m) {
		p.text(&b, args)
	}
	return b.String()
}

func (p Part) text(b *strings.Builder, args []Arg) {
	switch {
	case p.Slot != "":
		if v, ok := lookupArg(args, p.Slot); ok {
			fmt.Fprint(b, v)
		}
	case p.Wrap != "":
		for _, c := range p.Children {
			c.text(b, args)
		}
	default:
		b.WriteString(html.UnescapeString(p.Text))
	}
}

func lookupArg(args []Arg, name string) (any, bool) {
	for _, a := range args {
		if a.Name == name {
			return a.Value, true
		}
	}
	return nil, false
}

// Value is the value args give name, for renderers outside this package.
func Value(args []Arg, name string) (any, bool) { return lookupArg(args, name) }

// N is the plural key for count n in l: key+"#one", "#few", "#many" or
// "#other", whichever l's rule picks and the English catalog has (English
// has #one and #other; Polish adds #few and #many).
func N(l Lang, key string, n int) string {
	return key + "#" + PluralForm(l, n)
}

// PluralForm is the CLDR plural category of the whole number n in l.
func PluralForm(l Lang, n int) string {
	if n < 0 {
		n = -n
	}
	switch l {
	case Pl:
		switch {
		case n == 1:
			return "one"
		case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
			return "few"
		}
		return "many"
	}
	if n == 1 {
		return "one"
	}
	return "other"
}

// Forms are the plural categories a language's catalog must have for each
// plural key.
func Forms(l Lang) []string {
	if l == Pl {
		return []string{"one", "few", "many"}
	}
	return []string{"one", "other"}
}

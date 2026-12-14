package i18n

import (
	"slices"
	"strings"
)

// Part is one piece of a parsed message: literal text, a {slot}, or a
// <wrap>…</wrap> around more parts.
type Part struct {
	Text     string // literal HTML text, written as is
	Slot     string // a {name} value
	Wrap     string // a <name>…</name> wrapper
	Children []Part // inside the wrapper
}

// Parse splits message m into parts. A slot or wrapper name is lower-case
// letters, digits and "_"; any other "{" or "<" is literal text (so a
// message may hold an entity or a real tag like <br>), and an unclosed
// <name> is literal too.
func Parse(m string) []Part {
	ps, _ := parse(m, "")
	return ps
}

// parse reads m until </closing> (or the end, when closing is ""), and
// returns the parts and what follows the closing tag.
func parse(m, closing string) ([]Part, string) {
	var out []Part
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			out = append(out, Part{Text: lit.String()})
			lit.Reset()
		}
	}
	for len(m) > 0 {
		switch m[0] {
		case '{':
			if name, rest, ok := cutName(m[1:], '}'); ok {
				flush()
				out = append(out, Part{Slot: name})
				m = rest
				continue
			}
		case '<':
			if closing != "" && strings.HasPrefix(m, "</"+closing+">") {
				flush()
				return out, m[len(closing)+3:]
			}
			if name, rest, ok := cutName(m[1:], '>'); ok && strings.Contains(rest, "</"+name+">") {
				flush()
				kids, after := parse(rest, name)
				out = append(out, Part{Wrap: name, Children: kids})
				m = after
				continue
			}
		}
		lit.WriteByte(m[0])
		m = m[1:]
	}
	flush()
	return out, ""
}

// cutName reads a slot or tag name up to end: "link>rest" is "link", "rest".
func cutName(s string, end byte) (string, string, bool) {
	i := strings.IndexByte(s, end)
	if i <= 0 {
		return "", "", false
	}
	for _, c := range s[:i] {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return "", "", false
		}
	}
	return s[:i], s[i+1:], true
}

// EnglishWrap is the wrapper a translation puts around English words in it
// (catalog.go): the page renders it as <span lang="en">.
const EnglishWrap = "en"

// Names lists a message's {slots} and <wraps>, sorted, each once, each
// with the wrappers it sits in: "{n}", "<link>", "<link>{town}". Two
// languages' versions of a message must have the same, so a translation
// can't drop a slot or move one out of its link. A stray closing tag of a
// wrapper the message uses ("</link>" left as text by crossed tags) is
// listed as "stray </link>", which English never has.
func Names(m string) []string {
	var out, wraps, texts []string
	var walk func([]Part, string)
	walk = func(ps []Part, in string) {
		for _, p := range ps {
			switch {
			case p.Slot != "":
				out = append(out, in+"{"+p.Slot+"}")
			case p.Wrap == EnglishWrap:
				walk(p.Children, in) // a translation's own marking, not the message's structure
			case p.Wrap != "":
				out = append(out, in+"<"+p.Wrap+">")
				wraps = append(wraps, p.Wrap)
				walk(p.Children, in+"<"+p.Wrap+">")
			default:
				texts = append(texts, p.Text)
			}
		}
	}
	walk(Parse(m), "")
	for _, t := range texts {
		for _, w := range wraps {
			if strings.Contains(t, "</"+w+">") {
				out = append(out, "stray </"+w+">")
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

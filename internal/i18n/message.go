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

// Names lists a message's {slots} and <wraps>, sorted, each once, as
// "{name}" and "<name>": two languages' versions of a message must have
// the same.
func Names(m string) []string {
	var out []string
	var walk func([]Part)
	walk = func(ps []Part) {
		for _, p := range ps {
			switch {
			case p.Slot != "":
				out = append(out, "{"+p.Slot+"}")
			case p.Wrap != "":
				out = append(out, "<"+p.Wrap+">")
				walk(p.Children)
			}
		}
	}
	walk(Parse(m))
	slices.Sort(out)
	return slices.Compact(out)
}

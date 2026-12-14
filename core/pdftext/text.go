package pdftext

import (
	"bytes"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Text returns the text of every page, pages separated by a form feed: lines
// top to bottom, runs in drawing order (the PTAB tool reads decisions with it).
func Text(b []byte) (string, error) {
	f, err := parsePDF(b)
	if err != nil {
		return "", err
	}
	pages := f.pages()
	if len(pages) == 0 {
		return "", fmt.Errorf("no pages")
	}
	var out []string
	for _, pg := range pages {
		fonts := f.fonts(pg)
		var content []byte
		for _, m := range refsRe.FindAllSubmatch(value(dictOf(pg), "/Contents"), -1) {
			n, _ := strconv.Atoi(string(m[1]))
			data, err := f.stream(f.objs[n])
			if err == nil {
				content = append(append(content, data...), '\n')
			}
		}
		out = append(out, contentText(content, fonts))
	}
	return strings.Join(out, "\n\f\n"), nil
}

// textRun is a piece of text with where it was drawn.
type textRun struct {
	x, end, y, size float64
	s               string
	seq             int
}

// contentText interprets a content stream's text operators.
func contentText(c []byte, fonts map[string]*font) string {
	var runs []textRun
	var stack [][]byte
	arrays := map[int][][]byte{} // stack index → the array's elements, for a token "A"
	var cur *font
	var tmX, tmY, lineX, lineY, leading, size, scale float64
	scale = 1
	// ctm is only tracked for its translation and vertical scale, enough to
	// order lines; Word writes text with a flipped or plain matrix.
	seq := 0
	emit := func(s string, adv float64) {
		w := adv / 1000 * size * scale
		if s != "" {
			runs = append(runs, textRun{x: tmX, end: tmX + w, y: tmY, size: size * scale, s: s, seq: seq})
			seq++
		}
		tmX += w
	}
	num := func(i int) float64 {
		if i < 0 || i >= len(stack) {
			return 0
		}
		v, _ := strconv.ParseFloat(string(stack[i]), 64)
		return v
	}
	for i := 0; i < len(c); {
		ch := c[i]
		switch {
		case ch == ' ' || ch == '\n' || ch == '\r' || ch == '\t':
			i++
		case ch == '%':
			for i < len(c) && c[i] != '\n' && c[i] != '\r' {
				i++
			}
		case ch == '(':
			s, n := literal(c[i:])
			stack = append(stack, append([]byte{'('}, s...))
			i += n
		case ch == '<' && i+1 < len(c) && c[i+1] == '<':
			d := balanced(c[i:], "<<", ">>")
			stack = append(stack, d)
			i += len(d)
		case ch == '<':
			e := bytes.IndexByte(c[i:], '>')
			if e < 0 {
				i = len(c)
				continue
			}
			stack = append(stack, append([]byte{'<'}, hexBytes(c[i+1:i+e])...))
			i += e + 1
		case ch == '[':
			stack = append(stack, []byte{'['})
			i++
		case ch == ']':
			// Collapse back to the matching "[" into one array token.
			j := len(stack) - 1
			for j >= 0 && (len(stack[j]) != 1 || stack[j][0] != '[') {
				j--
			}
			if j < 0 {
				i++
				continue
			}
			arrays[j] = append([][]byte(nil), stack[j+1:]...)
			stack = append(stack[:j], []byte{'A'})
			i++
		case ch == '/':
			e := i + 1
			for e < len(c) && !bytes.ContainsRune([]byte(" \r\n\t/[]<>()"), rune(c[e])) {
				e++
			}
			stack = append(stack, c[i:e])
			i = e
		default:
			e := i
			for e < len(c) && !bytes.ContainsRune([]byte(" \r\n\t/[]<>()%"), rune(c[e])) {
				e++
			}
			if e == i {
				i++
				continue
			}
			tok := c[i:e]
			i = e
			if (tok[0] >= '0' && tok[0] <= '9') || tok[0] == '-' || tok[0] == '.' || tok[0] == '+' {
				stack = append(stack, tok)
				continue
			}
			n := len(stack)
			switch string(tok) {
			case "BT":
				tmX, tmY, lineX, lineY = 0, 0, 0, 0
			case "Tf":
				if n >= 2 {
					cur = fonts[strings.TrimPrefix(string(stack[n-2]), "/")]
					size = num(n - 1)
				}
			case "TL":
				leading = num(n - 1)
			case "Td", "TD":
				lineX += num(n - 2)
				lineY += num(n - 1)
				if string(tok) == "TD" {
					leading = -num(n - 1)
				}
				tmX, tmY = lineX, lineY
			case "Tm":
				lineX, lineY = num(n-2), num(n-1)
				if a := num(n - 6); a != 0 {
					scale = math.Abs(a)
				}
				tmX, tmY = lineX, lineY
			case "T*":
				lineY -= leading
				tmX, tmY = lineX, lineY
			case "Tj", "'", "\"":
				if string(tok) != "Tj" {
					lineY -= leading
					tmX, tmY = lineX, lineY
				}
				if n >= 1 && len(stack[n-1]) > 0 {
					emit(decodeTok(cur, stack[n-1]))
				}
			case "TJ":
				if n >= 1 && len(stack[n-1]) > 0 && stack[n-1][0] == 'A' {
					var b strings.Builder
					adv := 0.0
					for _, part := range arrays[n-1] {
						if len(part) == 0 {
							continue
						}
						if part[0] == '(' || part[0] == '<' {
							t, a := decodeTok(cur, part)
							b.WriteString(t)
							adv += a
						} else if v, err := strconv.ParseFloat(string(part), 64); err == nil {
							adv -= v
							if v < -180 {
								b.WriteByte(' ')
							}
						}
					}
					emit(b.String(), adv)
				}
			}
			stack = stack[:0]
			clear(arrays)
		}
	}
	return layout(runs)
}

func decodeTok(ft *font, t []byte) (string, float64) {
	if len(t) == 0 || (t[0] != '(' && t[0] != '<') {
		return "", 0
	}
	return ft.decode(t[1:])
}

// layout orders runs top to bottom (PDF y grows upward), keeping drawing
// order within a line, and joins a line's runs with spaces where needed.
func layout(runs []textRun) string {
	sort.SliceStable(runs, func(i, j int) bool {
		if math.Abs(runs[i].y-runs[j].y) > 2 {
			return runs[i].y > runs[j].y
		}
		return runs[i].seq < runs[j].seq
	})
	var b strings.Builder
	for i, r := range runs {
		if i > 0 {
			if math.Abs(runs[i-1].y-r.y) > 2 {
				b.WriteByte('\n')
			} else if !strings.HasSuffix(runs[i-1].s, " ") && !strings.HasPrefix(r.s, " ") &&
				r.x-runs[i-1].end > 0.15*max(r.size, 1) {
				// A gap wider than a thin space between runs drawn apart.
				b.WriteByte(' ')
			}
		}
		b.WriteString(r.s)
	}
	return b.String()
}

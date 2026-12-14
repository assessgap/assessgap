package pdftext

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Glyph is one character as drawn. Line is its position across the text
// direction and Pos along it, both in page units: for upright text Line is y
// and Pos x; for text turned a quarter turn (a landscape table printed on a
// portrait page) they swap, so a printed row is one Line either way.
type Glyph struct {
	Line, Pos float64
	R         string
}

// Pages returns each page's glyphs in drawing order.
func Pages(b []byte) ([][]Glyph, error) {
	f, err := parsePDF(b)
	if err != nil {
		return nil, err
	}
	pages := f.pages()
	if len(pages) == 0 {
		return nil, fmt.Errorf("pdftext: no pages")
	}
	out := make([][]Glyph, 0, len(pages))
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
		out = append(out, glyphs(content, fonts))
	}
	return out, nil
}

// matrix is a PDF transform [a b c d e f].
type matrix [6]float64

func (m matrix) apply(x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

// glyphs interprets a content stream's text operators, keeping the text
// matrix in full so a turned table reads in rows.
func glyphs(c []byte, fonts map[string]*font) []Glyph {
	var out []Glyph
	var stack [][]byte
	arrays := map[int][][]byte{}
	var cur *font
	ident := matrix{1, 0, 0, 1, 0, 0}
	tm, tlm := ident, ident // the text matrix and the line's
	var size, leading, charSp, wordSp float64
	num := func(i int) float64 {
		if i < 0 || i >= len(stack) {
			return 0
		}
		v, _ := strconv.ParseFloat(string(stack[i]), 64)
		return v
	}
	// show draws a string's codes, advancing the text matrix.
	show := func(t []byte) {
		if len(t) == 0 || (t[0] != '(' && t[0] != '<') {
			return
		}
		for _, g := range cur.glyphs(t[1:]) {
			ux, uy := tm.apply(0, 0)
			line, pos := uy, ux
			if math.Abs(tm[1]) > math.Abs(tm[0]) {
				line, pos = ux, uy
			}
			if g.r != "" {
				out = append(out, Glyph{Line: math.Round(line*10) / 10, Pos: pos, R: g.r})
			}
			adv := g.adv/1000*size + charSp
			if g.space { // word spacing applies to the single-byte code 32 only
				adv += wordSp
			}
			tm[4], tm[5] = tm[4]+adv*tm[0], tm[5]+adv*tm[1]
		}
	}
	move := func(tx, ty float64) {
		tlm[4], tlm[5] = tx*tlm[0]+ty*tlm[2]+tlm[4], tx*tlm[1]+ty*tlm[3]+tlm[5]
		tm = tlm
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
				tm, tlm = ident, ident
			case "Tf":
				if n >= 2 {
					cur = fonts[strings.TrimPrefix(string(stack[n-2]), "/")]
					size = num(n - 1)
				}
			case "Tc":
				charSp = num(n - 1)
			case "Tw":
				wordSp = num(n - 1)
			case "TL":
				leading = num(n - 1)
			case "Td":
				move(num(n-2), num(n-1))
			case "TD":
				leading = -num(n - 1)
				move(num(n-2), num(n-1))
			case "Tm":
				if n >= 6 {
					tlm = matrix{num(n - 6), num(n - 5), num(n - 4), num(n - 3), num(n - 2), num(n - 1)}
					tm = tlm
				}
			case "T*":
				move(0, -leading)
			case "Tj":
				if n >= 1 {
					show(stack[n-1])
				}
			case "'", "\"":
				move(0, -leading)
				if n >= 1 {
					show(stack[n-1])
				}
			case "TJ":
				if n >= 1 && len(stack[n-1]) > 0 && stack[n-1][0] == 'A' {
					for _, part := range arrays[n-1] {
						if len(part) == 0 {
							continue
						}
						if part[0] == '(' || part[0] == '<' {
							show(part)
						} else if v, err := strconv.ParseFloat(string(part), 64); err == nil {
							adv := -v / 1000 * size
							tm[4], tm[5] = tm[4]+adv*tm[0], tm[5]+adv*tm[1]
						}
					}
				}
			}
			stack = stack[:0]
			clear(arrays)
		}
	}
	return out
}

type glyph struct {
	r     string
	adv   float64
	space bool // single-byte code 32
}

// glyphs splits a string into its characters, each with its advance in
// 1/1000 of the size.
func (ft *font) glyphs(s []byte) []glyph {
	var out []glyph
	if ft != nil && ft.twoByte {
		for i := 0; i+1 < len(s); i += 2 {
			c := int(s[i])<<8 | int(s[i+1])
			out = append(out, glyph{ft.cmap[c], ft.width(c), false})
		}
		return out
	}
	for _, c := range s {
		t, _ := ft.decode([]byte{c})
		out = append(out, glyph{t, ft.width(int(c)), c == ' '})
	}
	return out
}

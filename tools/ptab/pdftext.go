package main

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// A small PDF text extractor for PTAB decisions, which a word processor
// writes: classic and compressed objects (object streams), Flate content
// streams, simple fonts in WinAnsi encoding and Type0 fonts with a ToUnicode
// map. It keeps reading order as drawn and starts a new line when the text
// moves down. It is not a general PDF reader; it needs no dependency.

type pdfFile struct {
	objs map[int][]byte // object number → body (dictionary, stream dictionary + raw stream data)
}

var (
	objHeadRe = regexp.MustCompile(`(\d+)\s+0\s+obj\b`)
	refRe     = regexp.MustCompile(`^(\d+)\s+0\s+R`)
	lengthRe  = regexp.MustCompile(`/Length\s+(\d+)(\s+0\s+R)?`)
)

func parsePDF(b []byte) (*pdfFile, error) {
	f := &pdfFile{objs: map[int][]byte{}}
	locs := objHeadRe.FindAllSubmatchIndex(b, -1)
	for i, l := range locs {
		n, _ := strconv.Atoi(string(b[l[2]:l[3]]))
		start := l[1]
		end := len(b)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		body := b[start:end]
		if e := bytes.Index(body, []byte("endobj")); e >= 0 && !bytes.Contains(body[:e], []byte("stream")) {
			body = body[:e]
		}
		f.objs[n] = body
	}
	if len(f.objs) == 0 {
		return nil, fmt.Errorf("no objects")
	}
	// Compressed objects live in object streams.
	for _, body := range f.objs {
		if !bytes.Contains(dictOf(body), []byte("/ObjStm")) {
			continue
		}
		data, err := f.stream(body)
		if err != nil {
			continue
		}
		first := intKey(dictOf(body), "/First")
		count := intKey(dictOf(body), "/N")
		if first <= 0 || first > len(data) {
			continue
		}
		nums := strings.Fields(string(data[:first]))
		for k := 0; k+1 < len(nums) && k/2 < count; k += 2 {
			on, _ := strconv.Atoi(nums[k])
			off, _ := strconv.Atoi(nums[k+1])
			s := first + off
			e := len(data)
			if k+3 < len(nums) {
				next, _ := strconv.Atoi(nums[k+3])
				e = first + next
			}
			if s < e && e <= len(data) {
				if _, ok := f.objs[on]; !ok {
					f.objs[on] = data[s:e]
				}
			}
		}
	}
	return f, nil
}

// dictOf is an object's dictionary text, before any stream data.
func dictOf(body []byte) []byte {
	if i := bytes.Index(body, []byte("stream")); i >= 0 {
		return body[:i]
	}
	return body
}

func intKey(dict []byte, key string) int {
	re := regexp.MustCompile(regexp.QuoteMeta(key) + `\s+(\d+)`)
	m := re.FindSubmatch(dict)
	if m == nil {
		return -1
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}

// stream returns an object's decoded stream data.
func (f *pdfFile) stream(body []byte) ([]byte, error) {
	i := bytes.Index(body, []byte("stream"))
	if i < 0 {
		return nil, fmt.Errorf("no stream")
	}
	dict := body[:i]
	j := i + len("stream")
	if j < len(body) && body[j] == '\r' {
		j++
	}
	if j < len(body) && body[j] == '\n' {
		j++
	}
	n := -1
	if m := lengthRe.FindSubmatch(dict); m != nil {
		v, _ := strconv.Atoi(string(m[1]))
		if len(m[2]) > 0 {
			if ref, ok := f.objs[v]; ok {
				v, _ = strconv.Atoi(strings.TrimSpace(string(dictOf(ref))))
			}
		}
		n = v
	}
	var raw []byte
	if n >= 0 && j+n <= len(body) {
		raw = body[j : j+n]
	} else if e := bytes.Index(body[j:], []byte("endstream")); e >= 0 {
		raw = body[j : j+e]
	} else {
		return nil, fmt.Errorf("stream without end")
	}
	if !bytes.Contains(dict, []byte("/FlateDecode")) {
		return raw, nil
	}
	zr, err := zlib.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	if err != nil && len(out) == 0 {
		return nil, err
	}
	return out, nil
}

// resolve follows "N 0 R" to the object's body; anything else is returned as is.
func (f *pdfFile) resolve(v []byte) []byte {
	v = bytes.TrimSpace(v)
	if m := refRe.FindSubmatch(v); m != nil {
		n, _ := strconv.Atoi(string(m[1]))
		return f.objs[n]
	}
	return v
}

// value returns the raw value after key in dict: a reference, a name, a
// number, an array or a dictionary.
func value(dict []byte, key string) []byte {
	re := regexp.MustCompile(regexp.QuoteMeta(key) + `\b`)
	loc := re.FindIndex(dict)
	if loc == nil {
		return nil
	}
	rest := bytes.TrimLeft(dict[loc[1]:], " \r\n\t")
	if len(rest) == 0 {
		return nil
	}
	switch {
	case bytes.HasPrefix(rest, []byte("<<")):
		return balanced(rest, "<<", ">>")
	case rest[0] == '[':
		return balanced(rest, "[", "]")
	}
	if m := refRe.Find(rest); m != nil {
		return m
	}
	end := bytes.IndexAny(rest[1:], "/[]<>() \r\n\t")
	if end < 0 {
		return rest
	}
	return rest[:end+1]
}

func balanced(s []byte, open, close string) []byte {
	depth := 0
	for i := 0; i < len(s); {
		switch {
		case bytes.HasPrefix(s[i:], []byte(open)):
			depth++
			i += len(open)
		case bytes.HasPrefix(s[i:], []byte(close)):
			depth--
			i += len(close)
			if depth == 0 {
				return s[:i]
			}
		default:
			i++
		}
	}
	return s
}

var refsRe = regexp.MustCompile(`(\d+)\s+0\s+R`)

// pages lists the page objects in order.
func (f *pdfFile) pages() [][]byte {
	var root []byte
	for _, body := range f.objs {
		d := dictOf(body)
		if bytes.Contains(d, []byte("/Type/Catalog")) || bytes.Contains(d, []byte("/Type /Catalog")) {
			root = f.resolve(value(d, "/Pages"))
			break
		}
	}
	var out [][]byte
	var walk func(node []byte, depth int)
	walk = func(node []byte, depth int) {
		if depth > 20 {
			return
		}
		d := dictOf(node)
		kids := value(d, "/Kids")
		if kids == nil {
			out = append(out, node)
			return
		}
		for _, m := range refsRe.FindAllSubmatch(kids, -1) {
			n, _ := strconv.Atoi(string(m[1]))
			walk(f.objs[n], depth+1)
		}
	}
	if root != nil {
		walk(root, 0)
	}
	return out
}

// font maps a font's codes to text.
type font struct {
	twoByte   bool
	cmap      map[int]string
	firstChar int
	widths    []float64 // glyph widths in 1/1000 of the size, from FirstChar
}

// width is the advance of code c in 1/1000 of the font size.
func (ft *font) width(c int) float64 {
	if ft == nil {
		return 500
	}
	if i := c - ft.firstChar; i >= 0 && i < len(ft.widths) {
		return ft.widths[i]
	}
	return 500
}

func (f *pdfFile) fonts(page []byte) map[string]*font {
	out := map[string]*font{}
	res := f.resolve(value(dictOf(page), "/Resources"))
	fd := f.resolve(value(dictOf(res), "/Font"))
	for _, m := range regexp.MustCompile(`/([A-Za-z0-9_.+-]+)\s+(\d+)\s+0\s+R`).FindAllSubmatch(fd, -1) {
		n, _ := strconv.Atoi(string(m[2]))
		d := dictOf(f.objs[n])
		ft := &font{}
		if bytes.Contains(d, []byte("/Type0")) {
			ft.twoByte = true
		}
		if fc := intKey(d, "/FirstChar"); fc >= 0 {
			ft.firstChar = fc
			ws := f.resolve(value(d, "/Widths"))
			for _, w := range strings.Fields(strings.Trim(string(dictOf(ws)), "[] \r\n")) {
				v, _ := strconv.ParseFloat(w, 64)
				ft.widths = append(ft.widths, v)
			}
		}
		if tu := value(d, "/ToUnicode"); tu != nil {
			if data, err := f.stream(f.resolve(tu)); err == nil {
				ft.cmap = parseCMap(data)
			}
		}
		out[string(m[1])] = ft
	}
	return out
}

var (
	bfcharRe  = regexp.MustCompile(`(?s)beginbfchar(.*?)endbfchar`)
	bfrangeRe = regexp.MustCompile(`(?s)beginbfrange(.*?)endbfrange`)
	hexRe     = regexp.MustCompile(`<([0-9A-Fa-f]+)>`)
)

func parseCMap(data []byte) map[int]string {
	m := map[int]string{}
	for _, blk := range bfcharRe.FindAllSubmatch(data, -1) {
		hs := hexRe.FindAllSubmatch(blk[1], -1)
		for i := 0; i+1 < len(hs); i += 2 {
			k, _ := strconv.ParseInt(string(hs[i][1]), 16, 32)
			m[int(k)] = utf16Hex(string(hs[i+1][1]))
		}
	}
	for _, blk := range bfrangeRe.FindAllSubmatch(data, -1) {
		for _, line := range strings.Split(string(blk[1]), "\n") {
			hs := hexRe.FindAllStringSubmatch(line, -1)
			if len(hs) != 3 || strings.Contains(line, "[") {
				continue
			}
			lo, _ := strconv.ParseInt(hs[0][1], 16, 32)
			hi, _ := strconv.ParseInt(hs[1][1], 16, 32)
			dst, _ := strconv.ParseInt(hs[2][1], 16, 32)
			for c := lo; c <= hi && c-lo < 65536; c++ {
				m[int(c)] = string(rune(dst + c - lo))
			}
		}
	}
	return m
}

func utf16Hex(h string) string {
	var rs []rune
	for i := 0; i+4 <= len(h); i += 4 {
		v, _ := strconv.ParseInt(h[i:i+4], 16, 32)
		rs = append(rs, rune(v))
	}
	return string(rs)
}

// cp1252 covers the WinAnsi codes 128–159 that differ from Latin-1.
var cp1252 = map[byte]rune{0x80: '€', 0x82: '‚', 0x84: '„', 0x85: '…', 0x91: '\'', 0x92: '\'', 0x93: '"', 0x94: '"',
	0x95: '•', 0x96: '–', 0x97: '—', 0x99: '™', 0xA0: ' '}

// decode returns the text of string s and its advance in 1/1000 of the size.
func (ft *font) decode(s []byte) (string, float64) {
	var b strings.Builder
	adv := 0.0
	if ft != nil && ft.twoByte {
		for i := 0; i+1 < len(s); i += 2 {
			c := int(s[i])<<8 | int(s[i+1])
			if t, ok := ft.cmap[c]; ok {
				b.WriteString(t)
			}
			adv += 500
		}
		return b.String(), adv
	}
	for _, c := range s {
		adv += ft.width(int(c))
		if ft != nil && ft.cmap != nil {
			if t, ok := ft.cmap[int(c)]; ok {
				b.WriteString(t)
				continue
			}
		}
		if r, ok := cp1252[c]; ok {
			b.WriteRune(r)
		} else {
			b.WriteRune(rune(c))
		}
	}
	return b.String(), adv
}

// pdfText returns the text of every page, pages separated by a form feed.
func pdfText(b []byte) (string, error) {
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

func literal(c []byte) ([]byte, int) {
	var out []byte
	depth := 0
	i := 0
	for i < len(c) {
		ch := c[i]
		switch {
		case ch == '(':
			if depth > 0 {
				out = append(out, ch)
			}
			depth++
			i++
		case ch == ')':
			depth--
			i++
			if depth == 0 {
				return out, i
			}
			out = append(out, ch)
		case ch == '\\' && i+1 < len(c):
			nx := c[i+1]
			switch nx {
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'b', 'f':
			case '\r', '\n':
			default:
				if nx >= '0' && nx <= '7' {
					j := i + 1
					v := 0
					for k := 0; k < 3 && j < len(c) && c[j] >= '0' && c[j] <= '7'; k++ {
						v = v*8 + int(c[j]-'0')
						j++
					}
					out = append(out, byte(v))
					i = j
					continue
				}
				out = append(out, nx)
			}
			i += 2
		default:
			out = append(out, ch)
			i++
		}
	}
	return out, i
}

func hexBytes(h []byte) []byte {
	var clean []byte
	for _, ch := range h {
		if (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
			clean = append(clean, ch)
		}
	}
	if len(clean)%2 == 1 {
		clean = append(clean, '0')
	}
	out := make([]byte, len(clean)/2)
	for i := range out {
		v, _ := strconv.ParseUint(string(clean[2*i:2*i+2]), 16, 8)
		out[i] = byte(v)
	}
	return out
}

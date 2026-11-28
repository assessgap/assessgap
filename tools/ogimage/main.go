// Command ogimage draws the site's link-preview image (Open Graph and Twitter
// card), 1200×630: the measuring-A mark and the AssessGap wordmark with its
// bracket (docs/brand), set in Space Grotesk, so it can be rebuilt byte for byte:
//
//	go run ./tools/ogimage -o internal/web/static/og.png
//
// It is one static image for every page. Nothing per home is ever drawn:
// previews are cached by third parties, so no address or PIN may appear in one.
//
// The fonts are Space Grotesk (SIL Open Font License 1.1, OFL.txt here).
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

//go:embed SpaceGrotesk-Bold.ttf
var boldTTF []byte

//go:embed SpaceGrotesk-Medium.ttf
var mediumTTF []byte

const (
	width, height = 1200, 630
	margin        = 96
	tagline       = "Free, open-source Cook County property tax appeal check"
)

// The brand palette (docs/brand/README.md, orange).
var (
	background = color.RGBA{0xff, 0xff, 0xff, 0xff}
	ink        = color.RGBA{0x12, 0x14, 0x17, 0xff}
	gapMark    = color.RGBA{0xf2, 0x61, 0x1d, 0xff} // the mark's crossbar
	gapLarge   = color.RGBA{0xe2, 0x56, 0x1a, 0xff} // "Gap" and its bracket
	muted      = color.RGBA{0x47, 0x55, 0x69, 0xff}
	gridLine   = color.NRGBA{0x12, 0x14, 0x17, 0x0b} // ink at ~4%
)

func main() {
	out := flag.String("o", "internal/web/static/og.png", "output PNG")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, "ogimage:", err)
		os.Exit(1)
	}
}

func run(out string) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	// The blueprint grid from the home page: 1 px lines every 32 px.
	for x := 0; x < width; x += 32 {
		draw.Draw(img, image.Rect(x, 0, x+1, height), image.NewUniform(gridLine), image.Point{}, draw.Over)
	}
	for y := 0; y < height; y += 32 {
		draw.Draw(img, image.Rect(0, y, width, y+1), image.NewUniform(gridLine), image.Point{}, draw.Over)
	}

	const size = 132.0
	word, err := face(boldTTF, size)
	if err != nil {
		return err
	}
	body, err := face(mediumTTF, 46)
	if err != nil {
		return err
	}
	site, err := face(mediumTTF, 34)
	if err != nil {
		return err
	}

	// The mark: its 64-unit viewBox scaled to markSize, left of the wordmark.
	const markSize, markTop = 168.0, 104.0
	mark(img, margin, markTop, markSize/64)

	// The wordmark, "Assess" + "Gap", with the measuring bracket under "Gap".
	x := margin + int(markSize) + 28
	base := int(math.Round(markTop + markSize*0.86))
	track := -0.03 * size // letter-spacing −0.03em
	x = textTracked(img, word, ink, x, base, "Assess", track)
	gx := x
	x = textTracked(img, word, gapLarge, x, base, "Gap", track)
	l, r, by := float64(gx)+4, float64(x)-4, float64(base)+44
	stroke(img, gapLarge, 7, false, [][2]float64{{l, by}, {r, by}})
	stroke(img, gapLarge, 7, false, [][2]float64{{l, by - 16}, {l, by + 16}})
	stroke(img, gapLarge, 7, false, [][2]float64{{r, by - 16}, {r, by + 16}})

	y := 430
	for _, line := range balance(body, tagline, width-2*margin) {
		text(img, body, muted, margin, y, line)
		y += 60
	}
	text(img, site, ink, margin, height-60, "assessgap.com")

	f, err := os.Create(out)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// mark draws the measuring A with its top-left at (x, y), at scale s per
// viewBox unit: legs M10 56 L32 8 L54 56 (stroke 7, round join), crossbar
// M26 40 H38 with ticks at 26 and 38 from 35 to 45 (stroke 3, round caps).
func mark(dst *image.RGBA, x, y, s float64) {
	p := func(u, v float64) [2]float64 { return [2]float64{x + u*s, y + v*s} }
	stroke(dst, ink, 7*s, false, [][2]float64{p(10, 56), p(32, 8), p(54, 56)})
	stroke(dst, gapMark, 3*s, true, [][2]float64{p(26, 40), p(38, 40)})
	stroke(dst, gapMark, 3*s, true, [][2]float64{p(26, 35), p(26, 45)})
	stroke(dst, gapMark, 3*s, true, [][2]float64{p(38, 35), p(38, 45)})
}

// stroke draws a polyline of width w, antialiased: each segment as a
// rectangle, round joins as circles, and round caps too when round is set.
// Each piece is filled on its own, so overlapping pieces can't cancel out.
func stroke(dst *image.RGBA, c color.RGBA, w float64, round bool, pts [][2]float64) {
	fill := func(path func(r *vector.Rasterizer)) {
		r := vector.NewRasterizer(width, height)
		path(r)
		r.Draw(dst, dst.Bounds(), image.NewUniform(c), image.Point{})
	}
	h := w / 2
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		dx, dy := b[0]-a[0], b[1]-a[1]
		n := math.Hypot(dx, dy)
		ox, oy := -dy/n*h, dx/n*h
		fill(func(r *vector.Rasterizer) {
			r.MoveTo(float32(a[0]+ox), float32(a[1]+oy))
			r.LineTo(float32(b[0]+ox), float32(b[1]+oy))
			r.LineTo(float32(b[0]-ox), float32(b[1]-oy))
			r.LineTo(float32(a[0]-ox), float32(a[1]-oy))
			r.ClosePath()
		})
	}
	for i, q := range pts {
		if !round && (i == 0 || i == len(pts)-1) {
			continue
		}
		fill(func(r *vector.Rasterizer) { circle(r, q[0], q[1], h) })
	}
}

func circle(r *vector.Rasterizer, cx, cy, rad float64) {
	const n = 48
	for i := 0; i <= n; i++ {
		t := 2 * math.Pi * float64(i) / n
		x, y := float32(cx+rad*math.Cos(t)), float32(cy+rad*math.Sin(t))
		if i == 0 {
			r.MoveTo(x, y)
		} else {
			r.LineTo(x, y)
		}
	}
	r.ClosePath()
}

func face(ttf []byte, size float64) (font.Face, error) {
	f, err := opentype.Parse(ttf)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}

// text draws s with its baseline at y.
func text(dst draw.Image, f font.Face, c color.Color, x, y int, s string) {
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

// textTracked draws s letter by letter with extra spacing track (pixels,
// negative to tighten) and returns the x after the last letter.
func textTracked(dst draw.Image, f font.Face, c color.Color, x, y int, s string, track float64) int {
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: f, Dot: fixed.P(x, y)}
	prev := rune(-1)
	for i, ch := range s {
		if i > 0 {
			d.Dot.X += f.Kern(prev, ch) + fixed.Int26_6(track*64)
		}
		d.DrawString(string(ch))
		prev = ch
	}
	return d.Dot.X.Round()
}

// wrap splits s into lines no wider than max pixels.
func wrap(f font.Face, s string, max int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		next := strings.TrimSpace(line + " " + word)
		if line != "" && font.MeasureString(f, next).Ceil() > max {
			lines = append(lines, line)
			next = word
		}
		line = next
	}
	return append(lines, line)
}

// balance wraps s in as few lines as wrap would, but as narrow as possible,
// so the last line isn't a short orphan.
func balance(f font.Face, s string, max int) []string {
	best := wrap(f, s, max)
	for w := max - 8; w > 0; w -= 8 {
		lines := wrap(f, s, w)
		if len(lines) > len(best) {
			break
		}
		best = lines
	}
	return best
}

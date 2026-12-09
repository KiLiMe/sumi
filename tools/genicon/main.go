// Command genicon draws the app icon: the page mark the window wears, at the
// sizes Windows, macOS and Linux ask for. The PNG it writes is what
// `go tool mygo build` embeds as the app icon.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const size = 1024

func main() {
	out := filepath.Join("resources", "icon.png")
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	img := draw(size)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		fail(err)
	}
	f, err := os.Create(out)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fail(err)
	}
}

func fail(err error) {
	os.Stderr.WriteString("genicon: " + err.Error() + "\n")
	os.Exit(1)
}

// draw renders the icon at n pixels square, with four samples per axis: the
// shapes are few and the edges are the whole design.
func draw(n int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	scale := float64(n) / size
	const samples = 4
	for y := range n {
		for x := range n {
			var r, g, b, a float64
			for sy := range samples {
				for sx := range samples {
					px := (float64(x) + (float64(sx)+0.5)/samples) / scale
					py := (float64(y) + (float64(sy)+0.5)/samples) / scale
					cr, cg, cb, ca := at(px, py)
					r, g, b, a = r+cr*ca, g+cg*ca, b+cb*ca, a+ca
				}
			}
			if a == 0 {
				continue
			}
			n4 := float64(samples * samples)
			img.SetNRGBA(x, y, color.NRGBA{
				R: clamp8(r / a),
				G: clamp8(g / a),
				B: clamp8(b / a),
				A: clamp8(a / n4 * 255),
			})
		}
	}
	return img
}

// at is the color at a point of the 1024 square, its alpha the coverage.
//
// The mark is the one the window draws beside its name, at the 16 DIP it is
// drawn for and 64 times up: a page with a blue header and three rules, the
// last one short, as a page of text ends.
func at(x, y float64) (float64, float64, float64, float64) {
	const (
		pageX, pageY = 128.0, 96.0
		pageW, pageH = 768.0, 832.0
		pageR        = 96.0
		// edgeW is the outline the mark keeps so that it reads on a light
		// window: a quarter of the one DIP a 16 DIP mark has, since the page
		// is a pale one and its own fill is close to white.
		edgeW = 24.0
		headH = 224.0
		ruleW = 56.0
	)
	paper := [3]float64{0xe8, 0xf4, 0xfd}
	edge := [3]float64{0xb3, 0xd7, 0xf5}
	header := [3]float64{0x4b, 0xa3, 0xe3}
	rule := [3]float64{0x00, 0x78, 0xd4}

	// The outline is the page one step out, so the mark has a rim all the way
	// round and the header still meets its top edge.
	outline := sdRoundRect(x-(pageX-edgeW), y-(pageY-edgeW), pageW+2*edgeW, pageH+2*edgeW, pageR+edgeW)
	cover := coverage(outline)
	if cover <= 0 {
		return 0, 0, 0, 0
	}
	r, g, b := edge[0], edge[1], edge[2]

	sheet := sdRoundRect(x-pageX, y-pageY, pageW, pageH, pageR)
	if c := coverage(sheet); c > 0 {
		r, g, b = mix(r, g, b, paper[0], paper[1], paper[2], c)
	}
	// The header takes the top corners of the page and squares off where the
	// first rule sits, so its bottom edge is a straight line.
	head := math.Max(sdRoundRect(x-pageX, y-pageY, pageW, headH, pageR), y-(pageY+headH))
	if c := coverage(head); c > 0 {
		r, g, b = mix(r, g, b, header[0], header[1], header[2], c)
	}
	// Three rules, the last one short, as a page of text ends.
	for _, line := range [][4]float64{
		{288, 448, 736, 448},
		{288, 608, 736, 608},
		{288, 768, 576, 768},
	} {
		if c := coverage(sdSegment(x, y, line[0], line[1], line[2], line[3]) - ruleW/2); c > 0 {
			r, g, b = mix(r, g, b, rule[0], rule[1], rule[2], c)
		}
	}
	return r, g, b, cover
}

// sdRoundRect is the signed distance to a w x h rounded rectangle whose top
// left corner is (0, 0).
func sdRoundRect(x, y, w, h, r float64) float64 {
	dx := math.Abs(x-w/2) - (w/2 - r)
	dy := math.Abs(y-h/2) - (h/2 - r)
	ox, oy := math.Max(dx, 0), math.Max(dy, 0)
	return math.Sqrt(ox*ox+oy*oy) + math.Min(math.Max(dx, dy), 0) - r
}

// sdSegment is the distance to the segment (x0, y0)-(x1, y1).
func sdSegment(x, y, x0, y0, x1, y1 float64) float64 {
	ex, ey := x1-x0, y1-y0
	px, py := x-x0, y-y0
	t := clamp01((px*ex + py*ey) / (ex*ex + ey*ey))
	dx, dy := px-t*ex, py-t*ey
	return math.Sqrt(dx*dx + dy*dy)
}

// coverage turns a signed distance into how much of the pixel the shape
// covers: no more than one pixel of feathering.
func coverage(d float64) float64 { return clamp01(0.5 - d) }

func mix(r0, g0, b0, r1, g1, b1, t float64) (float64, float64, float64) {
	return r0 + (r1-r0)*t, g0 + (g1-g0)*t, b0 + (b1-b0)*t
}

func clamp01(v float64) float64 { return math.Min(1, math.Max(0, v)) }

func clamp8(v float64) uint8 { return uint8(math.Min(255, math.Max(0, v+0.5))) }

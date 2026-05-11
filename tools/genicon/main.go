// Command genicon produces the icon.png used by fyne package.
//
// Run it from the repository root whenever the design changes:
//
//	go run ./tools/genicon
//
// We generate the icon programmatically so the build is reproducible and
// has no external dependencies (no ImageMagick, Inkscape, etc.).
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

const (
	size         = 512
	cornerRadius = 96
	outputPath   = "icon.png"
)

var (
	bgTop    = color.NRGBA{R: 79, G: 70, B: 229, A: 255}
	bgBottom = color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	fg       = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
)

func main() {
	canvas := image.NewNRGBA(image.Rect(0, 0, size, size))
	drawGradientRoundedSquare(canvas, cornerRadius, bgTop, bgBottom)
	drawMoveGlyphs(canvas)

	if err := writePNG(canvas, outputPath); err != nil {
		log.Fatalf("write %s: %v", outputPath, err)
	}
	log.Printf("wrote %s (%dx%d)", outputPath, size, size)
}

// drawGradientRoundedSquare paints a top-to-bottom vertical gradient
// inside a rounded square mask. Pixels outside the rounded shape are
// left transparent so the icon has a clean alpha edge.
func drawGradientRoundedSquare(img *image.NRGBA, radius int, top, bottom color.NRGBA) {
	for y := 0; y < size; y++ {
		t := float64(y) / float64(size-1)
		row := lerpColor(top, bottom, t)
		for x := 0; x < size; x++ {
			if !insideRoundedSquare(x, y, radius) {
				continue
			}
			img.Set(x, y, row)
		}
	}
}

// drawMoveGlyphs paints three simple glyphs representing rock, paper, and scissors.
func drawMoveGlyphs(img *image.NRGBA) {
	const (
		baselineY  = 280
		spacing    = 128
		glyphScale = 56
	)
	centers := []int{size/2 - spacing, size / 2, size/2 + spacing}

	drawFilledCircle(img, centers[0], baselineY, glyphScale, fg)             // rock
	drawRoundedRect(img, centers[1]-glyphScale, baselineY-glyphScale,
		glyphScale*2, glyphScale*2, 14, fg)                                  // paper
	drawScissorsGlyph(img, centers[2], baselineY, glyphScale, fg)            // scissors

	drawLabel(img, baselineY+glyphScale+44)
}

// drawLabel draws a small white pill underneath the glyphs as a visual base.
func drawLabel(img *image.NRGBA, centerY int) {
	const w, h, r = 280, 18, 9
	x0 := (size - w) / 2
	drawRoundedRect(img, x0, centerY-h/2, w, h, r, color.NRGBA{R: 219, G: 234, B: 254, A: 220})
}

// drawFilledCircle paints a filled antialiased circle.
func drawFilledCircle(img *image.NRGBA, cx, cy, radius int, c color.NRGBA) {
	for y := cy - radius - 1; y <= cy+radius+1; y++ {
		for x := cx - radius - 1; x <= cx+radius+1; x++ {
			if !inBounds(x, y) {
				continue
			}
			d := math.Hypot(float64(x-cx), float64(y-cy))
			alpha := smoothCoverage(d, float64(radius))
			if alpha <= 0 {
				continue
			}
			blendPixel(img, x, y, c, alpha)
		}
	}
}

// drawRoundedRect paints a filled rounded rectangle with antialiased corners.
func drawRoundedRect(img *image.NRGBA, x, y, w, h, r int, c color.NRGBA) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if !inBounds(px, py) {
				continue
			}
			alpha := roundedRectCoverage(px, py, x, y, w, h, r)
			if alpha <= 0 {
				continue
			}
			blendPixel(img, px, py, c, alpha)
		}
	}
}

// drawScissorsGlyph draws two overlapping rings to suggest scissors.
func drawScissorsGlyph(img *image.NRGBA, cx, cy, scale int, c color.NRGBA) {
	ringRadius := scale / 2
	thickness := scale / 6
	offset := scale / 3

	drawRing(img, cx-offset/2, cy+offset, ringRadius, thickness, c)
	drawRing(img, cx+offset/2, cy+offset, ringRadius, thickness, c)
	// Blade marker
	drawFilledCircle(img, cx, cy-offset, scale/6, c)
}

func drawRing(img *image.NRGBA, cx, cy, radius, thickness int, c color.NRGBA) {
	for y := cy - radius - 1; y <= cy+radius+1; y++ {
		for x := cx - radius - 1; x <= cx+radius+1; x++ {
			if !inBounds(x, y) {
				continue
			}
			d := math.Hypot(float64(x-cx), float64(y-cy))
			outer := smoothCoverage(d, float64(radius))
			inner := smoothCoverage(d, float64(radius-thickness))
			alpha := outer - inner
			if alpha <= 0 {
				continue
			}
			blendPixel(img, x, y, c, alpha)
		}
	}
}

func insideRoundedSquare(x, y, r int) bool {
	if x >= r && x < size-r {
		return true
	}
	if y >= r && y < size-r {
		return true
	}
	// Corner regions: must be within radius of the corresponding centre.
	cx, cy := clamp(x, r, size-1-r), clamp(y, r, size-1-r)
	d := math.Hypot(float64(x-cx), float64(y-cy))
	return d <= float64(r)
}

// roundedRectCoverage returns the alpha [0,1] for a pixel inside a
// rounded rect. Corners use a soft 1-pixel falloff for antialiasing.
func roundedRectCoverage(px, py, x, y, w, h, r int) float64 {
	if px < x || px >= x+w || py < y || py >= y+h {
		return 0
	}
	cx := clamp(px, x+r, x+w-1-r)
	cy := clamp(py, y+r, y+h-1-r)
	if cx == px && cy == py {
		return 1
	}
	d := math.Hypot(float64(px-cx), float64(py-cy))
	return smoothCoverage(d, float64(r))
}

// smoothCoverage maps a distance to alpha with a 1-pixel-wide edge.
func smoothCoverage(d, r float64) float64 {
	const aa = 1.0
	switch {
	case d <= r-aa:
		return 1
	case d >= r:
		return 0
	default:
		return r - d
	}
}

func blendPixel(img *image.NRGBA, x, y int, c color.NRGBA, alpha float64) {
	if alpha >= 1 {
		img.Set(x, y, c)
		return
	}
	existing := img.NRGBAAt(x, y)
	img.Set(x, y, color.NRGBA{
		R: blend(existing.R, c.R, alpha),
		G: blend(existing.G, c.G, alpha),
		B: blend(existing.B, c.B, alpha),
		A: 255,
	})
}

func blend(a, b uint8, t float64) uint8 {
	return uint8(float64(a)*(1-t) + float64(b)*t)
}

func lerpColor(a, b color.NRGBA, t float64) color.NRGBA {
	return color.NRGBA{
		R: blend(a.R, b.R, t),
		G: blend(a.G, b.G, t),
		B: blend(a.B, b.B, t),
		A: 255,
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func inBounds(x, y int) bool {
	return x >= 0 && x < size && y >= 0 && y < size
}

func writePNG(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// Command art paints the embedded sprites and scenery using a fixed palette,
// integer raster operations and seeded noise. Run from the repository root.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

type rgb uint32
type canvas struct{ *image.RGBA }

func newCanvas(w, h int) canvas { return canvas{image.NewRGBA(image.Rect(0, 0, w, h))} }
func (a canvas) save(name string) {
	const dir = "internal/game/art/"
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(err)
	}
	f, err := os.Create(dir + name + ".png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, a); err != nil {
		panic(err)
	}
}
func (c rgb) rgba() color.RGBA { return color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255} }
func mix(a, b rgb, t float64) rgb {
	t = min(1, max(0, t))
	var out rgb
	for _, s := range []int{0, 8, 16} {
		out |= rgb(math.Round(float64(byte(a>>s))*(1-t)+float64(byte(b>>s))*t)) << s
	}
	return out
}
func (a canvas) dot(x, y int, c rgb) { a.SetRGBA(x, y, c.rgba()) }
func (a canvas) box(x, y, w, h int, c rgb) {
	for j := range h {
		for i := range w {
			a.dot(x+i, y+j, c)
		}
	}
}
func (a canvas) bevel(x, y, w, h int, top, face, low rgb) {
	a.box(x, y, w, h, low)
	a.box(x+1, y, w-1, h-1, face)
	a.box(x+1, y, w-1, 1, top)
	a.box(x+w-1, y, 1, h-1, top)
}
func (a canvas) disc(x, y, r int, c rgb) {
	for j := -r; j <= r; j++ {
		u := round(math.Sqrt(float64(r*r - j*j)))
		a.box(x-u, y+j, u*2+1, 1, c)
	}
}
func round(x float64) int { return int(math.Round(x)) }
func (a canvas) line(x, y, u, v int, c rgb) {
	n := max(1, abs(u-x), abs(v-y))
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		a.dot(x+round(t*float64(u-x)), y+round(t*float64(v-y)), c)
	}
}
func abs(n int) int { return max(n, -n) }
func main() {
	sky()
	dock()
	sprites()
}

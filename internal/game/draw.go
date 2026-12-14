package game

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/png"
	"log"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"golem-sample-ebiten/internal/pilot"
	"golem-sample-ebiten/internal/yard"
)

//go:embed art/*.png
var art embed.FS

type assets struct {
	sky, dock, ring, parcel, drone, font, white *ebiten.Image
	tugs                                        [4]*ebiten.Image
	stars                                       [90]image.Point
}

func load() *assets {
	sprite := func(name string) *ebiten.Image {
		b, err := art.ReadFile("art/" + name + ".png")
		if err != nil {
			panic(err)
		}
		src, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			panic(err)
		}
		return ebiten.NewImageFromImage(src)
	}
	a := &assets{sky: sprite("sky"), dock: sprite("dock"), ring: sprite("mooring"), parcel: sprite("case"), font: alphabet(), white: ebiten.NewImage(1, 1)}
	a.white.Fill(color.White)
	a.drone = sprite("drone")
	for i := range a.tugs {
		a.tugs[i] = sprite("tug" + strconv.Itoa(i))
	}
	rng := rand.New(rand.NewPCG(4, 4))
	for i := range a.stars {
		a.stars[i] = image.Pt(rng.IntN(640), rng.IntN(360))
	}
	return a
}

type rgb uint32

const (
	ink     rgb = 0x102832
	night   rgb = 0x060f1b
	ivory   rgb = 0xfff1d0
	saffron rgb = 0xffb52e
	green   rgb = 0x39ccaa
	coral   rgb = 0xf57558
	mist    rgb = 0x9dbdc0
	steel   rgb = 0x36545c
	brass   rgb = 0xd08b53
)

var bands = []rgb{green, coral, 0x9393fc, 0x56b5fa}

func livery(id int64) int       { return int(id+1) % len(bands) }
func (c rgb) color() color.RGBA { return color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255} }

type draw struct {
	*Game
	*assets
	screen *ebiten.Image
}

func (d draw) box(x, y, w, h int, c rgb) {
	if w <= 0 || h <= 0 {
		return
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(w), float64(h))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c.color())
	d.screen.DrawImage(d.white, &op)
}
func round(a float64) int { return int(math.Round(a)) }
func (d draw) sprite(src *ebiten.Image, x, y int, angle float64) {
	b := src.Bounds()
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(-b.Dx()/2), float64(-b.Dy()/2))
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(float64(x), float64(y)+5)
	op.ColorScale.Scale(0, 0, 0, .42)
	d.screen.DrawImage(src, &op)
	op.GeoM.Translate(0, -5)
	op.ColorScale.Reset()
	d.screen.DrawImage(src, &op)
}

func (g *Game) Draw(screen *ebiten.Image) {
	d := draw{g, g.assets, screen}
	d.backdrop()
	s := g.snapshot
	parcel, ok := g.poses[s.Cargo.ID]
	ids := slices.Sorted(maps.Keys(s.Tugs))
	if bot, found := g.poses[s.Drone.ID]; found {
		d.maintenance(bot)
	}
	if ok {
		if t, found := g.poses[s.Cargo.Holder]; found {
			d.line(t, parcel)
		}
	}
	for _, id := range ids {
		d.tug(g.poses[id], s.Cargo.Holder == id)
	}
	if ok {
		d.caseAt(parcel)
	}
	if !g.hidden {
		d.hud(ids)
	}
	if s.Status != "Online" || s.Mine == 0 {
		d.connection()
	}
	if g.captureNext {
		g.captureNext = false
		g.captured = true
		if err := capture(screen, g.capture); err != nil {
			log.Print(err)
			g.alert("Capture failed")
		}
	}
}

func (d draw) backdrop() {
	d.screen.DrawImage(d.sky, nil)
	me := d.poses[d.snapshot.Mine]
	for i, p := range d.stars {
		factor := float64(1 + i%3)
		x := (p.X + 640 - round((me.X-249)*.014*factor) - d.frame/(45+(i%3)*35)%640) % 640
		y := p.Y - round((me.Y-210)*.014*factor)
		if math.Hypot(float64(x-700), float64(y+26)) < 315 {
			continue
		}
		c := []rgb{0x3a5369, 0x577393, 0x94b9cb}[i%3]
		if (d.frame+i*67)%271 < 9 {
			c = ivory
		}
		d.box(x, y, 1, 1, c)
	}
	d.screen.DrawImage(d.dock, nil)
	for i, y := range []int{91, 269} {
		if (d.frame+60*i)%120 < 24 {
			d.box(142, y-1, 3, 3, coral)
			d.box(143, y, 1, 1, ivory)
		}
	}
	const x, y = yard.BuoyX, yard.BuoyY
	d.sprite(d.ring, x, y, float64(d.frame)*.006)
	// Stationary marker inside the rotating mooring.
	d.box(x-5, y-5, 11, 11, ink)
	d.box(x-3, y-3, 7, 7, steel)
	d.box(x-2, y-2, 5, 5, green)
	d.box(x-1, y-1, 3, 3, ivory)
}

func (d draw) tug(t pilot.Pose, closed bool) {
	x, y := round(t.X), round(t.Y)
	sn, cs := math.Sincos(t.Heading)
	band := bands[livery(t.ID)]
	stamp := func(i, j, w int, c rgb) {
		d.box(x+round(float64(i)*cs-float64(j)*sn)-w/2, y+round(float64(i)*sn+float64(j)*cs)-w/2, w, w, c)
	}
	for _, side := range []int{-1, 1} {
		if t.Thrust {
			n := 9 + (d.frame/3+side)%5
			for i := range n {
				stamp(-21-i, side*12, 5-4*i/n, band)
			}
			for i := range n / 2 {
				stamp(-21-i, side*12, 3, ivory)
			}
		}
		gap := 6
		if closed {
			gap = 2
		}
		for i := range 9 {
			j := side * (5 + (gap-5)*i/8)
			stamp(-15-i, j, 5, night)
			stamp(-15-i, j, 3, brass)
		}
		stamp(-23, side*gap, 3, ivory)
	}
	d.sprite(d.tugs[livery(t.ID)], x, y, t.Heading)
	// A turning two-lobe winding key on the engine hub.
	phase := float64(d.frame) * .024
	if t.Thrust {
		phase *= 4
	}
	for _, side := range []float64{-1, 1} {
		u := x + round(-5*cs+side*math.Cos(phase)*4)
		v := y + round(-5*sn+side*math.Sin(phase)*4)
		d.box(u-2, v-2, 5, 5, brass)
		d.box(u-1, v-1, 3, 3, ivory)
		d.box(u, v, 1, 1, ink)
	}
}

func (d draw) caseAt(p pilot.Pose) {
	x, y := round(p.X), round(p.Y)
	d.sprite(d.parcel, x, y, 0)
	if d.flash > 0 {
		r := float64(35 - d.flash)
		for i := range 12 {
			s, c := math.Sincos(float64(i) * math.Pi / 6)
			d.box(x+round(r*c), y+round(r*s), 1+d.flash/6, 1+d.flash/6, ivory)
		}
	}
}

// Only replicated endpoints determine whether a cable exists. Bow the slack
// away from the straight chord and draw fewer pixels of sag under tension.
type cable struct{ x, y, dx, dy, length, sag float64 }

func between(t, p pilot.Pose, rest int32) cable {
	x, y := t.X-23*math.Cos(t.Heading), t.Y-23*math.Sin(t.Heading)
	dx, dy := p.X-x, p.Y-y
	distance := max(1, math.Hypot(dx, dy))
	stretch := math.Hypot(p.X-t.X, p.Y-t.Y) - float64(rest)
	sag := min(17, max(2, 16-stretch*.29))
	return cable{x, y, dx, dy, distance, min(sag, distance*.25)}
}
func (a cable) point(u float64) (int, int) {
	curve := a.sag * 4 * u * (1 - u) / a.length
	return round(a.x + a.dx*u - a.dy*curve), round(a.y + a.dy*u + a.dx*curve)
}
func (d draw) line(t, p pilot.Pose) {
	a := between(t, p, d.snapshot.Cargo.RestLength)
	n := 2*round(a.length) + 40
	for layer := range 3 {
		for i := 0; i <= n; i++ {
			u := float64(i) / float64(n)
			px, py := a.point(u)
			w, c := 5, night
			switch layer {
			case 1:
				w, c = 3, 0x167073
			case 2:
				w, c = 1, 0x8fffe4
				if int(u*a.length+float64(d.frame)/5)%17 < 3 {
					c = ivory
					w = 2
				}
			}
			d.box(px-w/2, py-w/2, w, w, c)
		}
	}
}

func capture(screen *ebiten.Image, path string) error {
	// Exact nearest-neighbour 2x copy of the logical framebuffer.
	dst := ebiten.NewImage(yard.Width*2, yard.Height*2)
	defer dst.Deallocate()
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(2, 2)
	dst.DrawImage(screen, &op)
	img := image.NewRGBA(dst.Bounds())
	dst.ReadPixels(img.Pix)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	log.Printf("Capturing %s", path)
	return png.Encode(f, img)
}

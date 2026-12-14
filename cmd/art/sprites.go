package main

import (
	"math"

	"golem-sample-ebiten/internal/yard"
)

func sprites() {
	for i, band := range []rgb{green, coral, 0x9393fc, 0x56b5fa} {
		tug(i, band).save("tug" + string(rune('0'+i)))
	}
	parcel().save("case")
	drone().save("drone")
	mooring().save("mooring")
}

func tug(model int, band rgb) canvas {
	a := newCanvas(48, 38)
	// Articulated tow yoke is rendered separately at the stern.
	a.bevel(9, 8, 24, 23, brass, rim, dark)
	a.bevel(5, 14, 10, 11, gold, brass, shade)
	a.box(5, 17, 5, 5, iron)
	for _, y := range []int{7, 31} {
		a.box(3, y-4, 9, 9, dark)
		a.bevel(4, y-3, 8, 7, paint, iron, dark)
		a.box(3, y-2, 2, 5, band)
		a.box(3, y-1, 1, 3, cream)
		for k := range 2 {
			a.bevel(6+3*k, y-4, 2, 9, gold, brass, shade)
		}
		a.box(10, y-5, 21, 11, dark)
		a.box(12, y-6, 16, 13, dark)
		a.bevel(11, y-4, 19, 9, mint, teal, rim)
		a.bevel(13, y-5, 14, 11, cream, 0xe3d3b3, 0x9b8067)
		a.box(17, y-5, 5, 10, band)
		a.box(16, y-4, 1, 9, iron)
		a.box(24, y-3, 4, 2, cream)
		a.box(12, y+4, 18, 1, iron)
		a.bevel(28, y-3, 5, 7, paint, rim, iron)
		a.dot(31, y-1, band)
	}
	// Keep the same tow socket, but change the outlines at the bow.
	switch model {
	case 1: // raised ceramic cheeks
		for _, y := range []int{6, 32} {
			a.bevel(27, y-4, 13, 9, iron, teal, dark)
			a.bevel(31, y-3, 10, 7, cream, 0xe3d3b3, shade)
			a.bevel(34, y-3, 4, 6, coral, coral, shade)
			a.box(39, y-1, 4, 3, brass)
		}
	case 2: // asymmetric sensor boom
		a.bevel(25, 4, 20, 5, brass, rim, dark)
		hub(a, 40, 6, 6)
		a.disc(40, 6, 2, band)
	case 3: // broad enamel bow
		a.bevel(29, 6, 15, 27, paint, teal, dark)
		a.bevel(41, 9, 5, 21, cream, 0xe3d3b3, shade)
		a.box(42, 14, 4, 11, band)
	}
	a.disc(31, 19, 12, dark)
	a.disc(31, 19, 11, 0x9a7051)
	a.disc(32, 18, 10, cream)
	a.bevel(15, 9, 18, 21, gold, brass, shade)
	a.bevel(16, 10, 13, 18, paint, teal, iron)
	a.disc(32, 19, 9, iron)
	a.disc(33, 18, 7, 0x196477)
	a.disc(34, 17, 5, 0x28a899)
	a.box(33, 12, 4, 2, 0xa0f6da)
	a.box(36, 14, 3, 3, 0x75dfcf)
	a.box(30, 22, 7, 2, 0x17475b)
	a.dot(36, 14, cream)
	a.box(27, 10, 3, 18, brass)
	a.box(29, 10, 1, 17, gold)
	a.box(42, 16, 3, 7, iron)
	a.box(42, 17, 2, 4, band)
	// Winding rotor, brass axle and position lights.
	hub(a, 19, 19, 8)
	a.disc(19, 19, 4, shade)
	a.disc(19, 18, 3, gold)
	a.box(17, 17, 5, 2, brass)
	a.box(18, 17, 2, 2, cream)
	a.box(14, 9, 6, 2, band)
	a.box(14, 28, 6, 2, band)
	return a
}

// The case is 33 by 22 by 22. In this overhead projection the visible
// side is foreshortened to four rows beneath the full 33 by 22 lid.
func parcel() canvas {
	a := newCanvas(36, 30)
	a.box(1, 3, 35, 26, dark)
	a.box(3, 1, 31, 28, dark)
	a.bevel(2, 2, 33, 26, cream, 0xc76316, 0x843d24)
	a.bevel(2, 2, 33, 22, 0xffdd7a, 0xffb52e, 0xe78012)
	a.box(3, 5, 31, 2, 0xffce56)
	a.box(3, 7, 31, 1, 0xffe491)
	a.box(3, 23, 31, 1, 0xffd660)
	for _, x := range []int{7, 26} {
		a.box(x, 2, 4, 26, iron)
		a.box(x+1, 3, 2, 20, 0x30505c)
		a.box(x, 6, 4, 2, 0x58808a)
		a.box(x, 23, 4, 3, dark)
		a.bevel(x-1, 16, 6, 4, brass, shade, iron)
		a.box(x, 17, 4, 2, gold)
	}
	for _, x := range []int{2, 29} {
		for _, y := range []int{2, 21} {
			a.bevel(x, y, 6, 7, cream, 0xe6c99b, 0x956f4e)
			a.box(x+1, y, 5, 4, cream)
			a.dot(x+3, y+2, 0xb58a5c)
		}
	}
	for j, row := range yard.Mark {
		for i, b := range row {
			if b == '#' {
				a.dot(14+i, 9+j, 0x102832)
			}
		}
	}
	a.dot(18, 13, cream)
	return a
}

func mooring() canvas {
	a := newCanvas(64, 64)
	for j := range 64 {
		for i := range 64 {
			dx, dy := float64(i)-31.5, float64(j)-31.5
			r := math.Hypot(dx, dy)
			angle := math.Atan2(dy, dx) + math.Pi
			sector := math.Mod(angle*8/math.Pi, 1)
			c := dark
			switch {
			case r > 30:
				continue
			case r > 28:
				c = iron
			case r > 27:
				c = gold
			case r > 25:
				c = brass
			case r > 24:
				c = shade
			case r > 23:
				c = dark
			case r > 18:
				c = 0xe8cda3
				if math.Mod(sector+(r-18)*.06, 1) < .54 {
					c = 0xb4553d
				}
				if r < 19 {
					c = mix(c, dark, .24)
				}
			case r > 16:
				c = iron
			case r > 15:
				c = paint
			case r > 14:
				c = mint
			case r > 12:
				c = teal
			default:
				continue
			}
			if r > 15 && r < 28 && math.Mod(angle*2/math.Pi+.04, 1) < .08 {
				c = rim
			}
			a.dot(i, j, c)
		}
	}
	for i := range 4 {
		t := float64(i) * math.Pi / 2
		x, y := 32+round(24*math.Cos(t)), 32+round(24*math.Sin(t))
		a.disc(x, y, 6, dark)
		a.disc(x, y, 5, rim)
		a.disc(x, y, 4, teal)
		a.disc(x, y, 3, green)
		a.disc(x, y, 1, cream)
	}
	return a
}

package main

import "math"

const (
	dark  rgb = 0x060f1b
	iron  rgb = 0x132331
	rim   rgb = 0x254655
	teal  rgb = 0x266371
	paint rgb = 0x38828a
	mint  rgb = 0x90d9c4
	shade rgb = 0x724436
	brass rgb = 0xc17a45
	gold  rgb = 0xf5bd77
	cream rgb = 0xfff1d0
	coral rgb = 0xf57558
	green rgb = 0x39ccaa
)

func radial(angle, r float64) (int, int) {
	return 234 - round(math.Cos(angle)*r), 180 + round(math.Sin(angle)*r)
}

// A pair of concentric trusses supports the radial enamel plates. Paint
// several offset decks first to give the near edge a deep, unlit underside.
func deck(a canvas, offset int) {
	for y := range 360 {
		for x := range 191 {
			dx, dy := float64(234-x), float64(y-180-offset)
			r := round(math.Hypot(dx, dy))
			angle := math.Atan2(dy, dx)
			if math.Abs(angle) > 1.03 || r < 161 || r > 261 {
				continue
			}
			t := int(math.Floor((angle+1.5)*200)) % 36
			if r < 168 && (t < 5 || t > 30) || r > 243 && t < 8 {
				continue
			}
			c := iron
			if offset > 0 {
				if r < 170 && t > 7 && t < 25 {
					c = rim
				}
				if r <= 162 || t < 2 {
					c = dark
				}
				if r < 167 && t >= 9 && t < 20 && offset == 6 {
					c = 0x397d82
				}
			} else {
				switch {
				case r < 163:
					c = gold
				case r < 166:
					c = brass
				case r == 166:
					c = shade
				case r < 169:
					c = dark
				case r <= 171:
					c = paint
				case r < 176:
					c = rim
				case r <= 181:
					c = dark
					if t >= 7 && t <= 28 && t%6 != 0 && r >= 178 && r <= 179 {
						c = green
					}
				case r == 182:
					c = gold
				case r < 186:
					c = brass
				case r <= 188:
					c = shade
				case r <= 218:
					c = teal
					if int((angle+1.5)*200)/36%3 == 0 {
						c = 0x326e76
					}
					if t == 2 || r == 190 {
						c = 0x649b94
					}
					if t == 0 || t == 35 || r == 218 {
						c = iron
					}
					if t >= 6 && t <= 29 && r >= 194 && r <= 212 {
						c = 0x22505d
						if r == 212 || t == 29 {
							c = paint
						}
						if r == 194 || t == 6 {
							c = rim
						}
						if t > 11 && t < 24 && t%3 == 1 && r >= 199 && r <= 207 {
							c = iron
						}
					}
				case r <= 223:
					c = dark
				case r < 226:
					c = brass
				case r == 226:
					c = gold
				case r < 231:
					c = shade
				case r <= 237:
					c = dark
				case r == 238:
					c = paint
				case r > 241 && t > 11 && t < 31:
					c = iron
					if r > 245 && r < 256 && t%5 < 2 {
						c = teal
					}
					if r == 243 {
						c = brass
					}
				default:
					c = rim
				}
				if r >= 168 && r < 177 && (t < 4 || t > 31) {
					c = iron
				}
				if t < 3 && r >= 181 {
					c = dark
				}
				if t >= 3 && t <= 5 && r >= 181 {
					c = 0x436672
				}
				if r >= 169 && r < 176 && (r+t)%12 < 5 {
					c = iron
				}
			}
			a.dot(x, y, c)
		}
	}
}
func hub(a canvas, x, y, r int) {
	for i, c := range []rgb{dark, shade, brass, gold, brass, iron, teal, rim, iron, paint, mint} {
		if i <= r {
			a.disc(x, y, r-i, c)
		}
	}
	a.box(x-2, y-1, 5, 2, iron)
	a.box(x-1, y-2, 3, 1, gold)
}

func dock() {
	a := newCanvas(640, 360)
	for _, off := range []int{14, 10, 6, 0} {
		deck(a, off)
	}
	for i := range 11 {
		angle := float64(i-5) * .18
		for _, r := range []float64{187, 215, 230} {
			x, y := radial(angle, r)
			a.disc(x, y, 3, iron)
			a.disc(x, y, 2, shade)
			a.disc(x+1, y-1, 1, gold)
		}
		x, y := radial(angle, 167)
		a.disc(x, y, 4, dark)
		a.bevel(x-2, y-3, 6, 6, gold, brass, shade)
		a.dot(x+1, y-1, cream)
	}
	// Two cantilevered berths, cable bundles, ceramic bumpers and guide lights.
	for _, sign := range []int{-1, 1} {
		x, y := radial(.90*float64(sign), 173)
		a.box(x-7, y-7, 74, 19, dark)
		a.bevel(x-2, y-6, 64, 15, paint, rim, iron)
		a.bevel(x+19, y-4, 38, 7, gold, brass, shade)
		a.box(x+19, y-2, 38, 3, iron)
		for k := range 6 {
			a.line(x+25+5*k, y-2, x+23+5*k, y, gold)
		}
		for _, k := range []int{0, 14, 54} {
			a.bevel(x+k, y-10, 9, 23, dark, iron, dark)
			a.bevel(x+k+1, y-9, 7, 17, cream, 0xe0c7a2, 0x927966)
			a.box(x+k+1, y+1, 7, 3, coral)
		}
		a.box(x+60, y-8, 11, 18, dark)
		a.bevel(x+61, y-7, 9, 14, mint, teal, rim)
		a.box(x+67, y-5, 3, 8, green)
		a.box(x+68, y-4, 2, 4, cream)
		hub(a, x+4, y, 12)
		// Antenna mast with a pair of aerials and a warning lamp.
		x, y = radial(.55*float64(sign), 171)
		a.box(x, y-2, 43, 5, dark)
		a.box(x+19, y-1, 25, 2, brass)
		a.box(x+24, y-5, 2, 10, brass)
		a.box(x+32, y-3, 2, 6, gold)
		a.box(x+44, y-1, 12, 1, paint)
		a.disc(x+55, y, 2, shade)
		a.dot(x+55, y, cream)
		a.bevel(x-8, y-9, 26, 19, paint, iron, dark)
		for i := range 5 {
			a.bevel(x-6+5*i, y-7, 4, 14, mint, teal, rim)
		}
		hub(a, x-7, y, 10)
		// Twin pressure cylinders.
		x, y = radial(.36*float64(sign), 210)
		for k := range 2 {
			u := x - 12 + k*15
			a.box(u-1, y-19, 15, 40, dark)
			a.bevel(u, y-17, 13, 35, cream, 0xbe9b7a, shade)
			a.box(u+6, y-16, 4, 33, 0xe9d2a7)
			for _, j := range []int{-14, 9} {
				a.bevel(u-1, y+j, 15, 5, 0x79a795, rim, iron)
			}
		}
	}
	// The central capstan and its numbered plate.
	for k := range 4 {
		y := 151 + k*18
		a.bevel(0, y, 48, 13, gold, brass, shade)
		a.box(0, y+3, 32, 2, shade)
	}
	a.bevel(6, 140, 51, 86, rim, iron, dark)
	a.bevel(11, 144, 43, 72, paint, teal, dark)
	a.bevel(8, 156, 53, 50, gold, brass, shade)
	a.bevel(10, 158, 49, 45, mint, teal, iron)
	a.bevel(13, 161, 43, 39, paint, iron, dark)
	for _, y := range []int{150, 211} {
		for i := range 7 {
			a.box(16+5*i, y, 3, 2, green)
		}
	}
	for _, x := range []int{12, 55} {
		for _, y := range []int{160, 199} {
			a.disc(x, y, 2, brass)
			a.dot(x+1, y-1, cream)
		}
	}
	for i, s := range []string{"0111000010", "1101100110", "1101101110", "1101110110", "1101111111", "1101100010", "0111000010"} {
		for j, b := range s {
			if b == '1' {
				u := 15 + 4*j
				if j >= 5 {
					u += 2
				}
				a.box(u, 167+i*4, 3, 4, 0xe7d2ab)
				if j < 9 && s[j+1] == '1' && j != 4 {
					a.box(u+3, 167+i*4, 1, 4, 0xe7d2ab)
				}
			}
		}
	}
	for _, y := range []int{136, 225} {
		hub(a, 36, y, 11)
	}
	a.save("dock")
}

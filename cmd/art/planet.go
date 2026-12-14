package main

import (
	"math"
	"math/rand/v2"
)

// Value noise, sampled in projected coordinates for sweeping atmospheric bands.
func hash(x, y int) float64 {
	v := uint32(x)*1597334677 + uint32(y)*3812015801
	v = (v ^ (v >> 16)) * 2246822519
	v = (v ^ (v >> 13)) * 3266489917
	return float64(v^(v>>16)) / 4294967296
}

func noise(x, y float64) float64 {
	i, j := int(math.Floor(x)), int(math.Floor(y))
	u, v := x-float64(i), y-float64(j)
	u *= u * (3 - 2*u)
	v *= v * (3 - 2*v)
	return ((1-u)*hash(i, j)+u*hash(i+1, j))*(1-v) + ((1-u)*hash(i, j+1)+u*hash(i+1, j+1))*v
}
func cloud(x, y float64) float64 {
	return noise(x, y)*.52 + noise(2.2*x, 2.2*y)*.26 + noise(5*x, 5*y)*.14 + noise(11*x, 11*y)*.08
}

func sky() {
	a := newCanvas(640, 360)
	stars := rand.New(rand.NewPCG(4, 7))
	for j := range 360 {
		for i := range 640 {
			x, y := float64(i), float64(j)
			dx, dy := x-700, y+26
			d := math.Hypot(dx, dy) - 306
			n := cloud(x/108, y/83)
			band := math.Abs(y + 0.38*x - 390 + 100*(n-.5))
			gas := cloud(x/74+10, y/33+x/80+n*2)
			t := .20*n + math.Exp(-band/53)*gas*gas*.94
			c := mix(0x060e20, 0x354570, math.Floor(t*23)/23)
			c = mix(c, 0x126678, math.Max(0, n-.42)*math.Exp(-math.Abs(y+x*.6-198)/110)*.82)
			if stars.Float64() < .004 {
				c = mix(0x1e3653, 0x8eafb9, math.Pow(stars.Float64(), 2))
			}
			sun := math.Exp(-math.Pow((y-102)/74, 2))
			if d > 0 {
				c = mix(c, 0x218fa2, math.Exp(-d/30)*.53)
				c = mix(c, 0x62e1dd, math.Exp(-d/7)*.7)
				c = mix(c, 0xffd798, sun*math.Exp(-d/9))
				if d < 1.6 {
					c = mix(0x86fff2, 0xfff1d0, sun*2)
				}
			} else {
				depth := math.Sqrt(-d * (612 + d))
				u := (dx*.93 + dy*.37 + depth*.28)
				v := (dy*.93 - dx*.37 - depth*.30)
				f := cloud(u/60+9, v/34)
				sea := cloud(u/75, v/54+f*.42)
				storm := cloud(u/68+2, v/12+f*2.7+.35*math.Sin(u*.047))
				light := .76 - (-d)/252 - y/710 + .19*sun
				level := light + (f-.5)*.49 + (sea-.5)*.53
				if sea > .52 {
					level += .11
				}
				if sea > .57 {
					level -= .27
				}
				if storm > .52 {
					level += .095
				}
				if storm > .61 {
					level += .16
				}
				if storm > .69 {
					level += .18
				}
				if f < .38 {
					level -= .08
				}
				level = math.Floor(level*14+hash(i, j)*.56) / 14
				c = mix(0x091a37, 0x11758a, level*1.7)
				if level > .58 {
					c = mix(0x11758a, 0x54dbc9, (level-.58)*2.1)
				}
				if level > 1.04 {
					c = mix(0x54dbc9, 0xc0f4dc, (level-1.04)*2.6)
				}
				c = mix(c, 0x7affdf, math.Exp(d/12)*.83)
				c = mix(c, 0xffedbb, sun*math.Exp(d/16)*.86)
				if d > -2.3 {
					c = mix(0x95ffe3, 0xfff6d2, sun*2)
				}
				if d > -0.5 && sun > .19 {
					c = 0xfffadd
				}
			}
			// A narrow horizontal flare along the sunrise.
			if i > 340 && i < 510 && abs(j-102) < 2 {
				c = mix(c, 0xfff4cd, .65*math.Exp(-math.Abs(x-422)/27)/float64(1+abs(j-102)))
			}
			a.dot(i, j, c)
		}
	}
	for _, s := range [][2]int{{211, 81}, {125, 245}, {472, 291}, {388, 303}, {592, 327}, {283, 274}, {353, 50}, {183, 158}, {403, 219}} {
		x, y := s[0], s[1]
		a.line(x-2, y, x+2, y, 0x477798)
		a.line(x, y-3, x, y+3, 0x426582)
		a.line(x, y-1, x, y+1, 0x9bccd6)
		a.dot(x, y, 0xfff1d0)
	}
	a.save("sky")
}

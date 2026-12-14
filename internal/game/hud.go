package game

import (
	"fmt"
	"math"

	"golem-sample-ebiten/internal/yard"
)

func (d draw) panel(x, y, w, h int) {
	d.box(x+3, y, w-6, h+2, night)
	d.box(x, y+3, w, h-4, night)
	d.box(x+2, y+2, w-4, h-4, ink)
	d.box(x+4, y+1, w-8, 1, steel)
}
func (d draw) mark(x, y int, c rgb) {
	for j, row := range yard.Mark {
		for i, b := range row {
			if b == '#' {
				d.box(x+2*i, y+2*j, 2, 2, c)
			}
		}
	}
}
func (d draw) hud(ids []int64) {
	s := d.snapshot
	d.panel(10, 9, 162, 38)
	d.mark(19, 19, green)
	d.text(45, 16, "GOLEM DISPATCH / 04", mist)
	d.typeAt(45, 27, "Orbit Yard", ivory, 2)
	if s.Status == "Online" {
		name := transport(s.Transport)
		w := 78 + len(name)*6
		x := 630 - w
		d.panel(x, 10, w, 21)
		for i := range 3 {
			d.box(x+8+i*3, 22-i*2, 2, 2+i*2, green)
		}
		d.text(x+23, 17, "Online", ivory)
		d.box(x+65, 16, 1, 9, steel)
		d.text(x+71, 17, name, green)
	}
	d.controls()
	l := d.reserve()
	if d.inside {
		d.inspector(&l)
	}
	if s.Cargo.ID != 0 && s.Mine != 0 {
		d.prompt(&l)
	}
	for _, id := range ids {
		d.nameplate(&l, d.poses[id])
	}
	if s.Drone.ID != 0 {
		d.droneLabel(&l)
	}
}

func (d draw) controls() {
	const y = 329
	items := [][2]string{{"WASD", "Fly"}, {"E", "Towline"}}
	s := d.snapshot
	if s.Mine != 0 && s.Cargo.Holder == s.Mine {
		items = append(items, [2]string{"Q", "Reel in"}, [2]string{"R", "Pay out"})
	}
	gaugeAt := len(items)
	items = append(items, [2]string{"I", "Inside Golem"}, [2]string{"H", "HUD"})
	const gaugeWidth = 105
	w := 0
	if s.Cargo.Holder != 0 {
		w += gaugeWidth
	}
	for _, b := range items {
		w += 6*(len(b[0])+len(b[1])) + 32
	}
	x := (yard.Width - w) / 2
	d.panel(x, y, w, 22)
	x += 10
	for i, b := range items {
		if i == gaugeAt && s.Cargo.Holder != 0 {
			d.lineGauge(x, y, s.Cargo.RestLength)
			x += gaugeWidth
		}
		if i != 0 {
			d.box(x-10, y+6, 1, 10, steel)
		}
		n := 6*len(b[0]) + 6
		c := ivory
		if b[0] == "E" {
			c = saffron
		} else if b[0] == "Q" || b[0] == "R" {
			c = green
		}
		d.box(x, y+5, n, 13, c)
		d.text(x+3, y+8, b[0], ink)
		d.text(x+n+6, y+8, b[1], ivory)
		x += n + 6*len(b[1]) + 26
	}
}

func (d draw) lineGauge(x, y int, length int32) {
	d.box(x-10, y+6, 1, 10, steel)
	d.text(x, y+8, "Line", mist)
	d.box(x+30, y+10, 30, 3, steel)
	d.box(x+30, y+10, int(length-yard.MinLine)*30/(yard.MaxLine-yard.MinLine), 3, green)
	d.text(x+65, y+8, fmt.Sprintf("%3d", length), ivory)
}

func (d draw) prompt(l *labels) {
	s := d.snapshot
	p, t := d.poses[s.Cargo.ID], d.poses[s.Mine]
	x, y := round(p.X), round(p.Y)
	verb := "Latch"
	color := saffron
	showKey := true
	switch {
	case d.notice > 0:
		verb = d.message
		showKey = false
		color = coral
	case d.trace.pending:
		verb = d.trace.verb + " ..."
		showKey = false
	case s.Cargo.Holder == s.Mine:
		verb = "Release"
	case s.Cargo.Holder != 0:
		verb = "Held by " + tag(s.Cargo.Holder)
		showKey = false
		color = ivory
	case math.Hypot(p.X-t.X, p.Y-t.Y) > yard.Reach:
		verb = "Move closer"
		showKey = false
		color = ivory
	}
	w := 6*len(verb) + 49
	if showKey {
		w += 17
	}
	u := max(4, min(636-w, x-w/2))
	place := l.place(rect(u, y-45, w, 22), rect(u, y+25, w, 22), rect(x+27, y-11, w, 22), rect(x-27-w, y-11, w, 22),
		rect(u, y-66, w, 22), rect(u, y+46, w, 22))
	u, v := place.X, place.Y
	d.panel(u, v, w, 20)
	d.text(u+7, v+7, "D-07", saffron)
	d.box(u+36, v+5, 1, 10, steel)
	u += 43
	if showKey {
		d.box(u, v+4, 12, 13, saffron)
		d.text(u+3, v+7, "E", ink)
		u += 17
	}
	d.text(u, v+7, verb, color)
	// Four L-shaped target corners keep the case readable over the limb.
	for _, a := range []int{-1, 1} {
		for _, b := range []int{-1, 1} {
			d.box(x+19*a-2, y+b*17, 5, 1, saffron)
			d.box(x+21*a, y+15*b-2, 1, 5, saffron)
		}
	}
}

func (d draw) connection() {
	s := d.snapshot
	msg := s.Status
	if msg == "Online" {
		msg = "Waiting for tug"
	}
	if s.Problem != "" {
		msg = s.Problem + " / " + msg
	}
	if s.Status == "Disconnected" || s.Status == "Reconnecting" {
		msg += " / R Retry"
	}
	w := 6*len(msg) + 20
	d.panel(630-w, 10, w, 22)
	d.text(640-w, 18, msg, ivory)
}

func (d draw) inspector(l *labels) {
	s := d.snapshot
	pos := l.place(rect(431, 51, 199, 166), rect(10, 52, 199, 166), rect(431, 157, 199, 166), rect(10, 157, 199, 166))
	x, y := pos.X, pos.Y
	d.panel(x, y, 199, 164)
	d.box(x+10, y+9, 3, 10, green)
	d.text(x+20, y+11, "Inside Golem", ivory)
	d.text(x+149, y+11, "I Close", mist)
	line := func(n int, k, v string, c rgb) {
		d.text(x+11, y+n, k, mist)
		d.text(x+78, y+n, v, c)
	}
	d.box(x+10, y+25, 179, 1, steel)
	line(32, "Platform", platform(), ivory)
	line(44, "Transport", transport(s.Transport), green)
	me, holder, cargo := "-", "Free / 0", "-"
	if s.Mine != 0 {
		me = tag(s.Mine)
	}
	if s.Cargo.ID != 0 {
		cargo = fmt.Sprintf("D-07 / #%d", s.Cargo.ID)
	}
	if s.Cargo.Holder != 0 {
		holder = tag(s.Cargo.Holder)
	}
	line(56, "Local tug", me, ivory)
	line(68, "Parcel", cargo, saffron)
	d.box(x+10, y+81, 179, 1, steel)
	sent, reply := "Press E", "-"
	if t := d.trace; t.seq != 0 {
		sent = fmt.Sprintf("%s #%d / v%d", t.verb, t.seq, t.epoch)
		reply = t.outcome
		if t.pending {
			reply = "Pending"
		} else if t.decided > s.Cargo.Epoch {
			reply = "Syncing " + reply
		}
	}
	line(89, "1 Input", sent, ivory)
	line(103, "2 Decision", reply, ivory)
	line(117, "3 Holder", fmt.Sprintf("%s / v%d", holder, s.Cargo.Epoch), green)
	d.box(x+10, y+130, 179, 1, steel)
	winch, mode := "-", "-"
	if s.Cargo.Holder != 0 {
		winch = fmt.Sprintf("%d px", s.Cargo.RestLength)
	}
	if s.Drone.ID != 0 {
		mode = d.droneMode()
		if s.Drone.Target != 0 {
			mode += " / " + tag(s.Drone.Target)
		}
	}
	line(137, "Winch", winch, green)
	line(149, fmt.Sprintf("Drone #%d", s.Drone.ID), mode, scanner)
}

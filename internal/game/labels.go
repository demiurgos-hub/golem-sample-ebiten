package game

import (
	"image"

	"golem-sample-ebiten/internal/pilot"
)

// Reserve sprites and the cable before fitting the inspector, prompt and IDs.
// Try nearby slots in order, falling back to the least overlap in a crowd.
type labels []image.Rectangle

func rect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }
func (l *labels) place(options ...image.Rectangle) image.Point {
	best, score := options[0], int(^uint(0)>>1)
	for _, r := range options {
		if !r.In(rect(3, 3, 634, 322)) {
			continue
		}
		area := 0
		for _, used := range *l {
			overlap := r.Intersect(used)
			area += overlap.Dx() * overlap.Dy()
		}
		if area < score {
			best, score = r, area
		}
		if area == 0 {
			break
		}
	}
	*l = append(*l, best.Inset(-3))
	return best.Min
}

func (d draw) reserve() labels {
	l := labels{rect(8, 7, 167, 45), rect(468, 7, 165, 27)}
	for id, t := range d.poses {
		r := 24
		if id == d.snapshot.Cargo.ID {
			r = 21
		} else if id == d.snapshot.Drone.ID {
			r = 17
		}
		l = append(l, rect(round(t.X)-r, round(t.Y)-r, 2*r, 2*r))
	}
	// Keep the middle of the beam visible when the drone scans from below.
	bot := d.snapshot.Drone
	if target, ok := d.poses[bot.Target]; ok && bot.ScanTick > 0 {
		p := d.poses[bot.ID]
		l = append(l, rect(round((p.X+target.X)/2)-9, round((p.Y+target.Y)/2)-9, 18, 18))
	}
	if tug, ok := d.poses[d.snapshot.Cargo.Holder]; ok {
		p := d.poses[d.snapshot.Cargo.ID]
		a := between(tug, p, d.snapshot.Cargo.RestLength)
		for i := range 10 {
			x, y := a.point(float64(i) / 10)
			l = append(l, rect(x-6, y-6, 13, 13))
		}
	}
	return l
}

func (d draw) nameplate(l *labels, t pilot.Pose) {
	label := tag(t.ID)
	if t.ID == d.snapshot.Mine {
		label += " / YOU"
	}
	w := len(label)*6 + 14
	x, y := round(t.X), round(t.Y)
	place := l.place(rect(x-w/2, y+26, w, 13), rect(x-w/2, y-40, w, 13), rect(x+27, y-6, w, 13), rect(x-27-w, y-6, w, 13),
		rect(x-w/2, y+43, w, 13), rect(x-w/2, y-57, w, 13))
	x, y = place.X, place.Y
	d.box(x, y, w, 13, night)
	d.box(x+2, y+2, 3, 9, bands[livery(t.ID)])
	d.text(x+9, y+3, label, ivory)
}

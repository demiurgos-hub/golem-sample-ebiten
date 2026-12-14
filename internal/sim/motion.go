// Package sim contains sample gameplay logic. The only clock is the server tick.
package sim

import (
	"math"

	"golem-sample-ebiten/internal/yard"
)

type vec struct{ x, y float64 }

func (a vec) add(b vec) vec     { return vec{a.x + b.x, a.y + b.y} }
func (a vec) sub(b vec) vec     { return vec{a.x - b.x, a.y - b.y} }
func (a vec) mul(k float64) vec { return vec{a.x * k, a.y * k} }
func (a vec) length() float64   { return math.Hypot(a.x, a.y) }
func (a vec) limit(m float64) vec {
	if d := a.length(); d > m {
		return a.mul(m / d)
	}
	return a
}
func direction(angle float64) vec { return vec{math.Cos(angle), math.Sin(angle)} }

type body struct{ pos, vel vec }

func wall(p, v *float64, low, high float64) {
	if *p < low {
		*p = low
		*v = math.Abs(*v) * 0.28
	}
	if *p > high {
		*p = high
		*v = -math.Abs(*v) * 0.28
	}
}

func (b *body) integrate(dt, drag, speed float64) {
	b.vel = b.vel.mul(math.Exp(-drag * dt)).limit(speed)
	if b.vel.length() < 0.05 {
		b.vel = vec{}
	}
	b.pos = b.pos.add(b.vel.mul(dt))
	wall(&b.pos.y, &b.vel.y, 61, 303)
	// The dock curves inwards near its two tips.
	dy := b.pos.y - 180
	wall(&b.pos.x, &b.vel.x, 99+dy*dy/245, 605)
}

func (p *pilot) fly(dt float64) {
	if p.input != (vec{}) {
		goal := math.Atan2(p.input.y, p.input.x)
		turn := math.Remainder(goal-p.heading, 2*math.Pi)
		p.heading = math.Remainder(p.heading+min(5*dt, max(-5*dt, turn)), 2*math.Pi)
	}
	p.vel = p.vel.add(p.input.mul(470 * dt))
	drag := 3.25
	if p.input == (vec{}) {
		drag = 8
	}
	p.integrate(dt, drag, 128)
}

// One damped spring to a moving point behind the tug. No normalization
// of the displacement is needed, even if the two centers coincide.
func spring(cargo body, tug *pilot, rest float64) vec {
	anchor := tug.pos.sub(direction(tug.heading).mul(rest))
	return anchor.sub(cargo.pos).mul(22).sub(cargo.vel.mul(6.1)).limit(910)
}

func (w *world) step() {
	const substeps = 4
	const dt = 1.0 / (substeps * yard.Hz)
	rest := float64(w.parcel.RestLength())
	// Preserve the stretch allowance when paying out. Reeling in must
	// still leave room for a full-range latch and the cargo's inertia.
	limit := yard.Break + max(0, rest-yard.Slack)
	for range substeps {
		for _, p := range w.pilots {
			p.fly(dt)
		}
		holder := w.parcel.Holder()
		p := w.pilots[holder]
		if holder != 0 && (p == nil || p.pos.sub(w.cargo.pos).length() > limit) {
			w.link(0)
			p = nil
		}
		drag := 1.6
		if p != nil {
			w.cargo.vel = w.cargo.vel.add(spring(w.cargo, p, rest).mul(dt))
			drag = 0
		}
		w.cargo.integrate(dt, drag, 178)
		if p != nil && p.pos.sub(w.cargo.pos).length() > limit {
			w.link(0)
		}
	}
}

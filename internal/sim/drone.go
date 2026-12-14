package sim

import (
	"math"

	gen "golem-sample-ebiten/internal/gen/server"
	"golem-sample-ebiten/internal/yard"
)

// One unowned NPC. Only the server chooses its waypoint or inspection target.
// Clients receive the pose, target ID and scan progress, including on late join.
type maintenance struct {
	entity                       *gen.SyncedDrone
	pos                          vec
	waypoint, cooldown, approach int
}

var route = [...]vec{{yard.BuoyX - 56, yard.BuoyY}, {170, 146}, {153, 256}, {124, 172}, {179, 85}}

func newDrone() maintenance {
	return maintenance{entity: gen.NewSyncedDrone(172, 105, 0, 0, 0), pos: vec{172, 105}}
}

func (d *maintenance) nearest(pilots map[int64]*pilot) int64 {
	var target int64
	best := 160.0
	for id, p := range pilots {
		distance := p.pos.sub(d.pos).length()
		// Resolve exact ties independently of Go's map iteration order.
		if distance < best || (distance == best && id < target) {
			target, best = id, distance
		}
	}
	return target
}

func (d *maintenance) resume() {
	d.entity.SetTarget(0)
	d.entity.SetScanTick(0)
	d.cooldown = 4 * yard.Hz
	d.approach = 0
}

func (d *maintenance) update(pilots map[int64]*pilot) {
	e := d.entity
	if d.cooldown > 0 {
		d.cooldown--
	} else if e.Target() == 0 {
		e.SetTarget(d.nearest(pilots))
	}

	var move, face vec
	if e.Target() != 0 {
		p := pilots[e.Target()]
		if p == nil || p.pos.sub(d.pos).length() > 190 || d.approach >= 2*yard.Hz || e.ScanTick() >= yard.ScanTicks {
			d.resume()
		} else {
			face = p.pos.sub(d.pos)
			distance := face.length()
			if distance < .01 {
				face = vec{1, 0}
			}
			// Hover at a safe offset. A departing tug can leave the scan.
			move = face.sub(face.limit(1).mul(78))
			switch {
			case e.ScanTick() > 0 && (distance > 124 || distance < 42):
				d.resume()
			case e.ScanTick() > 0 || math.Abs(distance-78) < 6:
				e.SetScanTick(e.ScanTick() + 1)
			default:
				d.approach++
			}
		}
	}
	if e.Target() == 0 {
		if route[d.waypoint].sub(d.pos).length() < 3 {
			d.waypoint = (d.waypoint + 1) % len(route)
		}
		move = route[d.waypoint].sub(d.pos)
		face = move
	}
	d.pos = d.pos.add(move.limit(72.0 / yard.Hz))
	d.pos.x = max(106, min(610, d.pos.x))
	d.pos.y = max(64, min(303, d.pos.y))
	e.SetPosition(float32(d.pos.x), float32(d.pos.y))
	e.SetHeading(float32(math.Atan2(face.y, face.x)))
}

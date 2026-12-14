package sim

import (
	"log"
	"math"

	"github.com/demiurgos-hub/golem-engine/golem"

	gen "golem-sample-ebiten/internal/gen/server"
	"golem-sample-ebiten/internal/yard"
)

type pilot struct {
	body
	tug                       *gen.SyncedTug
	input                     vec
	heading                   float64
	steerSeq, towSeq, expires uint64
	moves, requests           int
}

type world struct {
	rt     *gen.Runtime
	parcel *gen.SyncedParcel
	cargo  body
	drone  maintenance
	reel   winchIntent
	pilots map[int64]*pilot
	tick   uint64
}

// Install returns the one-time AfterRestore hook for this ephemeral yard.
func Install(rt *gen.Runtime) func(bool) error {
	w := &world{rt: rt, pilots: make(map[int64]*pilot), cargo: body{pos: vec{344, 193}}, drone: newDrone()}
	rt.Server.OnConnect(w.join)
	rt.Server.OnDisconnect(w.leave)
	rt.Commands.OnSteer(w.steer)
	rt.Commands.OnTow(w.tow)
	rt.Commands.OnWinch(w.winch)
	rt.Commands.BindAllHandlers(func(s *golem.Session, err error) { log.Printf("pilot %d: %v", s.ID, err) })
	rt.Server.OnTick(func(float64, *golem.Server) { w.advance() })
	return func(bool) error {
		w.parcel = gen.NewSyncedParcel(float32(w.cargo.pos.x), float32(w.cargo.pos.y), 0, 0, yard.Slack)
		if err := rt.Server.CreateEntity(w.parcel); err != nil {
			return err
		}
		return rt.Server.CreateEntity(w.drone.entity)
	}
}

func (w *world) join(s *golem.Session) {
	// Prefer an open berth near D-07, even after it has moved.
	var best body
	bestClearance := -1.0
	for i := range 12 {
		angle := math.Pi - 0.18 + float64((i*5)%12)*math.Pi/6
		b := body{pos: w.cargo.pos.add(direction(angle).mul(97))}
		b.integrate(0, 0, 0)
		clearance := b.pos.sub(w.cargo.pos).length()
		for _, p := range w.pilots {
			clearance = min(clearance, b.pos.sub(p.pos).length())
		}
		if clearance > bestClearance {
			bestClearance = clearance
			best = b
		}
		if clearance >= 82 {
			break
		}
	}
	diff := best.pos.sub(w.cargo.pos)
	p := &pilot{body: best, heading: math.Atan2(diff.y, diff.x)}
	p.tug = gen.NewSyncedTug(float32(p.pos.x), float32(p.pos.y), true, float32(p.heading), false)
	if err := w.rt.Server.SpawnAvatar(s, p.tug, golem.AvatarOptions{}); err != nil {
		log.Printf("spawn: %v", err)
		s.RequestCloseWithReason("spawn failed")
		return
	}
	w.pilots[p.tug.EntityID()] = p
	log.Printf("T%02d joined", p.tug.EntityID())
}

func (w *world) leave(s *golem.Session) {
	if t, ok := golem.AvatarOf[*gen.SyncedTug](w.rt.Server, s.ID); ok {
		w.remove(t.EntityID())
		log.Printf("T%02d departed", t.EntityID())
	}
	// Golem reaps the avatar after this callback.
}

func (w *world) remove(id int64) {
	if w.drone.entity.Target() == id {
		w.drone.resume()
	}
	if w.parcel.Holder() == id {
		w.link(0)
	}
	delete(w.pilots, id)
}

func (w *world) steer(_ int64, t *gen.SyncedTug, c *gen.SteerCommand) {
	p := w.pilots[t.EntityID()]
	if p == nil || c.Seq <= p.steerSeq || p.moves >= 5 {
		return
	}
	p.moves++
	v := vec{float64(c.X), float64(c.Y)}
	if !(math.Abs(v.x) <= 1 && math.Abs(v.y) <= 1) {
		return
	} // also rejects NaN
	p.input = v.limit(1)
	p.steerSeq = c.Seq
	p.expires = w.tick + 6
}

func (w *world) advance() {
	for _, p := range w.pilots {
		if w.tick >= p.expires {
			p.input = vec{}
		}
		p.moves, p.requests = 0, 0
	}
	w.adjustLine()
	w.step()
	w.drone.update(w.pilots)
	for _, p := range w.pilots {
		p.tug.SetPosition(float32(p.pos.x), float32(p.pos.y))
		p.tug.SetHeading(float32(p.heading))
		p.tug.SetThrust(p.input != (vec{}))
	}
	w.parcel.SetPosition(float32(w.cargo.pos.x), float32(w.cargo.pos.y))
	w.tick++
}

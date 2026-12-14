package sim

import (
	"fmt"
	"log"

	gen "golem-sample-ebiten/internal/gen/server"
	"golem-sample-ebiten/internal/yard"
)

// The typed router checks sender ownership before invoking this tick callback.
// Decisions go only to the requester. The link itself lives on the parcel.
func (w *world) tow(sender int64, t *gen.SyncedTug, c *gen.TowCommand) {
	p := w.pilots[t.EntityID()]
	if p == nil || p.requests >= 2 {
		return
	}
	p.requests++
	result := w.decide(p, c)
	log.Printf("T%02d tow #%d: %s (holder=%d epoch=%d)", t.EntityID(), c.Seq, result, w.parcel.Holder(), w.parcel.Epoch())
	if err := w.rt.Events.SendDecision(sender, c.Seq, result, w.parcel.Epoch()); err != nil {
		log.Print(err)
	}
	if result == "Latched" {
		if err := w.rt.Events.BroadcastClamp(w.parcel.EntityID(), w.parcel.Epoch()); err != nil {
			log.Print(err)
		}
	}
}

func (w *world) decide(p *pilot, c *gen.TowCommand) string {
	if c.Seq <= p.towSeq {
		return "Old request"
	}
	p.towSeq = c.Seq
	id, holder := p.tug.EntityID(), w.parcel.Holder()
	switch {
	case p.requests > 1:
		return "Too fast"
	case c.Parcel != w.parcel.EntityID():
		return "Unknown parcel"
	case c.Latch && holder != 0:
		return fmt.Sprintf("Held by T%02d", holder)
	case !c.Latch && holder != id:
		return "Not your line"
	case c.Epoch != w.parcel.Epoch():
		return "Link changed"
	case !c.Latch:
		w.link(0)
		return "Released"
	case p.pos.sub(w.cargo.pos).length() > yard.Reach:
		return "Move closer"
	}
	w.link(id)
	return "Latched"
}

func (w *world) link(id int64) {
	w.reel = winchIntent{}
	w.parcel.SetRestLength(yard.Slack)
	w.parcel.SetHolder(id)
	w.parcel.SetEpoch(w.parcel.Epoch() + 1)
}

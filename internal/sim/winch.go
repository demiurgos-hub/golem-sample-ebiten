package sim

import (
	gen "golem-sample-ebiten/internal/gen/server"
	"golem-sample-ebiten/internal/yard"
)

// A winch intent belongs to one attachment. link clears it on every change.
type winchIntent struct {
	seq, expires uint64
	direction    int32
	updates      int
}

// The generated router has already checked ownership of the command's Tug.
func (w *world) winch(_ int64, tug *gen.SyncedTug, c *gen.WinchCommand) {
	if w.parcel.Holder() != tug.EntityID() || c.Parcel != w.parcel.EntityID() || c.Epoch != w.parcel.Epoch() {
		return
	}
	r := &w.reel
	if c.Seq <= r.seq || c.Direction < -1 || c.Direction > 1 || r.updates >= 5 {
		return
	}
	r.updates++
	r.seq, r.direction, r.expires = c.Seq, c.Direction, w.tick+6
}

// Move at most two logical pixels per tick, independent of packet rate.
func (w *world) adjustLine() {
	r := &w.reel
	r.updates = 0
	if w.tick >= r.expires {
		r.direction = 0
	}
	if r.direction != 0 {
		next := w.parcel.RestLength() + 2*r.direction
		w.parcel.SetRestLength(max(yard.MinLine, min(yard.MaxLine, next)))
	}
}

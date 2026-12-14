package sim

import (
	"math"
	"testing"

	gen "golem-sample-ebiten/internal/gen/server"
	"golem-sample-ebiten/internal/yard"
)

func TestWinchIntent(t *testing.T) {
	w := scene()
	w.link(2)
	send := func(id, parcel int64, epoch, seq uint64, direction int32) {
		w.winch(0, w.pilots[id].tug, &gen.WinchCommand{Parcel: parcel, Epoch: epoch, Seq: seq, Direction: direction})
	}
	check := func(want int32) {
		t.Helper()
		w.advance()
		if got := w.parcel.RestLength(); got != want {
			t.Fatalf("tick %d: line %d, want %d", w.tick, got, want)
		}
	}
	send(3, 1, 1, 1, 1) // other tug
	send(2, 9, 1, 2, 1) // other parcel
	send(2, 1, 1, 3, -2)
	check(yard.Slack)
	for i := uint64(1); i <= 20; i++ {
		send(2, 1, 1, i, -1)
	}
	check(yard.Slack - 2)
	send(2, 1, 1, 1, 1) // old direction
	for i := int32(2); i <= 6; i++ {
		check(yard.Slack - i*2)
	}
	check(yard.Slack - 12) // no refresh
	send(2, 1, 1, 21, 1)
	check(yard.Slack - 10)
	send(2, 1, 1, 22, 0)
	check(yard.Slack - 10)
	send(2, 1, 1, 23, 1)
	w.link(0)
	w.link(2)
	send(2, 1, 1, 24, 1) // delayed input for previous attachment
	check(yard.Slack)
	send(2, 1, 3, 1, -1)
	check(yard.Slack - 2)
	w.remove(2)
	check(yard.Slack)
}

func TestWinchChangesSpring(t *testing.T) {
	w := scene()
	w.link(2)
	for _, tc := range []struct{ direction, length int32 }{{-1, yard.MinLine}, {1, yard.MaxLine}} {
		for range 4 * yard.Hz {
			w.winch(0, w.pilots[2].tug, &gen.WinchCommand{Parcel: 1, Epoch: 1, Seq: w.tick + 1, Direction: tc.direction})
			w.advance()
		}
		gap := w.cargo.pos.sub(w.pilots[2].pos).length()
		if w.parcel.Holder() != 2 || w.parcel.Epoch() != 1 || w.parcel.RestLength() != tc.length || math.Abs(gap-float64(tc.length)) > 1 {
			t.Fatalf("expected a %d px tow, got length %d and separation %.2f", tc.length, w.parcel.RestLength(), gap)
		}
	}
	// The longer line allows extra stretch, then breaks and resets.
	w.cargo.pos = vec{250 + yard.Break + 1, 193}
	w.advance()
	if w.parcel.Holder() != 2 {
		t.Fatal("paid-out line snapped at the default limit")
	}
	w.cargo.pos = vec{250 + yard.Break + yard.MaxLine - yard.Slack + 1, 193}
	w.advance()
	if w.parcel.Holder() != 0 || w.parcel.RestLength() != yard.Slack {
		t.Fatal("line did not reset after breaking")
	}
}

func TestDronePatrolAndInspection(t *testing.T) {
	w := scene()
	d := &w.drone
	start := d.pos
	d.update(nil)
	if d.entity.Target() != 0 || d.pos == start || d.pos.sub(start).length() > 72.0/yard.Hz+1e-6 {
		t.Fatal("expected a patrol step")
	}
	if d.nearest(w.pilots) != 2 {
		t.Fatal("should break a tie by tug ID")
	}
	w.pilots[3].pos = d.pos.add(vec{100, 0})
	w.advance()
	if d.entity.Target() != 3 || d.entity.ScanTick() != 0 {
		t.Fatal("expected approach to the nearer tug")
	}
	for range yard.Hz {
		w.advance()
		if d.entity.ScanTick() != 0 {
			break
		}
	}
	for i := int32(1); i <= yard.ScanTicks; i++ {
		if d.entity.Target() != 3 || d.entity.ScanTick() != i {
			t.Fatalf("expected scan tick %d on tug 3", i)
		}
		w.advance()
	}
	if d.entity.Target() != 0 || d.entity.ScanTick() != 0 || w.cargo != (body{pos: vec{344, 193}}) {
		t.Fatal("inspection must end in patrol and leave the parcel alone")
	}
}

func TestDroneLosesTarget(t *testing.T) {
	for _, disconnect := range []bool{false, true} {
		w := scene()
		w.pilots[2].pos = w.drone.pos.add(vec{78, 0})
		w.advance()
		if w.drone.entity.ScanTick() != 1 {
			t.Fatal("expected a scan")
		}
		if disconnect {
			w.remove(2)
		} else {
			w.pilots[2].pos = vec{540, 193}
		}
		w.advance()
		if w.drone.entity.Target() != 0 || w.drone.entity.ScanTick() != 0 {
			t.Fatal("drone retained departing pilot")
		}
	}
}

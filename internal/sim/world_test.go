package sim

import (
	"math"
	"testing"

	"github.com/demiurgos-hub/golem-engine/golem"

	"golem-sample-ebiten/internal/gen/protocol"
	gen "golem-sample-ebiten/internal/gen/server"
	"golem-sample-ebiten/internal/yard"
)

func scene() *world {
	w := &world{parcel: gen.NewSyncedParcel(344, 193, 0, 0, yard.Slack, 1), cargo: body{pos: vec{344, 193}}, pilots: make(map[int64]*pilot), drone: newDrone()}
	for id := int64(2); id <= 3; id++ {
		w.pilots[id] = &pilot{tug: gen.NewSyncedTug(250, 193, true, math.Pi, false, id), body: body{pos: vec{250, 193}}, heading: math.Pi}
	}
	return w
}

func TestFirstValidClaimAndStaleRelease(t *testing.T) {
	for _, first := range []int64{2, 3} {
		w := scene()
		winner, other := w.pilots[first], w.pilots[5-first]
		want := func(p *pilot, latch bool, epoch, seq uint64, result string) {
			t.Helper()
			got := w.decide(p, &gen.TowCommand{Parcel: 1, Latch: latch, Epoch: epoch, Seq: seq})
			if got != result {
				t.Fatalf("got %q, want %q", got, result)
			}
		}
		// Both pilots observed the same epoch. No step between commands.
		want(winner, true, 0, 1, "Latched")
		if result := w.decide(other, &gen.TowCommand{Parcel: 1, Latch: true, Seq: 1}); result != "Held by T02" && result != "Held by T03" {
			t.Fatal(result)
		}
		if w.parcel.Holder() != first || w.parcel.Epoch() != 1 {
			t.Fatal("second claimant changed link")
		}
		want(other, false, 1, 2, "Not your line")
		want(winner, false, 1, 2, "Released")
		want(winner, true, 2, 3, "Latched")
		want(winner, false, 1, 4, "Link changed")
		want(winner, false, 3, 2, "Old request")
		if w.parcel.Holder() != first || w.parcel.Epoch() != 3 {
			t.Fatal("old release cleared new link")
		}
		w.remove(other.tug.EntityID())
		if w.parcel.Holder() != first {
			t.Fatal("unrelated disconnect cleared link")
		}
		w.remove(first)
		if w.parcel.Holder() != 0 || w.parcel.Epoch() != 4 || len(w.pilots) != 0 {
			t.Fatal("ghost link")
		}
	}
}

func TestValidationAndTickRate(t *testing.T) {
	w := scene()
	p := w.pilots[2]
	for i, v := range []float32{2, -2, float32(math.NaN()), float32(math.Inf(1))} {
		w.steer(1, p.tug, &gen.SteerCommand{X: v, Seq: uint64(i + 1)})
		if p.input != (vec{}) {
			t.Fatal("non-finite or out-of-range motion")
		}
	}
	w.steer(1, p.tug, &gen.SteerCommand{X: 1, Y: 1, Seq: 5})
	w.steer(1, p.tug, &gen.SteerCommand{X: -1, Seq: 6})
	if p.input.x <= 0 || p.input.length() > 1 {
		t.Fatal("speed or rate limit")
	}
	w.advance()
	w.steer(1, p.tug, &gen.SteerCommand{X: -1, Seq: 4})
	if p.input.x <= 0 {
		t.Fatal("out of order intent")
	}
	for range 30 {
		w.advance()
	}
	if p.input != (vec{}) || p.vel != (vec{}) || p.tug.Thrust() {
		t.Fatal("stale thrust")
	}
	p.pos = vec{590, 180}
	if got := w.decide(p, &gen.TowCommand{Latch: true, Parcel: 1, Seq: 1}); got != "Move closer" {
		t.Fatal(got)
	}
	if got := w.decide(p, &gen.TowCommand{Latch: true, Parcel: 99, Seq: 2}); got != "Unknown parcel" {
		t.Fatal(got)
	}
	p.requests = 2
	if got := w.decide(p, &gen.TowCommand{Latch: true, Parcel: 1, Seq: 3}); got != "Too fast" {
		t.Fatal(got)
	}
}

func TestGeneratedRouterRejectsForeignTug(t *testing.T) {
	srv, rt := gen.NewServer(golem.ServerConfig{})
	tug := gen.NewSyncedTug(0, 0, true, 0, false)
	if err := srv.CreateEntity(tug, 33); err != nil {
		t.Fatal(err)
	}
	calls := 0
	rt.Commands.OnTow(func(sender int64, got *gen.SyncedTug, c *gen.TowCommand) {
		if sender != 33 || got != tug || c.Parcel != 7 || c.Latch {
			t.Fatal("misrouted")
		}
		calls++
	})
	release := protocol.BuildTowCommand(tug.EntityID(), 7, false, 1, 2).Marshal()
	for _, sender := range []int64{44, 33} {
		if err := rt.Commands.Dispatch(sender, release); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("got %d authorized calls", calls)
	}
}

func TestMotionAndTension(t *testing.T) {
	a, b := scene(), scene()
	for _, w := range []*world{a, b} {
		w.link(2)
		w.cargo.pos = w.pilots[2].pos // zero separation
	}
	for i := range 1600 {
		for _, w := range []*world{a, b} {
			p := w.pilots[2]
			input := direction(float64(i/28) * math.Pi / 2)
			w.steer(1, p.tug, &gen.SteerCommand{X: float32(input.x), Y: float32(input.y), Seq: uint64(i + 1)})
			w.advance()
			if !(spring(w.cargo, p, float64(w.parcel.RestLength())).length() <= 910.001 && p.vel.length() <= 128.001 && w.cargo.vel.length() <= 178.001) {
				t.Fatal("unbounded force or speed")
			}
			if w.parcel.Holder() != 0 && p.pos.sub(w.cargo.pos).length() > yard.Break {
				t.Fatal("overextended")
			}
			if i == 12 && w.cargo.pos.sub(vec{250, 193}).length() < 2 {
				t.Fatal("parcel did not move")
			}
		}
		if a.cargo != b.cargo || a.pilots[2].body != b.pilots[2].body {
			t.Fatalf("non-deterministic tick %d", i)
		}
	}
}

func TestBreakAndDrift(t *testing.T) {
	w := scene()
	w.link(2)
	w.cargo = body{pos: vec{550, 270}, vel: vec{150, 80}}
	w.advance()
	if w.parcel.Holder() != 0 || w.parcel.Epoch() != 2 || w.cargo.pos.x <= 550 {
		t.Fatal("overextension should release with momentum")
	}
	for range 200 {
		w.advance()
		if p := w.cargo.pos; p.x > 605 || p.x < 99 || p.y > 303 || p.y < 61 {
			t.Fatal("parcel left scene")
		}
	}
	if w.cargo.vel != (vec{}) {
		t.Fatal("free parcel did not settle")
	}
}

package game

import (
	"testing"

	"golem-sample-ebiten/internal/pilot"
	"golem-sample-ebiten/internal/yard"
)

func TestReplacementAndFlash(t *testing.T) {
	g := new(Game)
	s := pilot.Snapshot{Generation: 1, Flash: 1, Mine: 2, Tugs: map[int64]pilot.Pose{2: {ID: 2, Instance: 1, X: 20}}}
	g.absorb(s)
	if g.flash != 16 {
		t.Fatal("missing clamp")
	}
	g.flash = 0
	s.Tugs[2] = pilot.Pose{ID: 2, Instance: 1, X: 40}
	g.absorb(s)
	if g.flash != 0 || g.poses[2].X <= 20 || g.poses[2].X >= 40 {
		t.Fatal("duplicate flash or no smoothing")
	}
	s.Tugs[2] = pilot.Pose{ID: 2, Instance: 2, X: 190}
	g.absorb(s)
	if g.poses[2].X != 190 {
		t.Fatal("interpolated across replacement")
	}
	g.absorb(pilot.Snapshot{Generation: 2})
	if len(g.poses) != 0 || g.flash != 0 {
		t.Fatal("retained views")
	}
}

func TestDroneAndWinchSnapshots(t *testing.T) {
	g := new(Game)
	s := pilot.Snapshot{Generation: 1, Mine: 3,
		Drone: pilot.Drone{Pose: pilot.Pose{ID: 2, X: 140}, Target: 3},
		Cargo: pilot.Parcel{Pose: pilot.Pose{ID: 1, X: 100}, Holder: 3, Epoch: 1, RestLength: yard.Slack},
		Tugs:  map[int64]pilot.Pose{3: {ID: 3, X: 190}},
	}
	g.absorb(s)
	d := draw{Game: g}
	if d.droneMode() != "Approach" {
		t.Fatal("missing inspection target")
	}
	g.reeling, g.blockReel = -1, false
	s.Drone.X, s.Drone.ScanTick = 120, 1
	s.Cargo.RestLength = yard.MinLine
	g.absorb(s)
	if d.droneMode() != "Scan" || g.poses[2].X <= 120 || g.poses[2].X >= 140 {
		t.Fatal("expected a smoothed drone and live scan state")
	}
	if g.reeling != -1 || g.blockReel {
		t.Fatal("length updates interrupted the winch")
	}
	tug, parcel := g.poses[3], g.poses[1]
	if between(tug, parcel, yard.MinLine).sag >= between(tug, parcel, yard.MaxLine).sag {
		t.Fatal("line should straighten under tension")
	}
	s.Drone = pilot.Drone{}
	s.Cargo.Epoch += 2 // release and relatch between frames
	g.absorb(s)
	if _, exists := g.poses[2]; exists || g.reeling != 0 || !g.blockReel {
		t.Fatal("stale drone or held input survived a handoff")
	}
}

// Package pilot connects the generated protocol to the game thread.
package pilot

import (
	"maps"
	"sync"

	"golem-sample-ebiten/internal/gen/bridge"
	"golem-sample-ebiten/internal/gen/protocol"
)

// No generated entities or Ebitengine images cross this boundary.
type Pose struct {
	ID            int64
	X, Y, Heading float64
	Thrust        bool
	Instance      uint64
}
type Parcel struct {
	Pose
	Holder     int64
	Epoch      uint64
	RestLength int32
}
type Drone struct {
	Pose
	Target   int64
	ScanTick int32
}
type Snapshot struct {
	Generation                 uint64
	Status, Transport, Problem string
	Mine                       int64
	Tugs                       map[int64]Pose
	Cargo                      Parcel
	Drone                      Drone
	Flash                      uint64
	Reply                      protocol.DecisionEvent
}

type feed struct {
	mu      sync.Mutex
	session *protocol.Client
	state   Snapshot
}

func (f *feed) read() Snapshot {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.state
	s.Tugs = maps.Clone(s.Tugs)
	return s
}

func (f *feed) reset(status string) uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.session = nil
	f.state = Snapshot{Generation: f.state.Generation + 1, Status: status, Tugs: make(map[int64]Pose)}
	return f.state.Generation
}

func (f *feed) change(gen uint64, fn func(*Snapshot)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if gen == f.state.Generation {
		fn(&f.state)
	}
}

type tugView struct {
	*bridge.TugView
	instance uint64
}
type droneView struct {
	*bridge.DroneView
	instance uint64
}
type parcelView struct {
	*bridge.ParcelView
	instance uint64
	feed     *feed
	gen      uint64
}

func (v *parcelView) OnClamp(e *protocol.ClampEvent) {
	v.feed.change(v.gen, func(s *Snapshot) {
		if s.Cargo.Instance == v.instance && e.Epoch > s.Flash {
			s.Flash = e.Epoch
		}
	})
}

// Install factories before dialing. Capture the generation in every callback,
// including removals and direct replies. All generated state stays network-side.
func (f *feed) register(c *protocol.Client, gen uint64) {
	var instance uint64 // accessed only inside this session's inbox
	c.Entities.RegisterDrone(func(id int64) protocol.DroneClientEntity {
		instance++
		return &droneView{bridge.NewDroneView(id), instance}
	})
	c.Entities.RegisterTug(func(id int64) protocol.TugClientEntity {
		instance++
		return &tugView{bridge.NewTugView(id), instance}
	})
	c.Entities.RegisterParcel(func(id int64) protocol.ParcelClientEntity {
		instance++
		return &parcelView{bridge.NewParcelView(id), instance, f, gen}
	})
	publish := func(entity protocol.SyncedEntity) {
		f.change(gen, func(s *Snapshot) {
			id := entity.EntityID()
			switch v := entity.(type) {
			case *tugView:
				s.Tugs[id] = Pose{ID: id, X: float64(v.PosX()), Y: float64(v.PosY()), Heading: float64(v.Heading()), Thrust: v.Thrust(), Instance: v.instance}
				if v.Mine() {
					s.Mine = id
				}
			case *parcelView:
				s.Cargo = Parcel{
					Pose:   Pose{ID: id, X: float64(v.PosX()), Y: float64(v.PosY()), Instance: v.instance},
					Holder: v.Holder(), Epoch: v.Epoch(), RestLength: v.RestLength(),
				}
			case *droneView:
				s.Drone = Drone{
					Pose:   Pose{ID: id, X: float64(v.PosX()), Y: float64(v.PosY()), Heading: float64(v.Heading()), Instance: v.instance},
					Target: v.Target(), ScanTick: v.ScanTick(),
				}
			}
		})
	}
	c.Entities.OnSpawn(publish)
	c.Entities.OnUpdate(publish)
	c.Entities.OnRemove(func(id int64) {
		f.change(gen, func(s *Snapshot) {
			delete(s.Tugs, id)
			if id == s.Mine {
				s.Mine = 0
			}
			if id == s.Cargo.ID {
				s.Cargo = Parcel{}
				s.Flash = 0
			}
			if id == s.Drone.ID {
				s.Drone = Drone{}
			}
		})
	})
	c.Events.OnDecision(func(e *protocol.DecisionEvent) {
		if e != nil {
			f.change(gen, func(s *Snapshot) {
				if e.Seq > s.Reply.Seq {
					s.Reply = *e
				}
			})
		}
	})
}

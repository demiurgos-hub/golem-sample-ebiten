package pilot

import (
	"sync"
	"testing"

	"golem-sample-ebiten/internal/gen/protocol"
)

func TestSnapshotHandoff(t *testing.T) {
	f := new(feed)
	c := protocol.CreateClient()
	gen := f.reset("Online")
	f.register(c, gen)
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 1000 {
			c.Entities.ApplyEntityUpdate(&protocol.EntityUpdate{Payload: &protocol.EntityUpdate_TugState{TugState: &protocol.TugState{EntityId: 3, Mine: true, PosX: float32(i), PosY: float32(-i)}}})
		}
	})
	for range 1000 {
		s := f.read()
		if p := s.Tugs[3]; p.X != -p.Y || s.Mine != p.ID {
			t.Fatal("torn pose")
		}
		clear(s.Tugs)
	}
	wg.Wait()
	if s := f.read(); s.Tugs[3].X != 999 {
		t.Fatal("lost pose")
	}
	f.reset("Reconnecting")
	c.Entities.ApplyEntityUpdate(&protocol.EntityUpdate{Payload: &protocol.EntityUpdate_TugState{TugState: &protocol.TugState{EntityId: 4, Mine: true}}})
	c.Events.ApplyServerEvent(&protocol.ServerEvent{Payload: &protocol.ServerEvent_DecisionEvent{DecisionEvent: &protocol.DecisionEvent{Seq: 100}}})
	c.Entities.Clear()
	if s := f.read(); s.Mine != 0 || len(s.Tugs) > 0 || s.Reply.Seq != 0 {
		t.Fatal("obsolete session published a callback")
	}
}

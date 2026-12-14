package pilot

import (
	"context"
	"sync"

	client "github.com/demiurgos-hub/golem-engine/golem-go-client"

	"golem-sample-ebiten/internal/gen/protocol"
)

// In v0.4.0 GameClient can call Clear from a transport goroutine while
// dispatching the final update. Protect both generated managers together.
// This yard uses stream replication, so there is no compact resync callback.
type inbox struct {
	mu       sync.Mutex
	entities *protocol.EntityManager
	events   *protocol.EventManager
	retired  bool
}

func (m *inbox) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.retired = true
	m.entities.Clear()
}
func (m *inbox) Get(id int64) any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.entities.Get(id)
}
func (m *inbox) ApplyUpdate(v any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.retired {
		m.entities.ApplyUpdate(v)
	}
}
func (m *inbox) ApplyCompactUpdate(data []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.retired {
		m.entities.ApplyCompactUpdate(data)
	}
}
func (m *inbox) ApplyRaw(data []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.retired {
		m.events.ApplyRaw(data)
	}
}

// Assemble the generated Client as in protocol.CreateClient, inserting the
// inbox at the public GameClientOptions boundary. All codecs are generated.
func newSession() *protocol.Client {
	entities := protocol.NewEntityManager()
	events := protocol.NewEventManager(entities)
	m := &inbox{entities: entities, events: events}
	gc := client.NewGameClient(client.GameClientOptions{
		EntityManager: m, EventManager: m,
		DecodeEntity: func(data []byte) (any, error) {
			msg := new(protocol.EntityUpdate)
			return msg, msg.Unmarshal(data)
		},
		EncodeCommand: func(v any) ([]byte, error) { return v.(*protocol.ClientMessage).Marshal(), nil },
		EncodePacket:  func(frames [][]byte) ([]byte, error) { return (&protocol.ClientPacket{Frames: frames}).Marshal(), nil },
	})
	return &protocol.Client{GameClient: gc, Entities: entities, Events: events}
}

// The lifecycle goroutine alone replaces this session. A delayed callback
// holds only the old managers and its old feed generation.
type dialer struct {
	*protocol.Client
	feed   *feed
	notify func(client.DisconnectInfo)
}

func (d *dialer) OnDisconnect(fn func(client.DisconnectInfo)) { d.notify = fn }
func (d *dialer) Disconnect() {
	if d.Client != nil {
		d.Client.Disconnect()
	}
}
func (d *dialer) ConnectPlan(ctx context.Context, plan client.ConnectionPlan) error {
	gen := d.feed.read().Generation
	d.Client = newSession()
	d.feed.register(d.Client, gen)
	d.Client.OnDisconnect(func(info client.DisconnectInfo) {
		if d.feed.read().Generation == gen {
			d.notify(info)
		}
	})
	return d.Client.ConnectPlan(ctx, plan)
}

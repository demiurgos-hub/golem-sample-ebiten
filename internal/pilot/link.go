package pilot

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	golemebiten "github.com/demiurgos-hub/golem-engine/golem-ebiten"
	client "github.com/demiurgos-hub/golem-engine/golem-go-client"

	"golem-sample-ebiten/internal/gen/protocol"
)

// Link runs the lifecycle helper off the render thread. A retry or a slow
// HTTP bootstrap must not block Update (particularly in a browser).
type Link struct {
	feed   feed
	game   *golemebiten.Game
	cancel context.CancelFunc
	done   chan struct{}
	retry  chan struct{}
}

func Start(origin string) *Link {
	l := &Link{done: make(chan struct{}), retry: make(chan struct{}, 1)}
	l.feed.reset("Connecting")
	dial := &dialer{feed: &l.feed}
	var provider golemebiten.ConnectionPlanProvider = func(ctx context.Context) (client.ConnectionPlan, error) {
		status := "Connecting"
		if l.Read().Generation > 1 {
			status = "Reconnecting"
		}
		l.feed.reset(status)
		cfg, err := client.FetchRealtimeConfig(ctx, strings.TrimRight(origin, "/")+"/api/realtime-config", &http.Client{Timeout: 4 * time.Second})
		if err != nil {
			log.Print(err)
			return client.ConnectionPlan{}, err
		}
		return client.ConnectionPlanFromRealtimeConfig(cfg)
	}
	l.game = golemebiten.NewGame(golemebiten.GameConfig{
		Client: dial, ConnectionPlanProvider: provider, MaxReconnectAttempts: 4, ReconnectBaseDelay: 500 * time.Millisecond,
		OnConnect: func() {
			l.feed.mu.Lock()
			defer l.feed.mu.Unlock()
			if l.game.Connected() {
				l.feed.session = dial.Client
				l.feed.state.Status = "Online"
				l.feed.state.Transport = string(l.game.ConnectedTransport())
				l.feed.state.Problem = ""
			}
		},
		OnDisconnect: func(info client.DisconnectInfo) {
			if info.WasClean {
				l.feed.reset("Disconnected")
			} else {
				l.feed.reset("Reconnecting")
			}
		},
		OnReconnectFailed: func() { l.feed.reset("Disconnected") },
	})
	ctx, cancel := context.WithCancel(context.Background())
	l.cancel = cancel
	go l.run(ctx)
	return l
}

func (l *Link) run(ctx context.Context) {
	defer close(l.done)
	defer l.game.Disconnect()
	clock := time.NewTicker(50 * time.Millisecond)
	defer clock.Stop()
	attempt := func(fn func(context.Context) error) {
		dial, cancel := context.WithTimeout(ctx, 7*time.Second)
		defer cancel()
		if err := fn(dial); err != nil {
			l.feed.mu.Lock()
			if l.feed.state.Status != "Disconnected" {
				l.feed.state.Status = "Reconnecting"
			}
			l.feed.state.Problem = "Cannot reach yard"
			l.feed.mu.Unlock()
		}
	}
	attempt(l.game.Connect)
	for {
		select {
		case <-ctx.Done():
			return
		case <-l.retry:
			if !l.game.Connected() {
				attempt(l.game.Connect)
			}
		case <-clock.C:
			attempt(l.game.Update)
		}
	}
}

func (l *Link) Read() Snapshot { return l.feed.read() }
func (l *Link) Close()         { l.cancel(); <-l.done }
func (l *Link) Retry() {
	select {
	case l.retry <- struct{}{}:
	default:
	}
}

// Take the sender for this snapshot only. A replacement session may reuse
// the same numeric tug ID after a server restart.
func (l *Link) sender(s Snapshot) (*client.GameClient, error) {
	l.feed.mu.Lock()
	defer l.feed.mu.Unlock()
	if l.feed.session == nil || l.feed.state.Generation != s.Generation || s.Mine == 0 || s.Mine != l.feed.state.Mine {
		return nil, context.Canceled
	}
	return l.feed.session.GameClient, nil
}

func (l *Link) Steer(s Snapshot, x, y float32, seq uint64) error {
	c, err := l.sender(s)
	if err != nil {
		return err
	}
	return protocol.SendSteerOrdered(c, s.Mine, x, y, seq)
}

func (l *Link) Tow(s Snapshot, latch bool, seq uint64) error {
	c, err := l.sender(s)
	if err != nil {
		return err
	}
	return protocol.SendTowOrdered(c, s.Mine, s.Cargo.ID, latch, s.Cargo.Epoch, seq)
}

func (l *Link) Winch(s Snapshot, direction int32, seq uint64) error {
	c, err := l.sender(s)
	if err != nil {
		return err
	}
	return protocol.SendWinchOrdered(c, s.Mine, s.Cargo.ID, s.Cargo.Epoch, direction, seq)
}

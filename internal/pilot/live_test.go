//go:build integration

package pilot

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	client "github.com/demiurgos-hub/golem-engine/golem-go-client"

	"golem-sample-ebiten/internal/gen/protocol"
	"golem-sample-ebiten/internal/launch"
	"golem-sample-ebiten/internal/yard"
)

// The HTTP sidecar and WebTransport share a port number. A free TCP
// port may be reserved for UDP on Windows, so check both before startup.
func loopbackAddr(t *testing.T) string {
	t.Helper()
	var err error
	for range 32 {
		udp, listenErr := net.ListenPacket("udp4", "127.0.0.1:0")
		if listenErr != nil {
			t.Fatal(listenErr)
		}
		addr := udp.LocalAddr().String()
		var tcp net.Listener
		tcp, err = net.Listen("tcp4", addr)
		udp.Close()
		if err == nil {
			tcp.Close()
			return addr
		}
	}
	t.Fatalf("no shared TCP/UDP loopback port: %v", err)
	return ""
}

// Run against a real Host on an isolated loopback port. The second Go
// client chooses the published WebSocket fallback explicitly, like Wasm.
func TestHandoff(t *testing.T) {
	for _, key := range []string{"GOLEM_ADDR", "GOLEM_HTTP_ADDR", "GOLEM_SNAPSHOT_DIR", "GOLEM_ADMIN_ADDR", "GOLEM_PUBLIC_URL", "GOLEM_WS_FALLBACK_URL", "GOLEM_INSPECTOR_HUB_URL"} {
		t.Setenv(key, "")
	}
	addr := loopbackAddr(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	stopped := make(chan error, 1)
	go func() { stopped <- launch.Serve(ctx, addr) }()
	defer func() {
		cancel()
		if err := <-stopped; err != nil {
			t.Error(err)
		}
	}()
	origin := "http://" + addr
	a := Start(origin)
	defer a.Close()
	wait := func(f *feed, check func(Snapshot) bool) Snapshot {
		t.Helper()
		until := time.Now().Add(6 * time.Second)
		for time.Now().Before(until) {
			if s := f.read(); check(s) {
				return s
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("last state: %+v", f.read())
		return Snapshot{}
	}
	ready := func(s Snapshot) bool {
		return s.Mine != 0 && s.Cargo.ID != 0 && s.Drone.ID != 0 && s.Status == "Online"
	}
	s := wait(&a.feed, ready)
	if s.Transport != "webtransport" {
		t.Fatal(s.Transport)
	}
	if err := a.Tow(s, true, 1); err != nil {
		t.Fatal(err)
	}
	held := wait(&a.feed, func(s Snapshot) bool { return s.Reply.Result == "Latched" && s.Cargo.Holder == s.Mine && s.Flash == 1 })
	// One input expires after six steps. Join after the line has settled
	// at the new setting and the drone has begun inspecting the first tug.
	if err := a.Winch(held, -1, 1); err != nil {
		t.Fatal(err)
	}
	held = wait(&a.feed, func(s Snapshot) bool {
		return s.Cargo.RestLength == yard.Slack-12 && s.Drone.Target == s.Mine && s.Drone.ScanTick > 0
	})
	cfg, err := client.FetchRealtimeConfig(ctx, origin+"/api/realtime-config", nil)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := client.ConnectionPlanFromRealtimeConfig(cfg)
	if err != nil || plan.Fallback == nil {
		t.Fatalf("missing fallback: %v", err)
	}
	b := newSession()
	defer b.Disconnect()
	fb := new(feed)
	fb.register(b, fb.reset("Online"))
	if err := b.Connect(ctx, *plan.Fallback); err != nil {
		t.Fatal(err)
	}
	late := wait(fb, func(s Snapshot) bool { return ready(s) && len(s.Tugs) == 2 && s.Cargo.Holder == held.Mine })
	if b.ConnectedTransport() != client.TransportWebSocket || late.Mine == held.Mine || late.Flash != 0 || late.Reply.Seq != 0 {
		t.Fatalf("bad late join: %+v", late)
	}
	if late.Cargo.RestLength != held.Cargo.RestLength || late.Drone.ID != held.Drone.ID {
		t.Fatalf("equipment missing from late join: %+v", late)
	}
	request := func(s Snapshot, seq uint64) {
		t.Helper()
		if err := protocol.SendTowOrdered(b.GameClient, s.Mine, s.Cargo.ID, true, s.Cargo.Epoch, seq); err != nil {
			t.Fatal(err)
		}
	}
	winch := func(s Snapshot, seq uint64) {
		t.Helper()
		if err := protocol.SendWinchOrdered(b.GameClient, s.Mine, s.Cargo.ID, s.Cargo.Epoch, 1, seq); err != nil {
			t.Fatal(err)
		}
	}
	winch(late, 1)
	request(late, 1)
	denied := wait(fb, func(s Snapshot) bool { return strings.HasPrefix(s.Reply.Result, "Held by ") })
	if denied.Cargo.RestLength != held.Cargo.RestLength {
		t.Fatal("non-holder changed the winch")
	}
	if a.Read().Reply != held.Reply {
		t.Fatal("decision was not private")
	}
	a.Close()
	free := wait(fb, func(s Snapshot) bool { return len(s.Tugs) == 1 && s.Cargo.Holder == 0 && s.Cargo.Epoch == 2 })
	if free.Cargo.RestLength != yard.Slack {
		t.Fatal("winch did not reset on disconnect")
	}
	wait(fb, func(s Snapshot) bool { return s.Drone.Target != held.Mine })
	request(free, 2)
	next := wait(fb, func(s Snapshot) bool { return s.Cargo.Holder == s.Mine && s.Flash == 3 && s.Reply.Result == "Latched" })
	winch(next, 2)
	wait(fb, func(s Snapshot) bool { return s.Cargo.RestLength > yard.Slack })
	again := Start(origin)
	defer again.Close()
	reunited := wait(&again.feed, func(s Snapshot) bool {
		return ready(s) && len(s.Tugs) == 2 && s.Cargo.Holder == next.Mine && s.Cargo.RestLength > yard.Slack
	})
	if reunited.Mine == held.Mine || reunited.Flash != 0 || reunited.Reply.Seq != 0 {
		t.Fatal("reused session")
	}
	b.Disconnect()
	wait(&again.feed, func(s Snapshot) bool { return len(s.Tugs) == 1 && s.Cargo.Holder == 0 && s.Cargo.Epoch == 4 })
}

// Package game is the same Ebitengine game on desktop and in the browser.
package game

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"golem-sample-ebiten/internal/pilot"
	"golem-sample-ebiten/internal/yard"
)

type Game struct {
	link             *pilot.Link
	assets           *assets
	snapshot         pilot.Snapshot
	poses            map[int64]pilot.Pose
	frame            int
	hidden, inside   bool
	steerSeq, towSeq uint64
	lastX, lastY     float32
	lastMove         time.Time
	winchSeq         uint64
	lastReel         time.Time
	reeling          int32
	blockReel        bool
	blockKeys        bool
	trace            trace
	flash, notice    int
	message          string
	capture          string
	captureNext      bool
	captured         bool
}
type trace struct {
	verb, outcome       string
	seq, epoch, decided uint64
	sent                time.Time
	pending             bool
}

func New(origin, capture string) *Game {
	return &Game{link: pilot.Start(origin), capture: capture}
}
func (g *Game) Close()                     { g.link.Close() }
func (g *Game) Layout(int, int) (int, int) { return yard.Width, yard.Height }
func (g *Game) DrawFinalScreen(screen ebiten.FinalScreen, off *ebiten.Image, m ebiten.GeoM) {
	screen.DrawImage(off, &ebiten.DrawImageOptions{GeoM: m, Filter: ebiten.FilterNearest})
}

func (g *Game) absorb(s pilot.Snapshot) {
	old := g.snapshot
	if old.Generation != s.Generation || old.Mine != s.Mine {
		g.poses = make(map[int64]pilot.Pose)
		g.trace = trace{}
		g.flash, g.notice = 0, 0
		g.lastX, g.lastY = 0, 0
		g.blockKeys = true
	}
	if old.Generation != s.Generation || old.Mine != s.Mine || old.Cargo.Epoch != s.Cargo.Epoch {
		g.reeling = 0
		g.blockReel = true
	}
	g.snapshot = s
	for id := range g.poses {
		if _, ok := s.Tugs[id]; !ok && id != s.Cargo.ID && id != s.Drone.ID {
			delete(g.poses, id)
		}
	}
	for _, p := range s.Tugs {
		g.smooth(p)
	}
	if s.Cargo.ID != 0 {
		g.smooth(s.Cargo.Pose)
	}
	if s.Drone.ID != 0 {
		g.smooth(s.Drone.Pose)
	}
	if s.Flash != 0 && (old.Generation != s.Generation || old.Flash != s.Flash) {
		g.flash = 16
	}
	if g.trace.pending {
		if r := s.Reply; r.Seq == g.trace.seq {
			g.trace.pending = false
			g.trace.outcome, g.trace.decided = r.Result, r.Epoch
			if r.Result != "Latched" && r.Result != "Released" {
				g.alert(r.Result)
			}
		} else if time.Since(g.trace.sent) > 3*time.Second {
			g.trace.pending = false
			g.trace.outcome = "No reply"
			g.alert("No reply")
		}
	}
}

func (g *Game) smooth(p pilot.Pose) {
	if last, ok := g.poses[p.ID]; ok && p.Instance == last.Instance {
		const a = .43
		p.X = last.X + (p.X-last.X)*a
		p.Y = last.Y + (p.Y-last.Y)*a
		p.Heading = last.Heading + math.Remainder(p.Heading-last.Heading, 2*math.Pi)*a
	}
	g.poses[p.ID] = p
}

func (g *Game) alert(msg string) { g.message = msg; g.notice = 100 }
func held(a, b ebiten.Key) float32 {
	if ebiten.IsKeyPressed(a) || ebiten.IsKeyPressed(b) {
		return 1
	}
	return 0
}
func (g *Game) Update() error {
	if g.assets == nil {
		g.assets = load()
	}
	g.frame++
	if g.flash > 0 {
		g.flash--
	}
	if g.notice > 0 {
		g.notice--
	}
	s := g.link.Read()
	g.absorb(s)
	// For a reproducible action shot, capture the first live stretched cable.
	if g.capture != "" && !g.captured {
		if t, ok := g.poses[s.Cargo.Holder]; ok && t.Thrust {
			p := g.poses[s.Cargo.ID]
			g.captureNext = math.Hypot(p.X-t.X, p.Y-t.Y) > float64(s.Cargo.RestLength)+21
		}
	}
	focus := ebiten.IsFocused()
	pressed := func(k ebiten.Key) bool { return focus && inpututil.IsKeyJustPressed(k) }
	if pressed(ebiten.KeyH) {
		g.hidden = !g.hidden
	}
	if pressed(ebiten.KeyI) {
		g.inside = !g.inside
		g.hidden = false
	}
	if pressed(ebiten.KeyF9) && runtime.GOOS != "js" && g.capture != "" {
		g.captureNext = true
	}
	if s.Status != "Online" || s.Mine == 0 {
		if pressed(ebiten.KeyR) {
			g.link.Retry()
		}
		return nil
	}
	g.winch(s, focus)
	x := held(ebiten.KeyD, ebiten.KeyRight) - held(ebiten.KeyA, ebiten.KeyLeft)
	y := held(ebiten.KeyS, ebiten.KeyDown) - held(ebiten.KeyW, ebiten.KeyUp)
	if !focus {
		g.blockKeys = true
	}
	if g.blockKeys {
		if focus && x == 0 && y == 0 {
			g.blockKeys = false
		}
		x, y = 0, 0
	}
	if x != g.lastX || y != g.lastY || (x != 0 || y != 0) && time.Since(g.lastMove) >= 90*time.Millisecond {
		g.steerSeq++
		if err := g.link.Steer(s, x, y, g.steerSeq); err != nil {
			log.Print(err)
			g.alert("Steer failed")
		}
		g.lastMove = time.Now()
		g.lastX, g.lastY = x, y
	}
	if pressed(ebiten.KeyE) && !g.trace.pending && s.Cargo.ID != 0 {
		latch := s.Cargo.Holder != s.Mine
		verb := "Latch"
		if !latch {
			verb = "Release"
		}
		g.towSeq++
		g.trace = trace{verb: verb, epoch: s.Cargo.Epoch, seq: g.towSeq, sent: time.Now(), pending: true}
		if err := g.link.Tow(s, latch, g.towSeq); err != nil {
			log.Print(err)
			g.trace.pending = false
			g.trace.outcome = "Send failed"
			g.alert("Send failed")
		}
	}
	return nil
}

// R is only a retry key before connection. A new link starts neutral, even
// if a key was held across focus loss, a handoff or a reconnect.
func (g *Game) winch(s pilot.Snapshot, focus bool) {
	if s.Cargo.Holder != s.Mine {
		return
	}
	in, out := ebiten.IsKeyPressed(ebiten.KeyQ), ebiten.IsKeyPressed(ebiten.KeyR)
	if !focus {
		g.blockReel = true
	}
	if focus && !in && !out {
		g.blockReel = false
	}
	var direction int32
	if !g.blockReel && in != out {
		direction = 1
		if in {
			direction = -1
		}
	}
	if direction == g.reeling && (direction == 0 || time.Since(g.lastReel) < 90*time.Millisecond) {
		return
	}
	g.winchSeq++
	if err := g.link.Winch(s, direction, g.winchSeq); err != nil {
		log.Print(err)
		g.alert("Winch failed")
	}
	g.lastReel = time.Now()
	g.reeling = direction
}

func tag(id int64) string { return fmt.Sprintf("T%02d", id) }
func platform() string {
	if runtime.GOOS == "js" {
		return "Go / Wasm"
	}
	return "Go / " + runtime.GOOS
}
func transport(s string) string {
	switch s {
	case "websocket":
		return "WebSocket"
	case "webtransport":
		return "WebTransport"
	case "":
		return "-"
	}
	return s
}

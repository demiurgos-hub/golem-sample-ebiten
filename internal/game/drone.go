package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"golem-sample-ebiten/internal/pilot"
	"golem-sample-ebiten/internal/yard"
)

const scanner rgb = 0x79d5ff

func (d draw) droneMode() string {
	bot := d.snapshot.Drone
	if bot.Target == 0 {
		return "Patrol"
	}
	if bot.ScanTick == 0 {
		return "Approach"
	}
	return "Scan"
}

func (d draw) droneLabel(l *labels) {
	bot := d.snapshot.Drone
	p := d.poses[bot.ID]
	x, y := round(p.X), round(p.Y)
	label := fmt.Sprintf("M%02d / %s", bot.ID, d.droneMode())
	w := 6*len(label) + 9
	at := l.place(rect(x-w/2, y-31, w, 12), rect(x-w/2, y+20, w, 12), rect(x+20, y-6, w, 12), rect(x-w-20, y-6, w, 12))
	d.box(at.X, at.Y, w, 12, night)
	d.text(at.X+5, at.Y+2, label, scanner)
}

func (d draw) maintenance(bot pilot.Pose) {
	state := d.snapshot.Drone
	angle := bot.Heading
	if target, ok := d.poses[state.Target]; ok && state.ScanTick > 0 {
		dx, dy := target.X-bot.X, target.Y-bot.Y
		angle = math.Atan2(dy, dx)
		d.scan(bot, angle, math.Hypot(dx, dy), state.ScanTick)
	}
	d.sprite(d.drone, round(bot.X), round(bot.Y), angle)
}

// A fan of translucent columns, swept twice by the server's scan clock.
// Draw under the tugs so an inspection never hides the pilot or the cable.
func (d draw) scan(bot pilot.Pose, angle, distance float64, tick int32) {
	end := round(distance) - 10
	phase := float64(tick) / yard.ScanTicks
	sweep := round(float64(end-14)*(.5-.5*math.Cos(4*math.Pi*phase))) + 14
	for i := 12; i < end; i++ {
		half := 2 + 13*(i-12)/(end-12)
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(1, float64(half*2))
		op.GeoM.Translate(float64(i), -float64(half))
		op.GeoM.Rotate(angle)
		op.GeoM.Translate(bot.X, bot.Y)
		alpha := float32(.14)
		if i%5 == 0 {
			alpha = .27
		}
		if i == sweep || i == sweep-1 {
			alpha = .94
		}
		op.ColorScale.ScaleWithColor(scanner.color())
		op.ColorScale.ScaleAlpha(alpha)
		d.screen.DrawImage(d.white, &op)
	}
}

package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"golem-sample-ebiten/internal/game"
	"golem-sample-ebiten/internal/yard"
)

func main() {
	origin, capture := options()
	ebiten.SetWindowSize(yard.Width*2, yard.Height*2)
	ebiten.SetWindowTitle("Orbit Yard - Golem Dispatch / 04")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetRunnableOnUnfocused(true)
	g := game.New(origin, capture)
	err := ebiten.RunGame(g)
	g.Close()
	if err != nil {
		log.Fatal(err)
	}
}

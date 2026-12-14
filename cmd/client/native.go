//go:build !js

package main

import (
	"flag"

	"golem-sample-ebiten/internal/yard"
)

func options() (string, string) {
	origin := flag.String("server", "http://"+yard.Address, "HTTP origin serving /api/realtime-config")
	capture := flag.String("capture", "", "save the first taut tow to this PNG path (F9 to recapture)")
	flag.Parse()
	return *origin, *capture
}

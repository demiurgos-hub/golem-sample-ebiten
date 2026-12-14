package main

import (
	"flag"

	"golem-sample-ebiten/internal/launch"
	"golem-sample-ebiten/internal/yard"
)

func main() {
	addr := flag.String("addr", yard.Address, "game and HTTP listen address")
	flag.Parse()
	launch.Run(*addr)
}

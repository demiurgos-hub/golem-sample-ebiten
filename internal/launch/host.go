// Package launch shares the exact same server between demo and server.
package launch

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/demiurgos-hub/golem-engine/golem"
	"github.com/demiurgos-hub/golem-engine/golem/host"

	gen "golem-sample-ebiten/internal/gen/server"
	"golem-sample-ebiten/internal/sim"
	"golem-sample-ebiten/internal/yard"
)

func Run(addr string) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := Serve(ctx, addr); err != nil {
		log.Fatal(err)
	}
}

func Serve(ctx context.Context, addr string) error {
	cfg, opts := host.LocalDevelopment(golem.ServerConfig{
		Addr: addr, TickRate: yard.Hz, Transport: golem.TransportWebTransport,
		StateUpdateLane: golem.StateUpdateLaneStream,
	}, gen.HostOptions{Name: "Orbit Yard", HTTPAddr: addr, AssetsDir: "web/dist"})
	_, rt := gen.NewServer(cfg)
	opts.AfterRestore = sim.Install(rt)
	log.Printf("Orbit Yard  |  http://%s  |  Ctrl+C to stop", addr)
	return rt.Host(ctx, opts)
}

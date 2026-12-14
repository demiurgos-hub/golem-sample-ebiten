// Command demo stages the browser client and runs the same host as cmd/server.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golem-sample-ebiten/internal/launch"
	"golem-sample-ebiten/internal/yard"
)

func main() {
	addr := flag.String("addr", yard.Address, "game and HTTP listen address")
	flag.Parse()
	if err := build(); err != nil {
		log.Fatal(err)
	}
	launch.Run(*addr)
}

func build() error {
	const dist = "web/dist"
	if err := os.MkdirAll(dist, 0755); err != nil {
		return err
	}
	log.Print("Building Orbit Yard for js/wasm ...")
	cmd := exec.Command("go", "build", "-o", dist+"/yard.wasm", "./cmd/client")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("browser build: %w", err)
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	runtime := filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js")
	for _, file := range []string{"web/index.html", runtime} {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dist, filepath.Base(file)), data, 0644); err != nil {
			return err
		}
	}
	return nil
}

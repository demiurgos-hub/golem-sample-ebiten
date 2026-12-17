# Golem Dispatch / 04 — Orbit Yard

**Orbit Yard** is a multiplayer sample game for [Golem Engine](https://github.com/demiurgos-hub/golem-engine). Fly a salvage tug, winch in a drifting parcel and hand it off to another pilot. The same [Ebitengine](https://ebitengine.org/) client runs on desktop and in the browser, with one Go server simulating the yard.

![A maintenance drone scans a green tug towing D-07 while a second pilot watches from beside the mooring ring](docs/showcase.png)

**What happens when two pilots try to tow the same parcel?** The server accepts the first valid request. Both pilots see one cable, and only the challenger gets a refusal. Join halfway through a tow and you'll see the current line length and the drone's scan in progress.

[Run locally](#run-locally) · [Try a handoff](#try-a-handoff) · [Trace the code](#follow-one-press-of-e) · [Golem documentation](https://golemengine.dev/docs/)

## Run locally

You'll need **Go 1.26+** and a desktop browser with WebAssembly, WebGL 2 and WebSocket support. For the native client, see the [platform prerequisites](#platforms-and-limits). The repository includes the artwork and generated Go code. The demo uses published Go modules and needs no Node.js setup.

```sh
git clone https://github.com/demiurgos-hub/golem-sample-ebiten.git
cd golem-sample-ebiten
go run ./cmd/demo
```

Open [127.0.0.1:8114](http://127.0.0.1:8114/) and **press E to latch** the yellow parcel, D-07. Press **I** to see the server's decision in **Inside Golem**.

To join as a second pilot, open the same URL in another window or run the native client from a second terminal in the repository root.

```sh
go run ./cmd/client
```

[The demo helper](cmd/demo/main.go) compiles [the client](cmd/client) for WebAssembly, stages the matching Go runtime and [page](web/index.html) in `web/dist/`, then starts the server. Stop it with **Ctrl+C**. If the checkout is inside a Go workspace, set `$env:GOWORK = "off"` in PowerShell or `export GOWORK=off` in a POSIX shell before running Go commands.

## A 30-second flight

1. Find the tug marked **YOU**. Tap **E** once. The clamp flashes and a cable connects your tug to D-07.
2. Hold **Q** to reel in, then **R** to pay out. Watch the line gauge change and the parcel settle at its new distance.
3. Hold **A** briefly, turn up with **W**, then right with **D** above the striped ring. The parcel swings wide as the line stretches.
4. Tap **E** in flight and release the movement keys. Let the parcel coast, then fly back within reach and latch again.
5. Hover near the dock. When the maintenance drone approaches, press **I** and match its target ID to the tug under the blue beam.

| Key | Action |
| --- | --- |
| WASD or arrows | Fly. Release the keys to coast to a stop. |
| E | Latch or release D-07. Each press sends one request. |
| Q / R | While towing, hold Q to reel in or R to pay out. Release to stop. |
| I | Open or close Inside Golem. |
| H | Hide or restore the HUD. Connection problems remain visible. |
| R when disconnected | Retry the connection. |
| F9 | Save another frame when the native client has a `-capture` path. |

## Try a handoff

Start with the browser as pilot A. Latch D-07 and reel in before launching the desktop client as pilot B. Arrange the windows side by side and press **I** in each. Check the transport next to **Online**. The browser uses WebSocket. The desktop client tries WebTransport first and can fall back to WebSocket.

| Try this | What the two pilots see |
| --- | --- |
| B joins while A is towing | B sees the same holder ID and line length as A. The clamp flash has already passed. |
| B presses **E** | B gets **Held by T03** if T03 is the holder. A's decision still reads **Latched**. |
| A holds **Q** or **R** | Both gauges move together. Only A has winch controls. The holder and version stay the same. |
| A releases, then B latches within range | The holder changes through **Free / 0** to B's ID. B starts with a 90 px line. |
| B closes the window | B's tug and the cable disappear. A can claim D-07 again. Reopening B creates a new tug. |

The **Decision** row is the private reply to your last request. **Holder** is the shared state right now. The two can differ after a handoff. The `v` number is the link version, also called its epoch. Every attachment and release advances it.

## Follow one press of E

1. **Send intent.** [Game.Update](internal/game/game.go) reads the confirmed holder to choose latch or release. [Link.Tow](internal/pilot/link.go) sends an ordered [Tow command](schemas/commands/tow.yaml) to the pilot's own tug. The command carries the parcel ID, desired action, observed epoch and a sequence number.
2. **Validate on the server.** The [generated router](internal/gen/server/golem_helpers.go) checks that the sender owns the tug. [The tow handler](internal/sim/tow.go) checks request rate, sequence, parcel, holder, epoch and reach. An old release cannot detach a new line, even if the same tug has latched again.
3. **Replicate the result.** The server updates [Parcel.holder and epoch](schemas/entities/parcel.yaml). It sends a [Decision](schemas/events/decision.yaml) to the requester and broadcasts a [Clamp](schemas/events/clamp.yaml) flash on a successful latch. The replicated holder lets a late joiner draw the cable without replaying the flash.
4. **Draw the shared state.** [Client views](internal/pilot/views.go) wrap the [generated Ebitengine bridges](internal/gen/bridge) and copy poses into a snapshot. The [Tug.mine flag](schemas/entities/tug.yaml) identifies the local pilot. [Game.Draw](internal/game/draw.go) draws the line between the smoothed tug and parcel positions. [Inside Golem](internal/game/hud.go) displays the request, reply and holder separately.

### What else runs on the server?

**Adjustable winch.** The holder sends a [Winch command](schemas/commands/winch.yaml) with a direction and the current link version. [The server](internal/sim/winch.go) moves the resting length by two pixels per tick, from 56 to 124 px. [The spring](internal/sim/motion.go) uses the replicated `rest_length` to position its anchor behind the tug. A release, disconnect or broken line resets it to 90 px. Both winch and [steering](schemas/commands/steer.yaml) input expire after six ticks without a refresh.

**Maintenance drone.** [The patrol logic](internal/sim/drone.go) selects the nearest tug within 160 px, approaches it, scans for three seconds and resumes patrol. Fly out of range to interrupt the inspection. The [Drone entity](schemas/entities/drone.yaml) replicates position, heading, target ID and scan progress. The [client](internal/game/drone.go) draws the sweep from that progress. The scan leaves the tug and its cargo untouched.

### How the clients connect

[The host](internal/launch/host.go) uses Golem's `host.LocalDevelopment` and generated `Runtime.Host`. It serves assets, `/api/realtime-config` and `/api/ws` over TCP alongside WebTransport on UDP. [The world](internal/sim/world.go) starts with one unowned parcel and one drone. Each session gets its own tug. Restarting the server creates a fresh yard.

[The connection manager](internal/pilot/link.go) uses `golemebiten.Game` to fetch the connection plan and retry outside the render loop. [The session adapter](internal/pilot/session.go) serializes incoming updates with disconnect cleanup. Each connection has its own generated managers. Callbacks from an older connection cannot overwrite the current snapshot.

## Modify the sample

**Try a longer default line.** Change `Slack` from `90` to `100` in [yard.go](internal/yard/yard.go). Leave `Break` unchanged. The server runs at 20 Hz with four physics steps per tick. When you latch, the spring now pulls D-07 toward a point ten logical pixels farther behind the tug.

Stop the demo, run `go test ./internal/sim`, restart `go run ./cmd/demo`, reload the browser and relaunch the native client. This change needs no schema regeneration.

### Regenerate and verify

[go.mod](go.mod) pins Golem Engine and its bake tool at v0.4.1 and Ebitengine at v2.9.9. After editing [schemas](schemas) or [golem.yaml](golem.yaml), run `go tool golem-bake` from the repository root. Commit the generated [server](internal/gen/server), [client protocol](internal/gen/protocol) and [Ebitengine bridges](internal/gen/bridge) together. Rebuild both clients.

```sh
go mod download
go mod verify
go tool golem-bake --check
go test ./...
go test -race ./internal/sim ./internal/pilot ./internal/game
go test -race -tags integration ./internal/pilot -run TestHandoff -count=1
go build ./cmd/server ./cmd/client ./cmd/demo
```

[The handoff test](internal/pilot/live_test.go) starts a loopback host and connects two Go clients over WebTransport and WebSocket. It checks the drone scan, winch, late join, refusal, disconnect and reacquisition. [CI](.github/workflows/check.yml) also builds the WebAssembly client. Use the [two-window experiment](#try-a-handoff) to check the browser itself.

## Platforms and limits

- **Windows and macOS.** Use a desktop graphics driver. The Windows race detector requires cgo and a compatible 64-bit MinGW compiler. On macOS, install Xcode Command Line Tools.
- **Debian and Ubuntu.** For native builds install `build-essential libgl1-mesa-dev libx11-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev`. For headless tests install `xvfb xauth` and prefix test commands with `xvfb-run -a`.
- **Display.** Give the game keyboard focus. A 1280×720 or 1920×1080 window scales the 640×360 canvas evenly. Background tabs can suspend animation.
- **Local development.** Keep the host on loopback. Native WebTransport uses a short-lived development certificate. A hard network loss can take about 30 seconds to register. Press **R** if automatic retries end.
- **Desktop only.** Run `go run ./cmd/server` and then `go run ./cmd/client` in another terminal. This skips the Wasm build. Rerun the demo to refresh the browser files.
- **Alternate port.** Choose a port available for TCP and UDP. Run `go run ./cmd/demo -addr 127.0.0.1:18114`, visit [the alternate origin](http://127.0.0.1:18114/) and use `go run ./cmd/client -server http://127.0.0.1:18114`. The [browser client](cmd/client/browser_js.go) uses its page origin.

## Art and credits

Orbit Yard is station 04 in **Golem Dispatch**, following [Sluice Vault](https://github.com/demiurgos-hub/golem-sample-phaser), Sky Foundry and Cloud Roost. The scenery, sprites and [bitmap lettering](internal/game/font.go) were created for this sample. Run `go run ./cmd/art` to regenerate the [embedded PNGs](internal/game/art) from the [Go art sources](cmd/art).

To capture a frame like [the screenshot above](docs/showcase.png), launch the native observer with `go run ./cmd/client -capture tow.png`. Latch in the browser and thrust away. The native client saves a 1280×720 PNG when the line stretches under thrust. **F9** overwrites the file.

[Golem Engine v0.4.1](https://github.com/demiurgos-hub/golem-engine/blob/v0.4.1/LICENSE) and [Ebitengine v2.9.9](https://github.com/hajimehoshi/ebiten/blob/v2.9.9/LICENSE) use Apache-2.0. The demo stages `wasm_exec.js` from the installed [Go toolchain](https://go.dev/LICENSE) under its BSD-style license.

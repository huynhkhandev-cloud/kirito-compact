# Development Guide

Everything (Go toolchain, code generators, linters, tests, database, cache, game server, Godot exports) runs in Docker.
The host needs only the tools below. The host's own Go/protoc/sqlc installs are never used.

## 1. Prerequisites (macOS)

| Tool | Why | Install |
|---|---|---|
| OrbStack **or** Docker Desktop | Runs everything | `brew install --cask orbstack` |
| `make` | Entry point for all commands | `xcode-select --install` |
| Godot 4.7.2 (standard, not .NET) | Editing scenes/scripts, running clients locally | `brew install --cask godot` |
| Xcode | Only for the final iOS build | App Store |

Give the Docker VM at least 4 GB RAM (8 GB if you build the Android image). The running stack uses about 100 MiB.

## 2. First run

```bash
make images     # creates .env if needed, then builds tools and Godot images
```
```bash
make up         # creates .env from .env.example, starts postgres + redis + gameserver, waits until healthy
```
```bash
curl localhost:7777/readyz   # -> ready
```

`.env` holds local development secrets and is gitignored. Change every secret before deploying anywhere.

At the default port, `curl -fsS http://localhost:7777/healthz` returns `ok` when the HTTP handler responds. `curl -fsS http://localhost:7777/readyz` returns `ready` after the PostgreSQL and Redis probes succeed. A 503 on readiness with a working liveness endpoint points to a dependency check. Inspect `docker compose ps` and the gameserver log's `dependency` field. The Compose file uses `service_healthy` for both dependencies at startup. [Health handlers](../servers/internal/adapter/ws/http.go) · [Compose startup order](https://docs.docker.com/compose/how-tos/startup-order/)

## 3. Daily workflow

| Command | What it does |
|---|---|
| `make help` | Lists every target |
| `make up` / `make down` | Start / stop the stack (data volumes are kept) |
| `make dev` | Stack in the foreground; rebuilds the server when `servers/` or `data/` changes (Compose watch) |
| `make logs` | Follow gameserver logs (JSON) |
| `make ps` | Containers plus live memory usage |
| `make psql` | psql shell in the database |
| `make migrate` / `make migrate-down` | Apply / roll back migrations (the dev server also migrates on start) |

### Code generation

| Command | Input → output |
|---|---|
| `make gen-go` | `proto/kirito/v1/protocol.proto` → `servers/internal/gen/pb/protocol.pb.go` (buf + protoc-gen-go) |
| `make gen-sql` | `servers/queries/*.sql` + migrations → `servers/internal/adapter/postgres/sqlcgen/` (sqlc) |
| `make gen-client` | `protocol.proto` → `app/core/net/protocol.gd` (godobuf, run headless in the godot image) |
| `make gen` | All of the above |

Generated files are committed. Never edit them by hand. After changing `protocol.proto`, also refresh the cross-language fixtures:

```bash
docker compose run --rm -e UPDATE_FIXTURES=1 tools go test ./internal/adapter/ws -run TestProtocolFixtures
```

godobuf limitations to remember when editing the proto file: `message` cannot be used as a field name, and no type may be named `Error` (it clashes with Godot's built-in `Error`).

### Tests and quality

| Command | Scope |
|---|---|
| `make test` | Go unit tests with `-race`; fails if coverage of `internal/domain` + `internal/app` is below 80% |
| `make lint` | golangci-lint (including Clean Architecture import rules via depguard) + `buf lint` |
| `make test-integration` | Postgres/Redis adapters against the compose services (`kirito_test` database) |
| `make e2e` | Two Go bots over a real WebSocket: register, enter, see each other move, despawn, position restored |
| `make test-client` | GDScript tests: movement vectors, interpolation, protocol contract (byte-identical with Go) |
| `make smoke-client` | Two headless Godot clients (real client network code) against the running server |

Shared contracts both languages test against:
- `data/test_vectors/movement.json`: movement formula (Go `world.Displacement` and GDScript `Movement.displacement`)
- `data/test_vectors/protocol/*.bin`: wire messages (Go writes them, GDScript decodes and re-encodes them)

## 4. Running clients

**From the editor:** open `app/project.godot` in Godot 4.7.2 and press Play. To see two players at once, use Debug → Customize Run Instances → enable multiple instances (2), then press Play.
Default server: `ws://127.0.0.1:7777/ws`. The address can be changed on the login screen and is remembered in `user://config.cfg`.

Controls: WASD or arrow keys. A touch joystick appears on touch screens.

To check mobile layout, enter the village in landscape, walk toward a map edge and release the joystick. Resize the viewport, then repeat on a touch device. The stick is 160 logical pixels across and sits 40 logical pixels from the left and bottom edges. Check that the released character comes to rest on both clients. Godot measures control offsets from the selected anchors, so a bottom-anchored control uses a negative top offset. The automated smoke client sends movement directly. Physical touch input needs its own run. [Joystick implementation](../app/features/hud/touch_joystick.gd) · [Godot size and anchors](https://docs.godotengine.org/en/stable/tutorials/ui/size_and_anchors.html)

**Web build:**
```bash
make web        # exports build/web and serves it at http://localhost:8080
```

**On a phone over Wi-Fi:** find the Mac's LAN IP (`ipconfig getifaddr en0`), then:
- native app: enter `ws://<mac-ip>:7777/ws` as the server on the login screen;
- web build: open `http://<mac-ip>:8080` and add `<mac-ip>:*` to `WS_ALLOWED_ORIGINS` in `.env`, then run `make up`.

## 5. Exports

| Command | Output |
|---|---|
| `make export-web` | `build/web/` (single-threaded, so no COOP/COEP headers are needed) |
| `make export-desktop` | `build/linux/kirito.x86_64`, `build/windows/kirito.exe`, `build/macos/kirito.zip` (unsigned) |
| `make export-android` | `build/android/kirito.apk` (debug-signed) |

### Android

Building the Android image downloads Temurin JDK 17 and the Android SDK build-tools, and **accepts the Android SDK license**. Read the license first; the build refuses to run until you opt in:

```bash
ACCEPT_ANDROID_SDK_LICENSES=yes make export-android
```

The debug keystore is generated on first use into the `android-keystore` volume. Install the APK with `adb install build/android/kirito.apk`.

### iOS (host only)

Apple's toolchain runs only on macOS, so this is the one step outside Docker:
1. Open `app/` in the Godot editor → Project → Export → **iOS**. Set your Apple Developer Team ID in `application/app_store_team_id`.
2. Export the Xcode project into `build/ios/`.
3. Open the `.xcodeproj` in Xcode, choose a simulator or device, and run.
4. Product → Archive → Distribute to produce an `.ipa`.

## 6. Cleanup

| Command | Effect |
|---|---|
| `make clean` | Deletes `build/*`, stops and removes this Compose project's containers, then prunes dangling images across the active Docker daemon |
| `make nuke` | After confirmation, removes the project containers, named volumes (including the database and Android debug keystore) and `build/*` |

Use `make down` between development sessions to keep named volumes and exports. The image prune in `make clean` has daemon-wide scope because the Makefile supplies no project filter. [Cleanup recipes](../Makefile) · [Docker image pruning](https://docs.docker.com/engine/manage-resources/pruning/)

## 7. Troubleshooting

| Symptom | Fix |
|---|---|
| `port 5432 already in use` | The DB is published on `POSTGRES_HOST_PORT` (default 5433). Change it in `.env` |
| `RATE_LIMITED` errors while testing | Raise `AUTH_IP_LIMIT_PER_MIN` / `AUTH_USER_LIMIT_PER_MIN` in `.env`, then `make up` |
| Web client cannot connect | Check that the page origin is in `WS_ALLOWED_ORIGINS` and that the page is served over http (ws) rather than https (wss) |
| Godot prints `Failed to load script ... net_client.gd` during `make gen-client` | Expected: the generated file is deleted before regeneration. The target fails loudly only if generation itself fails |
| Docker feels slow / laptop swaps | Lower the Docker VM memory in OrbStack settings; only `postgres`, `redis` and `gameserver` stay resident |

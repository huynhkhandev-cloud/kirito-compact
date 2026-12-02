# Plan: Codebase Scaffold — Milestone 0 "Two players see each other"

> Status: **Implemented** (2026-12-02). See §12 for where the implementation differs from this plan.
> Created: 2026-12-02
> Stack reference: [../tech-stack.md](../tech-stack.md)
> Language of code, comments, commits and docs: English

## 1. Goal

Build the minimal, production-shaped skeleton of the game:

> A player registers, logs in, enters a map and moves around. A second player on another client
> (desktop, mobile or web) sees the first one move in real time, and the reverse.

All of it is built, tested and run **in Docker**, laid out in Clean Architecture, and kept small and memory-efficient.

### Definition of Done (Milestone 0)

- [ ] `make up` starts postgres, redis and gameserver with healthchecks passing, using under 650 MiB resident memory in total.
- [ ] `make gen` regenerates the Go + GDScript protocol code and sqlc code, and `git diff --exit-code` reports no changes.
- [ ] `make lint` and `make test` pass. Coverage is at least 80% on `internal/domain` and `internal/app`.
- [ ] `make e2e` passes: two headless Go bots register, log in, enter the same zone and see each other's moves.
- [ ] Two Godot clients (desktop, run from the editor) see each other move smoothly.
- [ ] `make export-web` produces a build served at `http://localhost:8080` that can play against the same server.
- [ ] `make export-desktop` and `make export-android` produce artifacts in `build/`. The iOS Xcode project exports from the host editor.
- [ ] The gameserver image is under 25 MB and runs as non-root with a read-only root filesystem.
- [ ] `docs/development.md` explains setup and every `make` target.

### Out of scope (later milestones)

Combat, skills, mobs, items/inventory, companions, chat, multiple characters per account, AOI culling, horizontal scaling, CI pipeline, payments, admin panel.

## 2. Constraints and conventions

| Topic | Decision |
|---|---|
| Environment | Only Docker, `make`, the Godot editor and Xcode on the host. **No host Go/protoc/sqlc.** |
| Architecture | Clean Architecture: `domain` ← `app` ← `adapter` ← `cmd`. Enforced by `depguard` in golangci-lint. |
| Minimalism | Stdlib first. Every new dependency needs a one-line justification in `docs/tech-stack.md`. |
| Immutability | Domain values are immutable value types. State changes inside a zone return new values; the zone actor is the single writer. |
| File size | 200–400 lines typical, 800 max. Functions under 50 lines. |
| Generated code | Committed (`internal/gen`, `internal/adapter/postgres/sqlcgen`, `app/core/net/protocol.gd`). Never edited by hand. |
| Secrets | `.env` (gitignored), `.env.example` committed. No secret in images, URLs or logs. |
| Commits | Conventional Commits (`feat:`, `chore:`, …). One commit per task. |
| Testing | TDD for domain and app: write the failing test first. Adapters get integration tests; the system gets e2e bot tests. |

## 3. Target repository layout

```
kirito-compact/
├── .dockerignore
├── .editorconfig
├── .env.example
├── .gitignore
├── Makefile
├── compose.yaml
├── README.md                       # overview only; links to docs/development.md
├── data/
│   └── maps.json                   # map definitions (size, spawn, zones, capacity)
├── docker/
│   ├── tools.Dockerfile            # Go 1.27.4 + buf + protoc-gen-go + sqlc + golangci-lint + goose
│   ├── godot.Dockerfile            # Godot 4.7.2 headless + release templates (web/desktop)
│   ├── godot-android.Dockerfile    # extends godot image with JDK 17 + Android SDK (built on demand)
│   └── nginx/web.conf              # serves app web export
├── proto/
│   ├── buf.yaml
│   ├── buf.gen.yaml
│   └── kirito/v1/protocol.proto    # single file in M0 (keeps godobuf simple)
├── servers/
│   ├── Dockerfile
│   ├── go.mod / go.sum             # module kirito/servers
│   ├── .golangci.yml
│   ├── sqlc.yaml
│   ├── cmd/gameserver/main.go      # composition root + subcommands: serve | migrate | healthcheck
│   ├── migrations/
│   │   ├── embed.go                # //go:embed *.sql
│   │   └── 00001_init.sql
│   ├── queries/                    # sqlc input
│   │   ├── accounts.sql
│   │   └── characters.sql
│   ├── test/e2e/                   # bot-based end-to-end tests (build tag e2e)
│   └── internal/
│       ├── domain/
│       │   ├── account/            # Account, Username, password policy
│       │   ├── character/          # Character, Name, Race
│       │   └── world/              # Vec2, MapDef, Movement rules
│       ├── app/
│       │   ├── auth/               # Register, Login use cases + ports
│       │   ├── play/               # EnterWorld, LeaveWorld use cases + ports
│       │   └── zone/               # Zone actor (tick loop), Registry (map → zones)
│       ├── adapter/
│       │   ├── ws/                 # HTTP server, WS gateway, session, pb ↔ app mapping
│       │   ├── postgres/           # repositories (+ sqlcgen/ generated)
│       │   ├── redis/              # session store, rate limiter
│       │   ├── crypto/             # Argon2id hasher with bounded concurrency
│       │   └── content/            # loads + validates data/*.json
│       ├── config/                 # env → Config (validated, fail fast)
│       └── gen/pb/                 # generated protobuf
├── app/                            # Godot project
│   ├── project.godot
│   ├── export_presets.cfg
│   ├── addons/protobuf/            # godobuf 0.7.0 (codegen only; excluded from exports)
│   ├── addons/gut/                 # tests only; excluded from exports
│   ├── core/
│   │   ├── config/app_config.gd    # server URL resolution per platform/build
│   │   └── net/
│   │       ├── protocol.gd         # generated
│   │       ├── net_client.gd       # autoload: WebSocketPeer lifecycle, send/recv, signals
│   │       └── message_router.gd   # decodes ServerMessage → typed signals
│   ├── features/
│   │   ├── auth/                   # login_screen.tscn/.gd
│   │   ├── world/                  # world.tscn/.gd, entity_registry.gd
│   │   ├── player/                 # local_player.gd (input + prediction), remote_player.gd (interpolation)
│   │   └── hud/                    # virtual_joystick.tscn/.gd, net_stats.gd
│   ├── shared/ui/                  # theme.tres, reusable controls
│   ├── assets/                     # original placeholder art only
│   └── tests/                      # GUT tests
├── build/                          # export output (gitignored)
└── docs/
    ├── tech-stack.md
    ├── development.md
    └── plans/
```

The existing empty folders `app/` and `servers/` are reused. `docs/docs/` is empty and unrelated, so remove it during Task 0.1.

## 4. Server architecture (Clean Architecture)

### 4.1 Layers and dependency rule

| Layer | May import | Must not import | Contains |
|---|---|---|---|
| `domain/*` | stdlib, `google/uuid` | anything else in `internal`, any I/O lib | Entities, value objects, pure rules |
| `app/*` | `domain/*`, stdlib | `adapter/*`, `gen/pb`, pgx, redis, websocket | Use cases, **ports** (interfaces defined where consumed), zone actor |
| `adapter/*` | `app/*`, `domain/*`, `gen/pb`, drivers | other adapters | Implementations of ports, transport mapping |
| `cmd/gameserver` | everything | — | Wiring, lifecycle, subcommands |

`depguard` rules in `.golangci.yml` enforce this, so a violation fails `make lint`.

### 4.2 Key types (sketch)

```go
// domain/world
type Vec2 struct{ X, Y int32 }                        // pixel units, immutable
type MapDef struct{ ID uint16; Name string; Width, Height int32; Spawn Vec2; Zones, Capacity int }
func (m MapDef) Clamp(p Vec2) Vec2                    // keep inside bounds
func Step(pos Vec2, dir Dir, speed int32, dt time.Duration) Vec2   // pure movement rule
type Dir struct{ X, Y int8 }                          // normalized input in [-127,127]

// app/auth — ports
type AccountRepo interface {
    Create(ctx context.Context, a account.Account) error
    FindByUsername(ctx context.Context, u account.Username) (account.Account, error)
}
type PasswordHasher interface { Hash(ctx context.Context, pw string) (string, error); Verify(ctx context.Context, pw, hash string) (bool, error) }
type SessionStore interface { Issue(ctx context.Context, id account.ID) (Token, error); Resolve(ctx context.Context, t Token) (account.ID, error); Revoke(ctx context.Context, t Token) error }
type RateLimiter interface { Allow(ctx context.Context, key string) (bool, error) }

// app/zone — the actor
type Command interface{ isCommand() }                 // Join, Leave, Move
type Event interface{ isEvent() }                     // Snapshot, Spawned, Despawned, Delta
type Outbox interface{ Send(ev Event) bool }          // non-blocking; false = client too slow
type Zone struct{ /* inbox chan Command (bounded), entities map[EntityID]entity, tick counter */ }
func (z *Zone) Run(ctx context.Context)               // ticker loop; single writer of state
func (z *Zone) step(dt time.Duration) []Event         // pure-ish, unit tested directly
```

### 4.3 Concurrency model

```
conn ─► ws.Session.readLoop ──(Command)──► zone.inbox (cap 256) ──► Zone.Run (tick 20 Hz)
                                                                      │ every 2nd tick
conn ◄── ws.Session.writeLoop ◄──(Event)── session.outbox (cap 64) ◄──┘ broadcast Delta (10 Hz)
```

- Each session has 2 goroutines (read/write). Each zone has 1 goroutine.
- When an outbox is full, the client is too slow: the session is closed with a `slow_consumer` reason. The zone never blocks.
- When the zone inbox is full, the command is dropped and `Error{code: SERVER_BUSY}` is returned.
- The zone owns all entity state. Sessions get only immutable event values.
- On disconnect, `LeaveWorld` saves the last position with a timeout context.

### 4.4 Protocol (proto/kirito/v1/protocol.proto)

```proto
syntax = "proto3";
package kirito.v1;
option go_package = "kirito/servers/internal/gen/pb;pb";

message ClientMessage {
  uint32 seq = 1;                       // client request id; echoed as ack_seq
  oneof payload {
    RegisterRequest register = 10;
    LoginRequest login = 11;
    EnterWorldRequest enter_world = 12;
    MoveInput move = 13;
    Ping ping = 14;
  }
}

message ServerMessage {
  uint32 ack_seq = 1;                   // 0 for server pushes
  oneof payload {
    AuthResult auth_result = 10;
    WorldSnapshot world_snapshot = 11;
    EntitySpawned entity_spawned = 12;
    EntityDespawned entity_despawned = 13;
    StateDelta state_delta = 14;
    Pong pong = 15;
    Error error = 16;
  }
}

message RegisterRequest { string username = 1; string password = 2; string character_name = 3; Race race = 4; }
message LoginRequest    { string username = 1; string password = 2; }
message AuthResult      { string session_token = 1; string character_name = 2; }
message EnterWorldRequest { uint32 map_id = 1; }        // 0 = last saved map
message MoveInput       { uint32 input_seq = 1; sint32 dir_x = 2; sint32 dir_y = 3; }
message Ping            { uint64 client_time_ms = 1; }
message Pong            { uint64 client_time_ms = 1; uint64 server_time_ms = 2; }

message EntityState     { uint32 id = 1; sint32 x = 2; sint32 y = 3; }
message EntitySpawned   { uint32 id = 1; string name = 2; Race race = 3; sint32 x = 4; sint32 y = 5; }
message EntityDespawned { uint32 id = 1; }
message WorldSnapshot   { uint32 map_id = 1; uint32 zone = 2; uint32 self_id = 3;
                          sint32 width = 4; sint32 height = 5; repeated EntitySpawned entities = 6; uint32 tick = 7; }
message StateDelta      { uint32 tick = 1; uint32 last_input_seq = 2; repeated EntityState entities = 3; }

enum Race { RACE_UNSPECIFIED = 0; RACE_HUMAN = 1; RACE_SAGE = 2; RACE_WARRIOR = 3; }  // original names
message Error { ErrorCode code = 1; string message = 2; }
enum ErrorCode { ERROR_CODE_UNSPECIFIED = 0; INVALID_ARGUMENT = 1; UNAUTHENTICATED = 2;
                 RATE_LIMITED = 3; ALREADY_EXISTS = 4; ZONE_FULL = 5; SERVER_BUSY = 6; INTERNAL = 7; }
```

Design notes:
- **Runtime entity IDs** are `uint32` values local to a zone, not database UUIDs. They are smaller on the wire and leak nothing.
- **`sint32` coordinates** use zig-zag varints: 1–3 bytes per coordinate.
- **Delta only:** `StateDelta` contains only entities that moved since the last broadcast.
- **Auth inside the WebSocket:** the session token never goes in a URL. After login the connection is authenticated. Reconnecting sends `LoginRequest` again (token-based resume is a later milestone).
- **Movement model:** free 2D movement within map bounds (works for flying characters). Gravity and platforms come later.

### 4.5 Database schema (migrations/00001_init.sql)

```sql
-- +goose Up
CREATE TABLE accounts (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  username      text NOT NULL,
  password_hash text NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX accounts_username_lower_uq ON accounts (lower(username));

CREATE TABLE characters (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  account_id  uuid NOT NULL UNIQUE REFERENCES accounts(id) ON DELETE CASCADE,  -- 1 per account in M0
  name        text NOT NULL,
  race        smallint NOT NULL CHECK (race BETWEEN 1 AND 3),
  map_id      integer NOT NULL DEFAULT 1,
  pos_x       integer NOT NULL,
  pos_y       integer NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX characters_name_lower_uq ON characters (lower(name));

-- +goose Down
DROP TABLE characters;
DROP TABLE accounts;
```

Registration creates the account and character in **one transaction**. Queries live in `queries/*.sql` and are compiled by sqlc into `adapter/postgres/sqlcgen` (pgx/v5 driver).

### 4.6 Security baseline

| Concern | Control |
|---|---|
| Passwords | Argon2id (m=19 MiB, t=2, p=1, 16-byte salt, PHC string). A semaphore of 4 caps hashing memory at about 76 MiB |
| Brute force | Redis fixed-window limiter: 10 login/register attempts per IP per minute, and 5 per username per minute |
| Input validation | Username `^[a-z0-9_]{3,16}$`, password 8–128 chars, character name `^[A-Za-z0-9]{3,12}$`, `dir` clamped to [-127,127] |
| Transport | `SetReadLimit(4096)`, WS `OriginPatterns` allow-list from env, 10 s auth deadline after connect, ping/pong keepalive 15 s |
| Sessions | 32 random bytes, base64url, stored as `session:<sha256(token)>` with a 24 h TTL. The raw token is never stored or logged |
| Errors | Clients get only an `ErrorCode` plus a generic message. Details are logged server-side with a request id |
| Containers | Non-root, `read_only: true`, `cap_drop: [ALL]`, `no-new-privileges`. Postgres is bound to `127.0.0.1` only. Redis is not published |

## 5. Docker and memory design

### 5.1 Images

| Image | Base | Contents | Size target |
|---|---|---|---|
| `kirito/gameserver` | build `golang:1.27.4-alpine` → run `gcr.io/distroless/static-debian13:nonroot` | static binary (`CGO_ENABLED=0 -trimpath -ldflags="-s -w"`), `data/` | < 25 MB |
| `kirito/tools` | `golang:1.27.4-alpine` | buf 1.75.0, protoc-gen-go v1.36.12, sqlc 1.31.1, golangci-lint v2.15.0, goose v3.30.2 (built in a builder stage, binaries copied) | ~ 600 MB, not resident |
| `kirito/godot` | builder downloads → final `debian:trixie-slim` | Godot 4.7.2 headless (arch from `TARGETARCH`), **release** templates only for web-nothreads, linux, windows, macos, android. SHA512 checked against the release `SHA512-SUMS.txt` | ~ 400 MB instead of 1.2 GB for all templates |
| `kirito/godot-android` | `kirito/godot` | Temurin JDK 17 + Android cmdline-tools/build-tools; debug keystore generated into a volume | built only by `make export-android` |

Build rules: BuildKit cache mounts (`--mount=type=cache,target=/go/pkg/mod` and `/root/.cache/go-build`), a narrow `.dockerignore` (excludes `app/`, `docs/`, `build/`, `.git`), and pinned versions passed as `ARG`s at the top of each Dockerfile.

### 5.2 compose.yaml services

| Service | Profile | Ports | Memory limit | Notes |
|---|---|---|---|---|
| `postgres` | default | `127.0.0.1:5432` | 256m | tuned flags (see tech-stack §4), named volume `pgdata`, `pg_isready` healthcheck |
| `redis` | default | none | 96m | `--maxmemory 64mb --maxmemory-policy volatile-lru --save "" --appendonly no` |
| `gameserver` | default | `7777` | 256m | `GOMEMLIMIT=200MiB`; healthcheck runs `/gameserver healthcheck`; `develop.watch` rebuilds on `servers/**` or `data/**` changes; runs migrations on start (`MIGRATE_ON_START=true` in dev only) |
| `tools` | `tools` | none | 1g | `run --rm`; mounts repo at `/src`; named volumes `gomod`, `gocache` for speed |
| `godot` | `tools` | none | 2g | `run --rm`; mounts `app/` and `build/` |
| `web` | `web` | `8080` | 32m | `nginx:stable-alpine` serving `build/web` with correct `.wasm` MIME type and gzip |

One network, `kirito`. Only `gameserver` and `web` are reachable from devices on the LAN (needed for phone testing).

### 5.3 Makefile targets (host entry points)

| Target | Runs |
|---|---|
| `make up` / `make down` | `docker compose up -d --wait` / `docker compose down` |
| `make dev` | `docker compose up --watch` (rebuild server on change) |
| `make logs` | `docker compose logs -f gameserver` |
| `make gen` | `tools: buf generate` + `tools: sqlc generate` + `godot: godobuf CLI` |
| `make lint` | `tools: golangci-lint run ./...` + `tools: buf lint` |
| `make test` | `tools: go test -race -cover ./...` |
| `make test-integration` | `tools: go test -tags=integration ./internal/adapter/...` against `kirito_test` DB |
| `make e2e` | `make up` then `tools: go test -tags=e2e ./test/e2e/...` against `gameserver:7777` |
| `make migrate` / `make migrate-down` | `gameserver migrate up/down` (one-off container) |
| `make export-web` / `export-desktop` / `export-android` | `godot --headless --export-release <preset> /build/...` |
| `make web` | `docker compose --profile web up -d web` |
| `make psql` | `docker compose exec postgres psql -U kirito` |
| `make clean` | remove `build/`, stopped containers, dangling images |
| `make nuke` | `clean` + remove volumes (asks for confirmation) |

## 6. Client architecture (Godot 4.7, GDScript)

### 6.1 Layering

| Layer | Folder | Rule |
|---|---|---|
| Core (infrastructure) | `core/` | No scene/UI knowledge. Exposes signals and plain methods. `NetClient` is the only autoload. |
| Features (presentation + feature logic) | `features/<name>/` | Each feature owns its scenes, scripts and tests. Features talk through `NetClient` signals and the scene tree, never through each other's internals. |
| Shared | `shared/` | Theme and reusable controls without game logic. |

Rules: statically typed GDScript everywhere (`var speed: float`), with `untyped_declaration` warnings treated as errors. Scenes only wire nodes and contain no logic. No global event bus beyond `NetClient`.

### 6.2 Networking flow

1. `NetClient.connect_to(url)` → `WebSocketPeer` in binary mode, polled in `_process`.
2. `MessageRouter` decodes `ServerMessage` and emits typed signals: `auth_succeeded`, `world_entered`, `entity_spawned`, `entity_despawned`, `state_delta`, `server_error`.
3. Requests carry `seq`. `NetClient` keeps a small pending map so callers can await a reply with a timeout.
4. `AppConfig.server_url()` uses an `ws://<host>:7777/ws` override from `user://config.cfg` in debug builds. On Web it derives from `JavaScriptBridge` (`location.hostname`), switching to `wss` when the page is served over https.

### 6.3 Movement and smoothing

- **Local player:** reads input (keyboard or virtual joystick) every physics frame and sends `MoveInput` at 20 Hz only when the direction changes, plus a keep-alive every 250 ms while moving. It predicts locally with the same `Step` rule as the server (ported to GDScript, with a shared test vector file `data/test_vectors/movement.json` used by both Go and GUT tests). It reconciles when the server position differs by more than 8 px, replaying unacknowledged inputs after `last_input_seq`.
- **Remote players:** buffer `StateDelta` positions with timestamps and render 100 ms behind, interpolating linearly.

### 6.4 Display and export settings

- Base resolution 1280×720, landscape. Stretch mode `canvas_items`, aspect `expand`. Touch controls are shown only when `DisplayServer.is_touchscreen_available()`.
- Compatibility renderer. Texture filter `nearest` for pixel art. VRAM-compressed textures (ETC2/ASTC for mobile, S3TC/BPTC for desktop).
- Web preset: thread support **off**, so no COOP/COEP headers are needed. `addons/` and `tests/` are excluded from every preset.

## 7. Implementation tasks

Each task: write the failing test (where applicable) → implement → `make lint test` → commit.

### Phase 0 — Repository and Docker toolchain

**Task 0.1 — Repo bootstrap**
- `git init`. Add `.gitignore` (`build/`, `.env`, `.godot/`, `*.keystore`, `coverage.out`), `.editorconfig`, `.dockerignore` and `.env.example` (all variables from Task 2.1 with safe dev defaults). Remove the empty `docs/docs/`.
- Verify: `git status` shows only intended files.

**Task 0.2 — Tools image**
- `docker/tools.Dockerfile`: builder stage runs `go install` for buf, protoc-gen-go, sqlc, golangci-lint and goose at pinned versions. The final stage copies the binaries onto `golang:1.27.4-alpine` and adds `git` and `make`.
- Add the `tools` service and `gomod`/`gocache` volumes to `compose.yaml`.
- Verify: `docker compose run --rm tools sh -c 'go version && buf --version && sqlc version && golangci-lint version && goose --version'` prints the pinned versions.

**Task 0.3 — Makefile skeleton**
- Targets from §5.3 (export targets are stubs until Phase 7). Add `make help` that prints each target's description.
- Verify: `make help`.

### Phase 1 — Protocol contract

**Task 1.1 — Go module init**
- `servers/go.mod` with `module kirito/servers` and `go 1.27`. Add pinned dependencies (tech-stack §3) via `go get` inside `tools`.
- Verify: `make test` runs (no packages yet) without errors.

**Task 1.2 — Proto + Go codegen**
- `proto/buf.yaml` (lint `STANDARD`, breaking `FILE`), `proto/buf.gen.yaml` (local plugin `protoc-gen-go`, `out: ../servers/internal/gen/pb`, `paths=source_relative`), and `protocol.proto` from §4.4.
- Verify: `make gen` creates `protocol.pb.go`; `buf lint` passes; running it twice gives no diff.

**Task 1.3 — Godot image + GDScript codegen (spike, de-risks godobuf on 4.7)**
- `docker/godot.Dockerfile` per §5.1. Vendor godobuf 0.7.0 into `app/addons/protobuf/` (tag `v0.7.0`, with license file).
- In the `make gen` step: `godot --headless --path /app -s res://addons/protobuf/protobuf_cmdln.gd --input=/proto/kirito/v1/protocol.proto --output=/app/core/net/protocol.gd`.
- Spike test (GUT, written in Task 6.1 but run now as a script): encode each message in Go → bytes fixture in `data/test_vectors/protocol/*.bin` → decode in GDScript and compare fields, then the reverse direction. Covers `oneof`, `sint32` negatives, repeated fields and enums.
- **Exit criteria:** all fixtures round-trip. **Fallback** if godobuf fails on 4.7: (a) pin the client to the latest Godot 4.6.x and record why in tech-stack, or (b) hand-write a ~200-line GDScript codec for this message set and keep the Go fixtures as the contract test.

### Phase 2 — Server foundation

**Task 2.1 — Config (TDD)**
- `internal/config`: `Load(getenv func(string) string) (Config, error)`. Variables: `HTTP_ADDR` (`:7777`), `DATABASE_URL`, `REDIS_ADDR`, `WS_ALLOWED_ORIGINS` (CSV), `DATA_DIR` (`/data`), `TICK_HZ` (20), `BROADCAST_EVERY` (2), `ZONE_INBOX` (256), `SESSION_OUTBOX` (64), `HASH_CONCURRENCY` (4), `MIGRATE_ON_START` (false), `LOG_LEVEL` (`info`).
- Tests: defaults, invalid numbers, missing required values, and a combined error listing every problem at once.

**Task 2.2 — Composition root and lifecycle**
- `cmd/gameserver/main.go` with subcommands `serve | migrate [up|down] | healthcheck`. Uses `slog` JSON handler, `signal.NotifyContext` (SIGINT/SIGTERM), and graceful shutdown in order: stop accepting → close sessions → stop zones → save positions → close pools (deadline 10 s).
- `adapter/ws/http.go`: `http.Server` with `ReadHeaderTimeout` 5 s and routes `/healthz` (liveness) and `/readyz` (pings postgres and redis with a 1 s timeout).

**Task 2.3 — Server Dockerfile + compose services**
- Multi-stage `servers/Dockerfile` per §5.1 (build context = repo root so `data/` can be copied). Add `postgres`, `redis` and `gameserver` services with the limits, healthchecks and hardening from §4.6/§5.2.
- Verify: `make up` reports all services healthy; `curl localhost:7777/readyz` returns 200; `docker image ls kirito/gameserver` is under 25 MB; `docker stats --no-stream` shows the total under 650 MiB.

### Phase 3 — Persistence

**Task 3.1 — Migrations**
- `migrations/embed.go` and `00001_init.sql` (§4.5). `gameserver migrate up` uses goose with the embedded FS and the pgx stdlib driver.
- Verify: `make migrate` then `make migrate-down` then `make migrate` all succeed; `\d characters` matches the schema.

**Task 3.2 — sqlc queries + repositories**
- `queries/accounts.sql`: `CreateAccount`, `GetAccountByUsername`. `queries/characters.sql`: `CreateCharacter`, `GetCharacterByAccount`, `UpdateCharacterPosition`.
- `adapter/postgres`: `AccountRepo`, `CharacterRepo` and `Registrar.RegisterWithCharacter` (one transaction). Map pg unique violations (`23505`) to `app.ErrAlreadyExists`. Pool `MaxConns=10`.
- Integration tests (`//go:build integration`): create/find, case-insensitive uniqueness, transaction rollback when the character insert fails.

### Phase 4 — Domain and authentication

**Task 4.1 — Domain: account, character, world (TDD)**
- Value constructors returning `(T, error)`: `account.NewUsername`, `account.ValidatePassword`, `character.NewName`, `character.ParseRace`.
- `world.MapDef.Clamp`, `world.Step` (pure; integer math; diagonal normalized). Table tests plus the shared `movement.json` vectors.
- Target: 100% coverage of the domain.

**Task 4.2 — Adapters: hasher, session store, rate limiter**
- `adapter/crypto.Argon2id` (PHC encode/decode, constant-time compare, semaphore). Unit tests use low params through an option.
- `adapter/redis.SessionStore` and `adapter/redis.RateLimiter` (`INCR` + `EXPIRE NX` in a pipeline). Integration tests against compose redis.

**Task 4.3 — Use cases: Register, Login (TDD with fakes)**
- `app/auth.Service{Register, Login}` depends only on ports. Login gives the same error for an unknown user and a wrong password, and runs a dummy hash for unknown users to equalize timing.
- Tests: happy paths, duplicate username/name, invalid input, rate limited, wrong password, hasher failure.

### Phase 5 — Real-time world

**Task 5.1 — Content loading**
- `data/maps.json` with at least 1 map (`id 1, "Starter Village", 2560×720, spawn (200,600), zones 3, capacity 20`).
- `adapter/content.LoadMaps(dir) ([]world.MapDef, error)` validates unique ids, positive sizes, spawn inside bounds and capacity in 1..100. Tests use `testdata/`.

**Task 5.2 — Zone actor (TDD)**
- `app/zone.Zone`: commands `Join{sessionID, character, outbox}`, `Leave{sessionID}`, `Move{sessionID, inputSeq, dir}`. `step(dt)` applies movement, marks dirty entities and returns events. `Run` drives `step` from a `time.Ticker` at `TICK_HZ` and broadcasts deltas every `BROADCAST_EVERY` ticks.
- Join sends a `Snapshot` to the joiner and `Spawned` to the others. Leave sends `Despawned` and returns the final position through a reply channel.
- Tests drive `step` directly (no real timers): join/leave events, movement and clamping, delta contains only moved entities, `last_input_seq` per entity, `ZONE_FULL`, and a slow outbox (`Send` returns false) leading to the session being kicked.

**Task 5.3 — Zone registry + play use cases**
- `app/zone.Registry`: creates `MapDef.Zones` zones per map at startup and picks the least-populated zone that has room.
- `app/play.Service{EnterWorld, LeaveWorld}`: loads the character, joins a zone, and saves the position on leave. Tests with fake repos and a real zone.

**Task 5.4 — WebSocket gateway**
- `adapter/ws.Gateway` accepts on `/ws` (origin allow-list, read limit). Per connection, `Session` runs a state machine `AwaitAuth → Authenticated → InWorld`, with `readLoop`/`writeLoop`, binary frames, and the 10 s auth deadline.
- `adapter/ws/mapper.go` translates `pb` ↔ app commands/events. It is the **only** place that imports `gen/pb` besides tests.
- Tests: mapper round-trip unit tests; an `httptest.Server` + `coder/websocket` client test for the auth-deadline timeout, an oversized frame rejected, and a bad origin rejected.

**Task 5.5 — End-to-end bots**
- `test/e2e/bot.go`: a minimal client (connect, register/login, enter world, send moves, collect events).
- `two_players_test.go`: bot A and bot B enter map 1. A moves right for 1 s. B receives deltas showing A's x increasing, then A disconnects and B receives `Despawned`. A re-logs and its saved position is restored.
- Verify: `make e2e` passes 10 times in a row (`-count=10`), proving no flakiness. Waits are event-driven with deadlines, never `sleep`.

### Phase 6 — Godot client

**Task 6.1 — Project setup**
- `project.godot`: name, Compatibility renderer, display settings (§6.4), input map (`move_left/right/up/down`), `NetClient` autoload, typed-GDScript warnings as errors. Vendor GUT (pin the version supporting 4.7) into `addons/gut/`.
- `make test-client`: `godot --headless -s addons/gut/gut_cmdln.gd -gdir=res://tests -gexit`.

**Task 6.2 — Core networking**
- `net_client.gd`, `message_router.gd`, `app_config.gd` per §6.2. Reconnect with exponential backoff (1 s → 30 s cap), drops back to the login screen on `UNAUTHENTICATED`.
- GUT tests: router decoding from the protocol fixtures, pending-request timeout.

**Task 6.3 — Login feature**
- `features/auth/login_screen`: username, password, character name + race (register mode), status label, buttons disabled while waiting. Client-side validation mirrors the server rules (the server stays authoritative).

**Task 6.4 — World, players, HUD**
- `features/world/world.tscn`: Camera2D following the local player, map bounds from `WorldSnapshot`, and simple original placeholder tiles.
- `entity_registry.gd` spawns/despawns `remote_player` instances keyed by entity id. `local_player.gd` handles prediction/reconciliation (§6.3). `remote_player.gd` handles interpolation.
- `features/hud`: virtual joystick (touch only) and a net stats label (ping from `Ping`/`Pong` every 2 s).
- GUT tests: movement vectors match `movement.json`; the interpolation buffer returns correct positions; reconciliation replays pending inputs.
- Manual check: run 2 editor instances (Debug → Run Multiple Instances = 2) and confirm both players see each other.

### Phase 7 — Exports

**Task 7.1 — Presets**
- `export_presets.cfg` with: `Web` (nothreads), `Linux`, `Windows`, `macOS`, `Android` (arm64-v8a; APK; debug keystore from the volume), `iOS` (team id from env, used on the host only). Exclude `addons/*` and `tests/*`.

**Task 7.2 — Docker exports**
- `make export-web` → `build/web/index.html`; `make web` serves it at `:8080`. Verify by playing against the docker server from Chrome **and** Safari.
- `make export-desktop` → `build/linux/`, `build/windows/`, `build/macos/` (macOS unsigned).
- `make export-android` builds `kirito/godot-android` on first use → `build/android/kirito.apk`. Install with `adb install` (host or container) and play over LAN using the Mac's IP.
- **iOS (host):** Godot editor → Export → iOS → Xcode project in `build/ios/` → Xcode → run on simulator/device → Archive → `.ipa`. Document the exact steps in `docs/development.md`.

### Phase 8 — Documentation and hardening pass

**Task 8.1 — docs/development.md**: prerequisites (§tech-stack 5), first-time setup, every `make` target, how to run 2 clients, how to test on a phone over LAN, export/iOS steps, troubleshooting (OrbStack memory settings, port conflicts, godobuf regen).
**Task 8.2 — README.md**: overview, architecture diagram, link to `docs/development.md` (no setup commands in README).
**Task 8.3 — Final verification**: walk through the Definition of Done checklist (§1), record `docker stats` and image sizes in the PR description, then run a code review and a security review over the whole diff.

## 8. Testing strategy summary

| Level | Where | Tooling | Runs via |
|---|---|---|---|
| Unit (domain, app, mappers, config) | `servers/internal/**/_test.go` | stdlib `testing`, table tests, fakes | `make test` (with `-race`) |
| Integration (postgres, redis) | `internal/adapter/**` with `//go:build integration` | real containers on the compose network, `kirito_test` DB | `make test-integration` |
| Contract (protocol Go ↔ GDScript) | `data/test_vectors/protocol` | Go writes the fixtures, GUT reads them | `make test` + `make test-client` |
| Shared rules (movement) | `data/test_vectors/movement.json` | Go and GUT both assert the same vectors | same |
| End-to-end | `servers/test/e2e` | Go bots over a real WebSocket | `make e2e` |
| Client unit | `app/tests` | GUT headless | `make test-client` |
| Manual | 2 desktop clients + web + Android | — | Definition of Done |

Coverage gate: `go test -coverprofile` combined for `internal/domain/...` and `internal/app/...` must be ≥ 80%; enforced in `make test`.

## 9. Risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| godobuf 0.7.0 targets Godot 4.6, not 4.7 | Client cannot decode messages | Spike in Task 1.3 runs **before** any client work. Fallbacks: pin Godot 4.6.x, or hand-written codec checked by the same fixtures |
| Export templates are 1.2 GB | Slow first build, disk use | Download once in a builder stage, keep release templates for needed platforms only, rely on the Docker layer cache |
| Android SDK image is large | Disk use | Separate `godot-android` image, built only on demand |
| iOS cannot be built in Docker | Not fully Docker-only | Documented host-only step. Everything else stays in Docker |
| Docker VM memory on macOS | Laptop slowdown | OrbStack, explicit limits per service, `tools`/`godot` as `run --rm` |
| WebSocket over plain `ws://` on mobile/web | Browsers block mixed content on https pages | Development uses http + ws. Production terminates TLS at a reverse proxy (later milestone) |
| Clock-driven tests become flaky | False failures | Zone logic tested through `step(dt)` with no timers; e2e uses event waits with deadlines |
| Redis licensing | Legal ambiguity for distribution | Used as an unmodified network service; Valkey is a drop-in swap via one image line |

## 10. M0 decisions in the repository

- The Compose defaults publish the game on 7777 and the Web preview on 8080. [Compose configuration](../../compose.yaml)
- The wire contract names Human, Sage and Warrior. The initial migration enforces one character per account with a unique account ID. [Race enum](../../proto/kirito/v1/protocol.proto) · [Initial schema](../../servers/migrations/00001_init.sql)
- The module is `kirito/servers`. A module rename would be a separate change to import paths. [Go module](../../servers/go.mod)
- Section 2 records the scaffold convention of a Conventional Commit per task. The M0 branch is `feat/scaffold-m0`.

Future gameplay and release questions are in the [decision checklist](2026-12-02-decision-checklist.md).

## 11. Execution order and estimates

| Phase | Depends on | Estimate |
|---|---|---|
| 0 Repo + toolchain | — | 0.5 day |
| 1 Protocol (incl. godobuf spike) | 0 | 1 day |
| 2 Server foundation | 1 | 0.5 day |
| 3 Persistence | 2 | 0.5 day |
| 4 Domain + auth | 3 | 1 day |
| 5 Real-time world + e2e | 4 | 1.5 days |
| 6 Godot client | 1 (protocol), 5 (for manual test) | 2 days |
| 7 Exports | 6 | 1 day |
| 8 Docs + hardening | all | 0.5 day |

Phases 2–5 (server) and 6.1–6.3 (client) can proceed in parallel once Phase 1 is done.

## 12. Implementation notes (deviations from this plan)

| Planned | Implemented | Why |
|---|---|---|
| godobuf in `addons/protobuf/` | `addons/godobuf/` | Folder name changed in godobuf 0.7.0 |
| `Error { message }` | `ErrorInfo { detail }` | godobuf rejects `message` as a field name; `Error` clashes with Godot's built-in `Error` type |
| — | `ERROR_CODE_INVALID_CREDENTIALS` added | Separates bad credentials from bad input |
| Registry picks the least-populated zone | Fills zones in order (first with room) | Keeps players together; spreading put two friends in different zones |
| Deltas only for moved entities | Every accepted input also marks the entity dirty | The client needs `last_input_seq` acknowledged even for "stop" |
| GUT for client tests | ~40-line headless runner (`app/tests/run_tests.gd`) | No vendored test framework; fewer moving parts |
| Reconnect with exponential backoff | Back to login screen on disconnect | YAGNI for M0; reconnect/resume is a later milestone |
| Input replay reconciliation | Snap to server when idle+acked or error > 48 px | The server applies a direction until it changes, so per-step replay does not apply |
| `VirtualJoystick` | `TouchJoystick` | Godot 4.7 ships a native class with that name |
| Postgres on host port 5432 | `POSTGRES_HOST_PORT`, default 5433 | Avoids clashing with a local Postgres |
| Fixed auth limits | `AUTH_IP_LIMIT_PER_MIN` / `AUTH_USER_LIMIT_PER_MIN` (defaults 10 / 5) | Local e2e loops need higher limits |
| Godot image ~400 MB | ~830 MB on disk | Desktop + Android templates are large; the web template is 10 MB |
| gameserver image < 25 MB | 15.5 MB binary; Docker reports 27 MB | containerd store accounting; the runtime base is distroless static |
| Android export verified | Image written, **not built yet** | Building accepts the Android SDK license, so it waits for an explicit opt-in (`ACCEPT_ANDROID_SDK_LICENSES=yes`) |

### Session behavior after the M0 fixes

The account claim identifies the owning session. On disconnect the zone drains a leave command even if movement filled the inbox. An evicted session can still collect its final position. The service holds the claim through the database save attempt and reports a failed write. A repeated leave from an older session cannot unlock the new owner. These cases have regression tests using the real zone actor. [Play tests](../../servers/internal/app/play/service_test.go) · [Zone admission and cancellation tests](../../servers/internal/app/zone/zone_test.go)

For movement, a direction change gets a new input sequence. An unacknowledged direction, including a stop, is retried after 250 ms with that same sequence. Remote players sample buffered positions 100 ms behind receipt time. When two ordered updates arrive in one millisecond the later position replaces the earlier sample. Snapshot interpolation trades a little display latency for smoother motion between updates. [Local input](../../app/features/player/local_player.gd) · [Interpolation tests](../../app/tests/test_interpolation.gd) · [Glenn Fiedler on snapshot interpolation](https://www.gafferongames.com/post/snapshot_interpolation/)

### Initial scaffold verification results (2026-12-02)

- `make test`: all packages pass with `-race`; domain + app coverage **97.4%**.
- `make lint`: 0 issues (golangci-lint v2.15 incl. depguard layer rules, buf lint).
- `make test-integration`: Postgres + Redis adapters pass.
- `make e2e`: passes **10/10** consecutive runs.
- `make test-client`: 10/10, including byte-identical protobuf encoding Go ↔ GDScript.
- `make smoke-client`: two headless Godot clients see each other move.
- Exports: Web, Linux, Windows, macOS succeeded. The Web build is served by nginx and loads in the browser.
- Resident memory with the stack idle after tests: gameserver ~51 MiB, postgres ~35 MiB, redis ~12 MiB.


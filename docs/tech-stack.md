# Tech Stack

> Status: **Accepted** · Last verified: 2026-12-02 (Go module versions from proxy.golang.org, tool versions from Homebrew, image tags from registry manifests, Godot assets from the GitHub release)
> Scope: a 2D online action RPG (zones/channels, mobs, bosses, items, companions), with an original setting and original art.
> One client codebase exports to Desktop, Android, iOS and Web. The server is authoritative.

## 1. Guiding principles

1. **Docker-first.** Everything that can run in a container does: the Go toolchain, code generators, linters, tests, the database, the cache, the game server and the Godot exports. The host machine needs only a small fixed set of tools (see §5). The host Go install is **not** used.
2. **Minimal.** Standard library first. Each dependency below exists because it removes real work. No DI framework, no ORM, no microservices, no message broker.
3. **Clean Architecture.** Dependencies point inward: `adapter → app → domain`. The domain has no I/O, and the composition root (`main.go`) wires everything by hand.
4. **Memory-conscious.** Small static binaries on distroless images, hard memory limits for every container, a tuned Go GC, bounded queues everywhere, and compact binary messages.
5. **Server authoritative.** Clients send intents. Only the server decides positions, damage, drops and currency.

## 2. Architecture overview

```
┌──────────────────────────────────┐   WebSocket (binary frames)   ┌────────────────────────────────┐
│ Client: Godot 4.7 + GDScript     │   Protobuf messages           │ Game server: Go 1.27           │
│ Desktop · Android · iOS · Web    │ ◄───────────────────────────► │ 1 zone = 1 goroutine (actor)   │
└──────────────────────────────────┘                               └───────────────┬────────────────┘
                                                                                   │
                                                          ┌────────────────────────┴───────────────┐
                                                          │ PostgreSQL 18 (durable)  Redis 8 (TTL) │
                                                          └────────────────────────────────────────┘
```

- **One port, one protocol.** WebSocket on `/ws` serves every platform, browsers included. Plain HTTP is used only for `/healthz` and `/readyz`.
- **Zones as actors.** Each zone (map + channel) is a single goroutine that owns its state exclusively and receives commands on a bounded channel. Game state needs no mutexes.
- **Small zones, no AOI yet.** Zones have a player capacity (default 20), so broadcasting to everyone in a zone is cheap. Area-of-interest culling is deferred until it is actually needed (YAGNI).

## 3. Versions (pinned)

### Client

| Component | Version | Notes |
|---|---|---|
| Godot Engine | **4.7.2-stable** (standard build, not .NET) | GDScript only, so the Web export works |
| Renderer | Compatibility (OpenGL ES 3 / WebGL 2) | Widest device coverage, smallest web build |
| godobuf (Protobuf → GDScript) | **0.7.0** | Built for Godot 4.6; **verified on 4.7.2** (byte-identical encoding with Go) |
| Client tests | built-in headless runner (`app/tests/run_tests.gd`) | No test framework dependency |

### Server and tooling (Go)

| Component | Version | Why it is needed |
|---|---|---|
| Go | **1.27.4** (`golang:1.27.4-alpine`) | Language/toolchain, used only inside Docker. Container-aware `GOMAXPROCS` |
| `github.com/coder/websocket` | **v1.8.15** | Small, context-aware WebSocket library |
| `google.golang.org/protobuf` | **v1.36.12** | Protobuf runtime |
| `github.com/jackc/pgx/v5` | **v5.13.0** | PostgreSQL driver + connection pool |
| `github.com/redis/go-redis/v9` | **v9.24.1** | Redis client (sessions, rate limiting) |
| `github.com/pressly/goose/v3` | **v3.30.2** | SQL migrations, embedded into the server binary |
| `golang.org/x/crypto` | **v0.59.0** | Argon2id password hashing |
| `github.com/google/uuid` | **v1.6.0** | Registration generates UUIDv7 in Go and inserts explicit IDs. PostgreSQL also defines UUIDv7 defaults for inserts that omit them |
| Logging | `log/slog` (stdlib) | Structured JSON logs, no dependency |
| Config | `os.Getenv` + validation (stdlib) | No config library needed |
| Tests | `testing` (stdlib) + hand-written fakes | No mocking/assertion libraries |

| Tool (in the `tools` image) | Version |
|---|---|
| buf | **1.75.0** |
| protoc-gen-go | **v1.36.12** (matches the runtime) |
| sqlc | **1.31.1** |
| golangci-lint | **v2.15.0** |
| goose CLI | **v3.30.2** |

### Infrastructure

| Component | Image | Notes |
|---|---|---|
| PostgreSQL | `postgres:18.7-alpine` | Built-in `uuidv7()`. Pin by digest after the first pull |
| Redis | `redis:8.12-alpine` | Sessions and rate limits only. `valkey/valkey` is a drop-in alternative if the AGPL/RSAL licensing is a concern |
| Server runtime | `gcr.io/distroless/static-debian13:nonroot` | No shell, non-root, roughly 2 MB base |
| Web preview | `nginx:stable-alpine` | Serves the Web export locally |
| Godot export image | `debian:trixie-slim` + Godot 4.7.2 headless + release-only export templates | Built locally (~830 MB) |
| Docker | Docker Engine 29.x + Compose v2 (with `watch`) | **OrbStack** recommended on macOS for lower RAM use |

## 4. Memory budget (local development)

| Container | Memory limit | Tuning |
|---|---|---|
| gameserver | 256 MiB | `GOMEMLIMIT=200MiB`, `GOGC=100`; bounded inbox/outbox channels; Argon2id limited to 4 concurrent hashes |
| postgres | 256 MiB | `shared_buffers=64MB`, `work_mem=4MB`, `max_connections=40`, `effective_cache_size=192MB` |
| redis | 96 MiB | `maxmemory 64mb`, `volatile-lru`, persistence off in development |
| tools / godot | not resident | Run with `docker compose run --rm` and removed on exit |
| **Total limit** | **≈ 610 MiB** | Measured idle use: ~100 MiB in total |

The game server has a 56 MiB gap between its Go runtime target and its container limit. `GOMEMLIMIT` is a soft target for memory managed by the runtime. The container also accounts for memory outside that target. When comparing a new map or login workload, record container memory for the same player count and tick rate, including the peak during login. Keep idle readings separate from loaded readings. The four 19 MiB Argon2 work areas live within the process budget. [Go garbage collector guide](https://go.dev/doc/gc-guide) · [Hasher parameters](../servers/internal/adapter/crypto/argon2id.go) · [Compose limits](../compose.yaml)

## 5. Host requirements (macOS)

| Tool | Purpose | Why it is not in Docker |
|---|---|---|
| OrbStack (or Docker Desktop) | Runs everything else | — |
| `make` (Xcode Command Line Tools) | Short commands wrapping `docker compose` | — |
| Godot 4.7.2 editor | Editing scenes and scripts | GUI editor; cannot run usefully in a Linux container on macOS |
| Xcode | Final iOS build/sign → `.ipa` | Apple toolchain runs on macOS only |

Desktop (Windows/Linux/macOS), Web and Android exports run in Docker. iOS (and macOS signing/notarization, if needed) are the only host-side build steps.

## 6. Repository layout

```
kirito-compact/
├── app/            # Godot client (feature-based)
├── servers/        # Go module: cmd/gameserver + internal/{domain,app,adapter}
├── proto/          # Protobuf contract (single source of truth for messages)
├── data/           # Game content as JSON (maps, later items/skills/mobs)
├── docker/         # tools, godot and nginx images/config
├── compose.yaml    # Local stack
├── Makefile        # The only entry point developers need
└── docs/           # development, tech stack, milestone plans and game design
```

Full details, including every file in the first milestone, are in [plans/2026-12-02-codebase-scaffold.md](plans/2026-12-02-codebase-scaffold.md).

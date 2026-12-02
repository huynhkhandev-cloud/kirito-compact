# Kirito

A 2D online action RPG with an original setting: zones, real-time movement, and (in later milestones) mobs, bosses, items and companions.
One Godot client exports to Desktop, Android, iOS and Web. A Go server is authoritative for every outcome.

## Architecture

```
Godot 4.7 client (GDScript)  ──WebSocket + Protobuf──►  Go 1.27 game server  ──►  PostgreSQL 18 / Redis 8
Desktop · Android · iOS · Web                           1 zone = 1 goroutine
```

- **Server** (`servers/`): Clean Architecture. `domain` (pure rules) ← `app` (use cases, zone actor) ← `adapter` (WebSocket, Postgres, Redis, Argon2id) ← `cmd/gameserver` (wiring). Import rules are enforced by the linter.
- **Client** (`app/`): `core/` (networking, config), `features/` (auth, world, player, hud), `shared/` (rules mirrored from the server).
- **Contract** (`proto/`): one Protobuf schema generates both the Go and GDScript code. Shared test vectors keep both sides byte-for-byte compatible.

## Status

Milestone 0, "two players see each other", is done: register/login, enter a map zone, move with client prediction and server reconciliation, and see other players in real time.

## Security

Argon2id password hashing with bounded memory, rate-limited auth, hashed session tokens, origin allow-list and frame/message limits on WebSockets, and non-root, read-only, capability-free containers.

## Documentation

- [docs/development.md](docs/development.md): setup, commands, testing, exports
- [docs/tech-stack.md](docs/tech-stack.md): technology choices and pinned versions
- [docs/game-design/](docs/game-design/README.md): game design for the full feature set (world, combat, items, quests, social, companions, live-ops)
- [docs/plans/](docs/plans/): implementation plans, including the [feature roadmap](docs/plans/2026-12-02-feature-roadmap.md) for milestones 1–8

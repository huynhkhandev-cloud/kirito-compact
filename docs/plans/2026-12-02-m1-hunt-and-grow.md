# Plan: Milestone 1 — "Hunt and grow" (combat core)

> Status: **Approved** (2026-12-02). Ready to implement; next plan: [M2](2026-12-02-m2-gear-up.md)
> Created: 2026-12-02
> Roadmap entry: [2026-12-02-feature-roadmap.md §4 M1](2026-12-02-feature-roadmap.md#m1--hunt-and-grow-combat-core--3-weeks)
> Design sources: [01 World](../game-design/01-world-and-maps.md), [02 Progression](../game-design/02-characters-and-progression.md), [03 Combat](../game-design/03-combat-and-skills.md), [08 §1, §7](../game-design/08-liveops-and-meta.md)
> Baseline code: commit `f22a9e7` (M0 + QA fixes)
> Language of code, comments, commits and docs: English

## 1. Goal

> A new player spawns in their race village, walks through portals to a shared field, fights mobs with a basic
> attack, gains Power and Potential, trains a stat, can be downed by a mob and returns to their village.
> A second player in the same zone sees the same mob HP, deaths and respawns.

### Definition of Done

- [ ] `make e2e` scenario `TestM1HuntAndGrow` passes 10 runs in a row. A bot:
  1. registers a Human in map 1;
  2. walks through portals 1 → 4 → 5 → 4;
  3. kills 10 mobs on map 4, with Power and Potential rising in `StatsChanged`;
  4. continues hunting until the quoted ×10 cost is affordable, then trains ATK ×10 and sees the exact quote from [02 §3](../game-design/02-characters-and-progression.md#spending-training) applied;
  5. lets an aggressive mob down it;
  6. revives in map 1 with 30% HP.
- [ ] `TestM1SharedMobView`: two bots in one zone receive the same `Damage` and `Death` events for one mob in the same order, with the same `hp_pct` values.
- [ ] `TestM1TransferFullZone` (the [01 §4](../game-design/01-world-and-maps.md#4-portals-and-map-transfer) acceptance test):
  1. a player uses a portal into a full destination and stays put, with the same coordinates on both clients;
  2. one place frees up and the retry succeeds;
  3. a reconnect loads the destination;
  4. at every step only one zone accepts that character's movement.
- [ ] Upgrade test: a database populated by M0 (characters at map 1) migrates to `00002` and every character loads with race-based HP/EP at full health, not downed.
- [ ] Compatibility matrix (§10) is recorded in this plan with results.
- [ ] Go and GDScript pass the same vectors: `movement.json` (unchanged), `combat.json`, `gain.json`, `training.json`.
- [ ] `BenchmarkZoneTickCombat` (20 players + 40 mobs, all fighting) is under 1 ms/op on the reference run. The run's parameters are recorded as in [roadmap §6](2026-12-02-feature-roadmap.md#6-testing-strategy-additions-to-m0).
- [ ] `make lint` reports 0 issues; `make test` passes with coverage ≥ 80% overall and 100% on new `domain` packages; `make test-client` and `make smoke-client` pass.
- [ ] Desktop and Web builds: target, attack, damage numbers, HP/EP bars, training panel, downed dialog, portal fade and zone picker all work in a manual playtest. The checklist is in §9.4.
- [ ] `/metrics` is reachable only on the internal port and shows the zone tick histogram.
- [ ] `docs/development.md` lists the new make targets and env vars; `docs/tech-stack.md` lists the new dependency.

## 2. Scope

### In scope

Handshake (`Hello`) · entity kinds · mobs with spawn, AI, attack and respawn · basic attack per race · damage, crit and floor · Power/Potential gains ·
training (×1/×10/×100) · HP/EP regeneration and meditation · downed state and village revive · revisioned 60 s checkpoints ·
portals, map transfer with reservation, zone list and zone switch · `min_power` gates · maps 1–5 · per-race starting village ·
per-session combat rate limit · Prometheus metrics on the internal port · combat benchmark · `cmd/balancesim` · client UI for all of the above.

### Deferred, with reasons

| Item | Design doc | Moved to | Why |
|---|---|---|---|
| Revive here (1 Gem) | 02 §4 | M2 | Gems do not exist before `00003_items.sql`. M1 offers village revive only |
| Flying EP cost and gravity | 01 §3 | M6 (needs its own vectors) | Changes the shared movement rule and client prediction. M1 keeps free 2D movement, so `movement.json` stays unchanged |
| Content hash download | 08 §1 | M3 | Nothing localizable ships before quests and dialogue. `content_hash` is sent but ignored |
| Skills other than the basic attack, skill bar | 03 §4–5 | M3 | Needs Skill Books (items) |
| Drops and kill credit | 03 §8–9 | M2 | Needs items. M1 grants gains per hit only |
| Training Ground, Focus Training | 02 §5 | M5 | [M5 D24](2026-12-02-m5-clans-and-routine.md#3-decisions-made-in-this-plan), decided in the [checklist](2026-12-02-decision-checklist.md#m3-quests-and-travel) |
| Effects (stun, shield, …), PvP | 03 §6, §10 | M6 | Shield absorption is still coded and vector-tested in `domain/combat`, so the formula is fixed early |

## 3. Decisions made in this plan

These resolve conflicts or gaps found while reviewing the design docs against the code. Each one updates the named doc in task L3.

| # | Decision | Reason |
|---|---|---|
| D1 | **Minimum damage of 1** for an unshielded hit that lands: `reduced = max(1, variance − def, variance × 50 / 1000)` | A landed starter hit (15 vs 20 DEF) deals 1 damage in the shared PvE vector. [Damage model](../game-design/03-combat-and-skills.md#2-damage-model-integer) |
| D2 | The zone owns live HP, EP, Power, Potential and base stats. `TrainStat` is a zone command. Persistence goes through checkpoints only | One writer for progression. No DB transaction on the hot path. Potential is not an economy currency, so no ledger is needed |
| D3 | Checkpoints carry `save_rev` (uint64, +1 per snapshot). The `UPDATE ... WHERE save_rev < $rev` only applies newer data. On login, revisions continue from the stored value | [02 §6](../game-design/02-characters-and-progression.md#6-persistence) out-of-order write rule |
| D4 | Location moves into the checkpoint. `SaveLocation` is removed and leave/transfer write one checkpoint with the same revision rule | One versioned write path, so a late cleanup from the source zone cannot overwrite a transfer (01 §4 step 3) |
| D5 | Zone entities are keyed by `EntityID`. Players keep an index `SessionID → EntityID`, and mobs have no session | Today `entities map[SessionID]entity` cannot hold mobs |
| D6 | Map layout: 1 Human village (the existing "Starter Village", renamed **Dawnbrook**), 2 Sage village **Mistveil**, 3 Warrior village **Ironhollow**, 4 field **Greenreach**, 5 hub **Crossroads**. Villages 1–3 each link to field 4; field 4 links to hub 5 | Existing characters saved on map 1 stay valid. The DoD route 1 → 4 → 5 → 4 crosses 3 portals |
| D7 | New characters start in their race village (`races.json: village_map`). The play service's `startMap` becomes the fallback for unknown saved maps only | [01 §1](../game-design/01-world-and-maps.md#1-player-facing-rules) |
| D8 | **Handshake compatibility.** `Hello` is optional while `MIN_PROTOCOL=0`. A first frame without `Hello` counts as protocol 0 (M0 client). When `MIN_PROTOCOL>0`, a legacy first frame gets `ErrorInfo{ERROR_CODE_UPDATE_REQUIRED, detail: <store url>}` and the connection closes | M0 clients already display `ErrorInfo`; they cannot decode `UpdateRequired`. New clients send `Hello` and get `HelloResult` or `UpdateRequired` ([roadmap §3.1](2026-12-02-feature-roadmap.md#31-protocol-field-ranges)). A protocol-0 session gets **legacy mapping**: no new messages, no new fields, players only (mobs omitted), because it is not yet verified that the M0 godobuf decoder skips unknown fields (A1 checks this) |
| D9 | One RNG per zone: `math/rand/v2` PCG, seeded from `crypto/rand` at zone start. Domain functions take explicit draws, not a source | Test vectors record the variance draw and crit draw separately ([03 §2](../game-design/03-combat-and-skills.md#2-damage-model-integer)) |
| D10 | Gains count **HP actually removed** (overkill capped) | [03 §2](../game-design/03-combat-and-skills.md#2-damage-model-integer) fixture note |
| D11 | Metrics use `github.com/prometheus/client_golang` on `INTERNAL_ADDR` (default `:9090`). The port is not published in compose | [08 §7](../game-design/08-liveops-and-meta.md#7-telemetry-and-operations) |
| D12 | The combat rate limit is a token bucket of 20/s, burst 5, per session. It is checked before a command enters the zone inbox and comes on top of the existing 60 msg/s cap. Over the limit, the client gets `RATE_LIMITED` and stays connected | [README §5](../game-design/README.md#5-cross-cutting-rules-for-every-feature) |
| D13 | Remote players are not shown as "downed" through a new message. `EntityState.hp_pct = 0` plus `CombatEvent.death` carries it | Fewer messages; one rule for players and mobs |
| D14 | **Touch attack input.** The attack button has hold-to-repeat and a persistent **Auto** toggle (off by default). Either mode stops on: releasing the button (hold mode), turning Auto off, target death or despawn, the target moving beyond skill range + 48 px, the app losing focus (`NOTIFICATION_APPLICATION_FOCUS_OUT`), any transfer (portal, zone switch, revive, which also clears the target), being downed, and opening a modal window (dialogue, shop, storage, trade). Moving does not stop it, and there is no auto-chase. Stopping drops only the client's queued next request; a request already sent is settled by the server cooldown. Entities keep pass-through movement (no collisions) in v1 | [03 §13 proposal](../game-design/03-combat-and-skills.md#13-open-questions); client-only, so the server rules and cooldown checks stay as they are. Decided in the [checklist](2026-12-02-decision-checklist.md#m1-combat-and-protocol) |
| D15 | **Schema layout rules.** v1 keeps **one schema file**, `proto/kirito/v1/protocol.proto`, with comment headers per field range. No `import` of other `.proto` files: godobuf 0.7.0 resolves an import relative to the importing file's folder (`parser.gd`, candidate paths), while buf resolves it from the module root, so no single path works for both. No proto3 `optional` on scalars: godobuf setters do not mark a scalar as filled, so an explicit 0 is never encoded and `has_x()` is always true. Where "absent" must differ from 0, use a one-field wrapper message (`U32Value`, `U64Value`), whose presence godobuf tracks. Every other scalar treats 0 as its default. The M0 decoder skips unknown fields (`skip_unknown_field` in the generated runtime); legacy mapping (D8) stays as designed | Read from the vendored godobuf 0.7.0 source in `app/addons/godobuf`; A1 turns into a regression fixture instead of a spike. Decided in the [checklist](2026-12-02-decision-checklist.md#m1-combat-and-protocol) |
| D16 | **Uncertain transfer commit.** The `characters` row (`map_id`, `save_rev`) is the authority. While a commit result is unknown, neither the frozen source entity nor the destination's committing reservation accepts movement, and the session epoch does not advance. The coordinator re-reads the row with backoff for up to 30 s: `save_rev = rev + 1` means committed (destination `Commit`, source `Retire`); `save_rev = rev` means rolled back (destination `Cancel`, source unfreezes). If the row cannot be read within 30 s, the session is closed, the destination slot is released and the source entity is removed without a checkpoint; the reconnect loads from the row. At every moment at most one zone accepts movement for the character | Closes the transfer question with one rule and a bounded wait. Decided in the [checklist](2026-12-02-decision-checklist.md#m1-combat-and-protocol) |

## 4. Content and data files

All files are loaded by `adapter/content.LoadBundle(dir)`, which runs every validation and returns one immutable `content.Bundle`.
A loader test reads the real `data/` directory, so broken content fails `make test`.

### 4.1 `data/races.json`

```jsonc
{ "races": [
  { "id": 1, "key": "human",   "village_map": 1, "base": { "hp": 200, "ep": 100, "atk": 15, "def": 0, "crit": 0 },
    "potential_bonus": 100, "ep_regen_bonus": 0,   "crit_dmg_bonus": 0,   "basic_skill": 1 },
  { "id": 2, "key": "sage",    "village_map": 2, "base": { "hp": 180, "ep": 160, "atk": 12, "def": 0, "crit": 0 },
    "potential_bonus": 0,   "ep_regen_bonus": 500, "crit_dmg_bonus": 0,   "basic_skill": 2 },
  { "id": 3, "key": "warrior", "village_map": 3, "base": { "hp": 240, "ep": 80,  "atk": 18, "def": 0, "crit": 0 },
    "potential_bonus": 0,   "ep_regen_bonus": 0,   "crit_dmg_bonus": 250, "basic_skill": 3 }
] }
```

Bonuses are in ‰. The validator checks that every race in `domain/character` has exactly one entry and that `village_map` exists.

### 4.2 `data/skills.json` (M1 subset: basic attacks only)

| id | race | name_key | kind | range px | power ‰ | cooldown ms | EP |
|---|---|---|---|---|---|---|---|
| 1 | human | `skill.palm_strike` | melee | 80 | 1000 | 500 | 0 |
| 2 | sage | `skill.thorn_bolt` | projectile (instant in M1) | 260 | 850 | 500 | 0 |
| 3 | warrior | `skill.crushing_blow` | melee | 80 | 1150 | 500 | 0 |

The fields follow [03 §4](../game-design/03-combat-and-skills.md#4-skill-data); M1 ignores `effects` and `learn`. Thorn Bolt resolves on the cast tick in M1. Travel time is added together with the projectile system in M3.

### 4.3 `data/mobs.json`

Three original mobs for Greenreach (map 4), plus a passive training mob placed in every village:

| id | name_key | power | hp | atk | def | speed | aggro | leash | reward ‰ | respawn s |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | `mob.straw_dummy` | 100 | 120 | 0 | 0 | 0 | 0 | 0 | 800 | 5 |
| 2 | `mob.meadow_hopper` | 800 | 300 | 8 | 1 | 120 | 0 | 400 | 1000 | 8 |
| 3 | `mob.thornback_boar` | 3000 | 900 | 22 | 4 | 150 | 0 | 500 | 1100 | 10 |
| 4 | `mob.dusk_wisp` (aggressive, used by the downed test) | 6000 | 700 | 60 | 2 | 160 | 220 | 600 | 1200 | 15 |

With zero starting Potential, ten kills cannot fund the initial ATK ×10 quote under these values. The highest possible gain per full-health kill is the boar’s `900 × 1.100 × 1.100 = 1,089` Human Potential, before weak-mob penalties and per-hit rounding. Ten such kills give at most 10,890 against a cost of 19,500. The e2e bot checks the first ten kills, follows its live balance until it can afford the quote and records the total kill count. The shared training fixture covers the exact 19,499 and 19,500 boundaries independently.

Attack range, cooldown and power use the shape in [03 §8](../game-design/03-combat-and-skills.md#8-mobs). The balance pass (task K2) may change any number; the e2e test reads values from the bundle, not from constants.

### 4.4 `data/balance.json`

```jsonc
{
  "training": {
    "hp":   { "step": 20, "a": 1000, "b": 1 },      // cost(v) = a + b·v
    "ep":   { "step": 20, "a": 1000, "b": 1 },
    "atk":  { "step": 1,  "a": 0,    "b": 100 },
    "def":  { "step": 1,  "a": 500,  "b": 500 },    // 500·(v+1)
    "crit": { "step": 10, "base": 10000000, "growth": 5, "cap": 100 }
  },
  "combat": { "variance_min": 950, "variance_max": 1050, "floor_permille": 50, "min_damage": 1,
              "crit_dmg_default": 1500, "crit_cap": 500, "range_slack_px": 48 },
  "gain":   { "weak_mob_divisor": 4, "level_factor_min": 100 },
  "regen":  { "delay_ms": 5000, "permille_per_s": 10, "meditate_permille_per_s": 30 },
  "revive": { "village_hp_permille": 300 },
  "checkpoint_s": 60,
  "ranks": [ { "key": "novice_1", "power": 0 }, { "key": "novice_2", "power": 2000 }, "..." ]
}
```

The validator checks ranks are strictly ascending, every `step > 0`, `crit_cap ≤ 1000`, and `variance_min ≤ variance_max`.

### 4.5 `data/maps.json` (extended)

The format follows [01 §2](../game-design/01-world-and-maps.md#2-map-definition-data). New fields are optional so an M0-style entry still loads.
M1 reads `name`, `name_key`, `kind`, `min_power`, `portals`, `spawns`, and `ground_y` (used only to place spawn areas).
Rules:
- Portals link both ways.
- Spawn areas and portal rectangles lie inside the map.
- The mob IDs in `spawns` exist.
- Total spawned mobs per zone are ≤ 40 (the benchmark budget).

### 4.6 Test vectors (`data/test_vectors/`)

| File | Each case | Must include |
|---|---|---|
| `combat.json` | atk, skill_power, def, crit, crit_dmg, pvp_scale, shield, variance_draw, crit_draw → final, absorbed, hp_damage | The [03 §2 fixture](../game-design/03-combat-and-skills.md#2-damage-model-integer) (150 / 225 / 112 / 72); the starter case returning 1 (D1); the crit cap; huge int64 values without overflow |
| `gain.json` | damage_removed, mob_power, player_power, reward, potential_bonus → power_gain, potential_gain | Equal tier; the weak-mob factor; the `level_factor_min` floor; the Human bonus |
| `training.json` | stat, base value, times, potential → ok, cost, new value, potential left | The 19,500 / 19,499 ATK pair from [02 §3](../game-design/02-characters-and-progression.md#spending-training); a crit batch crossing the cap (rejected); a huge HP batch (no overflow) |

## 5. Protocol changes (`proto/kirito/v1/protocol.proto`)

Task A1 first checks whether godobuf 0.7.0 handles `import`. If it does, new types may go into `world.proto`, `combat.proto` and `session.proto`. If it does not, they stay in one file with section comments.
No existing field changes number or type.

```proto
// ClientMessage.payload additions
Hello        hello        = 100;  // optional first frame (D8)
UsePortal    use_portal   = 20;
SwitchZone   switch_zone  = 21;
ZoneListRequest zone_list = 22;
UseSkill     use_skill    = 30;
TrainStat    train_stat   = 31;
Meditate     meditate     = 32;
Revive       revive       = 33;

// ServerMessage.payload additions
HelloResult    hello_result    = 100;
UpdateRequired update_required = 101;
ZoneListResult zone_list       = 20;
CharacterInfo  character_info  = 30;   // sent after WorldSnapshot and on revive
StatsChanged   stats_changed   = 31;   // own character only
Downed         downed          = 32;   // own character only: revive options

message Hello { uint32 protocol = 1; string client_version = 2; Platform platform = 3; string content_hash = 4; string locale = 5; }
message HelloResult { uint32 protocol = 1; uint32 server_time_ms = 2; }
message UpdateRequired { uint32 min_protocol = 1; string store_url = 2; }
message UsePortal { uint32 portal_id = 1; uint32 request_id = 2; }
message SwitchZone { uint32 zone = 1; uint32 request_id = 2; }
message ZoneListRequest {}
message ZoneInfo { uint32 zone = 1; uint32 players = 2; uint32 capacity = 3; }
message ZoneListResult { uint32 map_id = 1; repeated ZoneInfo zones = 2; }
message UseSkill { uint32 skill_id = 1; uint32 target_id = 2; sint32 aim_x = 3; sint32 aim_y = 4; }
message TrainStat { Stat stat = 1; uint32 times = 2; }
message Meditate { bool on = 1; }
message Revive { ReviveMode mode = 1; }
message CharacterInfo { Race race = 1; uint64 power = 2; uint64 potential = 3; string rank = 4;
                        Stats base = 5; Stats derived = 6; uint64 hp = 7; uint64 ep = 8; }
message Stats { uint64 hp_max = 1; uint64 ep_max = 2; uint64 atk = 3; uint64 def = 4; uint32 crit = 5; uint32 crit_dmg = 6; uint32 speed = 7; }
message StatsChanged { uint64 power = 1; uint64 potential = 2; string rank = 3;   // always the full set (D15)
                       Stats base = 4; Stats derived = 5; uint64 hp = 6; uint64 ep = 7; }
message U32Value { uint32 v = 1; }   // presence wrappers (D15)
message U64Value { uint64 v = 1; }
message Downed { uint32 by_id = 1; repeated ReviveMode options = 2; }

// Extensions of existing messages (new field numbers only)
// EntitySpawned: EntityKind kind = 6; uint32 template_id = 7; uint32 hp_pct = 8; string rank = 9;
// EntityState:   U32Value hp_pct = 4;             // wrapper (D15): absent = unchanged, v = 0 = downed
// StateDelta:    repeated CombatEvent combat = 4;
message CombatEvent { oneof event {
  Cast cast = 1; Damage damage = 2; Death death = 3; Respawn respawn = 4; } }
message Cast    { uint32 caster = 1; uint32 skill = 2; uint32 target = 3; uint32 cooldown_end_tick = 4; }
message Damage  { uint32 source = 1; uint32 target = 2; uint64 amount = 3; bool crit = 4; uint32 hp_pct = 5; }
message Death   { uint32 id = 1; uint32 killer = 2; }
message Respawn { uint32 id = 1; sint32 x = 2; sint32 y = 3; }

enum EntityKind { ENTITY_KIND_UNSPECIFIED = 0; ENTITY_KIND_PLAYER = 1; ENTITY_KIND_MOB = 2; ENTITY_KIND_NPC = 3; }
enum Stat { STAT_UNSPECIFIED = 0; STAT_HP_MAX = 1; STAT_EP_MAX = 2; STAT_ATK = 3; STAT_DEF = 4; STAT_CRIT = 5; }
enum ReviveMode { REVIVE_MODE_UNSPECIFIED = 0; REVIVE_MODE_VILLAGE = 1; REVIVE_MODE_HERE = 2; }
enum Platform { PLATFORM_UNSPECIFIED = 0; PLATFORM_DESKTOP = 1; PLATFORM_ANDROID = 2; PLATFORM_IOS = 3; PLATFORM_WEB = 4; }
// ErrorCode additions (each with the ERROR_CODE_ prefix): UPDATE_REQUIRED = 9; ON_COOLDOWN = 10; OUT_OF_RANGE = 11; INVALID_TARGET = 12;
//   NOT_ENOUGH_POTENTIAL = 13; POWER_TOO_LOW = 14; DOWNED = 15; TRANSFER_IN_PROGRESS = 16; TRAINING_CAP = 17;
```

Notes:
- `uint64` replaces the design doc's int64 on the wire because values are never negative. Go domain types stay `int64` and are checked to be ≥ 0 at the mapper.
- `Cast` is broadcast; failed casts are answered only to the caster with `ErrorInfo` (`ON_COOLDOWN`, `OUT_OF_RANGE`, `INVALID_TARGET`, `DOWNED`).
- Godot names to avoid: `message`, `Error` (known godobuf limits). Names were checked against these limits above.
- New fixtures in `data/test_vectors/protocol/`: `client_hello.bin`, `client_use_skill.bin`, `server_delta_combat.bin`, `server_character_info.bin`. The M0 fixtures stay and must still decode (§10).

## 6. Server design

### 6.1 Domain (pure, 100% coverage)

| Package | New code |
|---|---|
| `domain/stats` | `Base`, `Mods`, `Stats`, `Compute(raceBonus, base, mods) Stats`. Saturating int64 math with caps (crit ≤ cap) |
| `domain/combat` | `Hit{Atk, SkillPower, Def, Crit, CritDmg, PvPScale, Shield}`, `Draws{Variance, Crit}`, `Resolve(Hit, Draws, Rules) Outcome{Final, Absorbed, Crit}`, `ApplyToHP(hp, final) (newHP, removed)` |
| `domain/progression` | `Gain(removed, mobPower, playerPower, reward, bonus, Rules) (power, potential)`, `TrainQuote(stat, base, times, Rules) (cost, newBase, error)` using a closed-form sum, `RankFor(power, ranks)`, `Regen(hp, hpMax, permillePerS, dtMs)` |
| `domain/world` | `Rect`, `Portal{ID, Rect, ToMap, ToPortal, Exit}`, `MapDef` gains `Kind`, `MinPower`, `Portals`, `Spawns`. `Validate` stays backward compatible. `Distance2(a, b)` for range checks without `sqrt` |
| `domain/character` | `Character` gains `Progress{Power, Potential, Base stats.Base, HP, EP, SaveRev}`. `NewForRace(race, races) Character` seeds the base stats |

Rules (`combat.Rules`, `progression.Rules`) are plain structs built from `balance.json` by the content adapter. The domain does not read files.

### 6.2 Zone actor refactor (`app/zone`)

File plan (each under 400 lines):

| File | Content |
|---|---|
| `zone.go` | Struct, `Run`, public API (`Join`, `Leave`, `Move`, `UseSkill`, `Train`, `Meditate`, `Revive`, `Reserve`, `Commit`, `Cancel`, `Handoff`) |
| `entities.go` | `entity` (shared fields + `kind`), `player` and `mob` parts, `bySession` index, `order` slice for deterministic iteration (D5) |
| `commands.go` | Existing join/leave/move plus the new command types |
| `tick.go` | Tick pipeline (below) and broadcasts |
| `combat.go` | Skill validation, hit resolution, death, gains, `Downed` |
| `mob_ai.go` | Spawner and the Idle → Chase → Attack → Return → Dead state machine; threat table |
| `regen.go` | Regeneration and meditation |
| `transfer.go` | Reservations and handoff (§6.4) |
| `checkpoint.go` | Revisioned snapshots sent to the `Saver` port |

**Tick pipeline**, in fixed order for determinism:

1. Apply queued commands (already done by `Run` between ticks).
2. Move players (`world.Step`, unchanged).
3. Mob AI: pick a target, move, start attacks.
4. Resolve due attacks: players first in `order`, then mobs in spawn order.
5. Deaths, then respawn timers.
6. Regeneration.
7. Every `checkpoint_s`: enqueue checkpoints for players that changed.
8. On a broadcast tick: build one `Delta` with dirty positions, `hp_pct` changes and the combat events gathered since the last broadcast, then send it.

**Ports added to `app/zone`:**
```go
type Saver interface { Save(cp Checkpoint) }          // non-blocking; adapter queues and writes with save_rev
type Clock  interface { NowMs() int64 }               // tests use a fake
type Rules  struct { Combat combat.Rules; Prog progression.Rules; Skills map[uint16]Skill; Mobs map[uint16]MobDef }
```

`Saver` is implemented in `app/play` by a single save worker goroutine with a bounded queue that coalesces by character (only the newest revision per character is kept).
It calls `CharacterRepo.SaveCheckpoint`. On a full queue it keeps the newest and counts a metric. It never blocks the zone.

### 6.3 Combat flow inside the zone

`UseSkill` validation order:
1. The caster is alive.
2. The skill is the race's basic skill (M1).
3. The cooldown has ended (`tick ≥ readyTick`).
4. The target exists, is a mob and is alive.
5. `Distance2 ≤ (range + range_slack)²`.

If any check fails, the caster alone gets `ErrorInfo`. If all pass, the zone:
- emits `Cast`;
- resolves the hit with the zone RNG draws (D9);
- applies `ApplyToHP` and emits `Damage`;
- calls `progression.Gain` on HP removed (D10) and sends `StatsChanged` to the caster (Power, Potential, rank when it changes);
- adds threat to the mob, which wakes it if it was idle.

On mob death it emits `Death` and starts the respawn timer.

Mob attacks use the same `combat.Resolve` with the mob as attacker. A player at 0 HP becomes downed:
- `Death` is broadcast;
- `Downed{options:[VILLAGE]}` goes to that player;
- moves and casts are rejected with `DOWNED`;
- mobs drop the player from threat.

`Revive{VILLAGE}` runs a transfer to the race village (§6.4) with HP set to `village_hp_permille`.

### 6.4 Transfers (portal, zone switch, village revive)

The flow implements [01 §4](../game-design/01-world-and-maps.md#4-portals-and-map-transfer) as a two-phase move coordinated by `play.Service.Transfer`:

```
source zone                    play.Service.Transfer                   destination zone
  UsePortal ──validate overlap, gate, not downed──►
  freeze entity (inputs ignored), reply Handoff{char snapshot, rev+1}
                                  ── Reserve(sid, ttl 5 s) ──────────────►  slot held (counts toward capacity)
                                  ◄─ ok | ZONE_FULL ─────────────────────
                    fail: Cancel(source) → unfreeze, ErrorInfo
                                  Promote reservation, then SaveCheckpoint(map, exit, rev+1)
                    confirmed rollback: Cancel(dest), Cancel(source)
                    unknown result: keep frozen, resolve saved revision
                                  ── Commit(sid, char, outbox) ──────────►  entity active, Snapshot sent
  Retire(sid) ◄────────────────── remove entity, broadcast Despawned
                                  Presence updated (zone, entity id, epoch+1)
```

- **Idempotency:** `request_id` is stored per session. A repeated `UsePortal` with the same ID while in flight returns `TRANSFER_IN_PROGRESS`; after completion it is a no-op.
- **Movement binding:** `Presence` gets an `epoch`. Session commands carry the epoch, and a zone ignores commands whose epoch does not match its own membership record. A delayed move for the old zone cannot move the new entity.
- **Account lock:** the ISSUE-001 lock in `play.Service` is held for the whole transfer. `LeaveWorld` during a transfer waits for it to finish, then leaves from wherever the player ended up.
- **Reservation expiry:** a 5 s lease covers the initial hold. Before the location write, promote the hold to a committing reservation on the destination actor. If expiry won, unfreeze the source before any location write. If promotion won, count the slot toward capacity until the coordinator resolves the write. On a lost commit reply, read the authoritative location and revision after the transaction resolves. A committed destination resumes there, including on reconnect. A confirmed rollback releases the slot and resumes the source. Test expiry just before promotion and a DB commit whose acknowledgement arrives after 5 s.
- **Zone switch:** the same flow with the same map, plus a 5 s cooldown and a "not in combat" check (no damage dealt or taken in 5 s).

### 6.5 Play service and session

- `play.Service`: `EnterWorld` loads `Progress`, seeds missing values (D7) and passes `content.Bundle` rules to zones. New methods: `Transfer`, `UseSkill`, `Train`, `Meditate`, `Revive`, `ZoneList`.
- `ws.session`:
  - **Handshake state:** `stateAwaitHello` falls through to `stateAwaitAuth` for legacy frames (D8).
  - **New handlers:** each new payload is mapped in its own file (`mapper_combat.go`, `mapper_world.go`) so `session.go` stays small.
  - **Rate limits:** a combat token bucket (D12).
  - **On world entry:** `CharacterInfo` is sent right after `WorldSnapshot`.
- `ws.mapper`: maps new events and errors (cooldown → `ON_COOLDOWN`, …). Unknown errors still map to `INTERNAL`.

### 6.6 Persistence (`00002_progression.sql`)

```sql
-- +goose Up
ALTER TABLE characters
  ADD COLUMN power     bigint  NOT NULL DEFAULT 0 CHECK (power >= 0),
  ADD COLUMN potential bigint  NOT NULL DEFAULT 0 CHECK (potential >= 0),
  ADD COLUMN base_hp   bigint  NOT NULL DEFAULT 0,
  ADD COLUMN base_ep   bigint  NOT NULL DEFAULT 0,
  ADD COLUMN base_atk  bigint  NOT NULL DEFAULT 0,
  ADD COLUMN base_def  bigint  NOT NULL DEFAULT 0,
  ADD COLUMN base_crit integer NOT NULL DEFAULT 0,
  ADD COLUMN hp        bigint  NOT NULL DEFAULT 0,
  ADD COLUMN ep        bigint  NOT NULL DEFAULT 0,
  ADD COLUMN save_rev  bigint  NOT NULL DEFAULT 0;
-- Backfill M0 characters with the M1 starting values (one-time seed; later tuning of races.json does not touch existing rows).
UPDATE characters SET
  base_hp  = CASE race WHEN 1 THEN 200 WHEN 2 THEN 180 ELSE 240 END,
  base_ep  = CASE race WHEN 1 THEN 100 WHEN 2 THEN 160 ELSE 80 END,
  base_atk = CASE race WHEN 1 THEN 15  WHEN 2 THEN 12  ELSE 18 END;
UPDATE characters SET hp = base_hp, ep = base_ep;
ALTER TABLE characters ADD CONSTRAINT characters_base_hp_pos CHECK (base_hp > 0);
CREATE INDEX characters_power_idx ON characters (power DESC);
-- +goose Down
DROP INDEX characters_power_idx;
ALTER TABLE characters DROP CONSTRAINT characters_base_hp_pos,
  DROP COLUMN power, DROP COLUMN potential, DROP COLUMN base_hp, DROP COLUMN base_ep, DROP COLUMN base_atk,
  DROP COLUMN base_def, DROP COLUMN base_crit, DROP COLUMN hp, DROP COLUMN ep, DROP COLUMN save_rev;
```

A test (task D2) checks that the SQL seed values equal `races.json`, so a later edit to one cannot silently drift from the other while M1 is the current version.

Queries (sqlc):
- `CreateCharacter` gains the progression columns.
- `GetCharacterByAccount` returns them.
- New `SaveCheckpoint`:
  ```sql
  UPDATE characters SET map_id=$2, pos_x=$3, pos_y=$4, power=$5, potential=$6, base_hp=$7, base_ep=$8,
    base_atk=$9, base_def=$10, base_crit=$11, hp=$12, ep=$13, save_rev=$14, updated_at=now()
  WHERE id=$1 AND save_rev < $14;
  ```
  Zero rows affected means the save is stale; it is ignored and counted.
- `UpdateCharacterLocation` is deleted (D4).

A downed character's checkpoint stores `hp = 0`. On login, a character with `hp = 0` respawns in its village with `village_hp_permille`, so a disconnect cannot be used to dodge the downed state or to stay stuck in it.

### 6.7 Metrics (internal port)

`adapter/metrics` registers metrics and serves `/metrics` on `INTERNAL_ADDR`. Zones get a small `zone.Metrics` port (no Prometheus import in `app`).

| Metric | Type | Labels |
|---|---|---|
| `kirito_zone_tick_seconds` | histogram, buckets 0.00025 / 0.0005 / 0.001 / 0.002 / 0.005 / 0.01 | `map` |
| `kirito_zone_inbox_wait_seconds` | histogram | `map` |
| `kirito_zone_players`, `kirito_zone_mobs_alive` | gauge | `map`, `zone` |
| `kirito_commands_total` | counter | `class` (move / combat / train / transfer), `outcome` (ok / rejected / dropped) |
| `kirito_session_evictions_total` | counter | `reason` |
| `kirito_checkpoint_writes_total` | counter | `outcome` (ok / stale / error) |
| `kirito_checkpoint_age_seconds` | gauge | — (age of the oldest unsaved change) |
| `kirito_logins_total` | counter | `outcome` |

There are no character IDs in labels ([08 §7](../game-design/08-liveops-and-meta.md#7-telemetry-and-operations)). Compose does not publish port 9090; a compose test asserts this.

### 6.8 `cmd/balancesim`

A CLI that uses the domain packages and `content.Bundle` only:
- It simulates one player per race on a scripted route (kill the nearest same-tier mob, train when affordable using a fixed priority, walk time from map distances, regeneration while not fighting).
- It runs with a fixed seed and prints fighting, travelling and recovering time, gains per minute, and minutes to each rank ([02 §7](../game-design/02-characters-and-progression.md#7-balance-targets-for-tuning)).
- It is run by `make balancesim`. Its output is informative and is not a test gate.

## 7. Client design (Godot)

| Path | Responsibility |
|---|---|
| `core/net/net_client.gd` | Send `Hello` first; handle `HelloResult`/`UpdateRequired`; new send functions and signals per message |
| `core/net/protocol.gd` | Regenerated |
| `shared/combat.gd`, `shared/progression.gd` | Mirrors of `domain/combat` and `domain/progression` for previews; checked by vectors |
| `features/combat/target_selector.gd` | Tap or click to select, Tab or a button to cycle the nearest mob within 600 px |
| `features/combat/target_frame.gd/.tscn` | Name, rank, HP bar of the target |
| `features/combat/attack_button.gd` | Hold to repeat; follows the server cooldown via `Cast.cooldown_end_tick` |
| `features/combat/damage_numbers.gd` | Pooled floating labels; a crit is larger, gold and marked "!" (not color alone, per [03 §3](../game-design/03-combat-and-skills.md#3-server-flow)) |
| `features/mob/mob_avatar.gd` | Placeholder shape per mob template, HP bar, death fade, interpolated like remote players |
| `features/hud/vitals.gd` | Own HP/EP bars, Power, rank |
| `features/character/character_panel.gd/.tscn` | Base and derived stats, training buttons ×1/×10/×100 with a live cost preview from `shared/progression.gd`; disabled when unaffordable or over the cap |
| `features/character/downed_dialog.gd` | Village revive (the "here" option is shown disabled with a note in M1) |
| `features/world/world.gd` | Entity kinds; on a new snapshot after a transfer, clear all entities and interpolation history (entity IDs are zone-local, [01 §6](../game-design/01-world-and-maps.md#6-entity-kinds-and-area-of-interest-aoi)); portal rectangles drawn; fade on transfer |
| `features/world/zone_picker.gd` | List from `ZoneListResult`; switch with cooldown feedback |
| `app/tests/test_combat.gd`, `test_progression.gd`, `test_protocol.gd` | Vectors and the new fixtures |
| `app/tests/smoke/m1_combat.gd` | Headless: connect, Hello, enter, attack the village dummy, receive `Damage` |

UI rules:
- Touch targets are at least 44 px.
- The attack button and joystick do not overlap on a 1280×720 and a 1920×1080 layout.
- Every new error code has a readable message (EN and VI strings kept in `app/core/config/strings.gd` until i18n arrives in M3).

## 8. Implementation tasks

TDD order inside each task: write the failing test, implement it, refactor. One commit per task (`feat(m1): …`, `test(m1): …`).
Each task lists what "done" means.

### Phase A — Contract

| # | Task | Done when |
|---|---|---|
| A1 | Regression fixtures for D15: a wrapper field absent vs. `v = 0` round-trips through Go and GDScript; the saved M0 decoder parses a message carrying unknown fields | Fixture tests pass on both sides; Buf FILE checks against the M0 schema pass |
| A2 | Add the §5 messages and enums; `make gen` | Go and GDScript code generated; `make gen` is reproducible |
| A3 | New protocol fixtures and tests on both sides; old fixtures still decode | `protocol_fixtures_test.go` and `test_protocol.gd` pass |

### Phase B — Domain

| # | Task | Done when |
|---|---|---|
| B1 | `domain/combat` + `combat.json` vectors | Vectors pass; overflow and floor cases covered; D1 applied |
| B2 | `domain/progression` (gain, quote, rank, regen) + `gain.json`, `training.json` | Vectors pass; a property test confirms the quote equals the sum of single steps for random inputs |
| B3 | `domain/stats` (`Compute`) | Determinism and monotonicity tests |
| B4 | `domain/world`: `Rect`, `Portal`, `MapDef` extensions, `Distance2` | Old `maps.json` shape still validates; new validation errors are tested |
| B5 | `domain/character`: `Progress`, `NewForRace` | Seeds match `races.json` fixtures |

### Phase C — Content

| # | Task | Done when |
|---|---|---|
| C1 | `content.LoadBundle` with races, skills, mobs, balance, maps; cross-reference validation | Table tests per broken case (missing mob, one-way portal, bad rank order, spawn outside map, more than 40 mobs per zone) |
| C2 | Author `data/*.json` for maps 1–5 (D6) and the §4 tables | The loader test over the real `data/` passes |

### Phase D — Persistence

| # | Task | Done when |
|---|---|---|
| D1 | `00002_progression.sql` and the sqlc queries (§6.6) | `make gen-sql` is clean; `make migrate` then `migrate-down` then `migrate` works |
| D2 | Upgrade test: seed an M0 schema with characters, run `00002`, load through the store | Characters load with race HP/EP at full health; SQL seed equals `races.json` |
| D3 | `SaveCheckpoint` with the `save_rev` guard | Integration test: write rev 42, then rev 41, read back 42 (the [02 §6](../game-design/02-characters-and-progression.md#6-persistence) case) |
| D4 | Save worker in `app/play` (coalescing queue, non-blocking, metrics hook) | Unit test with a fake repo: bursts coalesce and the newest revision wins; a full queue never blocks |

### Phase E — Zone refactor and mobs

| # | Task | Done when |
|---|---|---|
| E1 | Re-key entities by `EntityID` with a session index (D5); no behavior change | All existing zone, play, ws and e2e tests pass unchanged |
| E2 | Inject the RNG, clock, rules and metrics ports into the zone config | Tests build zones with fake clock and fixed RNG |
| E3 | Mob spawner and respawn timers | Zone test: N mobs per spawn area inside bounds; respawn after `respawn_s` on the fake clock |
| E4 | Mob AI state machine and threat | Tests: passive until hit; aggro radius; chase; attack cooldown; leash and return with a full heal; the threat target switches to the top attacker |
| E5 | Mobs in `Snapshot`/`Spawned` (kind, template, hp_pct) and in deltas | The mapper test covers mob views; an M0 fixture still decodes |

### Phase F — Combat and progression in the zone

| # | Task | Done when |
|---|---|---|
| F1 | `UseSkill` validation and resolution (§6.3) | Tests for each rejection code; a hit emits `Cast` + `Damage` in order; overkill gain is capped |
| F2 | Mob death and gains to the attacker; `StatsChanged` to the caster | Test: killing a mob gives the vector-computed Power; the rank changes at a threshold |
| F3 | Mob attacks, the downed state, the input lock | Test: an aggressive mob downs a player; `Death` broadcast; `Downed` to the player; a move is rejected |
| F4 | Regeneration and meditation | Fake clock test: no regen within 5 s of combat; 1%/s after; meditation 3%/s and cancelled by a move |
| F5 | `Train` command | Test: the 19,500 / 19,499 pair; the cap rejection; `StatsChanged` carries new base and derived stats |
| F6 | Checkpoints every `checkpoint_s` and on leave, with `save_rev` | Test: only changed players are saved; revisions increase monotonically across a transfer |

### Phase G — Transfers

| # | Task | Done when |
|---|---|---|
| G1 | Zone `Reserve` / `Commit` / `Cancel` / `Handoff` / `Retire` and reservation expiry | Zone tests per step; capacity counts reservations |
| G2 | `play.Service.Transfer` with epoch, idempotent request IDs and the account lock | App tests: full destination; power gate; DB failure rolls back; repeat request; a leave during a transfer; D16 with a destination write delayed past the 5 s hold and its reply lost, once committed and once rolled back, each leaving exactly one zone that accepts movement and a matching reconnect snapshot |
| G3 | Portal use, zone switch (cooldown, out-of-combat check), village revive through the transfer | Tests per path |
| G4 | Per-race starting village (D7) | A new Sage starts in map 2; an unknown saved map falls back to the start map |

### Phase H — Transport

| # | Task | Done when |
|---|---|---|
| H1 | Handshake states, compatibility rules and legacy mapping (D8); config `MIN_PROTOCOL`, `STORE_URL` | Gateway tests: legacy frame accepted at min 0 and every frame it receives decodes with the M0-generated types; legacy frame gets `UPDATE_REQUIRED` at min 1; Hello below min gets `UpdateRequired` |
| H2 | Handlers and mappers for all new messages; `CharacterInfo` after the snapshot | Gateway tests cover every new payload and error code |
| H3 | Combat token bucket (D12) | Test: the 6th cast in a burst returns `RATE_LIMITED`; the connection stays open |

### Phase I — Operations

| # | Task | Done when |
|---|---|---|
| I1 | `adapter/metrics`, `INTERNAL_ADDR`, zone metrics port; dependency recorded in `tech-stack.md` | `/metrics` shows §6.7 series; compose test: port 9090 is not published |
| I2 | `BenchmarkZoneTickCombat` + `make bench` | Result and run parameters recorded in §11 |

### Phase J — Client

| # | Task | Done when |
|---|---|---|
| J1 | `net_client` Hello flow, new signals and senders; `shared/combat.gd`, `shared/progression.gd` with vector tests | `make test-client` passes |
| J2 | Mob avatars, entity kinds, transfer-safe entity reset | Two editor clients see the same mob move and die |
| J3 | Target selection, target frame, attack button, damage numbers | Playtest checklist items 1–4 (§9.4) |
| J4 | Vitals HUD, character panel with training preview, downed dialog | Checklist items 5–7 |
| J5 | Portal fade, zone picker, error messages | Checklist items 8–10 |
| J6 | `smoke/m1_combat.gd` + `make smoke-client` update | Smoke passes headless in Docker |

### Phase K — Balance

| # | Task | Done when |
|---|---|---|
| K1 | `cmd/balancesim` + `make balancesim` | Prints per-race time-to-rank for a fixed seed |
| K2 | Tune `mobs.json` and `balance.json` toward the [02 §7](../game-design/02-characters-and-progression.md#7-balance-targets-for-tuning) targets for the ranks reachable in M1 (Novice I – Adept I) | Simulated time to Adept I is 35–55 min for every race; the results table is in §11 |

### Phase L — Acceptance and docs

| # | Task | Done when |
|---|---|---|
| L1 | e2e: `TestM1HuntAndGrow`, `TestM1SharedMobView`, `TestM1TransferFullZone` | 10 runs in a row pass |
| L2 | Compatibility matrix runs (§10) | Results recorded in §10 |
| L3 | Docs: update 01/02/03/08 with D1–D13 where they changed the design; `development.md` (new targets, env vars, ports); README status | Link checker is clean; reviewed |

### Dependency graph

```
A1 ─► A2 ─► A3 ──────────────────────────────┐
B1..B5 (parallel) ─► C1 ─► C2 ─┐             │
D1 ─► D2, D3 ─► D4 ────────────┼─► E1 ─► E2 ─► E3 ─► E4 ─► E5 ─► F1..F6 ─► G1 ─► G2 ─► G3 ─► H1..H3 ─► L1
                               │                                    G4 ─┘
I1, I2 after F1 · J1 after A3 and B1/B2 · J2..J6 after H2 · K1 after C2 · K2 after F5 · L2 after H1 · L3 last
```

The domain (B) and persistence (D) phases are independent and can run in parallel. On the client, J1 can start as soon as the contract (A) is done.

## 9. Testing plan

### 9.1 Levels

| Level | What | Gate |
|---|---|---|
| Domain | Vectors and property tests (B1–B5) | 100% coverage on new domain packages |
| App/zone | Fake clock, fixed RNG, fake saver (E–G) | `make test`, coverage ≥ 80% |
| Integration | Migration upgrade, `save_rev` ordering, checkpoint round trip (D2–D3) | `make test-integration` |
| Transport | Gateway tests (H1–H3) | `make test` |
| e2e | Three M1 scenarios (L1) | `make e2e`, 10 consecutive runs |
| Client | Vectors, protocol fixtures, smoke (J1, J6) | `make test-client`, `make smoke-client` |
| Performance | `BenchmarkZoneTickCombat` (I2) | < 1 ms/op on the reference run |

### 9.2 Determinism

Zone tests run with a fixed RNG seed and fake clock, and assert the exact event sequence for a short fight. One golden test stores the expected event list in `testdata/fight_golden.json`. If the pipeline order changes, this test fails on purpose and the golden file is regenerated in a reviewed commit.

### 9.3 Race and timing tests

All run with `-race` (the tools image builds with cgo, as used in QA).
- Many casts on one mob from 20 sessions.
- A transfer while the destination fills.
- A leave during a transfer.
- A checkpoint during a transfer.

### 9.4 Manual playtest checklist (desktop, Web, and touch emulation)

1. Tap a mob: the target frame shows the name and HP.
2. Hold attack: hits repeat at the cooldown, with no faster spam.
3. A crit shows a larger gold number with "!", and stays readable in grayscale.
4. Tab cycles through the nearest mobs.
5. HP/EP bars and Power update after kills; the rank label changes at 2k Power.
6. The training preview equals the charged cost; the button is disabled when unaffordable.
7. Downed: the dialog appears, input is locked, and village revive works.
8. Portals fade, a new map loads, and no ghost entities remain from the old map.
9. Zone picker: shows populations; a switch during combat is refused with a message.
10. Disconnect while downed, then reconnect: the character is in the village with 30% HP.

## 10. Compatibility and migration matrix

| Client | Server | Expected | Result |
|---|---|---|---|
| M0 build (saved) | M1, `MIN_PROTOCOL=0` | Login, enter and move work through legacy mapping (D8): only players and M0 fields are sent, so the M0 decoder never sees unknown data | _to record in L2_ |
| M0 build | M1, `MIN_PROTOCOL=1` | `ErrorInfo UPDATE_REQUIRED` with the store URL shown by the M0 error label; connection closed | _to record_ |
| M1 build | M0 server | `Hello` is an unknown oneof to M0, which answers `INVALID_ARGUMENT "empty or unknown message"`. The M1 client detects the reply to `Hello` and shows "server is older than this client" | _to record_ |
| M1 build | M1 server | Full functionality | _to record_ |
| Database | | | |
| Empty DB | `migrate up` to 00002 | Schema created; registration seeds race stats | _to record_ |
| Populated M0 DB | `migrate up` to 00002 | Characters keep map and position, gain race HP/EP at full health | _to record_ |
| 00002 | `migrate down` to 00001 | Columns removed; M0 server runs | _to record_ |

The M0 fixtures (`data/test_vectors/protocol/*.bin`) are kept unchanged next to the new ones.

## 11. Measurements (filled in during the milestone)

| Measurement | Method | Value |
|---|---|---|
| `BenchmarkZoneTickCombat` | `make bench`, commit, Go version, CPU allocation (Docker `--cpus`), 20 Hz, 20 players + 40 mobs, `-benchtime=5s` | _pending_ |
| Inbox wait p99 under the e2e load | `kirito_zone_inbox_wait_seconds` | _pending_ |
| Checkpoint age during a 30 s Postgres outage | Stop postgres, read `kirito_checkpoint_age_seconds`, restart, check recovery | _pending_ |
| Stack RSS with 20 bots in one zone | `docker stats` (postgres, redis, gameserver) | _pending_ |
| Time to Adept I per race | `make balancesim --seed 1` | _pending_ |

## 12. Risks and open items

| Risk | Mitigation |
|---|---|
| The zone refactor (E1) breaks M0 behavior | E1 is a no-behavior-change task gated by the full M0 suite before any feature work |
| Transfer two-phase flow is complex | Each phase is a separate zone command with its own tests; G2 covers every failure branch; the e2e full-zone test exercises it end to end |
| godobuf limits with `optional` fields and imports | A1 spike first; fallback: one file, and `oneof`-wrapped values instead of `optional` if needed |
| Placeholder art makes playtests hard to read | Distinct shapes and colors per kind; names over every entity |
| Checkpoint loss on crash (up to 60 s) | Accepted in the design; measured in §11 |

**Confirmed by the product owner on 2026-12-02** (from [roadmap §8](2026-12-02-feature-roadmap.md#8-decisions-and-outstanding-questions)):
1. Realm 1 starts with 3 race villages + a shared field + a hub (D6).
2. Server time zone UTC+7 (only affects logs and future resets in M1).
3. D1 minimum damage of 1.
4. D8 compatibility window: `MIN_PROTOCOL` stays 0 for the whole M1 release.

**A1 spike result:** pending. The vendored parser contains import resolution and the runtime contains unknown-field handling. Those code paths still need a two-file generation and a fixture read by the saved M0 client. [Parser](../../app/addons/godobuf/parser.gd) · [Decoder](../../app/addons/godobuf/godobuf_core.gd)

## 13. Execution order and estimate

| Week | Work |
|---|---|
| 1 | A1–A3, B1–B5, D1–D4, C1–C2, E1 |
| 2 | E2–E5, F1–F6, G1–G2, I1 |
| 3 | G3–G4, H1–H3, J1–J6, K1–K2, I2, L1–L3 |

This adds up to about 3 weeks for one developer with AI assistance, matching the roadmap.
The critical path is E1 → F → G → H → L1. The client (J) and balance (K) work run beside it once their inputs exist.

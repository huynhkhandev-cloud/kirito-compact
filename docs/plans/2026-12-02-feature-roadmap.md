# Plan: Feature Roadmap — Milestones 1–8 "Full genre feature set"

> Status: **Proposed** (2026-12-02)
> Created: 2026-12-02
> Design source: [../game-design/README.md](../game-design/README.md) (documents 01–08)
> Builds on: [2026-12-02-codebase-scaffold.md](2026-12-02-codebase-scaffold.md) (Milestone 0, implemented)
> Language of code, comments, commits and docs: English

## 1. Goal

Grow the M0 skeleton (register, login, move, see others) into a complete 2D martial-arts MMORPG with the genre's full feature set:
combat and progression, items and economy, quests, social and clans, companions, bosses, events and live-ops. All content is original.

Each milestone ends with a **playable build** (desktop and Web) and a passing **bot scenario** in `make e2e`. A milestone is not done while only the server side works.

## 2. Constraints carried over from M0

All M0 rules still apply: Docker-only tooling, Clean Architecture enforced by depguard, TDD for `domain` and `app`, coverage ≥ 80%, files ≤ 800 lines, generated code committed, integer gameplay math with shared test vectors.

Additions for this roadmap:

| Topic | Rule |
|---|---|
| Content | Every content type is a JSON file in `data/`, validated at startup by `adapter/content`. An invalid file fails `make test` (a loader test loads the real `data/`) |
| Economy | Every Gold, Gems or item change runs in one transaction and writes `ledger` ([04 §9](../game-design/04-items-and-economy.md#9-persistence-and-safety)) |
| Zone tick budget | `BenchmarkZoneTickCombat` stays under 1 ms per tick (20 players + 40 mobs); CI fails above that |
| Original IP | New content names are checked against the policy in [README §2](../game-design/README.md#2-original-ip-policy-mandatory) during code review |
| Art | Placeholder art first (simple shapes and colors generated in Godot). Final sprites come from a separate art track and never block a milestone |

## 3. Cross-cutting technical decisions

### 3.1 Protocol field ranges

`ClientMessage.payload` and `ServerMessage.payload` oneofs get reserved ranges, so features never collide:

| Range | Area | Document |
|---|---|---|
| 10–19 | Session, auth, world entry (M0 uses 10–16) | — |
| 20–29 | Navigation: portals, zones, warp, NPC interaction | 01 |
| 30–39 | Character, training, combat, skills | 02, 03 |
| 40–59 | Items, shops, Refine and Infuse, trading, wallet | 04 |
| 60–69 | Quests, dialogue, daily tasks | 05 |
| 70–89 | Chat, friends, party, mail, clans | 06 |
| 90–99 | Apprentice, mounts, bosses, Oracle, events, tournament | 07 |
| 100–119 | Handshake, rankings, login calendar, achievements, codes, account | 08 |

Messages move into per-area files (`proto/kirito/v1/combat.proto`, …) imported by `protocol.proto`.
**First task of M1:** confirm godobuf 0.7.0 handles imports. If it does not, keep a single file and split by section comments; the generator works either way.

### 3.2 Server package layout (additions)

```
internal/domain/   stats, combat, progression, item, quest, party (pure rules, 100% covered)
internal/app/      zone (combat.go, mob_ai.go, effects.go, drops.go), presence, inventory, shop, trade,
                   quest, chat, party, clan, mail, apprentice, events, ranking, giftcode, admin
internal/adapter/  content (one Bundle with all data files), postgres (new stores), redis (rankings, caps),
                   ws (mappers per area), adminhttp (internal port)
cmd/gameserver     + subcommands: admin, audit; cmd/balancesim
```

The zone stays the single writer of everything inside a map. Use cases outside the zone talk to it only through commands.
When the zone needs persistence (pickup, consumables), it sends an async request and handles the reply on a later tick ([04 §9](../game-design/04-items-and-economy.md#9-persistence-and-safety)).

### 3.3 Client layout (additions)

```
app/features/  combat (target frame, skill bar, damage numbers), character (stats and training panel),
               inventory, shop, trade, quest (tracker, dialogue), chat, social (friends, party, mail),
               clan, apprentice, events, rankings, settings
app/shared/    combat.gd, training.gd (mirrors of the domain formulas, checked by test vectors)
app/core/ui/   theme, window manager, touch-friendly widgets (min 44 px targets)
app/core/content/  display-data loader (names, icons, i18n)
```

### 3.4 Migration sequence

| Migration | Milestone | Content |
|---|---|---|
| `00002_progression.sql` | M1 | Power, Potential, base stats, HP/EP on `characters` |
| `00003_items.sql` | M2 | `items`, `ledger`, Gold/Gems, `bag_size` |
| `00004_quests.sql` | M3 | `quest_progress`, `daily_tasks` |
| `00005_social.sql` | M4 | `friendships`, `mail`, `blocks`, `chat_reports` |
| `00006_clans.sql` | M5 | `clans`, `clan_members`, `clan_left_at` |
| `00007_companions.sql` | M7 | `apprentices`, `seed_trees`, `mounts`, `wish_log` |
| `00008_liveops.sql` | M5/M8 | `login_calendar`, `achievements`, `gift_codes`, `gift_code_uses`, `admin_audit`, bans |

## 4. Milestones

Each milestone lists its goal, the work on each side, and its Definition of Done (DoD). Estimates are for one developer with AI assistance and include tests.

### M1 — "Hunt and grow" (combat core) · ~3 weeks

**Goal:** fight mobs, gain Power and Potential, train stats, get downed and revive, and travel between maps.

- **Protocol:** `Hello` handshake; `CharacterInfo`, `StatsChanged`, `TrainStat`, `Meditate`, `Revive`; `UseSkill` (basic attack only), `StateDelta.combat`; `UsePortal`, `SwitchZone`, `ZoneList`; `EntitySpawned.kind`/`template_id`; `EntityState.hp_pct`.
- **Server:**
  1. `domain/stats`, `domain/combat`, `domain/progression`, with test vectors for damage, gain and training.
  2. Zone: entity kinds; mob spawns and AI; basic attack resolution; downed and revive; HP/EP regeneration; 60 s checkpoints.
  3. Portals, transfer and zone switch (keeping the ISSUE-001 account lock); `min_power` gates.
  4. `adapter/content`: `races.json`, `mobs.json`, `balance.json`, extended `maps.json` (maps 1–5 of Verdant Isles).
  5. Prometheus `/metrics` on the internal port; `BenchmarkZoneTickCombat`.
  6. `cmd/balancesim` prints time-to-rank for a scripted session.
- **Client:** target select and cycle; basic attack button (hold to repeat); floating damage numbers; HP/EP bars; character panel with training (×1/×10/×100); downed dialog; portal transitions with a loading fade; zone picker.
- **DoD:**
  - [ ] An e2e bot travels from map 1 to map 3, kills 10 mobs, trains ATK, gets downed, and revives in the village.
  - [ ] Two clients see the same mob HP and death; downed and revive sync across them.
  - [ ] The combat benchmark is under 1 ms per tick; coverage ≥ 80%; the movement and combat test vectors pass in Go and GDScript.

### M2 — "Gear up" (items and economy) · ~3 weeks

**Goal:** loot, inventory, equipment, consumables, Gold, NPC shops.

- **Protocol:** `Inventory`/`InventoryChanged`, `MoveItem`, `UseItem`, `EquipItem`, `UnequipItem`, `DropItem`, `SplitStack`, `PickUp`, `ShopOpen`, `ShopList`, `ShopBuy`, `ShopSell`, `WalletChanged`.
- **Server:** `domain/item` (templates, rolls, stack rules); the `items` and `ledger` tables; `app/inventory` and `app/shop` with row locks; drop tables with Redis daily caps; ground drops with the owner window; the async pickup flow; consumables (Vital Seed, Energy Tonic) applied on the zone tick; equipment feeding `stats.Compute`; visible gear in `EntitySpawned`.
- **Client:** bag and equipment windows (drag and drop on desktop, tap menus on mobile); item tooltips with stat comparison; shop window; loot sparkle and pickup; quick-use slots for consumables.
- **DoD:**
  - [ ] A bot kills mobs, picks up loot, sells it, buys gear, equips it, and its ATK rises in `StatsChanged`.
  - [ ] An integration test: 100 concurrent buy/use/sell calls on one character never break `gold ≥ 0` or duplicate items; the ledger sum equals the balance.
  - [ ] A statistical drop-table test is within ±1% over 1M rolls.

### M3 — "The path" (NPCs, quests, the rest of realm 1) · ~3 weeks

**Goal:** dialogue, the quest engine, main chapters 0–3, Warp Stones, skill books and the first non-basic skills.

- **Protocol:** `NpcInteract`, `Dialog`, `DialogClose`, `NpcMarkers`, `QuestLog`, `QuestUpdate`, `QuestAbandon`, `QuestTrack`, `WarpTo`, `SkillBar`, `SetSkillSlot`.
- **Server:** `domain/quest` (`Apply`, requirements, loader validation); `app/quest` (in-memory progress, write-through on step changes); a dialogue runner with named conditions and actions; gameplay events with per-character interest filtering; skill learning and leveling; skills 1–3 for each race; Verdant Isles maps 6–10 with a realm boss in a party instance.
- **Client:** dialogue box with portrait; quest tracker with auto-path to the target map; NPC markers; world map; skill bar (5 on mobile, 10 on desktop) with cooldown sweeps.
- **DoD:**
  - [ ] An e2e bot plays chapter 0 from start to finish (the content regression test).
  - [ ] A new player can reach the Ember Wastes gate through chapters 0–3 in a manual playtest on Web and Android.

### M4 — "Together" (chat, friends, party, mail, trading) · ~2.5 weeks

**Goal:** the social layer and player-to-player exchange.

- **Server:** `app/presence` (replaces the play service's online set); `app/chat` (hub, filter, rate limits, reports); friends; party with shared gains and loot rules; mail with escrow; trading with the lock/confirm flow and ordered row locks.
- **Client:** chat panel with channel tabs and speech bubbles; friend list; party frames; mailbox; trade window.
- **DoD:**
  - [ ] Bots: a 3-member party splits gains per the test vectors; a trade storm (50 pairs) finishes without deadlock or duplication.
  - [ ] Chat holds up when world chat is at its rate limit with 1,000 simulated clients, and the zone tick budget still holds.

### M5 — "Clans and routine" (clans, daily systems) · ~2.5 weeks

**Goal:** long-term groups and daily retention loops.

- **Server:** clans (roles, levels, funds, skills, base instance, Clan Trial); daily tasks; login calendar; achievements; titles.
- **Client:** clan window (members, notice, donations, skills); task board; login calendar popup; achievements list.
- **DoD:**
  - [ ] The clan permission matrix test and the concurrent-join race test pass.
  - [ ] Daily resets work with a fake clock at UTC+7 midnight.
  - [ ] A bot finishes 3 daily tasks.

### M6 — "Mastery" (full skill kits, effects, Awakening, PvP) · ~3 weeks

**Goal:** the complete combat depth.

- **Server:** all 8 skills for each race; the generic effect system; Awakening (Primal Fury tiers); duels, flagged and free PvP with PvP scale; chapter 4–5 content and Ember Wastes maps.
- **Client:** effect icons and auras; Awakening transformation visuals (palette swap and aura on placeholder art); duel request UI; PvP flag toggle.
- **DoD:**
  - [ ] Effect-stacking and immunity test vectors pass.
  - [ ] Duel bots end at 1 HP with no downed state.
  - [ ] Balance-sim class parity is within ±10% kill time at equal Power.

### M7 — "Companions and legends" (Apprentice, mounts, bosses, Relics, Seed Tree, events) · ~4 weeks

**Goal:** the genre's long-term chase systems.

- **Server:** Apprentice entity, AI modes and auto-spend policies; home instance and Seed Tree; mounts; field, world and clan bosses with phases and ranking rewards; the event scheduler; Star Relics and the Oracle; the event framework with hot reload; chapters 6–7 and the Azure Peaks.
- **Client:** apprentice panel; home scene; mount button; boss HP bar and ranking overlay; Oracle summon scene; event hub.
- **DoD:**
  - [ ] A world boss bot raid (20 bots) rewards ranking and participation correctly.
  - [ ] The Apprentice follows its owner across 3 transfers.
  - [ ] A wish is atomic; an event window works with a fake clock.

### M8 — "Live service" (Refine, Infuse, consignment, rankings, tournament, admin, anti-cheat) · ~4 weeks

**Goal:** endgame sinks, competition, and the tools to run the game.

- **Server:** Refine and Infuse; the consignment board; rankings (Redis ZSET with atomic swap); weekly rewards; gift codes; the Grand Tournament; the admin CLI and internal API with an audit log; the nightly `audit` job; bot analytics flags; daily `pg_dump`; chapter 8 and the Hollow Moon.
- **Client:** Refine and Infuse windows; consignment board; rankings; tournament bracket; settings, account and session management.
- **DoD:**
  - [ ] The audit job finds planted ledger and item faults; the admin API cannot be reached on the public port.
  - [ ] Concurrent use of a single-use gift code succeeds exactly once.
  - [ ] A load test: 500 bots across all maps for 30 minutes; p99 tick under 2 ms; RSS for the whole stack under 1 GiB.

## 5. Dependencies

```
M0 ─► M1 ─► M2 ─► M3 ─┬─► M4 ─► M5 ─┐
                      └─► M6 ───────┴─► M7 ─► M8
```

- M4 (social) and M6 (combat depth) can run in parallel after M3, by two developers or two branches with separate files.
- The art track (sprites, tiles, UI skin, audio) runs alongside from M1. Each milestone lists its placeholder assets, and the art backlog tracks their replacements.

## 6. Testing strategy (additions to M0)

| Level | New in this roadmap |
|---|---|
| Domain | Test vectors for combat, gain, training, party share and refine odds, shared by Go and GDScript |
| App | Fake clock for schedules and daily resets; deterministic RNG source injected into zones |
| Integration | Concurrency suites for economy (inventory, trade, mail, clan funds), all with ledger reconciliation |
| e2e bots | One scenario per milestone (§4), kept forever as regression tests |
| Load | `test/load` bot swarm (build tag `load`), run before each milestone tag |
| Content | A loader test over the real `data/` files, plus a reachability check of every main quest chapter |

## 7. Risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| Content volume (maps, quests, items) slows every milestone | High | Data-driven design, loader validation, and a small first slice (realm 1 only until M6) |
| Economy exploits (duplication, inflation) | High | Row locks, ledger, nightly audit, Gold source/sink metrics from M2 |
| Zone tick overload in boss fights | Medium | Benchmark gate, capped boss zone capacity, AOI plan ready ([01 §6](../game-design/01-world-and-maps.md#6-entity-kinds-and-area-of-interest-aoi)) |
| Too close to the reference franchise | High (legal) | IP policy, naming review, original art only, no "merge" mechanic |
| godobuf limits with a larger schema | Medium | Check imports in M1; keep names away from known reserved words (`message`, `Error`) |
| Mobile UI crowding with many systems | Medium | One window at a time on mobile, 44 px touch targets, a playtest each milestone on a low-end Android device |

## 8. Open decisions (confirm before M1)

1. Realm 1 map count and starting layout: 3 race villages + a shared hub (proposed).
2. PvP death penalty: none (proposed) ([02 §10](../game-design/02-characters-and-progression.md#10-open-questions)).
3. Shared ground drops with a 15 s owner window (proposed) or personal drops ([04 §15](../game-design/04-items-and-economy.md#15-open-questions)).
4. Server time zone for resets and schedules: UTC+7 (proposed).
5. Gem purchases stay out of scope until a separate legal and store plan exists (proposed).

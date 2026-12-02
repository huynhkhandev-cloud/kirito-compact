# Plan: Milestone 7 — "Companions and legends" (Apprentice, home and Seed Tree, mounts, bosses, Star Relics, events)

> Status: **Approved** (2026-12-02), kept as one milestone. Next plan: [M8](2026-12-02-m8-live-service.md)
> Created: 2026-12-02
> Roadmap entry: [2026-12-02-feature-roadmap.md §4 M7](2026-12-02-feature-roadmap.md#m7--companions-and-legends-apprentice-mounts-bosses-relics-seed-tree-events--5-weeks)
> Previous milestones: [M1](2026-12-02-m1-hunt-and-grow.md) … [M6](2026-12-02-m6-mastery.md) (all must be done first)
> Design sources: [07 Companions, bosses and events](../game-design/07-companions-bosses-events.md), [04 §6 Seed Tree](../game-design/04-items-and-economy.md#6-seed-tree-home), [01 §7 Home](../game-design/01-world-and-maps.md#7-home), [05 §3 chapters](../game-design/05-quests-and-npcs.md#3-main-quest-chapters-outline)
> Language of code, comments, commits and docs: English

## 1. Goal

> Players recruit an Apprentice that fights beside them and grows on its own, tend a Seed Tree at home, ride
> mounts, and gather for field, world and clan bosses with phases and fair rewards. They collect the five Star
> Relics and make a wish at the Oracle. Live-ops can run timed events from a data file without a deploy.

### Definition of Done

- [ ] `TestM7WorldBossRaid` (e2e): 20 bots fight a scheduled world boss (fake clock). The 70% and 30% phases trigger once each, even when one hit crosses both. Ranking rewards go to the top 10 and participation chests to every bot with at least 1% of boss HP in credited damage (99 HP gets nothing, 100 HP gets a chest on a 10,000 HP boss). A retried reward job pays nobody twice.
- [ ] `TestM7ApprenticeTransfers`: an Apprentice in Guard mode follows its owner through 3 map transfers. After each one it has a new entity ID, no target from the old zone, and the old attacker takes no more companion hits. Rest mode keeps it at home across transfers and reconnects ([07 §1 companion handoff](../game-design/07-companions-bosses-events.md#implementation)).
- [ ] `TestM7WishAtomic` (integration, `-race`): two concurrent wishes with one set of 5 relics give exactly one reward. The relics are removed and the reward given in one transaction, and the 7-day cooldown blocks a second wish.
- [ ] `TestM7EventWindow` (fake clock): an event's modifier applies from `start` (inclusive) to `end` (exclusive). A restart in the window resumes the same occurrence. Leftover event currency converts to Gold exactly once, for online and offline characters. A hot reload of a broken `events.json` is rejected and the old data stays.
- [ ] `TestM7SeedTree`: growth computed from timestamps matches `seed_tree.json` vectors; an upgrade finishes at the right time; a Gem speed-up is idempotent.
- [ ] A world boss zone with 40 players, the boss, 6 adds and 20 Apprentices keeps the tick p99 under 2 ms.
- [ ] A new player route: chapters 6–7 can be played from map 19 to the first wish on Web and Android.
- [ ] Coverage ≥ 80% (100% on `domain/apprentice`, `domain/boss`, `domain/seedtree`, `domain/event`, `domain/oracle`); lint 0 issues; client tests and smoke pass.

## 2. Scope

### In scope

- **Apprentice:** recruitment in chapter 6, entity and AI modes, auto-spend policies, skills, 5 gear slots, bond level, Apprentice Scroll and Skill Seal.
- **Home:** the private home instance, the Seed Tree, the home storage chest, the bed.
- **Mounts:** mount items, mounting and dismounting, speed in movement; the basic mount reward for chapter 3.
- **Bosses:** the phase system; field bosses; world bosses on a schedule; Clan Boss (weekly, from M5); phases for the existing realm bosses; ranking, participation and last-hit rewards; announcements and world map markers.
- **Star Relics and the Oracle:** relic drops with daily caps, Oracle Night at the hub, the six wishes, and the stat reset that the Renewal wish needs.
- **Event framework:** dated events with modifiers, currency, shop, quests, maps and login rewards; hot reload; the event hub.
- **Content:** Azure Peaks maps 20–28, chapters 6 and 7, the Azure gate.
- **Items pulled in from earlier plans:** friendship daily gifts (M5), the clan skill "Grove" (M5), Hard daily tasks that target a field boss (M5), and achievements for bosses and wishes (M5).

### Deferred, with reasons

| Item | Design doc | Moved to | Why |
|---|---|---|---|
| Permanent Oracle Altar in Hollow Moon | 07 §4 | M8 | Hollow Moon ships in M8; M7 uses the hub altar during Oracle Night |
| Gem shop mounts | 07 §2 | M8 | The Gem shop ships in M8 (M2 deferral) |
| Inviting other players into a home | 01 §7 | Not planned for v1 | Homes stay private; it adds moderation work for little value |
| A shared clan Seed Tree | 06 §5 | Not planned for v1 | The "Grove" clan skill gives the clan benefit through members' own trees |
| Merging with the Apprentice | 07 §9 | Not planned | The design rejects it for v1 |
| Admin command for event reload | 08 §5 | M8 | M7 reloads by watching the file; the admin API ships in M8 |

## 3. Decisions made in this plan

| # | Decision | Reason |
|---|---|---|
| D1 | **Apprentice state ownership** follows the player rule (M1 D2): the zone owns its HP, Power, Potential and base stats while it is spawned. Its row is written in the **owner's checkpoint transaction** under the owner's `save_rev`. Mode, policy, name, skills, gear and bond are DB-owned and changed by economy transactions | One checkpoint path; no separate revision to race |
| D2 | **Auto-spend** runs in the zone each time the Apprentice gains Potential: the policy picks the next stat by fixed weights and buys as many steps as it can afford with the player training formula ([02](../game-design/02-characters-and-progression.md)). Potential never goes negative (property test) | [07 §1](../game-design/07-companions-bosses-events.md#growth) |
| D3 | The Apprentice is spawned by the zone when its owner enters, is not counted in capacity, and is removed in the same tick as its owner. Its entity ID is new in every zone. Mode and `downed_until` persist (D1), so a portal or reconnect restores them ([07 §1](../game-design/07-companions-bosses-events.md#implementation)) | The handoff rules from the design |
| D4 | **Apprentices and PvP.** An Apprentice is hostile only to players who could attack its owner. It switches to Follow during a duel, and it is not spawned in Clan War or tournament instances | Keeps duels and competitive events one versus one |
| D5 | Apprentice gear uses container `4` (apprentice equipment, reserved for it in [04 §9](../game-design/04-items-and-economy.md#9-persistence-and-safety) and allowed by the M2 `CHECK (container BETWEEN 1 AND 5)`) on the owner's `character_id`. `EquipItem` gains a target field. Requirements check the Apprentice's Power | [07 §1](../game-design/07-companions-bosses-events.md#growth); the M2 container model extends without a new table or constraint change |
| D6 | **Bond** gains 1 point per kill where both owner and Apprentice dealt damage, capped at 500 per server day; levels 1–10 from `apprentice.json`. The owner gets +1% of the Apprentice's ATK and HP max per level as a `Mods` source | [07 §1](../game-design/07-companions-bosses-events.md#growth) with a daily cap against idle farming |
| D7 | **Home.** `Registry.Instance` gets the owner type `home` (map 96 "Homestead"). Its storage chest opens the existing storage container from M2, so items stored at the Crossroads NPC and at home are the same. The bed restores HP and EP fully, with a 10-minute cooldown | [01 §7](../game-design/01-world-and-maps.md#7-home); one storage avoids a second container to audit |
| D8 | **Seed Tree** follows [04 §6](../game-design/04-items-and-economy.md#6-seed-tree-home): growth from timestamps with no background job, levels 1–10, upgrades in real time. A Gem speed-up costs `ceil(remaining_minutes / 10)` Gems (minimum 1) through the economy with an `op_id`. The clan skill **Grove** lowers upgrade time by up to 10% | The design formula; the speed-up price is a proposal (§12) |
| D9 | **Friendship gifts.** Once per server day, a player may send a gift to up to 10 friends. Each gift becomes a system mail (M4 D15) with 1 Vital Seed of the sender's tree level, and gives the pair +5 friendship points (inside the M4 daily cap) | Closes the M5 deferral with existing mail; small, bounded faucet |
| D10 | **Mounts** are items of kind `mount` with a speed tier (+20/+40/+60 %). `Mount{item}` starts a 1 s cast that damage cancels; using a skill or entering combat dismounts. The zone passes the mounted speed to `world.Step`, so the movement vectors stay valid. Mounts never change combat stats. The chapter 3 quest gains a basic mount reward, and the migration grants it to characters who already finished chapter 3 | [07 §2](../game-design/07-companions-bosses-events.md#2-mounts) |
| D11 | **Boss phases** are evaluated after every damage application in the zone: all thresholds crossed by one hit fire **once each, in descending order**. Phase actions: summon adds, buff, change the attack pattern, spawn ground areas (M6 D8), telegraphs (M3 D12) | [07 §3 encounter example](../game-design/07-companions-bosses-events.md#rules) |
| D12 | **Damage credit** is the HP actually removed (capped at remaining HP), per player. Summons and Apprentices credit their owner. Support players earn participation credit by D27 ([07 §3](../game-design/07-companions-bosses-events.md#rules)) | One measurable rule for rewards |
| D13 | **Boss rewards.** At death the zone freezes the credit table and sends it to `app/boss`, which writes a `boss_runs` receipt (`run_id`) and grants: ranking rolls for the top 10, a participation chest for credit ≥ 1% of boss HP, and a small last-hit bonus. Grants go to the bag through the claims flow; a full bag sends the chest by system mail. A retry with the same `run_id` pays nothing new | [07 §3](../game-design/07-companions-bosses-events.md#rules) and the receipt pattern from M3–M6 |
| D14 | **Field bosses** respawn 30–60 min after death (random), in a random zone of their map. The next spawn time is stored in `boss_state`, so a restart does not reset it | [07 §3](../game-design/07-companions-bosses-events.md#types) |
| D15 | **World bosses** spawn from `bosses.json` schedules through the scheduler (D19). The announced zone's capacity rises to 40 for the event; players are moved into it by a "Join" button on the announcement (a zone switch, M1 flow). An unkilled boss despawns after 30 minutes and gives participation chests only | [07 §3](../game-design/07-companions-bosses-events.md#types) and [§9 proposal](../game-design/07-companions-bosses-events.md#9-open-questions) for one zone with capacity 40 |
| D16 | **Clan Boss** runs in the clan hall: an Officer or the Leader starts it once per clan per ISO week (`run_id = clan:<id>:<iso-week>`). Ranking inside the clan gives the rewards; clan EXP for a kill | Closes the M5 deferral |
| D17 | **Star Relics.** Dawn, Ember and Gale drop from mobs of Verdant Isles, Ember Wastes and Azure Peaks; Tide drops from field bosses; Dusk drops from world bosses. Each has a server daily cap (M2 `drop_caps`). Relics are tradable | [07 §4](../game-design/07-companions-bosses-events.md#4-star-relics-and-the-oracle) assigns one relic per realm band, but Hollow Moon arrives in M8; boss sources keep all 5 obtainable now |
| D18 | **Oracle.** In M7 the altar is in Crossroads and works only during the weekly "Oracle Night" event (Sunday 20:00–24:00 UTC+7). The wish transaction locks the wallet, removes the 5 relics, checks the 7-day cooldown in `wish_log`, and applies the reward. Insight is a progress outbox grant (M3 D3). **Renewal** is a new outbox grant kind `stat_reset`: the zone resets base stats to the race values and refunds the Potential the training formula charged for them | [07 §4](../game-design/07-companions-bosses-events.md#4-star-relics-and-the-oracle); the hub-at-night option from the design, and the zone keeps ownership of stats |
| D19 | **Event framework.** M6's `app/schedule` becomes `app/events`: weekly slots (Clan War, Oracle Night, world bosses) plus dated events from `events.json` with a `[start, end)` window in UTC+7. Each occurrence has a key (`event_id:start`) stored in `event_occurrences` with its open, close and settle state, so a restart resumes and never runs twice | [07 §5](../game-design/07-companions-bosses-events.md#5-event-framework) |
| D20 | **Modifiers** (Power, Gold, drop rate, extra drop tables) are pushed to every zone with a `SetModifiers` command at open and close; zones apply them to new gains only. Event maps are added to the registry at open and closed at close (players inside are returned to their `return_map`) | Zones stay the only place gains are computed |
| D21 | **Event currency settlement.** Currency templates carry their `event_id`. At close, online characters' currency converts to Gold in one transaction each; offline characters convert at their next load, and currency inside unclaimed mail converts on claim. `event_settlements (occurrence, character)` makes each conversion happen once | [07 §5](../game-design/07-companions-bosses-events.md#5-event-framework) "settle unconverted balances once" without a job that scans every character |
| D22 | **Hot reload.** The gameserver checks the hash of `data/events.json` every 30 s. A changed file is validated as a whole; if valid, it is swapped atomically, and running occurrences keep their snapshot of the event until they close. A bad file is logged, counted, and ignored | [07 §5](../game-design/07-companions-bosses-events.md#5-event-framework); no admin API before M8 |
| D23 | **Chapters 6–7.** Chapter 6 (Vanguard III, 40M Power; [M6 D26](2026-12-02-m6-mastery.md#3-decisions-made-in-this-plan)) recruits the Apprentice with a random race and a filtered name. Chapter 7 (Master I) teaches relics and the Oracle, and its final step is a wish (or talking to the Oracle keeper when the player has no relics yet, so the chapter never blocks on drop luck) | Main quest steps must not depend on rare drops |
| D24 | **Migration** `00009_companions.sql` as planned in the roadmap; live-ops administration follows (split by [M8 D27](2026-12-02-m8-live-service.md#32-m8b) into `00010_endgame` and `00011_liveops`) | Roadmap slot |
| D25 | Estimate is **5 weeks**, up from 4: home and Seed Tree (deferred from M2), stat reset, Clan Boss and friendship gifts (deferred from M5) and the 9 Azure Peaks maps. Splitting it into two milestones is an option (§12) | Roadmap rule to re-estimate when scope moves |
| D26 | **Stat resets.** Every character has one free reset (`characters.free_resets`, default 1), used at the Mentor NPC in Crossroads; the Renewal wish gives another. There is no Gem-priced reset in v1. A reset sets base stats to the race values and refunds Potential computed on the **current** training curve in `balance.json` (closed-form sum from the race base to the current value), not historical spending. A release that raises any training price adds 1 to every character's `free_resets` in its migration. Fixture `stat_reset.json`: a Human at base ATK 25 (race base 15) gets 19,500 Potential back. Price-change case: the same character after ATK cost changes from `100 × v` to `120 × v` gets 23,400, and the migration leaves `free_resets = 2` | Matches the [02 open question](../game-design/02-characters-and-progression.md#10-open-questions) proposal of a first free reset without adding a paid one. Decided in the [checklist](2026-12-02-decision-checklist.md#m7-companions-and-bosses) |
| D27 | **Support participation credit.** Participation credit = damage credit + `floor(effective healing × 500 / 1000)` + `floor(shield damage absorbed × 500 / 1000)`. Effective healing counts only HP restored to a player who took damage from the boss or its adds in the previous 10 s, capped at their missing HP. The top-10 ranking and the last-hit bonus use damage credit only. Examples on a 10,000 HP boss (chest at 100): a healer with 200 effective healing gets 100 → chest; 198 → 99 → no chest; a damage dealer with 100 damage → chest and ranked; an idle player → nothing; healing your own Blood Rage drain or players the boss never hit → 0 | Healers can earn the chest, damage still decides the ranking. Replaces the "heals credit nothing" part of D12. Decided in the [checklist](2026-12-02-decision-checklist.md#m7-companions-and-bosses) |

## 4. Content and data files

### 4.1 New files

| File | Content |
|---|---|
| `apprentice.json` | Race pools, skill unlock Power thresholds, policy weights, bond levels, downed return time (60 s), modes |
| `seed_tree.json` | Levels 1–10: upgrade Gold and time, capacity, interval, seed item per level |
| `mounts.json` | Mount item IDs, speed tiers, sprites |
| `bosses.json` | Field, world, clan and realm bosses: mob, kind, map, schedule or respawn range, phases, reward tables, minimum credit |
| `relics.json` | Relic item IDs, sources, daily caps |
| `oracle.json` | Wishes, rewards, cooldown days, altar map and event |
| `events.json` | Dated events ([07 §5](../game-design/07-companions-bosses-events.md#5-event-framework) shape) |

`schedule.json` (M6) gains `oracle_night` and the world boss slots. `quests.json` gains chapters 6–7 and the basic mount reward in chapter 3.

### 4.2 Maps

| Maps | Content |
|---|---|
| 20 Frostmere (hub town) | Waystone, shop (Azure gear, Skill Seals, Apprentice gear), task board, storage NPC |
| 21–27 | Field maps (`pvp: flagged`), mobs with skills, 2 field bosses |
| 28 Summit Temple | Chapter 7 finale, the Azure realm boss gate placeholder for M8 |
| 96 Homestead | Home instance (Seed Tree, chest, bed) |

The map-19 gate opens to map 20 (Power ≥ 40M).

### 4.3 Test vectors

| File | Cases |
|---|---|
| `seed_tree.json` (vectors) | Stored, elapsed, level → grown; capacity cap; upgrade end with the Grove skill; speed-up price |
| `apprentice_spend.json` | Potential, base stats, policy → purchases, remaining Potential |
| `boss_phases.json` | HP before and after a hit, thresholds → phases fired in order |
| `boss_rewards.json` | Credit table, boss HP → top 10, chest set, last hit; the 99/100 HP case; credit capped at remaining HP; the D27 healer 200/198, damage dealer and idle examples |
| `event_window.json` | Instants around `start` and `end`, DST-free UTC+7 → active or not |
| `stat_reset.json` | Race, base stats → reset stats and refunded Potential (uses the M1 training quote) |

## 5. Protocol changes

`Hello.protocol` becomes **7**. Companions use 90–99.

```proto
// ClientMessage.payload
ApprenticeAction apprentice_action = 90;
HomeAction       home_action       = 91;
MountAction      mount_action      = 92;
OracleAction     oracle_action     = 93;
EventListReq     event_list_req    = 105;
// FriendAction (M4) gains: string gift = 5;   EquipItem (M2) gains: bool apprentice = N (next free field).

// ServerMessage.payload
ApprenticeState  apprentice_state  = 90;
HomeState        home_state        = 91;
OracleState      oracle_state      = 92;
BossStatus       boss_status       = 93;   // active bosses: id, map, zone, hp_pct, phase, ends_ms
BossRanking      boss_ranking      = 94;   // live top 10 and own credit, every 2 s to participants
BossResult       boss_result       = 95;   // own reward after a boss run
EventList        event_list        = 106;

message ApprenticeAction { oneof action {
  ApprenticeMode set_mode = 1; ApprenticePolicy set_policy = 2; string rename = 3; ApprenticeReroll reroll_skill = 4;
  OpId use_scroll = 5; bool info = 6; } }
message ApprenticeReroll { OpId op = 1; uint32 slot = 2; }
message ApprenticeState { string name = 1; Race race = 2; uint64 power = 3; uint64 potential = 4; BaseStats base = 5;
  repeated uint32 skills = 6; ApprenticeMode mode = 7; ApprenticePolicy policy = 8; uint32 bond = 9; uint32 bond_exp = 10;
  repeated ItemInstance gear = 11; uint32 entity_id = 12; uint64 downed_until_ms = 13; uint32 hp_pct = 14; }
message HomeAction { oneof action { bool enter = 1; bool leave = 2; OpId harvest = 3; OpId upgrade = 4; OpId speed_up = 5; bool rest = 6; } }
message HomeState { uint32 tree_level = 1; uint32 stored = 2; uint32 capacity = 3; uint64 next_seed_ms = 4;
  uint64 upgrade_ends_ms = 5; uint64 bed_ready_ms = 6; uint32 speed_up_gems = 7; }
message MountAction { oneof action { bytes mount = 1; bool dismount = 2; } }
message OracleAction { oneof action { bool open = 1; OracleWish wish = 2; } }
message OracleWish { OpId op = 1; WishKind kind = 2; }
message OracleState { bool altar_open = 1; uint64 next_wish_ms = 2; repeated bool relics_held = 3; uint64 altar_closes_ms = 4; }
message EventListReq {}
message EventList { repeated EventInfo active = 1; repeated EventInfo upcoming = 2; }
message EventInfo { string id = 1; string name_key = 2; uint64 start_ms = 3; uint64 end_ms = 4; repeated string modifier_keys = 5;
  uint32 shop_id = 6; repeated uint32 maps = 7; }

enum ApprenticeMode { APPRENTICE_MODE_UNSPECIFIED = 0; APPRENTICE_MODE_FOLLOW = 1; APPRENTICE_MODE_ASSIST = 2;
  APPRENTICE_MODE_HUNT = 3; APPRENTICE_MODE_GUARD = 4; APPRENTICE_MODE_REST = 5; }
enum ApprenticePolicy { APPRENTICE_POLICY_UNSPECIFIED = 0; APPRENTICE_POLICY_BALANCED = 1; APPRENTICE_POLICY_OFFENSE = 2; APPRENTICE_POLICY_GUARD = 3; }
enum WishKind { WISH_KIND_UNSPECIFIED = 0; WISH_KIND_FORTUNE = 1; WISH_KIND_INSIGHT = 2; WISH_KIND_TREASURE = 3;
  WISH_KIND_RENEWAL = 4; WISH_KIND_COMPANION = 5; WISH_KIND_GEMS = 6; }
// Container (M2) gains: CONTAINER_APPRENTICE = 4 (5, mail escrow, stays server-only).
// EntitySpawned gains: uint32 owner_entity (apprentices; M6 added it to EntityState for summons), uint32 mount_item_template.
// EntityState gains: bool mounted = 9.   CombatEvent gains: PhaseChange phase_change = 16.
// ErrorCode (each with the ERROR_CODE_ prefix): NO_APPRENTICE = 71; APPRENTICE_DOWNED = 72; TREE_UPGRADING = 73;
//   TREE_EMPTY = 74; BED_COOLDOWN = 75; MOUNT_NOT_ALLOWED = 76; ALTAR_CLOSED = 77; RELICS_MISSING = 78;
//   WISH_COOLDOWN = 79; EVENT_CLOSED = 80;
```

Notes:
- System announcements (boss spawn, 50% HP, death, wishes) use the M4 system channel with i18n keys.
- New fixtures: `server_apprentice_state.bin`, `server_home_state.bin`, `server_boss_status.bin`, `server_event_list.bin`.
- Protocol-6 sessions are refused on maps 20–28 and 96 with an update message. They still see Apprentices of other players as plain entities, and world boss announcements as system chat.

## 6. Server design

### 6.1 Domain (pure, 100% coverage)

| Package | Content |
|---|---|
| `domain/apprentice` | Value; skill unlocks and re-roll; auto-spend (D2); bond (D6); mode target rules |
| `domain/seedtree` | Growth, harvest, upgrade, speed-up price (D8) |
| `domain/boss` | Phase crossing (D11); credit table and rewards (D12–D13); respawn window (D14) |
| `domain/oracle` | Relic set check; cooldown; wish reward selection |
| `domain/event` | Window test, occurrence key, modifier merge (several events at once: percentages add, extra drop tables union), validation |
| `domain/progression` | `StatReset(race, base) (base, refund)` for the Renewal wish (D18) |

### 6.2 Zone changes

| File | Change |
|---|---|
| `apprentice.go` | Spawn and remove with the owner; AI from the mob state machine with the owner as anchor; modes; gains and auto-spend; checkpoint data handed to the owner's checkpoint |
| `mount.go` | Mount cast, cancel rules, speed into movement |
| `boss.go` | Boss entities, phases, credit table, despawn timer, `BossStatus` updates, ranking snapshots every 2 s |
| `modifiers.go` | `SetModifiers` applied to new gains and drop rolls |
| `home.go` | Seed Tree and bed interactions forwarded to the app layer (DB-owned); bed restore applied in the zone |
| `grants.go` | New outbox grant kind `stat_reset` |

### 6.3 App services

| Package | Responsibility |
|---|---|
| `app/apprentice` | Recruitment, rename (M4 filter), re-roll with a Skill Seal, Apprentice Scroll, gear (container 4), state pushes |
| `app/home` | Home instance entry; Seed Tree harvest, upgrade and speed-up transactions; friendship gifts (D9) |
| `app/boss` | Field boss respawn state, world boss spawns from the schedule, Clan Boss runs, reward transactions with receipts, announcements |
| `app/oracle` | Altar state from Oracle Night, the wish transaction, the announcement |
| `app/events` | Scheduler (from M6 `app/schedule`), dated events, occurrences, modifiers, event maps, settlement (D21), hot reload (D22), event login rewards through the M5 calendar claim |

### 6.4 Persistence (`00009_companions.sql`)

```sql
-- +goose Up
CREATE TABLE apprentices (
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  name text NOT NULL, race smallint NOT NULL,
  power bigint NOT NULL DEFAULT 0, potential bigint NOT NULL DEFAULT 0 CHECK (potential >= 0),
  base jsonb NOT NULL, hp bigint NOT NULL, ep bigint NOT NULL, skills jsonb NOT NULL DEFAULT '[]',
  policy smallint NOT NULL DEFAULT 1, mode smallint NOT NULL DEFAULT 2, downed_until timestamptz,
  bond smallint NOT NULL DEFAULT 1, bond_exp integer NOT NULL DEFAULT 0, bond_day date, bond_today smallint NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX apprentices_name_lower_uq ON apprentices (lower(name));
CREATE TABLE seed_trees (
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  level smallint NOT NULL DEFAULT 1, stored integer NOT NULL DEFAULT 0,
  last_harvest_at timestamptz NOT NULL DEFAULT now(), upgrade_ends_at timestamptz,
  bed_ready_at timestamptz, gifts_day date, gifts_today smallint NOT NULL DEFAULT 0
);
CREATE TABLE wish_log (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  character_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  wish smallint NOT NULL, op_id bytea NOT NULL UNIQUE, at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX wish_log_character_idx ON wish_log (character_id, at DESC);
CREATE TABLE boss_state (
  boss_id integer PRIMARY KEY, next_spawn_at timestamptz, alive_run text
);
CREATE TABLE boss_runs (
  run_id text PRIMARY KEY, boss_id integer NOT NULL, ended_at timestamptz NOT NULL,
  killed boolean NOT NULL, credit jsonb NOT NULL, rewarded_at timestamptz
);
CREATE TABLE event_occurrences (
  occurrence text PRIMARY KEY,                    -- 'harvest_2027:2027-09-10T00:00:00+07:00'
  snapshot jsonb NOT NULL, opened_at timestamptz, closed_at timestamptz
);
CREATE TABLE event_settlements (
  occurrence text NOT NULL REFERENCES event_occurrences(occurrence),
  character_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  gold bigint NOT NULL, at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (occurrence, character_id)
);
ALTER TABLE characters ADD COLUMN free_resets smallint NOT NULL DEFAULT 1;   -- D26
-- Basic mount for characters who already finished chapter 3 (item template 6001), with ledger reason 'migration'.
-- +goose Down
DROP TABLE event_settlements; DROP TABLE event_occurrences; DROP TABLE boss_runs; DROP TABLE boss_state;
DROP TABLE wish_log; DROP TABLE seed_trees; DROP TABLE apprentices;
ALTER TABLE characters DROP COLUMN free_resets;
```

- The down migration refuses to run while items exist in container 4 (apprentice gear), like the M4 escrow guard.
- `boss_runs.credit` keeps the frozen table for disputes and for the weekly boss-hunter ranking in M8.

### 6.5 Metrics

| Metric | Type | Labels |
|---|---|---|
| `kirito_apprentices_spawned` | gauge | `mode` |
| `kirito_boss_runs_total` | counter | `kind`, `outcome` (killed / despawned) |
| `kirito_boss_participants` | histogram | `kind` |
| `kirito_wishes_total` | counter | `wish` |
| `kirito_events_active` | gauge | — |
| `kirito_events_reload_total` | counter | `outcome` (applied / rejected) |
| `kirito_event_settlements_total` | counter | `occurrence` |
| `kirito_seed_harvests_total` | counter | `level` |

## 7. Client design

| Path | Responsibility |
|---|---|
| `features/apprentice/apprentice_panel.gd/.tscn` | Stats, skills, gear slots, bond bar, mode and policy pickers, rename, scroll and seal actions |
| `features/world/apprentice_entity.gd` | Owner-coloured name, mode icon; downed timer |
| `features/home/home_scene.tscn` | Homestead: Seed Tree with growth bar, harvest, upgrade timer and speed-up price, chest (storage window from M2), bed |
| `features/mount/mount_button.gd` | Mount button with a 1 s cast bar; mount list from the bag |
| `features/boss/boss_bar.gd`, `boss_ranking.gd` | Top HP bar with phase marks, live top 10 and own credit, result popup |
| `features/world/world_map.gd` | Boss markers; Oracle Night altar marker |
| `features/oracle/oracle_scene.gd` | Relic slots, wish list, the darkened sky and summon effect (placeholder art) |
| `features/events/event_hub.gd` | Active and upcoming events, modifiers, event shop entry |
| `app/tests/smoke/m7_legends.gd` | Headless: switch Apprentice modes, harvest the tree, mount and dismount, open the event hub |

## 8. Implementation tasks

Same rules as earlier milestones: TDD, one commit per task, done only when the check passes.

### Phase A — Contract

| # | Task | Done when |
|---|---|---|
| A1 | §5 messages, field additions, protocol-7 feature entries | `make gen` reproducible; fixtures pass on both sides; older fixtures decode |

### Phase B — Domain

| # | Task | Done when |
|---|---|---|
| B1 | `domain/apprentice` + `apprentice_spend.json` | Vectors and the property test pass |
| B2 | `domain/seedtree` + vectors | Vectors pass in Go and GDScript |
| B3 | `domain/boss` + `boss_phases.json`, `boss_rewards.json` | Vectors pass |
| B4 | `domain/event` + `event_window.json`; `domain/oracle`; `StatReset` + `stat_reset.json` | Vectors pass |

### Phase C — Persistence

| # | Task | Done when |
|---|---|---|
| C1 | `00009_companions.sql`, queries, chapter 3 mount backfill | up → down → up; upgrade from a populated `00008` DB grants the mount once |
| C2 | Container 4 in the audit; down-migration guard | Audit detects a planted container-4 item without an apprentice |

### Phase D — Apprentice

| # | Task | Done when |
|---|---|---|
| D1 | Zone entity, AI modes, gains, auto-spend, owner checkpoint | Zone tests per mode |
| D2 | Transfers, reconnect, Rest, PvP rules (D3–D4) | `TestM7ApprenticeTransfers` |
| D3 | `app/apprentice`: recruitment, rename, re-roll, scroll, gear, bond | App tests; gear requirement uses Apprentice Power |

### Phase E — Home and mounts

| # | Task | Done when |
|---|---|---|
| E1 | Home instance, chest, bed | Zone tests; storage shared with the Crossroads NPC |
| E2 | Seed Tree, Grove clan skill, friendship gifts | `TestM7SeedTree`; gift limit test |
| E3 | Mounts | Mount cast cancelled by damage; speed vectors still pass |

### Phase F — Bosses

| # | Task | Done when |
|---|---|---|
| F1 | Boss entity, phases, credit, ranking snapshots | Zone tests from vectors |
| F2 | `app/boss`: rewards with receipts, field boss respawn state | Retry pays once; restart keeps the next spawn time |
| F3 | World bosses on the schedule; capacity 40; join button flow | `TestM7WorldBossRaid` |
| F4 | Clan Boss; realm boss phases; Hard daily tasks with field bosses; boss achievements | App tests; once per clan per week |

### Phase G — Relics, Oracle and events

| # | Task | Done when |
|---|---|---|
| G1 | `app/events`: scheduler migration from `app/schedule`, dated events, occurrences, modifiers, event maps | `TestM7EventWindow` (modifier and restart parts) |
| G2 | Settlement and hot reload | `TestM7EventWindow` (settlement and reload parts) |
| G3 | Relic drops with caps; Oracle Night; wish transaction; stat reset grant | `TestM7WishAtomic`; Renewal refund matches vectors |

### Phase H — Content, transport and operations

| # | Task | Done when |
|---|---|---|
| H1 | Maps 20–28 and 96, mobs, bosses, NPCs, chapters 6–7, i18n | Validator clean; a bot walks map 19 → 28 |
| H2 | Handlers and mappers (`mapper_companion.go`, `mapper_boss.go`, `mapper_events.go`); protocol-6 gating | Gateway tests |
| H3 | §6.5 metrics; world boss load run (40 players) | Tick p99 recorded in §11 |

### Phase J — Client

| # | Task | Done when |
|---|---|---|
| J1 | Vectors in GDScript; new message handling | `make test-client` passes |
| J2 | Apprentice panel and entity | Checklist items 1–3 |
| J3 | Home scene, mounts | Checklist items 4–5 |
| J4 | Boss bar, ranking, world map markers | Checklist items 6–7 |
| J5 | Oracle scene, event hub | Checklist items 8–10 |
| J6 | `smoke/m7_legends.gd` | `make smoke-client` passes |

### Phase L — Acceptance and docs

| # | Task | Done when |
|---|---|---|
| L1 | e2e: the four M7 scenarios; chapter 6–7 bot route | 10 runs in a row |
| L2 | Docs: 07 (D1–D23), 04 §6 (D8), 01 §7 (D7), 06 §2 (D9), 05 §3 (D23), roadmap; `development.md` (event reload); README status | Link check clean |

### Dependency graph

```
A1 ─────────────────────────────────────────────────────────────────────┐
B1 ─► C1 ─► C2 ─► D1 ─► D2 ─► D3 ─────────────────┐                      │
B2 ─────────► E1 ─► E2 ─► E3 ─────────────────────┤                      │
B3 ─────────► F1 ─► F2 ─► F3 ─► F4 ───────────────┼─► H1 ─► H2 ─► L1
B4 ─────────► G1 ─► G2 ─► G3 ─────────────────────┘
F3 needs G1 (scheduler) · H3 after F3 · J1 after A1 and B1–B4 · J2..J6 after H2 · L2 last
```

Four tracks (Apprentice, home and mounts, bosses, events and Oracle) can run in parallel after C1. Content (H1) can start in week 1.

## 9. Testing plan

### 9.1 Levels

| Level | What | Gate |
|---|---|---|
| Domain | Vectors, the auto-spend property test (B) | 100% on new domain packages |
| Zone and app | Fixed RNG, fake clock (D–G) | Coverage ≥ 80% |
| Integration | Wish race, reward receipts, settlement, migration (C, F, G) | `make test-integration` |
| Load | World boss zone at 40 players (H3) | Tick p99 < 2 ms |
| e2e | Four M7 scenarios and the chapter route (L1) | 10 consecutive runs |
| Client | Vectors, fixtures, smoke (J) | `make test-client`, `make smoke-client` |

### 9.2 Edge cases

- The owner is downed: the Apprentice keeps fighting in Guard or Hunt for 10 s, then follows the owner's respawn.
- A world boss dies at the same tick its despawn timer fires: kill wins; one `boss_runs` row.
- A player joins the boss zone after the boss reached 30%: credit counts from the join.
- Two events both raise Power gain: percentages add (the `domain/event` merge rule), and the client lists both.
- An event closes while its event map holds players in combat: they are moved out at close with their state checkpointed first.
- A wish during the last second of Oracle Night: the transaction checks the window at commit.
- A Renewal wish while the character is in another map's transfer: the grant waits in the outbox and applies on arrival.

### 9.3 Manual checklist

1. The Apprentice follows, fights by mode, and its panel shows gear and bond.
2. Rest mode removes it from the world; switching back spawns it next to the owner.
3. Apprentice gear checks the Apprentice's Power, not the player's.
4. Home: the tree shows its growth, harvest gives Seeds, the upgrade timer and speed-up price are correct; the chest shows the same items as the Crossroads storage.
5. Mounting takes 1 s, damage cancels it, and a skill dismounts.
6. A world boss announcement offers "Join"; the boss bar shows phases; the ranking updates.
7. The result popup shows rank, chest and last-hit bonus; a full bag sends the chest by mail.
8. The Oracle opens only during Oracle Night; the summon effect and announcement play.
9. The event hub lists active and upcoming events in local and server time.
10. Event currency converts to Gold after the event, with a mail note.

## 10. Compatibility and migration matrix

| Case | Expected | Result |
|---|---|---|
| M6 client ↔ M7 server | Protocol 6: maps 20–28 and 96 refused with an update message; other players' Apprentices appear as plain entities; world boss announcements arrive as system chat | _to record_ |
| M7 client ↔ M6 server | Apprentice, home, mount, Oracle and event UI hidden when `HelloResult.protocol < 7` | _to record_ |
| Populated `00008` DB → `00009` | Tables created; chapter 3 finishers own one basic mount; audit clean | _to record_ |
| `00009` → down → `00008` | Refused while container-4 items exist; otherwise tables dropped | _to record_ |

## 11. Measurements (filled in during the milestone)

| Measurement | Method | Value |
|---|---|---|
| World boss zone tick p99 at 40 players, 20 Apprentices, boss and adds | H3 load run; commit, Go version, CPU allocation | _pending_ |
| Apprentice AI share of tick time | CPU profile | _pending_ |
| Gold created by events and wishes vs. destroyed by sinks in a simulated week | `make economy-report` on the bot run | _pending_ |
| Hot reload time and memory for a 1 MB `events.json` | Benchmark | _pending_ |

## 12. Risks and open items

| Risk | Mitigation |
|---|---|
| Apprentices double the entity count and break the tick budget | Load gate at 40 players; Apprentices skip AI work in Follow mode; profiling |
| Wishes and events inflate the economy | Economy report on the bot run; Fortune and Gems are fixed amounts; the 7-day cooldown |
| Boss kill stealing | Rewards by credited damage; the last-hit bonus stays small |
| Event file mistakes during live-ops | Whole-file validation, atomic swap, occurrence snapshots, the rejected-reload metric |
| Five weeks is long for one milestone | Option: split into M7a (Apprentice, home, mounts, chapter 6) and M7b (bosses, relics, events, chapter 7), each about 2.5 weeks |

**Confirmed by the product owner on 2026-12-02** (estimate 5 weeks, one milestone):
1. In M7 the Oracle altar opens in Crossroads only during Oracle Night, Sunday 20:00–24:00 UTC+7 (D18).
2. Tide Relics drop from field bosses and Dusk Relics from world bosses until Hollow Moon arrives (D17).
3. Seed Tree speed-up costs 1 Gem per 10 minutes left (D8).
4. Estimate 5 weeks as one milestone (D25). The split in the risk table is a contingency.

## 13. Execution order and estimate

| Week | Work |
|---|---|
| 1 | A1, B1–B4, C1–C2, H1 (maps and mobs) |
| 2 | D1–D2, E1–E2, F1, G1 |
| 3 | D3, E3, F2–F3, G2, H1 (chapters) |
| 4 | F4, G3, H2, H3, J1–J3 |
| 5 | J4–J6, L1–L2, balance and economy pass |

The critical path is G1 → F3 → F4 → H2 → L1. The other tracks run in parallel.

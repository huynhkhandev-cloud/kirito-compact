# 05 — Quests and NPCs

> Part of [Kirito Game Design](README.md). Milestones: M3 (dialogue, main quest chapters 0–3, quest engine), M5 (daily tasks), later chapters added with content.

## 1. Player-facing rules

- **Main quest line.** One active main quest at a time. It teaches the game, moves the player through realms, and unlocks systems: Warp Stones, the Seed Tree, Awakening and the Apprentice.
  It is split into **chapters**; each chapter is gated by a rank ([02](02-characters-and-progression.md)).
- **Side quests.** Optional, from NPCs on each map, up to 10 active. They reward Gold, items and Potential.
- **Daily tasks.** A task board NPC in each hub gives one random task at a time, up to 20 per day (§5).
- **Tracker.** A HUD panel shows the current step ("Defeat Dune Crawlers 4/10"), and tapping it auto-paths to the target map or NPC.
- NPCs with something for the player show a marker: `!` new quest, `?` ready to turn in.

## 2. Quest data

```jsonc
// data/quests.json
{
  "id": 1003, "type": "main", "chapter": 1, "name_key": "quest.1003.name",
  "requires": { "quests": [1002], "rank": "novice_2" },
  "giver": 10, "turn_in": 10,
  "steps": [
    { "kind": "talk",    "npc": 14 },
    { "kind": "kill",    "mob": 3, "count": 10, "map": 7 },
    { "kind": "collect", "item": 7001, "count": 5, "drop": { "mob": 3, "chance": 400 } },
    { "kind": "reach",   "map": 9 }
  ],
  "rewards": { "gold": 5000, "potential": 20000, "items": [{ "item": 3001, "qty": 5 }],
               "unlock": "warp_stone" }
}
```

**Step kinds:** `talk`, `kill`, `collect` (quest drops are added only while the step is active), `reach` (map or area), `use_item`, `defeat_boss`,
`train` (a base stat reaches a value), `power` (reach a Power value), `equip` (a slot holds tier ≥ N), `deliver` (give an item to an NPC), `escort` (M6+).

The loader checks that every reference exists, the chain has no cycles, and every main chapter is reachable from chapter 0.

## 3. Main quest chapters (outline)

| Ch. | Rank gate | Realm | Teaches or unlocks |
|---|---|---|---|
| 0 | — | Race village | Movement, basic attack, first skill, training a stat, using a Vital Seed |
| 1 | Novice II | Verdant Isles | Equipment, shops, the hub town, zones, Warp Stones |
| 2 | Novice III | Verdant Isles | Solo field champion and first Skill Book. Dialogue previews parties (M4) and the Seed Tree (M7) |
| 3 | Adept I | Verdant Isles | Skill books and levels; the realm boss opens the Ember Wastes |
| 4 | Adept III | Ember Wastes | Clans and trading. The Refine tutorial arrives as an M8a side quest |
| 5 | Vanguard I | Ember Wastes | The race Awakening trial |
| 6 | Vanguard III | Azure Peaks | Apprentice quest: recruit and train a companion (offered at 40M, the Azure gate value; [M6 D26](../plans/2026-12-02-m6-mastery.md#3-decisions-made-in-this-plan)) |
| 7 | Master I | Azure Peaks | Star Relics and the Oracle |
| 8 | Master III | Hollow Moon | Endgame bosses. Primal Fury tiers already unlock by rank from M6 |

The story is original. Writers keep each step short: one or two lines of dialogue on mobile.

**Chapter 0 playtest script.** Give the player a visible destination, then let them select a practice target, land one basic attack and open the training panel. Grant or earn enough Potential for the next purchase before asking them to spend it. Offer a Vital Seed when the character has missing HP so the recovery is visible. Close the tracker mid-step, reconnect and ask the player to find their next action unaided. Record the step where they stopped and the exact hint they used. Xbox's objective-clarity guideline recommends interactive practice and a way to revisit instructions. [Xbox Accessibility Guideline 109](https://learn.microsoft.com/en-us/xbox/accessibility/xbox-accessibility-guidelines/109)

## 4. Dialogue

Dialogue is a tree of nodes. The server runs it, so the client cannot skip conditions or trigger actions:

```jsonc
// data/dialogs.json
{ "id": "elder_root",
  "nodes": {
    "start": { "text_key": "dlg.elder.greet",
               "options": [ { "text_key": "dlg.opt.quest", "if": "quest_available", "goto": "quest" },
                            { "text_key": "dlg.opt.shop",  "action": "open_shop:1" },
                            { "text_key": "dlg.opt.bye",   "action": "close" } ] },
    "quest": { "text_key": "dlg.elder.quest_offer",
               "options": [ { "text_key": "dlg.opt.accept", "action": "accept_quest" }, { "text_key": "dlg.opt.later", "action": "close" } ] } } }
```

- The server sends only the options whose conditions pass: `Dialog{npc, node, text_key, options[]}`. The client answers with an option index.
- Conditions and actions are a small fixed set (`quest_available`, `has_item:<id>`, `rank>=X`, `open_shop`, `accept_quest`, `turn_in`, `warp`, `storage`). Each is a named Go function, not a scripting language.
- The NPC range check (96 px) runs again on every option.

Inkle's dialogue examples make choices depend on previously visited nodes. For Kirito, base the Elder's menu on durable quest state. Before acceptance, offer the quest. While it is active, show the current objective. When ready, offer turn-in. After reward collection, show the completion line. Include all four states in the writer's preview in Vietnamese and English. Bind an option index to the menu revision the player saw. If a reward or inventory change invalidates that revision, return the refreshed menu so an old tap cannot select a different action. [Inkle tutorial on conditional content](https://www.inklestudios.com/ink/web-tutorial/)

## 5. Daily tasks

| Difficulty | Example | Reward |
|---|---|---|
| Easy | Defeat 20 mobs on the current realm's first maps | 2% of the Power needed for the next rank as Potential + Gold |
| Normal | Defeat 40 mobs at the player's level | 4% + Gold |
| Hard | Defeat a field boss, or 80 mobs | 8% + Gold + Refine Stone |
| Elite | Defeat 150 mobs at the player's level within 60 min | 15% + Gold + 5 Gems |

- The player picks a difficulty; the board rolls a target that fits their Power. Abandoning a task costs the slot.
- Up to 20 per day (reset 00:00 server time, UTC+7). Gems can buy 10 more slots.
- Completion streaks give a bonus chest at 10 and 20 tasks.

## 6. Quest engine (server)

```
zone (kill, pickup, reach area) ──GameplayEvent──► session ──► quest.Service.Observe(charID, ev)
NPC dialogue (accept, turn in, deliver)  ──────────────────────► quest.Service (use case)
```

- `app/quest.Service` keeps a `Progress` for each **online** character in memory, guarded by a per-character mutex.
- **Step completion, accept and turn-in** are written immediately in one transaction, together with rewards and the ledger.
- **Counters** (kill 4/10) are flushed every 30 s and on leave; losing up to 30 s of counters in a crash is accepted.
- A turn-in receipt identifies the character, quest and completion instance. Store the receipt, rewards and state transition in one transaction. A second tap or reconnect returns the same result. Give a repeatable daily task its own instance ID so tomorrow's completion can earn a new reward. A periodic counter flush must check the active step revision before writing.
- Zones emit only the gameplay events that quests listen for. Each online character has an `interests` set (mob and map IDs from active steps), so the zone filters events before sending.
- The domain function `quest.Apply(progress, event) (progress, []Effect)` is pure, so the rules are fully unit-tested.

```sql
-- 00004_quests.sql
CREATE TABLE quest_progress (
  character_id uuid    NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  quest_id     integer NOT NULL,
  state        smallint NOT NULL,              -- 1 active, 2 done
  step         smallint NOT NULL DEFAULT 0,
  counters     jsonb   NOT NULL DEFAULT '{}',
  updated_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (character_id, quest_id)
);
CREATE TABLE daily_tasks (
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  day date NOT NULL, done smallint NOT NULL DEFAULT 0, extra smallint NOT NULL DEFAULT 0,
  current jsonb                                  -- active task or null
);
```

## 7. Protocol additions

| Message | Direction | Fields |
|---|---|---|
| `NpcInteract` | C→S | `entity_id`, `option` ([01](01-world-and-maps.md)) |
| `Dialog` / `DialogClose` | S→C | `npc`, `node`, `text_key`, `options[]` |
| `QuestLog` (full) / `QuestUpdate` (diff) | S→C | id, step, counters, state |
| `QuestAbandon`, `QuestTrack` | C→S | `quest_id` |
| `DailyTaskPick`, `DailyTaskState` | C→S / S→C | difficulty, target, progress, remaining today |
| `NpcMarkers` | S→C | per NPC entity: none, new, or ready |

## 8. Tests

- **Domain:** `quest.Apply` for every step kind; requirements; chain validation in the loader (cycles, missing references).
- **App:** a turn-in is atomic (rewards and state together); accepting twice is rejected; a counter flush after a simulated crash keeps completed steps.
- **e2e:** a bot plays chapter 0 from start to finish with scripted inputs. This is the main regression test for new content.

## 9. Open questions

M3 uses text and portraits with Vietnamese and English strings. M5 uses fixed UTC+7 for the daily reset. Revisit cutscenes only if the content budget changes. [Decision checklist](../plans/2026-12-02-decision-checklist.md#m3-quests-and-travel)

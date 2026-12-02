# 03 — Combat and Skills

> Part of [Kirito Game Design](README.md). Milestones: M1 (basic attack, mobs, damage), M2 (drops), M6 (full skill kits, effects, Awakening, PvP).

## 1. Player-facing rules

- **Target lock.** Tap or click an enemy to select it; the target frame shows its name, rank or level, and HP bar.
  A Tab key or button cycles through the nearest enemies.
- **Basic attack** costs zero EP and has a 0.5 s cooldown. Human and Warrior melee reach 80 px. Sage Thorn Bolt reaches 260 px. Holding attack repeats it.
- **Skills** sit in a bar of up to 5 slots on mobile and 10 on desktop (keys 1–0). Each skill has an EP cost, cooldown, range and effect.
- **Flying combat.** Fighting happens in the air or on the ground; range is a 2D distance.
- **Feedback.** Damage numbers float up (crits are larger and gold), targets flash, and skills have cast and impact animations.

## 2. Damage model (integer)

```
raw      = attacker.atk × skill.power‰ / 1000
variance = raw × rng(950..1050) / 1000                // server RNG, seeded per zone
reduced  = max(1, variance − target.def, variance × 50 / 1000)
crit     = rng(0..999) < attacker.crit
final    = crit ? reduced × attacker.crit_dmg / 1000 : reduced
final    = final × pvp_scale‰ / 1000                  // 500‰ when both sides are players
final    = target.shield > 0 ? absorb(final) : final
```

- The formulas are in `domain/combat` as pure functions that take explicit variance and crit draws from the zone, so tests are deterministic.
- Test vectors: `data/test_vectors/combat.json` (inputs, RNG draws, expected output).
- Heals use `caster.ep_max × skill.power‰ / 1000` so Sages scale with Energy.

**Proposed combat fixture.** With 120 ATK, a 1500‰ skill, a variance draw of 1000, and 30 DEF, the ordinary PvE hit is 150. A 1500‰ critical hit gives 225. Against another player at 500‰ scale that becomes 112 after integer division. A 40-point shield then breaks and 72 reaches HP. Record the variance draw and crit draw separately so Go and Godot can check the same outcome without sharing a random-number generator. Count actual HP removed for overkill credit. A target with 10 HP can contribute at most 10 HP of damage-based progression from this hit.

For a landed PvE hit with variance-adjusted damage 15 against 20 DEF, the 5% term truncates to zero. The explicit minimum gives one damage before crit and shields. Go and Godot should both return one for the unshielded, non-critical fixture. [M1 damage decision](../plans/2026-12-02-m1-hunt-and-grow.md#3-decisions-made-in-this-plan)

## 3. Server flow

```
client ── UseSkill{skill_id, target_id, aim_x, aim_y} ──► session ──► zone.inbox
zone.tick:
  1. validate: alive, not stunned, skill learned and slotted, cooldown ready, EP ≥ cost,
     target exists and is hostile, distance ≤ range + 48 px (latency allowance)
  2. spend EP, start cooldown, emit SkillCast event
  3. resolve now (melee, instant) or schedule at tick + travel_ticks (projectile)
  4. on resolve: re-check target alive, apply damage and effects, emit Damage events,
     award Power/Potential, handle death (mob → drops; player → downed)
broadcast: combat events in the next StateDelta (10 Hz), in order
```

- The client plays the cast animation as soon as it sends (cosmetic prediction). If the server rejects the cast, the client cancels it and shows the reason (cooldown, energy, range).
- Cooldowns are counted in ticks on the server. The client shows its own countdown and corrects it from `SkillCast.cooldown_end_tick`.
- **Budget:** one zone tick with 20 players and 40 mobs in combat must take under 1 ms (benchmark in CI).

For a mobile playtest, show a boss area attack with an outlined footprint that closes on impact and a distinct wind-up sound. Give a critical hit a text or shape cue as well as its gold color. Check once with audio muted and once with similar colors rendered in grayscale. The player should still identify the dangerous area and the moment to move. This applies Microsoft's guidance on presenting important cues through multiple sensory channels. [Xbox Accessibility Guideline 103](https://learn.microsoft.com/en-us/xbox/accessibility/xbox-accessibility-guidelines/103)

## 4. Skill data

```jsonc
// data/skills.json
{
  "id": 101, "race": "human", "name_key": "skill.radiant_beam",
  "unlock_rank": "novice_2", "max_level": 7,
  "kind": "projectile",              // melee | projectile | area | self | ally | summon | dash
  "range": 420, "radius": 0, "travel_px_s": 900,
  "cast_ms": 300, "cooldown_ms": 4000,
  "ep_cost": { "base": 20, "per_level": 10 },
  "power":   { "base": 1800, "per_level": 250 },    // ‰ of attack
  "effects": [ { "type": "knockback", "px": 40 } ],
  "learn":   { "book_item": 5101, "gold_per_level": 5000 }
}
```

M3 caps the initial skills at level 5. The example above shows the later level-7 cap.

Learning and leveling: the player uses a **Skill Book** item (from shops or drops) to learn a skill, then pays Gold per level up to `max_level`, gated by rank.

## 5. Race skill kits (8 each, names are original)

| # | Human | Sage | Warrior |
|---|---|---|---|
| 1 | Palm Strike: basic melee | Thorn Bolt: basic ranged | Crushing Blow: basic melee, high damage |
| 2 | Radiant Beam: long projectile | Mending Light: heal self or an ally | Rush Combo: dash + 3 hits |
| 3 | Flash Burst: area stun, 1.5 s | Root Bind: root, 2 s | Ground Breaker: area knock-up |
| 4 | Guardian Barrier: shield = 20% HP max | Sap Field: zone that drains enemy EP | War Cry: party +15% ATK, 20 s |
| 5 | Afterimage Step: dash, dodge the next hit | Call Familiar: summon a fighter for 30 s | Iron Skin: −30% damage taken, 8 s |
| 6 | Inner Focus: +200‰ crit, 10 s | Mirror Ward: reflect 30% damage, 6 s | Blood Rage: +40% ATK, lose 1% HP/s |
| 7 | Starfall Cannon: charged ultimate beam | Tempest Spire: large area ultimate | Meteor Drop: leap ultimate, area |
| 8 | Awakening: **Ascended Form** | Awakening: **Elder Aspect** | Awakening: **Primal Fury** (3 tiers) |

## 6. Status effects

Effects use one generic structure in the zone, so new skills need data, not code:

```go
type Effect struct{ Kind EffectKind; Magnitude int64; Source EntityID; UntilTick uint32 }
// kinds: stun, root, slow, shield, dot, hot, buff_pct, debuff_pct, reflect, dodge_next, ep_drain
```

- Stacking: effects of the same kind from the same source refresh instead of stacking.
- Bosses are immune to stun and root, and slows are halved.
- `EntityState` carries an `effects` bitmask so other clients can show icons and auras.

## 7. Awakening

- Unlocked by a race quest chapter ([05](05-quests-and-npcs.md)) at Vanguard I.
- While active, it gives stat multipliers and changes the sprite or adds an aura. It drains a percentage of EP max per second and ends when EP runs out or the player cancels.
- Primal Fury (Warrior) has 3 tiers unlocked at later ranks. Each tier drains more and gives more.
- Values live in `data/awakenings.json` and are applied as `stats.Mods` ([02](02-characters-and-progression.md)).

## 8. Mobs

```jsonc
// data/mobs.json
{ "id": 3, "name_key": "mob.dune_crawler", "sprite": "crawler",
  "power": 4000, "hp": 900, "atk": 35, "def": 4, "speed": 140,
  "aggro_radius": 0,                 // 0 = passive until hit
  "leash_radius": 500, "attack": { "range": 60, "cooldown_ms": 1500, "power": 1000 },
  "reward": 1200,                    // ‰ applied to damage-based gains
  "drop_table": 3, "flying": false }
```

**AI** is a small state machine that runs in the zone tick:

```
Idle/Wander ──(hit or player in aggro radius)──► Chase ──(in range)──► Attack
     ▲                                             │ (beyond leash or target gone)
     └────────────── Return (heal to full, ignore hits) ◄┘
Dead ──(respawn_s from map spawn)──► Idle at a random spawn point
```

- Mobs target the player with the most **threat** (damage dealt, plus heals × 0.5).
- Movement uses the same `world.Step`. Mobs are clamped to the spawn area plus the leash radius.
- **Loot ownership:** ordinary mob drops belong to the highest-threat player at death (their party from M4) for 15 s, then anyone can take them.

## 9. Ground drops

- A dropped item is a `DROP` entity in the zone with `{template, qty, owner, expires_tick}`.
- Pickup: the client sends `PickUp{entity_id}`. The zone checks distance ≤ 64 px and ownership, then the app layer moves the item into the inventory in a transaction ([04](04-items-and-economy.md)).
  If the inventory is full, the drop stays on the ground.
- Gold drops go straight to the owner when picked up.
- Drops despawn after 60 s.

## 10. PvP

| Mode | Where | Rule |
|---|---|---|
| Duel | Any map except towns | `DuelRequest` → `DuelAccept`; ends at 1 HP (no downed state); 60 s limit |
| Flagged | `pvp: flagged` maps | Players who turn on the PvP flag can attack each other. The flag stays on 5 minutes after the last hit |
| Free | `pvp: free` maps | Everyone can be attacked; party and clan members are excluded |

- PvP damage uses `pvp_scale` 500‰. Downed players in PvP return to the village for free.
- Clan wars use the same rules on scheduled event maps ([06](06-social.md), [07](07-companions-bosses-events.md)).

## 11. Protocol additions

| Message | Direction | Fields |
|---|---|---|
| `UseSkill` | C→S | `skill_id`, `target_id`, `aim_x`, `aim_y` |
| `SelectTarget` | C→S | `target_id` (optional; used for party target hints) |
| `PickUp` | C→S | `entity_id` |
| `SetPvpFlag`, `DuelRequest`, `DuelAccept` | C→S | — |
| `StateDelta.combat` | S→C | repeated `CombatEvent{oneof cast, damage, heal, effect_on, effect_off, death, respawn}` |
| `SkillBar` / `SetSkillSlot` | S→C / C→S | slots and learned skills with levels |

## 12. Tests

- **Domain:** damage, crit, floor, shield absorption, and effect stacking, all with test vectors.
- **Zone:** cooldown and EP rejection; range tolerance; projectile hits after travel and misses if the target died first; mob leash and return; threat ordering; kill credit.
- **Benchmark:** `BenchmarkZoneTickCombat` with 20 players and 40 mobs must stay under 1 ms per tick (fails CI above that).
- **e2e:** a bot kills a mob, gains Power, and picks up its drop.

## 13. Open questions

Decided: the attack button has hold-to-repeat plus a persistent Auto toggle with fixed stop conditions, and entities do not collide in v1 ([M1 D14](../plans/2026-12-02-m1-hunt-and-grow.md#3-decisions-made-in-this-plan), [decision checklist](../plans/2026-12-02-decision-checklist.md#m1-combat-and-protocol)).

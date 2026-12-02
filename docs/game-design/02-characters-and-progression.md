# 02 — Characters and Progression

> Part of [Kirito Game Design](README.md). Milestones: M1 (stats, Power, Potential, death), M6 (Awakening hooks).

## 1. Races

Each account has one character. The race is picked at registration and cannot be changed.

| Race | Fantasy | Base HP / EP / ATK | Passive | Skill identity ([03](03-combat-and-skills.md)) |
|---|---|---|---|---|
| **Human** | Disciplined martial artist | 200 / 100 / 15 | **Focus:** +10% Potential from every gain | Strong energy beams, shields, a stun |
| **Sage** | Mystic from the peaks | 180 / 160 / 12 | **Wellspring:** +50% EP regeneration | Heals, an energy-drain zone, summons |
| **Warrior** | Battle-born clan fighter | 240 / 80 / 18 | **Fury:** +25% crit damage | Heavy melee combos, the strongest Awakening |

The numbers are starting values and live in `data/races.json`. Balance targets are in §7.

## 2. Stats

| Stat | Key | Type | Meaning |
|---|---|---|---|
| Max HP | `hp_max` | int64 | 0 HP means the character is downed |
| Max Energy | `ep_max` | int64 | Spent by skills and flying |
| Attack | `atk` | int64 | Base of all damage |
| Defense | `def` | int64 | Flat reduction per hit |
| Crit chance | `crit` | int32 ‰ | Chance per hit, capped at 500‰ |
| Crit damage | `crit_dmg` | int32 ‰ | Default 1500‰ (×1.5) |
| Move speed | `speed` | int32 px/s | Default 240 (M0 `DefaultSpeed`) |

**Derived stats** are computed by a pure domain function. It runs whenever an input changes, not every tick.

```go
// domain/stats
type Base struct{ HPMax, EPMax, Atk, Def int64; Crit int32 }   // trained with Potential
type Mods struct{ Flat Base; Pct map[Key]int32 }                // from gear, buffs, Awakening, clan
func Compute(race Race, b Base, mods []Mods) Stats              // (base + Σflat) × (1000 + Σpct) / 1000
```

## 3. Power and Potential

- **Power** measures overall strength. It is cumulative, never goes down, and gates realms, quests and gear.
- **Potential** is earned at the same time as Power and is spent to train base stats.

### Earning

Each landed hit on a mob earns:

```
gain      = damage_dealt × mob.reward‰ / 1000 × level_factor‰ / 1000
level_factor = 1000 when mob.power ≥ player.power / 4,
               else max(100, 1000 × mob.power × 4 / player.power)   // farming weak mobs gives less
power     += gain
potential += gain × (1000 + race_bonus‰) / 1000                    // Human +100‰
```

Bosses, quests and events give flat rewards defined in data.
In a party, gains are shared ([06](06-social.md)). An Apprentice earns its own Power from its own hits ([07](07-companions-bosses-events.md)).

### Spending (training)

The client sends `TrainStat{stat, times}` with `times` ∈ {1, 10, 100}. The server prices the whole batch with a closed-form sum and rejects it if Potential is short (no partial buy).

| Stat | Step | Cost of the next step (`v` = current base value) |
|---|---|---|
| HP max | +20 | `1000 + v` |
| EP max | +20 | `1000 + v` |
| Attack | +1 | `100 × v` |
| Defense | +1 | `500 × (v + 1)` |
| Crit | +10‰ | `10_000_000 × 5^(v/10)`, max 100‰ from training |

All constants live in `data/balance.json`. The formulas are shared with the client for price previews and are covered by test vectors (`data/test_vectors/training.json`).

**Worked training quote for M1.** A Human at base ATK 15 buying ten steps pays for values 15 through 24. The total is `100 × (15 + 24) × 10 / 2 = 19,500` Potential and the new ATK is 25. With 19,499 Potential, both the balance and ATK stay unchanged. Include both cases in the client preview and server purchase fixtures. For a batch that would cross the training cap, quote the largest legal preset or disable the button before submission.

### Ranks

The rank is a label computed from Power. It appears next to the name and in rankings.

| Rank | Power ≥ |
|---|---|
| Novice I–III | 0 / 2k / 15k |
| Adept I–III | 100k / 500k / 1.5M |
| Vanguard I–III | 5M / 15M / 40M |
| Master I–III | 120M / 400M / 1.2B |
| Ascendant I–III | 4B / 15B / 50B |

Reaching a new rank unlocks skill slots and quest chapters and shows an announcement to the zone.

## 4. HP, Energy, regeneration, downed state

- **Regeneration:** after 5 s with no damage taken or dealt, regain 1% of HP max and EP max per second.
  **Meditate** (sit) to regain 3% per second; any input cancels it.
- **Downed:** at 0 HP the character falls and cannot act. The player gets two choices:
  - **Return to village:** free; respawn at the race village with 30% HP.
  - **Revive here (M2, once wallets ship):** 1 Gem; full HP and EP at the same spot. Not allowed in boss arenas.
- PvE death has no currency or Power penalty. Field PvP kills grant no progression at launch. The downed player returns to the village for free. Clan War uses its own arena respawn. [M6 PvP rules](../plans/2026-12-02-m6-mastery.md#3-decisions-made-in-this-plan)

## 5. Training ground (idle progression)

The genre expects "train while busy". We provide a bounded version:
- In a **Training Ground** map, the player can start **Focus Training**: the character punches a dummy automatically.
  It earns 50% of normal gains, only while connected, and stops after 2 hours.
- No offline gains in v1. They need anti-abuse rules and a separate design note.

## 6. Persistence

New migration `00002_progression.sql`. Hot values live on `characters` (always loaded together, written on leave and every 60 s):

```sql
ALTER TABLE characters
  ADD COLUMN power      bigint  NOT NULL DEFAULT 0,
  ADD COLUMN potential  bigint  NOT NULL DEFAULT 0,
  ADD COLUMN base_hp    bigint  NOT NULL DEFAULT 0,  -- set from race on create
  ADD COLUMN base_ep    bigint  NOT NULL DEFAULT 0,
  ADD COLUMN base_atk   bigint  NOT NULL DEFAULT 0,
  ADD COLUMN base_def   bigint  NOT NULL DEFAULT 0,
  ADD COLUMN base_crit  integer NOT NULL DEFAULT 0,
  ADD COLUMN hp         bigint  NOT NULL DEFAULT 0,
  ADD COLUMN ep         bigint  NOT NULL DEFAULT 0;
CREATE INDEX characters_power_idx ON characters (power DESC);  -- rankings
```

**Saving:** the zone actor owns live HP/EP/Power/Potential. It sends a `Checkpoint` snapshot to a save worker every 60 s and on leave.
An unconditional update can overwrite a newer checkpoint when two saves finish out of order. The zone assigns a monotonically increasing revision to each snapshot, continues from the persisted revision on login and the save worker writes only if the stored revision is older. Test revisions 41 and 42 by completing 42 first, then replaying 41. A reconnect must load 42. The 60 s interval is a target for healthy storage. Measure the age of the last successful write during a database outage.

## 7. Balance targets (for tuning)

- New player reaches Adept I (100k) in about 45 minutes of play.
- Ember Wastes gate (1.5M) is reached after about 4 hours of play.
- At equal Power, a Warrior kills a same-tier mob about 10% faster; a Sage survives about 20% longer.
- A balance simulator (`servers/cmd/balancesim`, M1) replays the formulas over a scripted session and prints time-to-rank.

For each race, run the same route and equipment budget with a fixed seed. Record time fighting, travelling and recovering separately, gains per minute, and minutes until the next affordable upgrade. Compare these with a first-time player's route. For example, if both runs kill at the target rate but only the playtest misses Adept I, inspect time spent finding targets before raising every mob reward. Schreiber's cost-curve method relates the cost of an upgrade to the benefit it buys. The 45-minute target belongs to Kirito and needs playtest evidence. [Game Balance Concepts, Level 3](https://gamebalanceconcepts.wordpress.com/2010/07/21/level-3-transitive-mechanics-and-cost-curves/)

## 8. Protocol additions

| Message | Direction | Fields |
|---|---|---|
| `CharacterInfo` | S→C | race, power, potential, rank, base stats, derived stats, hp, ep |
| `StatsChanged` | S→C | only the changed fields (sent on train, equip, buff) |
| `TrainStat` | C→S | `stat`, `times` |
| `Meditate` | C→S | `on` |
| `Revive` | C→S | `mode` (VILLAGE \| HERE) |
| `EntityState.hp_pct` | S→C | uint32 0–1000, so others can see health bars |

## 9. Tests

- Test vectors for gain, training cost and stat computation are shared by Go and GDScript.
- Property tests: Power never decreases; training never leaves Potential negative; `Compute` is deterministic and monotonic in each input.
- App: a batch purchase is all-or-nothing; a checkpoint after a crash restores the last saved state.

## 10. Open questions

M1 allows training up to 100‰ base Crit. M6 specifies free village return after field PvP. Stat resets are decided: one free reset per character plus the Renewal wish, refunded on the current training curve, with no Gem-priced reset in v1 ([M7 D26](../plans/2026-12-02-m7-companions-and-legends.md#3-decisions-made-in-this-plan)). Focus Training ships in M5 ([M5 D24](../plans/2026-12-02-m5-clans-and-routine.md#3-decisions-made-in-this-plan)).

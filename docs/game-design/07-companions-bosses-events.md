# 07 — Companions, Bosses and Events

> Part of [Kirito Game Design](README.md). Milestones: M7 (Apprentice, mounts, world bosses, Star Relics, event framework), M8 (Grand Tournament).

## 1. Apprentice

The Apprentice is an AI fighter that follows the player and grows on its own. It is the genre's signature long-term goal.

### Getting one

- Main quest chapter 6 ([05](05-quests-and-npcs.md)) gives the first Apprentice. Its race is random; its name is chosen by the player and filtered.
- An **Apprentice Scroll** (rare drop or event reward) re-rolls the race and skills. Power is reset to 50%.

### Growth

- The Apprentice earns Power and Potential **from its own hits**, using the same formula as players ([02](02-characters-and-progression.md)).
- Its Potential is **auto-spent** by a policy the player picks: Balanced, Offense (ATK and crit) or Guard (HP and DEF). This keeps mobile UI simple.
- **Skills:** up to 4. Each unlocks at a Power threshold, picked at random from its race pool. Players can re-roll one slot with a Skill Seal item.
- **Gear:** 5 slots, same items as players. Its gear power requirement checks the Apprentice's Power, not the player's.
- **Bond level:** fighting together raises the bond (1–10). Each level gives the player +1% of the Apprentice's ATK and HP max as a passive bonus.

### Behaviour modes

| Mode | Behaviour |
|---|---|
| Follow | Stays within 150 px of the owner, does not attack |
| Assist | Attacks the owner's target, otherwise follows (default) |
| Hunt | Attacks the nearest mob within 400 px of the owner |
| Guard | Attacks anything that hits the owner |
| Rest | Not spawned; regains HP at home |

### Implementation

- An `APPRENTICE` entity in the same zone as its owner, created on enter and on transfer, removed on leave. The zone tick runs its AI, reusing the mob state machine with "owner" as the anchor instead of a spawn point.
- It does not count against zone capacity. It is excluded from PvP targeting unless its owner is attackable.
- If it is downed, it returns after 60 s; no item cost.

**Companion handoff.** Persist the selected mode and the downed-until time across a portal or reconnect. Rebuild the local entity ID on arrival, clear the previous zone's target, then reacquire a legal target under the selected mode. An acceptance run sends a Guard Apprentice through a portal while its attacker stays behind. The old attacker must receive no further companion hits. If the owner has selected Rest, arriving in the new zone keeps the companion at home.

```sql
CREATE TABLE apprentices (
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  name text NOT NULL, race smallint NOT NULL,
  power bigint NOT NULL DEFAULT 0, potential bigint NOT NULL DEFAULT 0,
  base jsonb NOT NULL, skills jsonb NOT NULL DEFAULT '[]',
  policy smallint NOT NULL DEFAULT 1, mode smallint NOT NULL DEFAULT 2,
  bond smallint NOT NULL DEFAULT 1, bond_exp integer NOT NULL DEFAULT 0
);
```

## 2. Mounts

- A mount raises movement speed (+20% to +60%) and changes the sprite. **Mounts never give combat stats** (keeps PvP fair).
- Sources: quests (a basic mount at chapter 3), events, boss drops, and the Gem shop (cosmetic variants of the same speed tiers).
- Mounting takes 1 s and is cancelled by damage. Dismount happens automatically when using a skill.
- The mount speed goes into `world.Step` as the entity's speed, so the movement test vectors stay valid.

## 3. Bosses

### Types

| Type | Spawn | Where | Participants |
|---|---|---|---|
| **Field boss** | Respawns 30–60 min after death (randomized) | A fixed map, a random zone | Anyone in the zone |
| **World boss** | Schedule, e.g. 12:00, 19:00, 22:00 (UTC+7) | Announced map and zone | Anyone; the zone capacity rises to 40 for the event |
| **Realm boss** | Main quest step | A private instance for the party | The party |
| **Clan boss** | Weekly | Clan base | Clan members ([06](06-social.md)) |

### Rules

- Bosses have large HP pools, immunity to stun and root, and **phases** (data-driven):
  - at 70% HP: summon adds;
  - at 30% HP: enrage, +50% ATK, a new attack pattern.
- Attack patterns are telegraphed (a warning area shown for 1 s), so positioning matters on mobile too.
- **Rewards:**
  - A damage ranking (top 10 get extra rolls).
  - Every player who did at least 1% of the boss HP gets a participation chest.
  - A last-hit bonus that is small, so stealing the kill does not matter much.
- **Announcements:** spawn, 50% HP and death go out on the system channel. The world map shows a boss marker while a boss is alive.
- **Anti-abuse:** reward chests need a minimum of real damage; players in Rest/AFK states get nothing.

```jsonc
// data/bosses.json
{ "id": 9001, "mob": 901, "kind": "world", "schedule": ["12:00", "19:00", "22:00"], "map": 15,
  "phases": [ { "at_hp": 700, "summon": { "mob": 42, "count": 6 } },
              { "at_hp": 300, "buff": { "atk_pct": 500 }, "pattern": "enraged" } ],
  "rewards": { "rank_table": 9101, "participation_table": 9102, "min_damage_pct": 10 } }
```

**Scheduler:** `app/events.Scheduler` (a single goroutine with a timer heap) sends `SpawnBoss` commands to zones. Schedules use the server time zone from config.

**Encounter example.** A 10,000 HP boss goes from 7,200 HP to 2,900 in one hit. Process the 70% and 30% crossings once each in descending order. A repeat notification of the same hit must not summon a second wave. The proposed 1% chest threshold is 100 actual HP of credited damage. Test 99 and 100, and cap the final hit's credit at remaining HP. Track support-only participants in the playtest so the team can evaluate a separate contribution rule before locking rewards.

## 4. Star Relics and the Oracle

- **5 Star Relics** (Dawn, Tide, Ember, Gale, Dusk). Each drops rarely from mobs in its own realm band, with a server daily cap ([04](04-items-and-economy.md)).
  Relics are tradable, which creates a player market.
- Bringing all 5 to the **Oracle Altar** (a Hollow Moon map, or the hub at night during events) summons the Oracle. The player picks **one wish** from a list:

| Wish | Reward |
|---|---|
| Fortune | 50M Gold |
| Insight | Potential equal to 5% of the Power needed for the next rank |
| Treasure | One random epic gear piece for the player's tier |
| Renewal | Free stat reset |
| Companion | An Apprentice Scroll |
| Gems | 100 Gems |

- The relics are consumed. Each player can make one wish every 7 days.
- The summon is visible to everyone in the zone: the sky darkens and a big effect plays, then a system announcement goes out.

## 5. Event framework

Timed events are data, so live-ops can run them without a deploy:

```jsonc
// data/events.json
{ "id": "harvest_2027", "start": "2027-09-10T00:00:00+07:00", "end": "2027-09-25T00:00:00+07:00",
  "modifiers": { "power_gain_pct": 500, "drop_tables": { "add": [8801] } },
  "currency": { "item": 8800, "name_key": "item.harvest_token" },
  "shop": 88, "quests": [8810, 8811], "maps": [80], "login_rewards": 8899 }
```

- **Modifiers:** global multipliers (Power, Gold, drop rate) and extra drop tables during the window.
- **Event currency** items drop during the event and are exchanged at an event shop. Leftover currency converts to Gold when the event ends.
- **Event maps** are added to the registry only during the window.
- Common events: Weekend Double Power, seasonal festivals, and a monthly Boss Rush.
- Changing `events.json` triggers a hot reload: the file is re-validated and swapped atomically; a bad file is rejected and the old one is kept.

Treat an event window as `[start, end)` in the configured time zone. To include the whole last day of the Harvest example, set the end to midnight on September 25. Persist an occurrence key made from the event ID and scheduled instant. On restart during a window, resume that occurrence and deliver each outstanding reward once. After the end, close its shop and settle unconverted balances once. Test reload at the exact opening instant, a restart before a chest is acknowledged and a restart after expiry. The duplicate-or-missed-run case is documented for periodic schedulers such as CronJob and applies as a failure test for Kirito's own timer heap. [Kubernetes CronJob limitations](https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/#cronjob-limitations)

## 6. Grand Tournament (M8)

- A weekly 1v1 bracket tournament by rank tier (Novice to Adept, Vanguard, Master and up). Sign-up closes 30 minutes before the start.
- Matches run in private arena instances: best of 3 rounds of 60 s each, at PvP scale, with no consumables.
- Rewards: titles, Gems, a cosmetic aura for the champion, and a hall of fame in rankings ([08](08-liveops-and-meta.md)).

## 7. Protocol additions

| Message | Direction |
|---|---|
| `ApprenticeInfo`, `ApprenticeSetMode`, `ApprenticeSetPolicy`, `ApprenticeRename` | both |
| `Mount{item_id}`, `Dismount` | C→S |
| `BossStatus{boss_id, map, zone, hp_pct, phase}`, `BossRanking` | S→C |
| `SummonOracle`, `OracleWishes`, `MakeWish{wish}` | both |
| `EventList{active[], upcoming[]}` | S→C |
| `TournamentSignUp`, `TournamentBracket`, `TournamentMatch` | both |

## 8. Tests

- **Apprentice:** each mode's AI targeting; auto-spend policies (property: Potential is never negative); it follows the owner through a map transfer.
- **Bosses:** phase triggers at exact HP thresholds; damage ranking and participation thresholds; the scheduler fires at the configured times (fake clock).
- **Oracle:** all 5 relics are required; the 7-day cooldown; the wish is applied atomically (relics removed and reward given in one transaction).
- **Events:** a modifier applies only inside the window (fake clock); hot reload rejects a bad file and keeps the old one.

## 9. Open questions

M7 excludes Apprentice merging and assigns one world boss to the announced zone with capacity 40. Whether healing should count toward a future participation chest depends on the support playtest. [Decision checklist](../plans/2026-12-02-decision-checklist.md#m7-companions-and-bosses)

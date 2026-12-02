# Plan: Milestone 5 — "Clans and routine" (clans, daily tasks, login calendar, achievements, titles)

> Status: **Approved** (2026-12-02). Next plan: [M6](2026-12-02-m6-mastery.md)
> Created: 2026-12-02
> Roadmap entry: [2026-12-02-feature-roadmap.md §4 M5](2026-12-02-feature-roadmap.md#m5--clans-and-routine-clans-daily-systems--25-weeks)
> Previous milestones: [M1](2026-12-02-m1-hunt-and-grow.md), [M2](2026-12-02-m2-gear-up.md), [M3](2026-12-02-m3-the-path.md), [M4](2026-12-02-m4-together.md) (all must be done first)
> Design sources: [06 §5 Clans](../game-design/06-social.md#5-clans), [05 §5 Daily tasks](../game-design/05-quests-and-npcs.md#5-daily-tasks), [08 §2 Daily login and achievements](../game-design/08-liveops-and-meta.md#2-daily-login-and-achievements)
> Language of code, comments, commits and docs: English

## 1. Goal

> Players found and run clans with roles, a shared fund, levels and passive skills, meet in a clan hall and
> clear the daily Clan Trial together. Every day they come back to a task board, a login calendar and a list
> of achievements that award Gems and titles. All daily limits reset at 00:00 server time (UTC+7).

### Definition of Done

- [ ] `TestClanPermissionMatrix`: a table test over every role × action pair (invite, accept, kick, set role, edit notice, spend funds, start Trial, transfer leadership, disband) gives exactly the result in §6.1.
- [ ] `TestClanJoinRace` (integration, `-race`): 30 players accept invites to a clan with 2 free slots at the same time. Exactly 2 join, the others get `CLAN_FULL`, and no character ends up in two clans.
- [ ] `TestClanFundsNeverNegative`: 20 concurrent skill purchases and donations. Funds never go below zero, and the clan ledger reconciles.
- [ ] `TestDailyResetUTC7` (fake clock): a character's daily tasks, donation tiers, calendar claim and Trial chest open again at exactly 00:00:00 UTC+7 (17:00:00 UTC), not one second earlier. A player online across midnight gets the reset pushed without relogging.
- [ ] `TestM5DailyTasks` (e2e): a bot picks and finishes 3 daily tasks (Easy, Normal, Hard). Each pays once, a reconnect during turn-in returns the same receipt, and the streak counter shows 3.
- [ ] `TestM5ClanTrial` (e2e): 3 bots in one clan start the Trial, clear all waves, and each gets one personal chest; the clan gets its EXP once. A second run the same day gives clan EXP up to the daily cap and no chests.
- [ ] `TestM5Calendar`: day 1 to day 7 claims with a fake clock, a skipped day does not catch up, and a double claim returns the same result.
- [ ] Achievements: a bot reaching Adept I unlocks the hidden achievement, gets its Gems and title, and can show the title, which other players see under the name.
- [ ] Coverage ≥ 80% (100% on `domain/clan`, `domain/daily`, `domain/clock`); lint 0 issues; client tests and smoke pass.
- [ ] Manual checklist (§9.5) passes on desktop, Web and touch.

## 2. Scope

### In scope

- **Clans:** founding, search, applications and invites, roles and permissions, notice, daily donations, clan EXP and levels, member cap by level, clan skills bought with funds, leaving and its 24 h cooldown, leadership transfer and the 14-day inactive-leader claim, disbanding, clan chat.
- **Clan hall:** a shared instance per clan with a training dummy.
- **Clan Trial:** daily scaling waves in the clan hall.
- **Daily tasks:** a board NPC in each hub, 4 difficulties, 20 per day plus 10 buyable slots, streak chests at 10 and 20.
- **Login calendar:** the 7-day loop and the 28-day monthly track.
- **Achievements and titles:** the first set of achievements on the M3 quest engine, owned titles, one shown at a time.
- **Server day:** one shared definition of the server day and its reset.

### Deferred, with reasons

| Item | Design doc | Moved to | Why |
|---|---|---|---|
| Clan War | 06 §5 | M6 | Needs free PvP and PvP scale from M6 |
| Clan Boss | 06 §5, 07 §3 | M7 | Built with the boss framework (phases, damage ranking) |
| Clan Seed Tree in the hall | 06 §5 | M7 | The Seed Tree system ships in M7 |
| Clan ranking board | 08 §3 | M8 | Rankings ship in M8; clan level and EXP are stored now |
| Hard tasks that target a field boss | 05 §5 | M7 | Field bosses ship in M7; Hard tasks use the 80-mob form until then |
| Achievements for Refine and world bosses | 08 §2 | M7/M8 | The systems that emit those events do not exist yet |
| Friendship daily gifts | 06 §2 | M7 | Planned with home and Seed Tree gifts; M4 friendship points keep accruing |
| Clan alliances | 06 §9 | Not planned | The design proposes no alliances in v1 |

## 3. Decisions made in this plan

| # | Decision | Reason |
|---|---|---|
| D1 | **Server day.** `domain/clock.ServerDay(t)` returns the calendar date of `t` in a fixed UTC+7 offset (`time.FixedZone("ICT", 7*3600)`, no tz database lookup). Every daily limit stores the server day it belongs to and resets **lazily**: a value whose day is older than today counts as zero. A midnight ticker pushes refreshed state to online players | [05 §9](../game-design/05-quests-and-npcs.md#9-open-questions) and [roadmap §8](2026-12-02-feature-roadmap.md#8-decisions-and-outstanding-questions) propose UTC+7. Vietnam has no daylight saving time. Lazy reset needs no batch job, and a job that fails cannot leave stale limits |
| D2 | Clans live in the DB as the source of truth. `app/clan` caches each online clan (members, roles, level, skills) in memory, reloads it after every committed change and pushes `SetClan` to the zones of online members | Clan changes are rare and economic; members across many zones need the same view |
| D3 | **Lock order.** Every transaction that touches both a player wallet and a clan locks **character wallets first (by `character_id`), then the clan row**. Clan-only actions lock the clan row only. The join path locks the clan row, counts members, then inserts `clan_members` (the primary key on `character_id` blocks a second clan) | One order everywhere prevents deadlocks; the count under the row lock settles the join race |
| D4 | Clan funds are a column on `clans` (`funds`). Every change writes a `ledger` row with `kind = 'clan_gold'`, `clan_id` set and `character_id` set to the member who caused it ([06 §5](../game-design/06-social.md#persistence)). The audit reconciles `clans.funds` against the clan ledger | The design already states this rule; it reuses the M2 audit |
| D5 | **Donations.** Three tiers per member per server day: 10k, 100k and 1M Gold, each usable once. Each gives clan funds equal to the Gold, clan EXP (10, 100, 1,000) and the same amount of personal contribution. Donation Gold moves from the player to the clan in one transaction (player `−gold`, clan `+gold`, so the ledger nets to zero) | Fixed tiers are easy to balance and stop "donate 1 Gold 1,000 times" EXP farming |
| D6 | **Clan levels 1–10.** EXP thresholds and member caps (20 at level 1, +3 per level, 47 at level 10, 50 with the level-10 skill) live in `data/clans.json`. Level-ups happen inside the transaction that adds the EXP | [06 §5](../game-design/06-social.md#rules) gives the range; exact numbers sit in data for tuning |
| D7 | **Clan skills.** Each skill has levels unlocked by clan level and bought by an Officer or the Leader with clan funds. Skill effects become a `Mods` value for each member ([02](../game-design/02-characters-and-progression.md), the "clan" source). M5 ships 4 skills: Vitality (+HP max %), Focus (+EP max %), Drive (+Power gain %), Kinship (+3 member cap at level 10). The Seed Tree skill waits for M7 | Skills that affect only existing systems are testable now |
| D8 | A member who leaves or is kicked has `characters.clan_left_at` set and cannot join or found a clan for 24 h. Contribution is lost on leaving. Clan funds and skills stay with the clan | [06 §5](../game-design/06-social.md#rules) |
| D9 | **Inactive leader.** `characters.last_seen_at` is added and written at LeaveWorld and at each checkpoint (at most once per 10 min). If the leader's `last_seen_at` is older than 14 days, the Officer with the earliest `joined_at` may claim leadership. With no Officers, the Elite with the earliest `joined_at` may claim it | [06 §5](../game-design/06-social.md#rules); the M0–M4 schema has no "last seen" column |
| D10 | **Disbanding.** Only the Leader of a clan with no other members can disband. Remaining funds are destroyed with ledger reason `clan_disband` (a sink) | No funds are paid out to one player; no member is removed without consent |
| D11 | **Clan hall.** Map 91 "Clan Hall" has `kind: clan_base`. `Registry.Instance` (M3 D11) gets an owner type: account, party (M4 D13) or clan. Any member can enter through the clan NPC in Crossroads; the hall stops 60 s after it empties. It holds the clan NPC, a notice board and a **training dummy**: a mob flagged `dummy` that has unlimited HP, gives no rewards, never attacks, and shows damage per second over the last 10 s | Reuses the instance system; the dummy is cheap and lets players compare builds |
| D12 | **Clan Trial.** An Officer or the Leader starts it in the hall; it runs at most 15 minutes. It has 10 waves whose mob level and count scale with clan level (`data/clans.json`). Clearing it gives clan EXP (500 × clan level, at most 2 clears a day for the clan) and **one personal chest per member per server day**, given only to members in the hall who dealt damage during at least 3 waves | [06 §5](../game-design/06-social.md#clan-events); the wave rule stops members idling at the entrance for chests |
| D13 | Clan chat uses the `CHAT_CHANNEL_CLAN` value reserved in M4, with a 1 s interval and the same text rules. Members come from `app/clan` | Reuses `app/chat` |
| D14 | **Daily tasks run on the quest engine.** A task is a generated quest (`type: daily`, one kill step) with a fresh `instance` per pick, so turn-in receipts (M3 D4) and the progress outbox (M3 D3) work unchanged. `daily_tasks` holds the server day, tasks done, extra slots bought, the streak and the current task | [05 §6](../game-design/05-quests-and-npcs.md#6-quest-engine-server) asks for a new instance ID per daily completion |
| D15 | **Task targets.** The board picks a mob from the maps whose recommended Power range contains the player's Power (falling back to the nearest map), with a fixed count per difficulty (Easy 20, Normal 40, Hard 80, Elite 150 within 60 min). Rewards are a share of the Power needed for the next rank, paid as Potential through the outbox, plus Gold. Hard also gives 1 Refine Stone, which is stored in the bag and becomes usable in M8. A player at the last rank gets the share of the last rank step | [05 §5](../game-design/05-quests-and-npcs.md#5-daily-tasks); Refine Stones are collected now so M8 starts with stock |
| D16 | Abandoning a task uses up the slot ([05 §5](../game-design/05-quests-and-npcs.md#5-daily-tasks)). Buying extra slots costs **5 Gems per slot** (up to 10 per day) and goes through the M2 economy with an `op_id`. Streak chests at 10 and 20 completed tasks are granted once per server day | Price recorded in §12 |
| D17 | **Login calendar.** One row per character with the claimed server day for the 7-day loop and the month track. A claim is allowed once per server day, does not catch up missed days, and advances the loop position (day 1–7, then back to 1). The 28-day track counts claims inside the calendar month (UTC+7) and gives a title on the 28th claim. Rewards go straight into the bag and wallet in the claim transaction (reason `login_reward`) with `op_id = sha256(character, server_day)`. If the bag is full, the items go by system mail (M4 D15) | [08 §2](../game-design/08-liveops-and-meta.md#2-daily-login-and-achievements); direct claim gives instant feedback, and mail covers a full bag |
| D18 | **Achievements are always-active hidden quests** (`type: achievement`). Their progress rows are created when the first matching event arrives, not at login. Only events that the M5 server emits are allowed: rank reached, mobs defeated (total and per realm), quests completed, daily tasks completed, Trial clears, friends made, trades completed. The content validator rejects others | [08 §2](../game-design/08-liveops-and-meta.md#2-daily-login-and-achievements); lazy rows keep the table small |
| D19 | The zone emits a new `RankReached` gameplay event when Power crosses a rank threshold (it already announces ranks in M1). The event goes through the M3 `QuestEvents` port | Achievements need it, and it keeps rank logic inside the zone |
| D20 | **Titles** are rows in `character_titles` (granted by achievements, the calendar and later events). One is shown: `characters.title_id`. `EntitySpawned` and `CharacterInfo` gain `title_id`; clients look up the name in display data. Titles are cosmetic only | [08 §2](../game-design/08-liveops-and-meta.md#2-daily-login-and-achievements) |
| D21 | **Migrations.** M5 ships two migrations: `00006_clans.sql` and `00007_daily.sql`. M6 uses 00008 for PvP, M7 uses 00009 for companions, and M8 uses 00010–00011 | The [roadmap §3.4](2026-12-02-feature-roadmap.md#34-migration-sequence) records the calendar and achievements in M5 and administration in M8b |
| D22 | Envelope fields follow M4 D20: one `ClanAction` field with an inner `oneof` (76), daily tasks in the quests range (65), and calendar, achievements and titles in the meta range (102–104) | Saves the 70–89 range for later clan events |
| D23 | Estimate stays at **2.5 weeks**. Clan War and Clan Boss are out; the clan hall and Trial are in | Moves balance out |
| D24 | **Focus Training** (moved from M3). Map 98 "Training Grounds" is a private instance (owner type account) entered from the Crossroads trainer. It holds a training dummy (D11) scaled to the player (level factor 1000). Starting Focus Training makes the character attack the dummy automatically with basic attacks; each hit gives 50% of the gain the same damage would give on a reference mob at the player's Power. It runs only while connected, stops on any player input, on disconnect, and when the day's total reaches 2 hours (server day, D1; stored in `daily_tasks` as `focus_seconds`). No offline gains | [02 §5](../game-design/02-characters-and-progression.md#5-training-ground-idle-progression); reuses the dummy and instances. About 2 days of work, inside the 2.5-week estimate. Decided in the [checklist](2026-12-02-decision-checklist.md#m3-quests-and-travel) |
| D25 | **Seven-day Warp Stone fixture** (`warp_supply.json`, supply rules in [M3 D19](2026-12-02-m3-the-path.md#3-decisions-made-in-this-plan)). Start with 4 stones after chapter 1. Day 1: warp succeeds → 3. Day 2: warp to a full destination fails and refunds → 3. Day 3: calendar → 4. Day 4: buy 1 for 2,000 Gold → 5. Day 5: warp → 4. Day 6: calendar → 6. Day 7: warp → 5. Ledger rows match every step | Closes the travel supply question with a testable sequence |

## 4. Content and data files

### 4.1 `data/clans.json`

```jsonc
{
  "found": { "min_power": 1500000, "gold": 500000, "name": [3, 16], "tag": [2, 4] },
  "levels": [ { "level": 1, "exp": 0, "members": 20 }, { "level": 2, "exp": 5000, "members": 23 } /* … to 10 */ ],
  "roles": { "officer_max": 4, "elite_max": 10 },
  "donations": [ { "gold": 10000, "exp": 10 }, { "gold": 100000, "exp": 100 }, { "gold": 1000000, "exp": 1000 } ],
  "skills": [
    { "id": "vitality", "levels": [ { "clan_level": 2, "cost": 2000000, "mods": { "hp_max_pct": 2 } } /* … */ ] },
    { "id": "focus",    "levels": [ /* ep_max_pct */ ] },
    { "id": "drive",    "levels": [ /* power_gain_pct, max 3 */ ] },
    { "id": "kinship",  "levels": [ { "clan_level": 10, "cost": 50000000, "members_add": 3 } ] }
  ],
  "leave_cooldown_h": 24, "inactive_leader_days": 14,
  "trial": { "map": 91, "waves": 10, "time_limit_s": 900, "clan_exp_per_level": 500, "daily_clan_clears": 2,
             "min_waves_for_chest": 3, "chest_item": 5201, "scaling": [ /* per clan level: mob id, level, count */ ] }
}
```

### 4.2 `data/daily.json`

```jsonc
{
  "reset_utc_offset_s": 25200,
  "tasks": { "per_day": 20, "extra_max": 10, "extra_gems": 5,
    "difficulties": {
      "easy":   { "kills": 20,  "potential_pct": 2,  "gold": 5000 },
      "normal": { "kills": 40,  "potential_pct": 4,  "gold": 12000 },
      "hard":   { "kills": 80,  "potential_pct": 8,  "gold": 30000, "items": [ { "id": 7001, "qty": 1 } ] },
      "elite":  { "kills": 150, "potential_pct": 15, "gold": 60000, "gems": 5, "time_limit_s": 3600 } },
    "streak_chests": { "10": 5202, "20": 5203 } },
  "calendar": {
    "loop": [ { "gold": 20000 }, { "items": [ { "id": 3001, "qty": 5 } ] }, { "items": [ { "id": 3201, "qty": 1 } ] },
              { "gold": 50000 }, { "items": [ { "id": 3001, "qty": 10 } ] }, { "items": [ { "id": 3201, "qty": 2 } ] },
              { "gems": 20 } ],
    "month": { "milestones": { "7": { "gems": 10 }, "14": { "gold": 200000 }, "21": { "gems": 20 }, "28": { "title": 2001 } } } }
}
```

Reuse 3001 (M2 Vital Seed), 3201 (M3 Warp Stone) and 7001 (M2 Refine material). Assign 5201 to the Trial Chest and 5202–5203 to Streak Chests. M3 already assigns 5101–5106 to Skill Books. The M5 loader test should load both milestones together, reject duplicate item IDs and check each reward reference resolves to its expected item kind.

### 4.3 `data/achievements.json` and `data/titles.json`

- About 20 starter achievements, for example: reach each rank up to Adept III; defeat 1,000 / 10,000 mobs; finish chapters 0–3; finish 50 daily tasks; clear 10 Trials; make 10 friends; complete 10 trades.
- Each has a name key, a hidden flag (default true), an event filter, a target, Gems and an optional title.
- `titles.json` holds IDs, name keys and an optional colour.
- All display text is in `data/i18n/vi.json` and `en.json`.

### 4.4 Test vectors

| File | Cases |
|---|---|
| `server_day.json` | UTC instants → server day, including 16:59:59 and 17:00:00 UTC, month and year boundaries, 29 February 2028 |
| `clan_permissions.json` | Role × action → allowed (used by Go and by the client to grey out buttons) |
| `daily_rewards.json` | Power, difficulty → Potential and Gold, including the last-rank case |

## 5. Protocol changes

`Hello.protocol` becomes **5**.

```proto
// ClientMessage.payload
ClanAction        clan_action        = 76;
DailyTaskAction   daily_task_action  = 65;
CalendarClaim     calendar_claim     = 102;
AchievementsReq   achievements_req   = 103;
SetTitle          set_title          = 104;

// ServerMessage.payload
ClanState         clan_state         = 79;   // full state of the player's clan
ClanNotice        clan_notice        = 80;   // invites, applications, role changes, kicks
ClanSearchResult  clan_search_result = 81;
DailyTaskState    daily_task_state   = 65;
CalendarState     calendar_state     = 102;
AchievementList   achievement_list   = 103;
TitleList         title_list         = 104;
DailyReset        daily_reset        = 105;  // pushed at 00:00 UTC+7 to online players

message ClanAction { oneof action {
  ClanFound found = 1; string search = 2; bytes apply = 3; string invite = 4; ClanRespond respond = 5;
  string kick = 6; ClanSetRole set_role = 7; string notice = 8; uint32 donate_tier = 9; ClanBuySkill buy_skill = 10;
  bool leave = 11; string transfer = 12; bool claim_leadership = 13; bool disband = 14; bool start_trial = 15;
  bool info = 16; } }
message ClanFound { OpId op = 1; string name = 2; string tag = 3; }
message ClanRespond { bytes clan_id = 1; string applicant = 2; bool accept = 3; }   // invite answer or application decision
message ClanSetRole { string member = 1; ClanRole role = 2; }
message ClanBuySkill { OpId op = 1; string skill = 2; uint32 level = 3; }
message ClanState { bytes clan_id = 1; string name = 2; string tag = 3; uint32 level = 4; uint64 exp = 5; uint64 exp_next = 6;
  uint64 funds = 7; string notice = 8; repeated ClanMember members = 9; repeated ClanSkillLevel skills = 10;
  uint32 max_members = 11; ClanRole my_role = 12; uint32 donations_used_mask = 13; uint32 trial_clears_today = 14;
  repeated string applicants = 15; }
message ClanMember { string name = 1; Race race = 2; ClanRole role = 3; uint64 contribution = 4; bool online = 5;
  string rank = 6; uint64 last_seen_ms = 7; }
message ClanSkillLevel { string skill = 1; uint32 level = 2; }
message ClanNotice { oneof notice { ClanInvite invite = 1; string kicked_by = 2; ClanRole role_changed = 3; string applicant = 4; } }
message ClanInvite { bytes clan_id = 1; string clan_name = 2; string from = 3; }
message ClanSearchResult { repeated ClanSummary clans = 1; }
message ClanSummary { bytes clan_id = 1; string name = 2; string tag = 3; uint32 level = 4; uint32 members = 5; uint32 max_members = 6; }

message DailyTaskAction { oneof action { TaskDifficulty pick = 1; bool abandon = 2; bool turn_in = 3; OpId buy_slot = 4; bool open = 5; } }
message DailyTaskState { uint32 done_today = 1; uint32 remaining_today = 2; uint32 extra_bought = 3; uint32 streak = 4;
  DailyTask current = 5; repeated uint32 streak_chests_claimed = 6; uint64 server_day = 7; }
message DailyTask { uint32 quest_instance = 1; TaskDifficulty difficulty = 2; uint32 mob_id = 3; uint32 map_id = 4;
  uint32 progress = 5; uint32 target = 6; uint64 deadline_ms = 7; }

message CalendarClaim { OpId op = 1; }
message CalendarState { uint32 loop_day = 1; bool claimed_today = 2; uint32 month_claims = 3; repeated uint32 month_milestones_claimed = 4; }
message AchievementsReq {}
message AchievementList { repeated AchievementEntry done = 1; repeated AchievementEntry visible_progress = 2; }
message AchievementEntry { uint32 id = 1; uint64 progress = 2; uint64 target = 3; uint64 done_ms = 4; }
message SetTitle { uint32 title_id = 1; }   // 0 = none
message TitleList { repeated uint32 owned = 1; uint32 shown = 2; }
message DailyReset { uint64 server_day = 1; }

enum ClanRole { CLAN_ROLE_UNSPECIFIED = 0; CLAN_ROLE_MEMBER = 1; CLAN_ROLE_ELITE = 2; CLAN_ROLE_OFFICER = 3; CLAN_ROLE_LEADER = 4; }
enum TaskDifficulty { TASK_DIFFICULTY_UNSPECIFIED = 0; TASK_DIFFICULTY_EASY = 1; TASK_DIFFICULTY_NORMAL = 2;
                      TASK_DIFFICULTY_HARD = 3; TASK_DIFFICULTY_ELITE = 4; }
// EntitySpawned gains: uint32 title_id; string clan_tag.   CharacterInfo gains: uint32 title_id.
// ErrorCode (each with the ERROR_CODE_ prefix): CLAN_NAME_TAKEN = 51; CLAN_FULL = 52; CLAN_PERMISSION = 53;
//   CLAN_COOLDOWN = 54; ALREADY_IN_CLAN = 55; NOT_IN_CLAN = 56; CLAN_FUNDS = 57; TASK_SLOTS_USED = 58;
//   TASK_ACTIVE = 59; ALREADY_CLAIMED = 60; TITLE_NOT_OWNED = 61;
// Donation tiers and other per-day caps reuse DAILY_LIMIT (24) from M2.
```

Notes:
- Achievements are hidden until done. `visible_progress` lists only non-hidden ones (none in the starter set).
- New fixtures: `client_clan_action.bin`, `server_clan_state.bin`, `server_daily_task_state.bin`, `server_calendar_state.bin`.
- Protocol-4 sessions get no M5 messages. Their characters still get clan skill mods server-side if they belong to a clan.

## 6. Server design

### 6.1 Permission matrix (`domain/clan`)

| Action | Leader | Officer | Elite | Member |
|---|---|---|---|---|
| Invite, accept applications | ✓ | ✓ | ✓ | — |
| Kick | ✓ (anyone) | ✓ (Elite, Member) | — | — |
| Set role | ✓ (Officer, Elite, Member) | ✓ (Elite ↔ Member) | — | — |
| Edit notice | ✓ | ✓ | — | — |
| Spend funds (buy skills) | ✓ | ✓ | — | — |
| Start Clan Trial | ✓ | ✓ | — | — |
| Transfer leadership | ✓ | — | — | — |
| Claim leadership (D9) | — | ✓ (earliest) | ✓ (earliest, no Officers) | — |
| Disband (D10) | ✓ (alone) | — | — | — |
| Donate, chat, enter hall, leave | ✓ (leave only after transfer) | ✓ | ✓ | ✓ |

The role caps (4 Officers, 10 Elites) are checked on promotion.

### 6.2 Domain (pure, 100% coverage)

| Package | Content |
|---|---|
| `domain/clock` | `ServerDay(t)`, `NextReset(t)`, `SameServerDay(a, b)`, `MonthOf(day)` |
| `domain/clan` | `Clan` value; `Can(role, action, targetRole)`; `ValidateName/Tag`; `LevelFor(exp)`; `MaxMembers(level, skills)`; `SkillMods(skills) Mods`; `CanClaimLeadership(members, now)`; donation tier rules |
| `domain/daily` | `TaskSpec(difficulty, power, maps) (mob, count, reward)`; slot counting with lazy reset; streak chest rule; calendar `Claim(state, day) (state, reward, error)` |
| `domain/achievement` | Event filter matching; title ownership rules |

### 6.3 App services

| Package | Responsibility |
|---|---|
| `app/clan` | Use cases for every `ClanAction`; the cache (D2); `SetClan` to member zones (tag, skill mods); notices through presence; inactive-leader check on claim; search by name prefix (case-insensitive, 20 results) |
| `app/clan` (trial) | Trial runs per clan: wave spawning through zone commands, damage-per-wave tracking per member, the time limit, the clear transaction (clan EXP, chests for qualifying members via the M2 claims flow) |
| `app/daily` | Task board (`pick`, `abandon`, `turn_in`, `buy_slot`) on top of `app/quest` with generated quest instances; calendar claim; midnight ticker that sends `DailyReset` and fresh states to online players |
| `app/achievement` | Subscribes to quest-engine events; creates progress rows lazily; completion transaction: Gems via the economy, title row, analytics event; `SetTitle` |
| `app/economy` | New ledger kinds and reasons: `clan_gold`, `clan_donate`, `clan_skill`, `clan_found` (sink), `clan_disband` (sink), `daily_task`, `daily_slot`, `login_reward`, `achievement`; audit of clan funds |

### 6.4 Zone changes

| File | Change |
|---|---|
| `clan.go` | `SetClan{clan_id, tag, mods}` per player; mods feed `stats.Compute`; the tag is sent in `EntitySpawned` |
| `events.go` | `RankReached` gameplay event (D19); kill events now carry the realm ID for achievement filters |
| `dummy.go` | Mobs flagged `dummy`: damage is applied to a rolling 10 s counter instead of HP; no death, loot or Power; DPS sent in the delta for the attacker only |
| `trial.go` | Commands from `app/clan` to spawn a wave and report "wave cleared"; per-wave damage per player reported back |

### 6.5 Flows

**Join through an invite:**
```
Officer: ClanAction.invite(name) → presence lookup (block check, M4 D7) → ClanNotice.invite to the target
Target: respond(accept) → tx: lock clan row → cooldown (clan_left_at), not in a clan, count < MaxMembers
   → insert clan_members (PK on character_id) → commit → cache reload → SetClan to the new member's zone
   → ClanState to all online members
```

**Donation:**
```
donate_tier(t) → tx: lock wallet (character) → lock clan row → tier unused today (daily_donations row)
  → wallet −gold, clans.funds +gold, exp +n, contribution +n, level-up check → ledger rows (player and clan_gold)
  → commit → WalletChanged + ClanState
```

**Daily task turn-in:**
```
turn_in → app/quest turn-in of the generated quest instance (receipt, M3 D4)
  → progress_grants row for the Potential (M3 D3) + Gold/items through TxRunner (op from the receipt)
  → daily_tasks.done += 1, streak chest if 10 or 20 → DailyTaskState
```

**Midnight:** at `NextReset(now)` the ticker sends `DailyReset` and fresh `DailyTaskState`, `CalendarState` and `ClanState` to online players. Rows are not touched; the lazy rule (D1) makes the old values count as zero.

### 6.6 Persistence

```sql
-- 00006_clans.sql
-- +goose Up
CREATE TABLE clans (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  name text NOT NULL, tag text NOT NULL,
  level smallint NOT NULL DEFAULT 1, exp bigint NOT NULL DEFAULT 0,
  funds bigint NOT NULL DEFAULT 0 CHECK (funds >= 0),
  notice text NOT NULL DEFAULT '', skills jsonb NOT NULL DEFAULT '{}',
  trial_day date, trial_clears smallint NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX clans_name_lower_uq ON clans (lower(name));
CREATE UNIQUE INDEX clans_tag_lower_uq ON clans (lower(tag));
CREATE TABLE clan_members (
  clan_id uuid NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  role smallint NOT NULL, contribution bigint NOT NULL DEFAULT 0,
  joined_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX clan_members_clan_idx ON clan_members (clan_id);
CREATE UNIQUE INDEX clan_members_one_leader_uq ON clan_members (clan_id) WHERE role = 4;
CREATE TABLE clan_applications (
  clan_id uuid NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
  character_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (clan_id, character_id)
);
CREATE TABLE daily_donations (
  character_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  day date NOT NULL, tiers_mask smallint NOT NULL DEFAULT 0,
  PRIMARY KEY (character_id)
);
ALTER TABLE characters ADD COLUMN clan_left_at timestamptz, ADD COLUMN last_seen_at timestamptz;
UPDATE characters SET last_seen_at = updated_at;
ALTER TABLE ledger ADD COLUMN clan_id uuid;
CREATE INDEX ledger_clan_idx ON ledger (clan_id, at) WHERE clan_id IS NOT NULL;
-- +goose Down
DROP INDEX ledger_clan_idx; ALTER TABLE ledger DROP COLUMN clan_id;
ALTER TABLE characters DROP COLUMN last_seen_at, DROP COLUMN clan_left_at;
DROP TABLE daily_donations; DROP TABLE clan_applications; DROP TABLE clan_members; DROP TABLE clans;
```

```sql
-- 00007_daily.sql
-- +goose Up
CREATE TABLE daily_tasks (
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  day date NOT NULL, done smallint NOT NULL DEFAULT 0, used smallint NOT NULL DEFAULT 0,
  extra smallint NOT NULL DEFAULT 0, chests_mask smallint NOT NULL DEFAULT 0,
  focus_seconds integer NOT NULL DEFAULT 0,      -- D24, valid when day = today
  current jsonb                                  -- {instance, difficulty, mob, map, target, deadline}
);
CREATE TABLE login_calendar (
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  last_day date, loop_day smallint NOT NULL DEFAULT 0,
  month date, month_claims smallint NOT NULL DEFAULT 0, month_mask integer NOT NULL DEFAULT 0
);
CREATE TABLE character_titles (
  character_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  title_id integer NOT NULL, granted_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (character_id, title_id)
);
ALTER TABLE characters ADD COLUMN title_id integer;
-- Achievements reuse quest_progress and quest_completions (type: achievement quests); no new table.
-- +goose Down
ALTER TABLE characters DROP COLUMN title_id;
DROP TABLE character_titles; DROP TABLE login_calendar; DROP TABLE daily_tasks;
```

- `used` counts picks (including abandoned ones) and `done` counts completions. Each row's counters are valid only when `day` equals today (D1).
- `ON DELETE CASCADE` on `clan_members` removes a deleted character from its clan. When the Leader's character is deleted (M8), `app/clan` promotes the earliest Officer in the same transaction.

### 6.7 Metrics

| Metric | Type | Labels |
|---|---|---|
| `kirito_clans_total` | gauge | — |
| `kirito_clan_actions_total` | counter | `action`, `outcome` |
| `kirito_clan_trials_total` | counter | `outcome` (cleared / timeout / abandoned) |
| `kirito_daily_tasks_total` | counter | `difficulty`, `outcome` (picked / done / abandoned / expired) |
| `kirito_calendar_claims_total` | counter | `loop_day` |
| `kirito_achievements_total` | counter | `id` |
| `kirito_daily_reset_push_seconds` | histogram | — |

## 7. Client design

| Path | Responsibility |
|---|---|
| `core/state/clan_state.gd`, `daily_state.gd` | State and signals |
| `features/clan/clan_window.gd/.tscn` | Tabs: Overview (name, tag, level bar, funds, notice), Members (role, contribution, online, last seen; actions by permission from `clan_permissions.json`), Donate (three tier buttons), Skills (levels, cost, buy), Applications |
| `features/clan/clan_found.gd`, `clan_search.gd` | Founding form (name, tag, cost shown) and search with apply |
| `features/clan/trial_hud.gd` | Wave counter, timer, members who qualify for the chest |
| `features/clan/dummy_dps.gd` | DPS label over the dummy |
| `features/daily/task_board.gd/.tscn` | Board NPC window: difficulty cards with rewards, remaining today, buy slot, current task tracker (reuses the M3 quest tracker) |
| `features/daily/calendar_popup.gd/.tscn` | Shown after login when a claim is open; 7-day row and month track |
| `features/achievements/achievements_window.gd` | Done list with dates, title picker |
| `features/world/name_plate.gd` | Clan tag before the name, title under it |
| `app/tests/smoke/m5_routine.gd` | Headless: found a clan, donate tier 1, pick and finish an Easy task, claim the calendar |

## 8. Implementation tasks

Same rules as earlier milestones: TDD, one commit per task, done only when the check passes.

### Phase A — Contract

| # | Task | Done when |
|---|---|---|
| A1 | §5 messages and protocol-5 feature entries | `make gen` reproducible; fixtures pass on both sides; older fixtures decode |

### Phase B — Domain and data

| # | Task | Done when |
|---|---|---|
| B1 | `domain/clock` + `server_day.json` | Vectors pass in Go and GDScript |
| B2 | `domain/clan` + `clan_permissions.json` | Matrix test (DoD) passes |
| B3 | `domain/daily` + `daily_rewards.json` | Vectors pass; lazy reset table tests |
| B4 | `domain/achievement`; loaders and validator for `clans.json`, `daily.json`, `achievements.json`, `titles.json` | Validator rejects unknown events, missing item IDs and missing i18n keys |

### Phase C — Persistence

| # | Task | Done when |
|---|---|---|
| C1 | `00006_clans.sql`, `00007_daily.sql`, queries | up → down → up; upgrade from a populated `00005` DB |
| C2 | Clan fund ledger and audit | Audit detects a planted fund mismatch |
| C3 | Roadmap migration slots renumbered (D21). Already done while writing this plan; check it still matches at release | Link check clean |

### Phase D — Clans

| # | Task | Done when |
|---|---|---|
| D1 | `app/clan`: found, search, apply, invite, respond, leave, kick, roles, notice, transfer, claim, disband | App tests per action; join race (DoD) |
| D2 | Donations, levels, skills; `SetClan` and mods in the zone | Funds concurrency test (DoD); a skill raises HP max for online members within one tick of commit |
| D3 | Clan chat channel | `app/chat` test: only members receive |
| D4 | Clan hall instance (owner type clan) and training dummy | Zone test: dummy takes damage, never dies, gives nothing |
| D5 | Clan Trial | App test with the fake clock: clear, timeout, chest rule, daily clan cap |

### Phase E — Daily systems

| # | Task | Done when |
|---|---|---|
| E1 | `last_seen_at` writes; midnight ticker and `DailyReset` | Reset test (DoD) |
| E2 | Daily task board on the quest engine | e2e 3 tasks (DoD) |
| E3 | Login calendar | Calendar test (DoD); full bag falls back to system mail |
| E4 | `RankReached` event, achievements, titles | Achievement DoD item; title visible to another client |
| E5 | Focus Training (D24) and the `warp_supply.json` fixture (D25) | Gains are 50% of the reference hit; any input stops; the 2-hour daily cap holds across reconnects; the seven-day fixture passes |

### Phase G — Transport

| # | Task | Done when |
|---|---|---|
| G1 | Handlers and mappers (`mapper_clan.go`, `mapper_daily.go`); rate limits; protocol-4 gating | Gateway tests per action and error |

### Phase H — Operations

| # | Task | Done when |
|---|---|---|
| H1 | §6.7 metrics; analytics events (`clan_found`, `daily_task_done`, `calendar_claim`, `achievement`) | Metrics visible; analytics batch test |

### Phase J — Client

| # | Task | Done when |
|---|---|---|
| J1 | State, senders, `server_day.json` and `clan_permissions.json` vectors in GDScript | `make test-client` passes |
| J2 | Clan window, founding, search | Checklist items 1–4 |
| J3 | Trial HUD, dummy DPS, name plates | Checklist items 5–6 |
| J4 | Task board, calendar popup, achievements window | Checklist items 7–10 |
| J5 | `smoke/m5_routine.gd` | `make smoke-client` passes |

### Phase L — Acceptance and docs

| # | Task | Done when |
|---|---|---|
| L1 | e2e: `TestM5DailyTasks`, `TestM5ClanTrial`, `TestM5Calendar`, the achievement scenario | 10 runs in a row |
| L2 | Docs: 06 §5 (D3–D12), 05 §5 (D14–D16), 08 §2 (D17–D20), roadmap; `development.md`; README status | Link check clean |

### Dependency graph

```
A1 ───────────────────────────────────────────────────────────────┐
B1 ─► B3 ─┐                                                       │
B2 ───────┼─► C1 ─► C2 ─► D1 ─► D2 ─► D3 ─► D4 ─► D5 ─┐            │
B4 ───────┘          └──► E1 ─► E2 ─► E3 ─► E4 ───────┴─► G1 ─► L1
C3 any time · H1 after D5 and E4 · J1 after A1 and B1 · J2..J5 after G1 · L2 last
```

Clans (D) and daily systems (E) can run in parallel after C1.

## 9. Testing plan

### 9.1 Levels

| Level | What | Gate |
|---|---|---|
| Domain | Vectors and table tests (B) | 100% on new domain packages |
| App and zone | Fakes, fake clock (D, E) | Coverage ≥ 80% |
| Integration | Join race, fund concurrency, migrations (C, D) | `make test-integration` |
| Audit | Clan fund reconciliation (C2) | Planted faults detected |
| e2e | Four M5 scenarios (L1) | 10 consecutive runs |
| Client | Vectors, fixtures, smoke (J) | `make test-client`, `make smoke-client` |

### 9.2 Clock

Every app service takes a `clock.Clock` port. The e2e build exposes a test-only control on the internal address to move the fake clock; it is compiled out of release builds (build tag `e2e`).

### 9.3 Concurrency cases (`-race`)

- A donation racing with a skill purchase that needs exactly the donated funds.
- A kick racing with the kicked member's donation (one order wins; the ledger always nets).
- Two Officers claiming leadership at the same time (the partial unique index allows one Leader).
- A turn-in at 23:59:59.9 server time racing with the midnight push (the task counts for the day of the turn-in transaction's `now`).

### 9.4 Daily boundary cases

- A pick at 23:59 and a turn-in at 00:01: the completion counts toward the new day, and the pick's slot stays used for the old day.
- An Elite task whose 60-minute deadline crosses midnight keeps its deadline.
- Calendar claim at 23:59:59 and again at 00:00:00: two claims on two server days.

### 9.5 Manual checklist

1. Founding shows the cost and checks name and tag live; a taken name gets a clear error.
2. Members see role changes and kicks instantly; buttons a role cannot use are hidden.
3. Donating shows the tier used for today and the level bar moving.
4. Buying a skill raises HP max for every online member.
5. The clan hall shows the dummy with live DPS; the Trial HUD shows waves, the timer and chest status.
6. Clan tag and title show on name plates for other players.
7. Task board offers four difficulties with rewards; the tracker shows the target mob and map.
8. Remaining tasks reset at midnight while online.
9. The calendar popup appears once a day after login; claiming twice is not possible.
10. Achievements appear when done, with the reward and the new title available in the picker.

## 10. Compatibility and migration matrix

| Case | Expected | Result |
|---|---|---|
| M4 client ↔ M5 server | Protocol 4: no M5 messages; clan skill mods still apply server-side | _to record_ |
| M5 client ↔ M4 server | Clan, task board, calendar and achievements UI hidden when `HelloResult.protocol < 5` | _to record_ |
| Populated `00005` DB → `00007` | Tables created; `last_seen_at` backfilled; audit clean | _to record_ |
| `00007` → down → `00005` | Tables and columns dropped; audit clean | _to record_ |

## 11. Measurements (filled in during the milestone)

| Measurement | Method | Value |
|---|---|---|
| Midnight push time for 1,000 online players | `kirito_daily_reset_push_seconds` | _pending_ |
| Join-race throughput (30 accepts) | Integration test timing | _pending_ |
| Trial zone tick p99 at 10 members and wave 10 | `kirito_zone_tick_seconds` | _pending_ |
| Achievement progress rows per active character after one week of bots | `count(*)` on `quest_progress` where type is achievement | _pending_ |

## 12. Risks and open items

| Risk | Mitigation |
|---|---|
| Daily limits reset at the wrong moment | One `ServerDay` function with vectors in both languages; lazy reset; the boundary cases in §9.4 |
| Clan fund theft by a rogue Officer | Only skill purchases spend funds; there is no withdrawal; every spend is in the ledger with the member's ID |
| Clan Trial chest farming with alt characters | The 3-wave damage rule; one chest per character per day; clan clears capped at 2 per day |
| Achievement events add load to the quest queue | Interest filtering in the zone (M3), lazy rows, counters flushed every 30 s |
| Lock-order mistakes cause deadlocks | D3 rule, a helper that locks wallets then the clan, and the concurrency suite |

**Confirmed by the product owner on 2026-12-02:**
1. Donation tiers 10k / 100k / 1M Gold, once each per day (D5).
2. Extra task slots at 5 Gems each, up to 10 a day (D16).
3. Clan Trial: one personal chest per day, only after damaging in 3 waves; clan EXP from at most 2 clears a day (D12).
4. Clan War moves to M6 and Clan Boss to M7.

## 13. Execution order and estimate

| Week | Work |
|---|---|
| 1 | A1, B1–B4, C1–C3, D1–D2, E1 |
| 2 | D3–D5, E2–E4, G1, H1 |
| 2.5 | J1–J5, L1–L2 |

The critical path is C1 → D1 → D2 → D5 → G1 → L1. Daily systems run in parallel with clans from week 1.

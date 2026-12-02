# Decisions by milestone

All 15 questions raised in the plan review were decided on 2026-12-02 at the product owner's request, so development can start without waiting for them. Each entry gives the question, the decision, the test or fixture that proves it, and the plan row where developers find the full rule. The plan row is the source of truth; this page is the index.

A decision can still change after a playtest or a measurement. Then record the new answer, reviewer and date here, update the linked plan row and its test, and say what the current build does until the change ships.

## M1 combat and protocol

- [x] **How does repeated attack stop on touch?**
  - **Decision:** the attack button has hold-to-repeat plus a persistent **Auto** toggle, off by default.
  - **Either mode stops on:** release (hold mode), Auto off, target death or despawn, the target leaving skill range + 48 px, losing app focus, any transfer (which also clears the target), being downed, and opening a modal window.
  - Moving does not stop it, and there is no auto-chase.
  - Stopping drops only the client's queued next request.
  - Entities keep pass-through movement in v1.
  - **Proof:** client tests for each stop condition; manual checklist item 2.
  - **Rule:** [M1 D14](2026-12-02-m1-hunt-and-grow.md#3-decisions-made-in-this-plan)
- [x] **Can new types live in imported files with the shipped generators?**
  - **Decision:** no. v1 keeps **one schema file**.
  - **Why no imports:** godobuf 0.7.0 resolves imports from the importing file's folder, but buf resolves them from the module root.
  - **No proto3 `optional` on scalars:** godobuf never encodes an explicit 0 and `has_x()` is always true.
  - **When "absent" must differ from 0:** use the wrapper messages `U32Value` / `U64Value`. `StatsChanged` now always sends the full set.
  - **Unknown fields:** the M0 decoder skips them. Legacy mapping stays as designed.
  - **Proof:** the A1 regression fixtures (wrapper absent vs. 0; M0 decoder with unknown fields).
  - **Rule:** [M1 D15](2026-12-02-m1-hunt-and-grow.md#3-decisions-made-in-this-plan), with M1 and M3 schema snippets updated.
- [x] **Which zone can accept movement after an uncertain transfer commit?**
  - **Decision:** the `characters` row (`map_id`, `save_rev`) decides.
  - **While unknown:** neither zone accepts movement.
  - **Resolution:** the coordinator re-reads the row for up to 30 s and finishes the commit or the rollback. If the row cannot be read, it closes the session and the reconnect loads from the row.
  - **Proof:** G2 tests with the destination write delayed past the 5 s hold and the reply lost, once committed and once rolled back.
  - **Rule:** [M1 D16](2026-12-02-m1-hunt-and-grow.md#3-decisions-made-in-this-plan)

## M2 items and currency

- [x] **How will a paid use survive a restart?**
  - **Decision:** a `pending_effects` receipt is written with the debit and settled by the revisioned checkpoint.
  - **After a restart:** unsettled receipts are applied on load.
  - **Rejection:** a definitive rejection refunds once.
  - **Item consumes:** one bag slot is reserved until settlement.
  - **Ground loot:** a timeout never unclaims; only a definitive rollback does.
  - **Proof:** restarts after debit, after apply and after checkpoint for a 1-Gem revive and a last-item consume; a delayed loot grant with two competing characters gives one award.
  - **Rule:** [M2 D14](2026-12-02-m2-gear-up.md#3-decisions-made-in-this-plan), with the table added to `00003_items.sql`.
- [x] **Is another recurring Gold sink needed?**
  - **Decision:** no durability or repair in v1.
  - **Guard:** at Vanguard and above, sinks must be at least 70% of sources over a simulated week. It is checked at every milestone review and binding from M8a.
  - **If missed:** tune sink prices in data.
  - **Proof:** `make economy-report` on the balance-sim run.
  - **Rule:** [M2 D15](2026-12-02-m2-gear-up.md#3-decisions-made-in-this-plan)

## M3 quests and travel

- [x] **Where does Focus Training ship?**
  - **Decision:** M5, in a private Training Grounds instance (map 98) using the M5 dummy.
  - **Gains:** 50% of the reference gain, only while connected.
  - **Stops on:** any input, or 2 hours per server day.
  - **Proof:** M5 task E5.
  - **Rule:** [M5 D24](2026-12-02-m5-clans-and-routine.md#3-decisions-made-in-this-plan)
- [x] **How often is a free Warp Stone available?**
  - **Decision:** never as a daily freebie.
  - **Sources:** 5 from chapter 1, 2,000 Gold in hub shops, and calendar days 3 (1 stone) and 6 (2 stones).
  - **Failed warps:** refunded.
  - **Proof:** `warp_supply.json` seven-day fixture (4 → 3 → 3 refunded → 4 → 5 bought → 4 → 6 → 5).
  - **Rule:** [M3 D19](2026-12-02-m3-the-path.md#3-decisions-made-in-this-plan) · [M5 D25](2026-12-02-m5-clans-and-routine.md#3-decisions-made-in-this-plan)

## M4 and M5 social progression

- [x] **Does group progression still match the per-hit rule?**
  - **Decision:** yes, gains are shared **per hit**.
  - **Eligibility:** taken at the hit's tick relative to the hitter. Another zone on the same map gets nothing.
  - **Friendship points:** at the killing tick, among that hit's eligible set.
  - **Proof:** `party_share.json` case `two_hit_kill`, ending at A 127 / 139, B 127 / 127, C 82 / 82, D 0.
  - **Rule:** [M4 D22](2026-12-02-m4-together.md#3-decisions-made-in-this-plan)

## M6 mastery

- [x] **Can one player finish chapter 4 on an empty server?**
  - **Decision:** yes. The exchange step is delivering a Courier Parcel to the Ashgate courier NPC.
  - **Optional:** a real trade or mail is the side quest "First Exchange".
  - **Proof:** chapter 4 run with one account, no clan invite and no other player.
  - **Rule:** [M6 D25](2026-12-02-m6-mastery.md#3-decisions-made-in-this-plan)
- [x] **When should the Azure chapter become actionable?**
  - **Decision:** at 40M Power (Vanguard III), the same value as the gate.
  - **Journal:** shows the chapter locked with its requirement after chapter 5.
  - **Proof:** checks at 15M, at 39,999,999 and at 40M.
  - **Rule:** [M6 D26](2026-12-02-m6-mastery.md#3-decisions-made-in-this-plan); [05 §3](../game-design/05-quests-and-npcs.md#3-main-quest-chapters-outline) updated.

## M7 companions and bosses

- [x] **Is there a stat reset outside the Renewal wish?**
  - **Decision:** yes, one free reset per character. There is no Gem-priced reset in v1.
  - **Refund:** uses the current training curve.
  - **Price increases:** a release that raises training prices grants one extra free reset.
  - **Proof:** `stat_reset.json` (19,500 refund; 23,400 after a price change, `free_resets = 2`).
  - **Rule:** [M7 D26](2026-12-02-m7-companions-and-legends.md#3-decisions-made-in-this-plan)
- [x] **Do support-only players need participation credit?**
  - **Decision:** yes. Effective healing on players the boss hit, and shield absorption, count at 50% toward the participation chest.
  - **Damage only:** the ranking and the last-hit bonus.
  - **Proof:** `boss_rewards.json` with healer 200 (chest) and 198 (none), damage dealer and idle cases.
  - **Rule:** [M7 D27](2026-12-02-m7-companions-and-legends.md#3-decisions-made-in-this-plan)

## M8 endgame and operations

- [x] **What advances the bracket on a perfect tie or double no-show?**
  - **Decision:** a perfect tie goes to the higher seed.
  - **Double no-show:** both lose and the next opponent advances by walkover. If both finalists are absent, there is no champion that week.
  - **Restarts:** results are stored after each round, so a restart replays them.
  - **Proof:** `bracket.json` and `round_result.json` cases.
  - **Rule:** [M8 D29](2026-12-02-m8-live-service.md#31-m8a)
- [x] **How is a 5% fee rounded in whole Gold?**
  - **Decision:** `fee = floor(price × 5%)` with no minimum. The seller gets the rest.
  - **Examples:** prices 1 / 19 / 20 / 21 give fees 0 / 0 / 1 / 1.
  - **Ledger:** a fee row is written only when the fee is above 0.
  - **Proof:** `market_fee.json`; UI preview.
  - **Rule:** [M8 D30](2026-12-02-m8-live-service.md#31-m8a)
- [x] **What survives account deletion and a backup restore?**
  - **Decision:** the deletion job cleans every table that links to the player first.
    - **Mail sent to the player:** returned to the senders.
    - **Mail the player sent:** stays claimable by the recipients.
    - **Reports:** names are scrubbed.
    - **Hall of fame:** names are scrubbed.
    - **Rankings and logs:** the player's rows are deleted.
    - **Kept with only the random UUID:** ledger, trades and boss credit.
  - **Restores:** each deletion is appended to `deletions.jsonl` on the backup volume. After a restore, maintenance mode stays on until `gameserver deletions reapply` has run.
  - **Proof:** M8b tasks B7 and B9, with checks for the deleted player and the other mail participant.
  - **Rule:** [M8 D31](2026-12-02-m8-live-service.md#32-m8b)

## Recorded plan decisions

| Milestone | Already specified | Evidence |
|---|---|---|
| M0 | Default game and preview ports, three wire race names, one character per account, Go module path and scaffold commit convention | [Scaffold and source links](2026-12-02-codebase-scaffold.md#10-m0-decisions-in-the-repository) |
| M1 | Race villages 1–3, shared field 4, hub 5. Trainable base Crit caps at 100‰, total Crit at 500‰. Village revive is free. M0 protocol compatibility lasts through M1 | [M1 rules and data](2026-12-02-m1-hunt-and-grow.md#3-decisions-made-in-this-plan) |
| M2 | Shared drops with a 15-second owner window, wallet-funded revive and 10 welcome Gems. Wallet balances and the combat checkpoint have separate ownership | [M2 rules](2026-12-02-m2-gear-up.md#3-decisions-made-in-this-plan) |
| M3 | Text and portrait dialogue in Vietnamese and English, a consumable Warp Stone and a solo realm encounter. Party entry arrives in M4, the persistent tree in M7 | [M3 plan](2026-12-02-m3-the-path.md) |
| M4–M5 | World chat costs 100 Gold. Eligible party sizes 1–5 use 1000 / 900 / 820 / 760 / 700‰. Daily limits use fixed UTC+7 midnight. Clan alliances are outside v1 | [M4 rules](2026-12-02-m4-together.md#3-decisions-made-in-this-plan) · [M5 scope](2026-12-02-m5-clans-and-routine.md#2-scope) |
| M6–M8a | Towns are safe, Ember fields are flagged, Clan War and Hollow Moon fields allow free PvP. Field PvP deaths return to the village without a Gold penalty and kills give no Power. Clan War uses arena respawns | [M6 PvP](2026-12-02-m6-mastery.md#3-decisions-made-in-this-plan) · [M8a Hollow Moon](2026-12-02-m8-live-service.md#31-m8a) |
| M7–M8b | M7 uses one announced world-boss zone with capacity 40 and leaves out Apprentice merging. M8a covers endgame and M8b covers operations. Real-money Gem purchases are outside v1 | [M7 scope and rules](2026-12-02-m7-companions-and-legends.md#2-scope) · [Design scope](../game-design/README.md#6-out-of-scope-for-this-design-version) |

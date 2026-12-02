# Decisions to revisit by milestone

The detailed milestone plans record the v1 scope. Use this checklist when a choice still changes what a player sees, what a test must assert, or which milestone owns a feature. The checks below are open. A proposed answer is a starting point for the named owner.

At each milestone review, record the answer, reviewer and date beside the item. Link the updated design rule and acceptance test, or the measurement that resolved it. Mark the item complete when those agree. If the decision moves, give it a new milestone and record what the current build will do.

## M1 combat and protocol

- [ ] **Client and combat design — How does repeated attack stop on touch?** M1 specifies hold-to-repeat. Decide whether to add a persistent toggle after testing release, loss of focus, target death and map transfer on touch. Record which actions cancel the next cast. Keep player pass-through as the M0 baseline unless the two-player doorway test gives a reason to add collisions. [Combat questions](../game-design/03-combat-and-skills.md#13-open-questions) · [M0 movement](../../servers/internal/domain/world/world.go)
- [ ] **Protocol owner — Can new types live in imported files with the shipped generators?** Run A1 on two files with an imported type and an optional scalar, including absent versus explicitly zero. Read unknown fields with the saved M0 decoder and record both client/server version directions in the M1 matrix. A passing two-file result permits imports for new types. The fallback is one schema file. [M1 compatibility matrix](2026-12-02-m1-hunt-and-grow.md#10-compatibility-and-migration-matrix) · [Buf configuration](../../proto/buf.yaml)
- [ ] **Server owner — Which zone can accept movement after an uncertain transfer commit?** Delay the destination write past the initial hold and lose its reply. Check the stored map and revision, both zone counts and the reconnect snapshot. Close this when committed and rolled-back transfers each leave one playable owner. [M1 transfer protocol](2026-12-02-m1-hunt-and-grow.md#64-transfers-portal-zone-switch-village-revive)

## M2 items and currency

- [ ] **Economy and server owners — How will a paid use survive a restart?** Evaluate the pending-effect receipt in M2 against checkpoint and refund behavior. Restart at each documented boundary for both a consumable and a Gem revive. Check final HP/EP, inventory, wallet and ledger on reconnect. For ground loot, delay the grant beyond its timeout and reconcile one award across competing characters. [M2 transaction flows](2026-12-02-m2-gear-up.md#64-flows)
- [ ] **Economy design — Is another recurring Gold sink needed?** The design proposes omitting durability and repair. Use the M2 source/sink report to record net Gold per active hour at starter and higher gear tiers. Revisit when M8a Refine and fees are measurable. A decision to add repair needs a price curve and an owner for UI and persistence. [Economy questions](../game-design/04-items-and-economy.md#15-open-questions)

## M3 quests and travel

- [ ] **Content owner — Where does Focus Training ship?** M1 deferred the Training Ground to M3. The M3 task list has no map, activity or test for it. Either allocate a map, estimate the work and test 50% connected gains and the two-hour stop, or assign a later milestone and keep it off the M3 route. [Training design](../game-design/02-characters-and-progression.md#5-training-ground-idle-progression) · [M3 scope](2026-12-02-m3-the-path.md#2-scope)
- [ ] **Economy and content owners — How often is a free Warp Stone available?** M3 spends a stone on successful travel and supplies stones in chapter 1. The M5 calendar gives stones on loop days 3 and 6. The original proposal also offered one daily. Choose the supply schedule and record a seven-day inventory fixture including a failed warp with a full destination. [M3 chapters](2026-12-02-m3-the-path.md#45-quests-dataquestsjson) · [M5 reward table](2026-12-02-m5-clans-and-routine.md#42-datadailyjson)

## M4 and M5 social progression

- [ ] **Gameplay and QA — Does group progression still match the per-hit rule?** Record two hits by different party members, a member leaving range and the killing blow. Reconcile total Power and Potential with the hit vectors. Each qualifying friendship pair gains one point for the kill. Include a member on the same map in a different zone. [Party flow](2026-12-02-m4-together.md#64-flows) · [Base gain formula](../game-design/02-characters-and-progression.md#3-power-and-potential)

## M6 mastery

- [ ] **Quest design — Can one player finish chapter 4 on an empty server?** The clan guide covers a solo player at the clan step. The next trade or mail step still needs a recipient. Decide whether an NPC exchange or a dialogue demonstration counts, then run the chapter with one account, no clan invitation and no player mail recipient. Refine is an M8a side quest. [M6 chapter rules](2026-12-02-m6-mastery.md#3-decisions-made-in-this-plan)
- [ ] **Content and balance — When should the Azure chapter become actionable?** Chapter 6 names Vanguard II (15M Power). The map-19 gate opens at 40M (Vanguard III). Decide whether the journal previews the chapter at 15M or first offers it at 40M. Verify the hint at 15M, the locked portal just below 40M and entry at 40M. [Rank thresholds](../game-design/02-characters-and-progression.md#ranks) · [M7 maps](2026-12-02-m7-companions-and-legends.md#42-maps)

## M7 companions and bosses

- [ ] **Progression design — Is there a stat reset outside the Renewal wish?** Decide whether the wish alone is sufficient or whether to add a first-free reset and paid repeats. If training prices change between versions, choose whether Renewal refunds historical spending or the current curve. Close with a pre-change character fixture and an exact Potential refund. [Renewal rule](2026-12-02-m7-companions-and-legends.md#3-decisions-made-in-this-plan)
- [ ] **Encounter design — Do support-only players need participation credit?** The M7 baseline counts actual damage, including owner-attributed pets, and gives a chest at 1% of boss HP. Record healer outcomes in the raid playtest. Keep or revise the baseline using concrete examples for a healer, a damage dealer and an idle participant, alongside the existing 99/100-HP fixture. [Boss rewards](2026-12-02-m7-companions-and-legends.md#43-test-vectors)

## M8 endgame and operations

- [ ] **Tournament design — What advances the bracket on a perfect tie or double no-show?** D15 tests remaining HP percentage and then damage. Select a bounded final outcome for equal values and for two absences. Add both to the bracket fixtures and replay the result after restart. [M8a tournament rules](2026-12-02-m8-live-service.md#31-m8a)
- [ ] **Economy design — How is a 5% fee rounded in whole Gold?** Proposed rule: floor the fee once and give the seller the remainder. For prices 1, 19, 20 and 21, the fees would be 0, 0, 1 and 1. A minimum fee changes low-price listings. Record the chosen examples in the UI preview and ledger tests so buyer debit equals seller credit plus fee. [M8a market](2026-12-02-m8-live-service.md#31-m8a)
- [ ] **Operations and product — What survives account deletion and a backup restore?** List the disposition of wallet history, mail escrow belonging to other players, chat reports, ranking generations and tournament names. A retained character UUID can still join to identifying records. Define how an older restore reapplies completed deletion requests before reopening. Close with a disposable restore fixture and checks for both the deleted player and the other mail participant. [M8b account and backup design](2026-12-02-m8-live-service.md#32-m8b)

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

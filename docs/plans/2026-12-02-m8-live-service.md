# Plan: Milestone 8 — "Live service" (endgame sinks, competition, operations)

> Status: **Approved** (2026-12-02), as two releases M8a and M8b. This is the last milestone plan.
> Created: 2026-12-02
> Roadmap entry: [2026-12-02-feature-roadmap.md §4 M8](2026-12-02-feature-roadmap.md#m8--live-service-refine-infuse-consignment-rankings-tournament-admin-anti-cheat--6-weeks)
> Previous milestones: [M1](2026-12-02-m1-hunt-and-grow.md) … [M7](2026-12-02-m7-companions-and-legends.md) (all must be done first)
> Design sources: [04 §7–8, §10, §12](../game-design/04-items-and-economy.md#7-refine-1--8) (Refine, Infuse, Gem shop, consignment), [08 Live-ops and meta](../game-design/08-liveops-and-meta.md) (§3–8), [07 §6 Grand Tournament](../game-design/07-companions-bosses-events.md#6-grand-tournament-m8), [01 realm outline](../game-design/01-world-and-maps.md#realm-outline)
> Language of code, comments, commits and docs: English

M8 is the last planned milestone. It is planned as **two releases** that each ship on their own:

- **M8a "Endgame":** Refine, Infuse, consignment board, Gem shop, Hollow Moon and chapter 8, rankings and weekly rewards, Grand Tournament.
- **M8b "Operations":** admin CLI and internal API, moderation, gift codes, maintenance mode, account safety, anti-cheat analytics, the nightly audit job, backups and the restore drill, and the launch load test.

Two developers can work on M8a and M8b concurrently. The documented upgrade path applies 00010 before 00011. M8b acceptance uses an M8a client and a backup containing a weekly reward receipt.

## 1. Goal

> Endgame players sink Gold and materials into Refine and Infuse, trade on the consignment board, explore the
> Hollow Moon and compete on rankings and in the weekly tournament. The team can run the game: moderate,
> compensate, issue gift codes, find bots, prove the economy reconciles every night, and restore from backup.

### Definition of Done — M8a

- [ ] `refine.json` vectors pass: success rates, costs, the +6 to +8 failure drop and Guard Charm, and +8% base stats per level. `TestRefineDistribution` (10,000 seeded attempts per level) stays within ±1 percentage point of each published rate.
- [ ] `TestMarketStorm` (integration, `-race`): 50 buyers race for 20 listings for 60 s. Each listing sells at most once, a seller's offline proceeds arrive, expired listings return the item, and the audit is clean, including escrow.
- [ ] `TestRankingSwap`: readers never see an empty or half-built board during a refresh. A page from an older generation makes the client restart at page one. Equal Power at places 50, 100 and 1,000 keeps a stable order. Weekly rewards are frozen at the reset and pay once on retry.
- [ ] `TestM8Tournament` (e2e, fake clock): 16 bots sign up in one tier. The bracket runs best-of-3 rounds of 60 s with no consumables. No-shows lose, a champion is crowned, and rewards and the hall of fame are written once.
- [ ] A new player route: chapter 8 can be played from map 28 to its last boss on Web and Android (seeded Power).
- [ ] Coverage ≥ 80% (100% on `domain/refine`, `domain/infuse`, `domain/market`, `domain/ranking`, `domain/tournament`); lint 0 issues; client tests and smoke pass.

### Definition of Done — M8b

- [ ] The audit job finds planted ledger, item, escrow and clan fund faults in its nightly run, and raises the alert metric.
- [ ] The admin API cannot be reached on any published port (compose test). A wrong token gets 401 in constant time. Every admin action writes an `admin_audit` row.
- [ ] `TestGiftCodeRace`: 50 concurrent redemptions of a single-use code succeed exactly once; the global cap and expiry hold.
- [ ] Maintenance mode blocks new logins with the end time, counts down for online players, and saves everyone on shutdown.
- [ ] Account safety: a password change revokes other sessions; "log out everywhere" works; an account deletion request can be cancelled for 14 days and then runs the deletion policy across live data and backups. Check retained ledger IDs for links to identifying records as part of the [M8b decision](2026-12-02-decision-checklist.md#m8-endgame-and-operations).
- [ ] Restore drill: a backup restored into a disposable database passes the audit, and a sampled inventory, mail attachment and weekly reward receipt match the backup. Backup age and restore time are recorded.
- [ ] **Launch load test:** 500 bots across all maps for 30 minutes. Zone tick p99 stays under 2 ms and the RSS of the whole stack stays under 1 GiB.

## 2. Scope

### In scope

**M8a**
- Refine +1 to +8 with Guard Charms; auras at +7 and +8; server announcement at +8.
- Infuse: sockets, Socket Drills, 7 crystal kinds × 5 grades, combining, removing.
- Consignment board.
- Gem shop with cosmetics and convenience items, including mount skins.
- Hollow Moon maps 29–36, chapter 8, the permanent Oracle Altar, free PvP fields.
- Rankings (Power, Power by race, clan, weekly boss hunter, tournament hall of fame) and weekly rewards.
- Grand Tournament.
- **Deferred items that land here:** the chapter 4 Refine side quest, Refine achievements, the Dusk Relic from Hollow Moon mobs.

**M8b**
- Admin CLI and internal API with an audit log: grant, ban, mute, kick, announce, events reload, gift code creation, maintenance.
- A read-only page for the report queue and review flags.
- Moderation notices for affected players.
- Gift codes.
- Maintenance mode.
- Account safety: change password, session list, log out everywhere, account deletion, hourly play-time reminder on mobile.
- Anti-cheat analytics flags.
- The nightly audit job.
- Daily `pg_dump` and the restore drill.
- The launch load test.

### Deferred, with reasons

| Item | Design doc | Moved to | Why |
|---|---|---|---|
| Email binding for account recovery | 08 §8 | After launch | Needs an email provider and verification flow |
| Real-money purchases | README | Out of scope | The design keeps purchases out of scope |
| Automatic bans | 08 §6 | Not planned for v1 | The design asks for review flags, not automatic action |
| Point-in-time recovery, dashboards | 08 §7 | Later ops plan | The design defers them |
| Multi-process deployment (Redis presence, Pub/Sub chat) | 06 §1, §6 | When load needs it | One process meets the launch load target |

## 3. Decisions made in this plan

### 3.1 M8a

| # | Decision | Reason |
|---|---|---|
| D1 | **Refine RNG.** Attempts draw from a server RNG (`math/rand/v2` ChaCha8, seeded from `crypto/rand` at start) that is separate from the zone RNG. Each attempt writes `refine_log (item, from, to, roll, rate, charm, op_id)` in the same transaction as the cost and result | [04 §7](../game-design/04-items-and-economy.md#7-refine-1--8): server RNG and a log of every roll; a separate stream keeps zone tests deterministic |
| D2 | Refine is an economy operation with an `op_id` (M2). The item may be in the bag or equipped; an equipped item's new stats reach the zone through `SetMods` after commit. A Guard Charm is consumed only when the attempt fails at +6 to +8 | Consistent with M2 equip rules; players do not lose a charm on a success |
| D3 | Refine bonus: +8% of the item's **base** stats per level, applied in `stats.Compute`. Gear visuals in `EntitySpawned` gain the refine level for the +7/+8 aura. A +8 result sends a system announcement | [04 §7](../game-design/04-items-and-economy.md#7-refine-1--8) |
| D4 | **Sockets.** From M8a, new gear rolls 0–2 sockets on drop (`drops.json` weight per tier). Older items keep 0 and can be drilled. Socket Drill opens one, up to 3. Crystals are stackable items; inserting moves one into the item's `sockets` JSON (the crystal item row is deleted with an `infuse_insert` ledger row), removing re-creates it (`infuse_remove`) for a Gold fee | [04 §8](../game-design/04-items-and-economy.md#8-infuse-sockets-and-crystals); the ledger stays exact when a crystal leaves the item table |
| D5 | Combining 3 crystals of a kind and grade gives 1 of the next grade for a Gold fee; it always succeeds | [04 §8](../game-design/04-items-and-economy.md#8-infuse-sockets-and-crystals) states no failure chance |
| D6 | **Container 5 becomes generic escrow.** A listed item moves to container 5 on the seller. The audit rule becomes "every container-5 item has exactly one `mail_attachments` row or one active `market_listings` row" | Reuses the M4 escrow container and guard; no constraint change |
| D7 | **Consignment board.** Power ≥ 1.5M, up to 10 active listings per character, a fixed price from 1 to 2B Gold, 48 h duration, no bound items, no Gems. A listing cannot be edited, only cancelled. On a sale, the buyer pays the price, the seller receives 95% directly in the wallet (ledger `market_sale`), and 5% is destroyed (`market_fee`, a sink). The seller gets a system mail notice. Both wallets are locked in ID order with M4's `WithCharacters` | [04 §12](../game-design/04-items-and-economy.md#12-trading-player-to-player) |
| D8 | An expired or cancelled listing returns the item to the bag if it fits; otherwise it becomes a mail attachment to the seller (the item stays in container 5, and a `mail_attachments` row replaces the listing). Expiry runs in the M4 mail expiry worker | No item is ever stuck; one worker handles timed escrow |
| D9 | Market search: by category, template, name prefix and refine level, sorted by price or newest, with keyset pagination (20 per page). Buys are limited to 2 per second per session | Keeps queries indexed and bot buying bounded |
| D10 | **Gem shop** uses the M2 shop structure with `currency: gems`. It sells cosmetics (mount skins at the existing speed tiers, titles, name colours), Guard Charms, Socket Drills, bag slots and Seed Tree speed-ups. No item gives stats directly | [04 §10](../game-design/04-items-and-economy.md#10-shops) |
| D11 | **Rankings.** Every 5 minutes (Power boards) or 10 minutes (clan), a refresh reads one PostgreSQL snapshot ordered by `power DESC, id ASC`. It writes the positions of **all** ranked characters to `ranking_positions (board, generation, character_id, position)`, then builds a new Redis ZSET of the top 1,000 with the position as the score, then publishes the generation key. The previous generation is kept until the next one is published | [08 §3](../game-design/08-liveops-and-meta.md#3-rankings): positions as scores avoid float rounding, and the SQL table answers "my position" outside the top 1,000 |
| D12 | `RankingPage{board, page, generation}` returns 50 rows, the generation and its refresh time, plus the asker's own position. If the requested generation is no longer current, the reply says so and the client restarts at page one | [08 §3](../game-design/08-liveops-and-meta.md#3-rankings) |
| D13 | **Weekly boards and rewards.** The boss hunter board sums credited damage from M7 `boss_runs` within the ISO week (UTC+7). At Monday 00:00 the standings are frozen into `weekly_standings`; at 00:05 the top 100 get system mail with receipts keyed `(board, week, character)`. The scheduler (M7 `app/events`) drives both steps | [08 §3](../game-design/08-liveops-and-meta.md#3-rankings) |
| D14 | **Hollow Moon.** Maps 29 (hub, `pvp: off`, permanent Oracle Altar), 30–35 (fields, `pvp: free`, low gravity through the map's `gravity` value in `world.Step`), 36 (endgame boss instance). Gate at 1.2B Power. Free PvP excludes party and clan members and gives no reward ([M6 deferral](2026-12-02-m6-mastery.md#2-scope)). Dusk Relics also drop from Hollow Moon mobs | [01 §10 proposal](../game-design/01-world-and-maps.md#10-open-questions): town off, field flagged, Hollow Moon free |
| D15 | **Grand Tournament.** Weekly on Friday 20:00 UTC+7 in 3 tiers (Novice–Adept, Vanguard, Master and above). Sign-up closes 30 minutes before. Single elimination, seeded by Power, with byes; at most 64 per tier (the first 64 to sign up). Each match runs in a private arena instance, best of 3 rounds of 60 s at PvP scale, with no consumables and no Apprentices (M7 D4). A round ends at 1 HP (duel rule) or on time; on time, the higher HP percentage wins, then the higher damage dealt. A player absent 60 s after the match opens loses it. A disconnect loses the current round, and a reconnect resumes the match | [07 §6](../game-design/07-companions-bosses-events.md#6-grand-tournament-m8) |
| D16 | Tournament rewards (titles, Gems, a champion aura cosmetic) and the hall of fame are written in one transaction per tier and week, with a receipt keyed `(tier, week)` | Same receipt rule as earlier milestones |

### 3.2 M8b

| # | Decision | Reason |
|---|---|---|
| D17 | **Internal API** runs on the existing internal listener (`INTERNAL_ADDR`, M1 D11) under `/admin/`. It requires `ADMIN_TOKEN` from the environment, compared with `crypto/subtle.ConstantTimeCompare`. The compose file never publishes the port; a CI test parses the compose file and fails if it does | [08 §5](../game-design/08-liveops-and-meta.md#5-admin-and-moderation-tools) |
| D18 | Every admin action, from the API or the CLI, writes `admin_audit (at, admin, action, target, payload)` in the same transaction as its effect. The admin name comes from a required `X-Admin` header (API) or `--admin` flag (CLI) | [08 §5](../game-design/08-liveops-and-meta.md#5-admin-and-moderation-tools) |
| D19 | **Sanctions** live in `account_sanctions (account, kind ban/mute, until, reason, admin)`. Login rejects a banned account with the reason and end time. Presence caches mutes, and chat rejects muted senders. A kick closes the session after its checkpoint. The affected player sees a `ServerNotice` with the reason and end time | [08 §5](../game-design/08-liveops-and-meta.md#5-admin-and-moderation-tools) |
| D20 | **Report queue page.** The internal API serves a read-only HTML page (server-rendered with `html/template`, no JavaScript) listing open chat reports with their context, and review flags (D25). Actions are taken with the API or CLI, not from the page | [08 §5](../game-design/08-liveops-and-meta.md#5-admin-and-moderation-tools) asks for a simple read-only page; no admin UI to secure |
| D21 | **Gift codes.** The CLI creates codes and stores only `sha256(code)`; the plain code is printed once. Redemption is rate limited (5 per hour per account), locks the `gift_codes` row to check the global cap, inserts into `gift_code_uses` (unique on code and account), and sends the reward by system mail (M4 D15), all in one transaction | [08 §4](../game-design/08-liveops-and-meta.md#4-gift-codes) |
| D22 | **Maintenance mode** is set through the API (`until` time). New logins get `MAINTENANCE{until}`; online players get a `ServerNotice` countdown from 5 minutes; at zero the server runs the M0 graceful shutdown (save everyone). The flag is stored in Redis so a restarted server keeps it | [08 §1](../game-design/08-liveops-and-meta.md#1-client-version-and-content-handshake) |
| D23 | **Account safety.** Change password needs the current password and revokes all other sessions. The session list shows device, platform and last use. Deletion sets `accounts.delete_after = now + 14 days` and logs the account out; logging in during the window cancels it. A daily job deletes due accounts: characters cascade, ledger rows keep their character ID (no foreign key), and the account and character names are freed | [08 §8](../game-design/08-liveops-and-meta.md#8-account-and-player-safety) |
| D24 | **Nightly audit job** runs inside the gameserver at 03:00 UTC+7 from the scheduler, in one `REPEATABLE READ, READ ONLY` transaction with a statement timeout. It runs every audit check from M2, M4, M5 and M7. A mismatch increments `kirito_audit_failures_total`, logs the details, and appears on the report page | One consistent snapshot; no extra service to run |
| D25 | **Anti-cheat analytics** run nightly after the audit and write `review_flags (character, kind, score, details)`: Power or Gold per hour more than 4 standard deviations above the same rank band; sessions over 24 h without a 10-minute break; combat command timing with very low variance (the gateway records per-session inter-arrival statistics); and trade or mail graphs where 5 or more accounts send most of their Gold to one account. No automatic action | [08 §6](../game-design/08-liveops-and-meta.md#6-anti-cheat) |
| D26 | **Backups.** A compose `backup` profile runs `pg_dump -Fc` daily into a mounted volume and keeps 7 copies. `make restore-drill` restores the newest copy into a disposable Postgres container, runs `gameserver audit`, compares samples, and prints backup age and restore time | [08 §7](../game-design/08-liveops-and-meta.md#7-telemetry-and-operations) |
| D27 | **Migrations.** M8a ships `00010_endgame.sql`; M8b ships `00011_liveops.sql`. The roadmap slot `00010_liveops` is split accordingly | Each release migrates on its own |
| D28 | **Estimate is 6 weeks**, up from 4: M8a about 3.5 weeks, M8b about 2.5 weeks. Run in parallel by two people, the calendar time is about 3.5 weeks | The roadmap line held 12 systems; deferrals from M2–M7 add the Gem shop, moderation, account safety and Hollow Moon content |
| D29 | **Tournament ties and no-shows.** A round tied on HP percentage and on damage goes to the higher seed (lower seed number, stored with the bracket). Both players disconnecting mid-round is a tie. A double no-show is a loss for both, and the next-round opponent advances by walkover; a match between two walkovers is also a walkover. If both finalists are absent, there is no champion and no hall-of-fame row that week, and both get the 3rd–4th place rewards. Every round result is written to `tournaments.bracket` before the next round starts, so a restart replays from the stored state | Every match ends in a bounded number of steps with a stored, repeatable result. Fixtures added to `bracket.json` and `round_result.json`. Decided in the [checklist](2026-12-02-decision-checklist.md#m8-endgame-and-operations) |
| D30 | **Market fee rounding.** `fee = floor(price × 50 / 1000)`, seller receives `price − fee`, no minimum fee. Prices 1 / 19 / 20 / 21 / 2,000,000,000 give fees 0 / 0 / 1 / 1 / 100,000,000 and proceeds 1 / 19 / 19 / 20 / 1,900,000,000. Ledger: buyer −price, seller +proceeds, and a `market_fee` row only when the fee is above 0, so buyer debit = seller credit + fee. The listing form previews both numbers | One floor, exact integer ledger. Fixture `market_fee.json`. Decided in the [checklist](2026-12-02-decision-checklist.md#m8-endgame-and-operations) |
| D31 | **Account deletion and restores.** Before removing a due account, the job: cancels its market listings; returns unclaimed player mail sent **to** it to the senders (`mail_return`) and deletes its system mail; leaves mail it **sent** claimable by the recipients (sender shown as "Deleted player"), and if such mail expires unclaimed its items and Gold are destroyed (`mail_orphan_expired`); hands over clan leadership (M5); sets `chat_reports.reporter_id`/`reported_id` to NULL and replaces its name in report context with `[deleted]`; deletes its `ranking_positions`, `refine_log` and `events_analytics` rows; sets `hall_of_fame.champion_name` to "Deleted player" and `champion_id` to NULL. Kept with only the random character UUID: ledger, trades, boss run credit and weekly standings (rendered as "Deleted player"). `admin_audit` is kept. Each completed deletion appends `{account_id, character_ids, at}` to `deletions.jsonl` on the backup volume, outside the database dump. After any restore, maintenance mode stays on until `gameserver deletions reapply --file deletions.jsonl` has run | No identifying data survives in rows that keep the UUID; a restored backup cannot bring a deleted player back. The restore drill covers it (B9). Decided in the [checklist](2026-12-02-decision-checklist.md#m8-endgame-and-operations) |

## 4. Content and data files

| File | Content |
|---|---|
| `refine.json` | Rates, Gold formula per tier and level, stones, failure rules, the per-level bonus |
| `crystals.json` | 7 kinds (Ruby ATK, Jade HP max, Sapphire EP max, Onyx DEF, Topaz crit, Garnet crit damage, Pearl regeneration) × 5 grades with flat stats; combine and remove fees |
| `market.json` | Fee, duration, listing cap, price range, Power gate |
| `shops.json` | Gem shop entries |
| `rankings.json` | Boards, refresh intervals, sizes, weekly reward tables |
| `tournament.json` | Schedule, tiers, bracket size, round rules, rewards |
| `giftcode` | No file; codes are created by the CLI |
| Maps 29–36, mobs, bosses, chapter 8, i18n | Content for D14 and the chapter 4 Refine side quest |

### Test vectors

| File | Cases |
|---|---|
| `refine.json` (vectors) | Level, roll, charm → result level, costs; per-level stat bonus |
| `infuse.json` | Socket counts, insert, remove, combine; stat totals |
| `market_fee.json` | Price → seller proceeds and fee (D30): 1, 19, 20, 21 and 2B Gold |
| `ranking_ties.json` | Equal Power across page boundaries → positions |
| `bracket.json` | Sign-up lists → seeded brackets with byes for 2–64 players; double no-shows and walkover chains (D29); replay from stored state |
| `round_result.json` | HP, damage, timer → round winner; a perfect tie goes to the higher seed (D29) |

## 5. Protocol changes

`Hello.protocol` becomes **8** for M8a and **9** for M8b.

```proto
// M8a — ClientMessage.payload
RefineAction      refine_action      = 53;
InfuseAction      infuse_action      = 54;
MarketAction      market_action      = 55;
RankingPageReq    ranking_page_req   = 106;
TournamentAction  tournament_action  = 108;
// M8a — ServerMessage.payload
MarketPage        market_page        = 48;
RefineResult      refine_result      = 49;
RankingPage       ranking_page       = 107;
TournamentState   tournament_state   = 108;
TournamentMatch   tournament_match   = 109;

message RefineAction { OpId op = 1; bytes item_id = 2; bool use_charm = 3; }
message RefineResult { OpId op = 1; bytes item_id = 2; uint32 from = 3; uint32 to = 4; bool success = 5; bool charm_used = 6; }
message InfuseAction { oneof action { InfuseDrill drill = 1; InfuseInsert insert = 2; InfuseRemove remove = 3; InfuseCombine combine = 4; } }
message InfuseDrill { OpId op = 1; bytes item_id = 2; }
message InfuseInsert { OpId op = 1; bytes item_id = 2; uint32 socket = 3; bytes crystal_id = 4; }
message InfuseRemove { OpId op = 1; bytes item_id = 2; uint32 socket = 3; }
message InfuseCombine { OpId op = 1; uint32 crystal_template = 2; uint32 times = 3; }
message MarketAction { oneof action { MarketSearch search = 1; MarketList list = 2; MarketBuy buy = 3; bytes cancel = 4; bool mine = 5; } }
message MarketSearch { uint32 category = 1; uint32 template_id = 2; string name_prefix = 3; uint32 min_refine = 4;
                       MarketSort sort = 5; bytes after = 6; }
message MarketList { OpId op = 1; bytes item_id = 2; uint32 qty = 3; uint64 price = 4; }
message MarketBuy { OpId op = 1; bytes listing_id = 2; uint64 expected_price = 3; }
message MarketPage { repeated MarketListing listings = 1; bytes next = 2; }
message MarketListing { bytes listing_id = 1; ItemInstance item = 2; uint64 price = 3; string seller = 4; uint64 expires_ms = 5; }
message RankingPageReq { RankingBoard board = 1; uint32 page = 2; uint64 generation = 3; }
message RankingPage { RankingBoard board = 1; uint64 generation = 2; uint64 refreshed_ms = 3; repeated RankingRow rows = 4;
                      uint32 my_position = 5; bool generation_changed = 6; uint32 pages = 7; }
message RankingRow { uint32 position = 1; string name = 2; string clan_tag = 3; Race race = 4; uint64 value = 5; }
message TournamentAction { oneof action { bool sign_up = 1; bool withdraw = 2; bool info = 3; bool enter_match = 4; } }
message TournamentState { TournamentTier tier = 1; uint64 starts_ms = 2; uint64 signup_closes_ms = 3; bool signed_up = 4;
                          repeated BracketMatch bracket = 5; TournamentPhase phase = 6; }
message BracketMatch { uint32 round = 1; uint32 index = 2; string a = 3; string b = 4; string winner = 5; }
message TournamentMatch { uint32 round = 1; uint32 game = 2; uint32 wins_me = 3; uint32 wins_them = 4; uint64 ends_ms = 5; string opponent = 6; }

// M8b — ClientMessage.payload
RedeemCode        redeem_code        = 107;
AccountAction     account_action     = 109;
// M8b — ServerMessage.payload
AccountState      account_state      = 110;
ServerNotice      server_notice      = 111;

message RedeemCode { string code = 1; }
message AccountAction { oneof action { ChangePassword change_password = 1; bool list_sessions = 2; bool logout_all = 3;
                                       bool request_deletion = 4; bool cancel_deletion = 5; } }
message ChangePassword { string current = 1; string next = 2; }
message AccountState { repeated SessionInfo sessions = 1; uint64 delete_after_ms = 2; }
message SessionInfo { bytes session_id = 1; string platform = 2; string client_version = 3; uint64 last_used_ms = 4; bool current = 5; }
message ServerNotice { NoticeKind kind = 1; string text_key = 2; repeated TextArg args = 3; uint64 until_ms = 4; }

enum MarketSort { MARKET_SORT_UNSPECIFIED = 0; MARKET_SORT_PRICE_ASC = 1; MARKET_SORT_PRICE_DESC = 2; MARKET_SORT_NEWEST = 3; }
enum RankingBoard { RANKING_BOARD_UNSPECIFIED = 0; RANKING_BOARD_POWER = 1; RANKING_BOARD_POWER_HUMAN = 2; RANKING_BOARD_POWER_SAGE = 3;
                    RANKING_BOARD_POWER_WARRIOR = 4; RANKING_BOARD_CLAN = 5; RANKING_BOARD_BOSS_WEEKLY = 6; RANKING_BOARD_HALL_OF_FAME = 7; }
enum TournamentTier { TOURNAMENT_TIER_UNSPECIFIED = 0; TOURNAMENT_TIER_ADEPT = 1; TOURNAMENT_TIER_VANGUARD = 2; TOURNAMENT_TIER_MASTER = 3; }
enum TournamentPhase { TOURNAMENT_PHASE_UNSPECIFIED = 0; TOURNAMENT_PHASE_SIGNUP = 1; TOURNAMENT_PHASE_RUNNING = 2; TOURNAMENT_PHASE_DONE = 3; }
enum NoticeKind { NOTICE_KIND_UNSPECIFIED = 0; NOTICE_KIND_MAINTENANCE = 1; NOTICE_KIND_BAN = 2; NOTICE_KIND_MUTE = 3;
                  NOTICE_KIND_KICK = 4; NOTICE_KIND_ANNOUNCEMENT = 5; NOTICE_KIND_PLAYTIME = 6; }
// ErrorCode (each with the ERROR_CODE_ prefix): REFINE_MAX = 81; NO_SOCKET = 82; SOCKET_FULL = 83; LISTING_GONE = 84;
//   LISTING_LIMIT = 85; PRICE_CHANGED = 86; RANKING_STALE = 87; TOURNAMENT_CLOSED = 88; MAINTENANCE = 89; BANNED = 90;
//   MUTED = 91; CODE_INVALID = 92; CODE_USED = 93; WRONG_PASSWORD = 94;
```

Notes:
- `MarketBuy.expected_price` protects against buying a different listing after a client cache mix-up. Listings cannot change price (D7), so a mismatch means the client is out of date.
- `MAINTENANCE`, `BANNED` and `MUTED` errors are also sent before login, so even a protocol-8 client shows them (as a generic error with its key).
- New fixtures: `server_market_page.bin`, `server_ranking_page.bin`, `server_tournament_state.bin`, `server_notice.bin`.

## 6. Server design

### 6.1 Domain (pure, 100% coverage)

| Package | Content |
|---|---|
| `domain/refine` | Rate and cost lookup; `Attempt(level, roll, charm)`; bonus mods |
| `domain/infuse` | Socket rules; insert, remove, combine; stat totals |
| `domain/market` | Listing validation; fee split; expiry; search filter normalisation |
| `domain/ranking` | Position assignment with ties; page slicing; generation rules |
| `domain/tournament` | Seeding and byes; round and match results; no-show and disconnect rules |
| `domain/analytics` | Outlier scoring; break detection; timing variance; trade graph concentration |

### 6.2 App services

| Package | Responsibility |
|---|---|
| `app/forge` | Refine and Infuse transactions, logs, announcements |
| `app/market` | List, cancel, search, buy (two-wallet lock), expiry handoff to the mail worker |
| `app/ranking` | Refresh jobs, Redis generations, `ranking_positions`, weekly freeze and reward mail |
| `app/tournament` | Sign-up, brackets, arena instances, match flow, rewards, hall of fame |
| `app/admin` | Use cases shared by CLI and API: grant, sanction, kick, announce, events reload, gift codes, maintenance |
| `adapter/adminhttp` | `/admin/` handlers, token check, report page templates |
| `app/account` | Password change, sessions, deletion requests and the deletion job, play-time notice timer |
| `app/giftcode` | Redemption |
| `app/ops` | Nightly audit, analytics flags, backup status metric |

### 6.3 Zone changes

- **Refine:** refine levels and auras in the gear visuals.
- **Arena instances:** match rules, round timers and the no-consumable rule.
- **Hollow Moon:** low gravity uses the existing map `gravity` field, with movement vectors added for gravity 0.5.
- **Combat timing:** each session records inter-arrival statistics for combat commands (count, mean and variance in one running summary) for the analytics job.

### 6.4 Persistence

```sql
-- 00010_endgame.sql (M8a)
-- +goose Up
CREATE TABLE refine_log (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  item_id uuid NOT NULL, character_id uuid NOT NULL, from_level smallint NOT NULL, to_level smallint NOT NULL,
  roll integer NOT NULL, rate_permille integer NOT NULL, charm boolean NOT NULL, op_id bytea NOT NULL UNIQUE,
  at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX refine_log_character_idx ON refine_log (character_id, at DESC);
CREATE TABLE market_listings (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  seller_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  item_id uuid NOT NULL UNIQUE REFERENCES items(id),
  template_id integer NOT NULL, category smallint NOT NULL, name_lower text NOT NULL, refine smallint NOT NULL,
  qty integer NOT NULL, price bigint NOT NULL CHECK (price BETWEEN 1 AND 2000000000),
  expires_at timestamptz NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX market_category_price_idx ON market_listings (category, price, id);
CREATE INDEX market_template_price_idx ON market_listings (template_id, price, id);
CREATE INDEX market_newest_idx ON market_listings (created_at DESC, id);
CREATE INDEX market_seller_idx ON market_listings (seller_id);
CREATE INDEX market_expiry_idx ON market_listings (expires_at);
CREATE TABLE ranking_positions (
  board smallint NOT NULL, generation bigint NOT NULL, subject_id uuid NOT NULL, position integer NOT NULL, value bigint NOT NULL,
  PRIMARY KEY (board, generation, subject_id)
);
CREATE TABLE weekly_standings (
  board smallint NOT NULL, week text NOT NULL, subject_id uuid NOT NULL, position integer NOT NULL, value bigint NOT NULL,
  rewarded_at timestamptz,
  PRIMARY KEY (board, week, subject_id)
);
CREATE TABLE tournaments (
  id text PRIMARY KEY,                           -- 'adept:2027-W05'
  tier smallint NOT NULL, state smallint NOT NULL, bracket jsonb NOT NULL DEFAULT '[]', rewarded_at timestamptz
);
CREATE TABLE tournament_entries (
  tournament_id text NOT NULL REFERENCES tournaments(id),
  character_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  seed smallint, final_place smallint, signed_up_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tournament_id, character_id)
);
CREATE TABLE hall_of_fame (
  tournament_id text PRIMARY KEY REFERENCES tournaments(id), champion_id uuid, champion_name text NOT NULL, at timestamptz NOT NULL
);
-- +goose Down
DROP TABLE hall_of_fame; DROP TABLE tournament_entries; DROP TABLE tournaments; DROP TABLE weekly_standings;
DROP TABLE ranking_positions; DROP TABLE market_listings; DROP TABLE refine_log;
```

```sql
-- 00011_liveops.sql (M8b)
-- +goose Up
CREATE TABLE admin_audit (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, at timestamptz NOT NULL DEFAULT now(),
  admin text NOT NULL, action text NOT NULL, target text, payload jsonb NOT NULL DEFAULT '{}'
);
CREATE TABLE account_sanctions (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  kind smallint NOT NULL, until timestamptz NOT NULL, reason text NOT NULL, admin text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(), lifted_at timestamptz
);
CREATE INDEX account_sanctions_active_idx ON account_sanctions (account_id, kind, until) WHERE lifted_at IS NULL;
CREATE TABLE gift_codes (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, code_hash bytea NOT NULL UNIQUE,
  reward jsonb NOT NULL, starts_at timestamptz NOT NULL, ends_at timestamptz NOT NULL,
  global_cap integer, uses integer NOT NULL DEFAULT 0, per_account smallint NOT NULL DEFAULT 1, min_rank text,
  created_by text NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE gift_code_uses (
  code_id bigint NOT NULL REFERENCES gift_codes(id), account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  n smallint NOT NULL DEFAULT 1, at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (code_id, account_id, n)
);
CREATE TABLE review_flags (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, character_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  kind text NOT NULL, score integer NOT NULL, details jsonb NOT NULL, day date NOT NULL, status smallint NOT NULL DEFAULT 1,
  UNIQUE (character_id, kind, day)
);
ALTER TABLE accounts ADD COLUMN delete_after timestamptz;
-- +goose Down
ALTER TABLE accounts DROP COLUMN delete_after;
DROP TABLE review_flags; DROP TABLE gift_code_uses; DROP TABLE gift_codes; DROP TABLE account_sanctions; DROP TABLE admin_audit;
```

- `market_listings.name_lower` is filled from display data at listing time, so search needs no join with content.
- Sessions for the session list come from the existing auth session store (Redis in M0). Each session gains platform, client version and last-used fields.

### 6.5 Metrics

| Metric | Type | Labels |
|---|---|---|
| `kirito_refine_attempts_total` | counter | `to_level`, `outcome` |
| `kirito_market_total` | counter | `action` (list / sale / cancel / expire) |
| `kirito_market_gold` | counter | `direction` (traded / fee) |
| `kirito_ranking_refresh_seconds` | histogram | `board` |
| `kirito_tournament_matches_total` | counter | `tier`, `result` |
| `kirito_admin_actions_total` | counter | `action` |
| `kirito_audit_failures_total` | counter | `check` |
| `kirito_review_flags_total` | counter | `kind` |
| `kirito_backup_age_seconds` | gauge | — |

## 7. Client design

| Path | Responsibility |
|---|---|
| `features/forge/refine_window.gd` | Item slot, rate and cost, charm toggle, roll animation, result |
| `features/forge/infuse_window.gd` | Sockets, crystal picker, drill, combine, remove |
| `features/market/market_window.gd` | Search with filters and sort, paged results, buy with confirmation, my listings, list an item with fee preview |
| `features/shop/gem_shop.gd` | Gem shop tab in the shop window, cosmetic previews |
| `features/ranking/ranking_window.gd` | Boards, pages, own position, generation restart handling |
| `features/tournament/tournament_window.gd` | Sign-up, bracket view, match HUD (round, wins, timer) |
| `features/account/account_window.gd` | Change password, sessions, log out everywhere, deletion request and countdown |
| `features/system/server_notice.gd` | Maintenance countdown, sanctions, announcements, hourly play-time reminder on mobile |
| `features/settings/redeem_code.gd` | Code entry |
| `app/tests/smoke/m8_live.gd` | Headless: refine to +1, list and buy on the market between two clients, open rankings, redeem a test code |

## 8. Implementation tasks

Same rules as earlier milestones: TDD, one commit per task, done only when the check passes.

### M8a

| # | Task | Done when |
|---|---|---|
| A1 | M8a messages; protocol-8 entries | `make gen` reproducible; fixtures pass on both sides |
| A2 | `domain/refine`, `domain/infuse`, `domain/market`, `domain/ranking`, `domain/tournament` with vectors | Vectors pass in Go and GDScript |
| A3 | `00010_endgame.sql`, queries; escrow audit rule (D6) | up → down → up; audit detects a container-5 item with no listing or mail |
| A4 | `app/forge`: Refine and Infuse | `TestRefineDistribution`; crystal ledger reconciles |
| A5 | `app/market` | `TestMarketStorm` |
| A6 | Gem shop data and checks | Shop tests; no stat items in a Gem shop (validator) |
| A7 | `app/ranking` and weekly rewards | `TestRankingSwap` |
| A8 | `app/tournament` and arena rules | `TestM8Tournament` |
| A9 | Hollow Moon maps, chapter 8, altar, Refine side quest, achievements, i18n | Validator clean; a bot walks map 28 → 36 |
| A10 | Handlers and mappers; protocol-7 gating | Gateway tests |
| A11 | Client: forge, market, Gem shop, rankings, tournament; smoke | `make test-client`, `make smoke-client`; checklist items 1–6 |

### M8b

| # | Task | Done when |
|---|---|---|
| B1 | M8b messages; protocol-9 entries | Fixtures pass |
| B2 | `00011_liveops.sql`, queries | up → down → up |
| B3 | `app/admin` + CLI subcommands + `adapter/adminhttp` with token and audit rows | API tests; compose port test |
| B4 | Sanctions, notices, report page | Ban, mute and kick tests; page renders reports and flags |
| B5 | Gift codes | `TestGiftCodeRace` |
| B6 | Maintenance mode | Countdown and shutdown test |
| B7 | Account safety and deletion job (D31) | Session revocation and deletion tests with the fake clock; each D31 disposition checked for the deleted player and for the other mail participant |
| B8 | Nightly audit job and analytics flags | Planted faults raise the metric; seeded bot sessions get flags |
| B9 | Backup profile, `make restore-drill`, `gameserver deletions reapply` (D31) | Drill passes; a backup taken before a deletion, once restored and reapplied, no longer contains the deleted player; values recorded in §11 |
| B10 | Client: account window, notices, redeem code, play-time reminder | Checklist items 7–10 |
| B11 | Launch load test (500 bots, 30 min) | Values in §11 meet the DoD |

### Acceptance and docs

| # | Task | Done when |
|---|---|---|
| L1 | e2e suites for M8a and M8b | 10 runs in a row each |
| L2 | Docs: 04 §7–12 (D1–D10), 08 (D11–D13, D17–D26), 07 §6 (D15–D16), 01 (Hollow Moon), roadmap; `development.md` (admin CLI, token, restore drill, backups); README status and a launch checklist | Link check clean |

### Dependency graph

```
M8a:  A1 ─► A2 ─► A3 ─┬─► A4 ─► A5 ─► A6 ─┐
                      ├─► A7 ──────────────┼─► A10 ─► A11 ─► L1
                      └─► A8 ─► A9 ────────┘
M8b:  B1 ─► B2 ─► B3 ─► B4 ─► B5 ─► B6 ─► B7 ─► B8 ─► B9 ─► B10 ─► B11 ─► L1
L2 last. The two tracks share nothing except L1 and L2.
```

## 9. Testing plan

| Level | What | Gate |
|---|---|---|
| Domain | Vectors and table tests | 100% on new domain packages |
| App and zone | Fakes, fake clock | Coverage ≥ 80% |
| Integration | Market storm, gift code race, refine log, ranking swap, migrations | `make test-integration` |
| Security | Admin port not published, constant-time token check, no secrets or chat text in logs, report page escapes all content | Tests in CI |
| Audit | Planted faults across every check | Nightly job raises the metric |
| Load | Launch load test | Tick p99 < 2 ms; RSS < 1 GiB |
| e2e | M8a and M8b scenarios | 10 consecutive runs |
| Client | Vectors, fixtures, smoke | `make test-client`, `make smoke-client` |

Edge cases:
- **Market:** a listing bought while it expires (one wins, the other gets `LISTING_GONE`).
- **Market:** a seller deleting their account with active listings (items return before the deletion job removes the character).
- **Refine:** an equipped item refined while its owner is downed (stats update on revive).
- **Rankings:** a ranking refresh during the weekly freeze (the freeze reads its own snapshot).
- **Tournament:** a match where both players disconnect (both lose; the next round gets a bye).
- **Gift codes:** a code redeemed in the second it expires (the transaction time decides).

### Manual checklist

1. Refine shows the rate and cost, and the result matches the server; +8 announces to everyone.
2. Infuse shows sockets and crystal stats; combine and remove update the bag.
3. The market search, sort and pages work on touch; buying shows the price confirmation.
4. Gem shop previews cosmetics; nothing gives stats.
5. Rankings show own position, and a refresh during paging restarts at page one with a notice.
6. Tournament sign-up, bracket and match HUD work; the champion's aura shows on other clients.
7. Change password logs out other devices; the session list matches.
8. A deletion request shows the countdown; logging in cancels it.
9. Maintenance countdown appears for online players; new logins see the end time.
10. A muted player sees the reason and end time when trying to chat.

## 10. Compatibility and migration matrix

| Case | Expected | Result |
|---|---|---|
| M7 client ↔ M8a server | Protocol 7: maps 29–36 refused with an update message; market, forge, rankings and tournament hidden | _to record_ |
| M8a client ↔ M8b server | Protocol 8: account window and redeem code hidden; sanctions and maintenance still shown before login as keyed errors | _to record_ |
| Populated `00009` DB → `00011` | Tables created; audit clean | _to record_ |
| `00011` → down → `00009` | Refused while active market listings exist (escrow guard); otherwise tables dropped | _to record_ |

## 11. Measurements (filled in during the milestone)

| Measurement | Method | Value |
|---|---|---|
| Launch load: tick p99, RSS of the stack, DB and Redis CPU | B11 with 500 bots, 30 min; commit, Go version, host | _pending_ |
| Ranking refresh time for 10,000 and 100,000 characters | `kirito_ranking_refresh_seconds` | _pending_ |
| Market search p99 with 50,000 listings | Benchmark | _pending_ |
| Nightly audit time on the load-test database | Job log | _pending_ |
| Backup size, backup age at drill, restore time | `make restore-drill` | _pending_ |
| Refine distribution per level | `TestRefineDistribution` output | _pending_ |

## 12. Risks and open items

| Risk | Mitigation |
|---|---|
| Refine feels unfair | Published rates, a log of every roll, the distribution test |
| Market bots snipe listings | Buy rate limit, the Power gate, analytics flags on unusual buying |
| Admin token leak | Port never published, constant-time check, audit rows, token rotation documented in `development.md` |
| Launch load target missed | The load test is in DoD; profiling hooks from earlier milestones; multi-process work stays a deferred option |
| Six weeks for one milestone | Two workstreams can run in parallel. Release and migration order are M8a then M8b |

**Confirmed by the product owner on 2026-12-02:**
1. Plan M8 as two releases, M8a "Endgame" and M8b "Operations" (D27–D28).
2. Hollow Moon field maps are free PvP with no kill reward (D14).
3. Grand Tournament every Friday 20:00 UTC+7, at most 64 per tier (D15).
4. Consignment fee 5%, taken from the seller's proceeds on sale; listings cannot be edited (D7).

## 13. Execution order and estimate

| Week | M8a | M8b |
|---|---|---|
| 1 | A1–A3 | B1–B3 |
| 2 | A4–A5, A9 (maps) | B4–B6 |
| 3 | A6–A8, A9 (chapter) | B7–B9 |
| 3.5 | A10–A11, L1 | B10–B11, L1 |

One person runs M8a then M8b (about 6 weeks). Two people run them side by side (about 3.5 weeks). L2 and the launch checklist close the milestone.

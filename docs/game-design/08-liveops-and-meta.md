# 08 — Live-ops and Meta Systems

> Part of [Kirito Game Design](README.md). Milestones: M1 (version handshake, metrics), M5 (daily login, achievements), M8 (rankings, gift codes, admin and moderation, anti-cheat analytics).

## 1. Client version and content handshake

The first message after connecting becomes `Hello{client_version, platform, content_hash, locale}`. M0's `Register`/`Login` stay as the next step.

- If the server's `min_client_version` is higher, it replies `UpdateRequired{store_url}` and closes the connection.
- If `content_hash` differs, the client downloads display data (`/content/<hash>.json.gz`, served by the gameserver in M3 with an immutable cache entry) before login.
  Gameplay values stay server-only. The client gets localized display data and the portal graph. It checks the bundle hash before using the download. [M3 content handshake](../plans/2026-12-02-m3-the-path.md#66-content-handshake-d13)
- **Maintenance mode:** a config flag rejects new logins with `MAINTENANCE{until}` and sends a 5-minute countdown to online players. Graceful shutdown (already in M0) saves everyone.

## 2. Daily login and achievements

- **Login calendar:** a 7-day loop (Gold, Vital Seeds, Warp Stone, Gems on day 7) plus a 28-day monthly track with a cosmetic at the end.
  Claiming is manual, once per server day, with no catch-up in v1.
- **Achievements:** one-time goals (reach a rank, defeat 1,000 mobs, refine to +6, defeat each world boss). They reward Gems and titles.
  They run on the quest engine's events ([05](05-quests-and-npcs.md)) with `type: achievement` quests that are always active and hidden until done.
- **Titles:** a cosmetic label under the name; one is shown at a time.

## 3. Rankings

| Board | Metric | Refresh | Store |
|---|---|---|---|
| Power | `characters.power` | Every 5 min | Redis ZSET `rank:power` |
| Power by race | Same, per race | Every 5 min | `rank:power:<race>` |
| Clan | Clan level, then EXP | Every 10 min | `rank:clan` |
| Boss hunter (weekly) | World-boss damage | Live during the week | `rank:boss:<iso-week>` |
| Tournament | Hall of fame | After each tournament | Postgres |

- For the Power board, the proposed refresh assigns positions in PostgreSQL using `ORDER BY power DESC, id ASC`. Store the top 1,000 in a fresh Redis ZSET with the **position** as its score, then publish the completed generation. The client reads it in ascending position order. This keeps tie order stable and avoids rounding an int64 Power value when converting it to a Redis score. Redis documents exact integer scores through 2⁵³. [Redis ZADD score precision](https://redis.io/docs/latest/commands/zadd/)
- The client asks for one page at a time: `RankingPage{board, page}`, 50 rows, plus the asker's own position.
- Freeze the previous ISO week on Monday at 00:00 UTC+7 and mail the top 100 at 00:05 UTC+7. [M8a weekly rewards](../plans/2026-12-02-m8-live-service.md#31-m8a)

Include the generation and refresh time in a page response. If page two belongs to a newer generation, restart pagination at page one so a player cannot appear twice. For an exact personal placement outside the cached 1,000, retain the character's ordinal from the same SQL snapshot. Freeze the weekly standings at the reset boundary and use the frozen list for payout. A reward receipt keyed by board, week and recipient makes a retried mail job safe. Test equal scores either side of places 50, 100 and 1,000.

## 4. Gift codes

- Codes are created by the admin CLI. Only `sha256(code)` is stored; the plain code is shown once at creation.
- Fields: reward bundle, start and end time, global use cap, per-account limit (usually 1), and an optional minimum rank.
- Redeeming: `RedeemCode{code}` → rate limited (5 per hour per account) → checked → reward sent by system mail → `gift_code_uses (code_id, account_id)` with a unique index stops double use.

## 5. Admin and moderation tools

M0 has CLI subcommands (`migrate`, `healthcheck`). Live-ops adds:

| Tool | Form | Purpose |
|---|---|---|
| `gameserver admin grant --character X --gold N --reason TICKET` | CLI (runs in the tools container against the DB) | Compensation; writes ledger `reason=admin`, `ref=ticket` |
| `admin ban/mute/kick` | CLI + internal API | Ban (account login blocked until a time), mute (chat), kick (online session) |
| `admin announce "text"` | Internal API | System-channel message |
| `admin events reload` | Internal API | Re-validate and swap `events.json` ([07](07-companions-bosses-events.md)) |
| `admin giftcode create` | CLI | §4 |
| Reports queue | Internal API + simple read-only page | Review chat reports and act on them |

- The **internal API** listens on a separate port that is **never published** in compose (reachable only from the Docker network or an SSH tunnel). It requires a static admin token from env, compared in constant time.
  Every call writes `admin_audit (at, admin, action, target, payload)`.
- Moderation actions are visible to the affected player with a reason and end time.

## 6. Anti-cheat

The server-authoritative design ([README §5](README.md#5-cross-cutting-rules-for-every-feature)) blocks most cheats by construction. On top of that:

| Threat | Defense |
|---|---|
| Speed hack, teleport | The server simulates movement from intents (M0); impossible positions never exist |
| Skill spam, cooldown hacks | Cooldowns and EP are counted only on the server ([03](03-combat-and-skills.md)) |
| Packet flood | Per-session message rate limit (M0) and per-intent token buckets |
| Duplication exploits | Row-level item ownership, transactions, and ledger reconciliation ([04](04-items-and-economy.md)) |
| Bots and auto-farmers | Analytics: Power per hour and Gold per hour outliers, 24 h nonstop sessions, very regular input timing. They raise flags for review; there are no automatic bans in v1 |
| Gold selling and multi-accounting | Trade graph analysis (many accounts feeding one), the Power gate on trade and mail, the IP rate limits from M0 |

A nightly job, `cmd/gameserver audit`, checks:
- that each character's ledger sum equals its balance;
- that no item ID appears in two places;
- that there are no negative values.

Any mismatch raises an alert.

## 7. Telemetry and operations

- **Metrics:** Prometheus text format on the internal port at `/metrics`, using `prometheus/client_golang` (new dependency; justification: the standard exporter for Go, and it avoids a hand-written format).
  Metrics: online players, players per zone, zone tick duration (histogram), inbox drops, slow-consumer kicks, DB latency, Gold created and destroyed per reason, and logins.
- **Logs:** structured `slog` JSON (as in M0), with request IDs on use cases. No secrets or chat text in logs.
- **Gameplay analytics:** a small `events_analytics` table (or a file sink), written in batches. It records funnel steps (registered, finished chapter 0, reached Adept, joined a clan) and retention (D1/D7/D30), and is used by the balance pass.
- **Backups:** a daily `pg_dump` from a compose `backup` profile to a mounted volume, keeping 7 days of copies. Point-in-time recovery is a later ops plan.
- **Dashboards:** a later ops plan; the metrics above are its input.

Proposed zone instrumentation records tick duration in seconds and separates queueing delay from simulation time. Put histogram boundaries around the roadmap budgets of 0.001 s and 0.002 s. Track rejected movement and consumer evictions as counters. Use bounded labels such as command class and outcome. Keep character IDs, chat text and operation IDs out of metric labels. Each distinct label set creates another time series with a storage and memory cost. [Prometheus instrumentation guidance](https://prometheus.io/docs/practices/instrumentation/)

For an M8 restore drill, restore a backup into a disposable database, run the ledger reconciliation and compare a sampled inventory, outstanding mail attachment and weekly reward receipt with the backup snapshot. Record the backup age and elapsed restore time. These are separate measurements of possible progress loss and time to recovery.

## 8. Account and player safety

- Change password (requires the current password, revokes other sessions) and a session list with "log out everywhere".
- Account deletion has a 14-day cancellation window. The M8b schema retains character IDs in the ledger. Before calling those IDs anonymous, decide how to handle references in reports, mail, leaderboards and restored backups. [M8b deletion checklist](../plans/2026-12-02-decision-checklist.md#m8-endgame-and-operations)
- Optional email binding for account recovery (later; needs an email provider and verification flow).
- Chat safety and reporting ([06](06-social.md)). A play-time reminder each hour on mobile (store-friendly).

## 9. Protocol additions

| Message | Direction |
|---|---|
| `Hello`, `UpdateRequired`, `ServerNotice{kind, text_key, until}` | both |
| `LoginCalendar`, `ClaimLogin` | both |
| `Achievements`, `SetTitle` | both |
| `RankingPage`, `RankingResult` | both |
| `RedeemCode` | C→S |
| `ChangePassword`, `SessionList`, `LogoutAll` | both |

## 10. Tests

- **Handshake:** an old client is rejected; a matching content hash skips the download; maintenance blocks new logins only.
- **Gift codes:** concurrent redemption of a single-use code succeeds exactly once; the global cap; expiry.
- **Rankings:** the atomic swap leaves no empty board while rebuilding; pagination; the asker's own position.
- **Admin API:** it is not reachable on the public port (compose test); a bad token gets 401 in constant time; every action writes an audit row.
- **Audit job:** detects a planted ledger mismatch and a duplicated item.

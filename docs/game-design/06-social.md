# 06 — Social Systems

> Part of [Kirito Game Design](README.md). Milestones: M4 (chat, friends, party, mail), M5 (clans).

## 1. Chat

| Channel | Scope | Limit | Notes |
|---|---|---|---|
| Zone | Everyone in the zone | 1 msg / 2 s | Default; also shown as a speech bubble above the speaker |
| World | Whole server | 1 msg / 30 s; needs Power ≥ 100k | Costs a small Gold fee (anti-spam, Gold sink) |
| Party | Party members | 1 msg / s | |
| Clan | Clan members | 1 msg / s | |
| Whisper | One player by name | 1 msg / s | Blocked if the receiver has blocked the sender |
| System | Server → players | — | Announcements, rare drops, +8 Refine, boss spawns |

- For the M4 draft, count 1–120 user-visible characters as extended grapheme clusters and enforce the transport's byte limit independently. A Vietnamese vowel written with combining marks occupies one visible character. Preserve joiners in valid emoji sequences, reject line and control characters disallowed in single-line chat, and render accepted text as plain text. Test both `ế` and the sequence `U+0065 U+0302 U+0301` at the 120-character boundary. [Unicode Standard Annex 29](https://www.unicode.org/reports/tr29/)
- **Filter:** a word list per language (`data/i18n/chat_filter_<lang>.txt`) masks banned words. Links and phone numbers are masked for players under Adept rank (anti-scam).
- **Report and block:** any message can be reported. The last 50 lines around it are attached to the report for moderators ([08](08-liveops-and-meta.md)). Blocking hides whispers and bubbles from that player.
- **Fan-out:**
  - Zone chat runs through the zone actor.
  - World, clan and whisper chat use an in-process `chat.Hub` with per-channel subscriber lists.
  - With more than one server process later, the hub moves to Redis Pub/Sub. The interface stays the same.
- Chat is not stored long term. Reported context is kept 30 days; whispers are not logged otherwise (privacy).

For a report, resolve the message reference on the server and attach only context from the conversation the reporter could see. For example, reporting a zone message must never attach a nearby player's private whisper. Apply the receiver's block list before rendering a bubble or delivering a whisper. If the planned Redis fan-out loses a subscription, refresh presence and inbox state on reconnect. Mail attachments and claim receipts remain in PostgreSQL. Redis documents at-most-once Pub/Sub delivery, so a subscriber can miss a notification permanently. [Redis Pub/Sub delivery semantics](https://redis.io/docs/latest/develop/pubsub/)

## 2. Friends

- Request, accept, remove, and block. Up to 100 friends.
- The friend list shows online status, map and rank. Status updates are pushed when a friend logs in or out or changes map.
- Friendship points: fighting in a party with a friend earns points that unlock small daily gifts (Vital Seeds, Gold).

```sql
CREATE TABLE friendships (
  a uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  b uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  state smallint NOT NULL,           -- 1 pending (a asked b), 2 friends, 3 a blocked b
  points integer NOT NULL DEFAULT 0,
  PRIMARY KEY (a, b)
);
```

## 3. Party

- Up to 5 players. The leader invites; a player in a party cannot join another one.
- **Shared gains:** when a party member lands a hit, each living member within 1200 px of the attacker in the same zone gets `floor(gain × share / 1000)`.
  `share` goes from 1000‰ (solo) to 700‰ each with 5 members. The total grows with party size, so grouping is rewarded.
- **Loot:** the drop owner is the party. Rules: free-for-all (default) or round-robin for rare and higher items.
- The party HUD shows each member's HP/EP bars, map and zone. Leader tools: kick, promote, and "summon to my zone" (members confirm).
- Parties live in memory only (`app/party`) and break up when the last member logs out. Membership survives map transfers.

**Party-share fixture.** With five eligible members, a base gain of 100 and the 700‰ share yield 70 base Power per member, 350 in total. Apply race-specific Potential modifiers after this calculation. For a member crossing a portal on the award tick, evaluate membership, distance and zone from the same server snapshot. In the three-member bot test, give the party one qualifying kill, move one member beyond 1200 px and repeat. Record the eligible set for each kill. For 1–5 eligible members the rates are 1000, 900, 820, 760 and 700‰. With a base gain of 100, three eligible members get 82 each. If the third is out of range, the other two get 90 each. [M4 party decisions](../plans/2026-12-02-m4-together.md#3-decisions-made-in-this-plan)

## 4. Mail

- System mail delivers rewards (events, gift codes, compensation) and returned trade or consignment items.
- Player mail: text plus up to 3 items and Gold. It costs a postage fee, needs Power ≥ 1.5M, and bound items cannot be attached.
- Attachments sit in escrow (`items.container = 5`) until claimed. Unclaimed player mail returns after 7 days; system mail expires after 30 days.
- Claiming moves the rows in one transaction with a ledger entry ([04](04-items-and-economy.md)).

## 5. Clans

### Rules

- Founding needs Power ≥ 1.5M and 500k Gold. The name is 3–16 characters, unique, and filtered. The tag is 2–4 characters and shown before member names.
- **Roles:** Leader (1), Officer (up to 4), Elite (up to 10), Member. Permissions: invite, kick, accept, edit notice, spend clan funds, start clan events.
- **Size** grows with clan level: 20 members at level 1, up to 50 at level 10.
- **Clan level and EXP:** members contribute through daily donations (Gold) and by completing clan tasks.
  Each level unlocks **clan skills**, passive bonuses for all members bought with clan funds, e.g. +5% HP max, +3% Power gain, −10% Seed Tree upgrade time.
- **Clan base:** a shared map instance with a clan Seed Tree and a training dummy. It is the stage for clan events.
- **Leaving:** a player who leaves or is kicked cannot join another clan for 24 h. The leader must hand over leadership before leaving.
  If the leader is inactive for 14 days, the senior officer can claim leadership.

### Clan events

| Event | When | Description |
|---|---|---|
| Clan Trial | Daily, any time | Members fight scaling waves at the clan base; rewards clan EXP and personal chests |
| Clan War | Weekly, scheduled | Two-hour event map with free PvP between clans; capture points give score; the top 3 clans get a weekly buff and a title |
| Clan Boss | Weekly | A raid boss; damage ranking inside the clan gives rewards |

### Persistence

```sql
CREATE TABLE clans (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  name text NOT NULL, tag text NOT NULL,
  level smallint NOT NULL DEFAULT 1, exp bigint NOT NULL DEFAULT 0,
  funds bigint NOT NULL DEFAULT 0 CHECK (funds >= 0),
  notice text NOT NULL DEFAULT '', skills jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX clans_name_lower_uq ON clans (lower(name));
CREATE TABLE clan_members (
  clan_id uuid NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,  -- one clan per character
  role smallint NOT NULL, contribution bigint NOT NULL DEFAULT 0,
  joined_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE characters ADD COLUMN clan_left_at timestamptz;
```

Clan funds use the same ledger rules as personal Gold, with `kind = 'clan_gold'` and `character_id` set to the member who triggered the change.

## 6. Presence service

Friends, party, clan and whisper all need to know "who is online, and where". `app/presence` keeps
`characterID → {session, map, zone, rank}` in memory. ISSUE-001's online-account set moves here so that one source of truth serves both.
`EnterWorld`, `Transfer` and `LeaveWorld` update it. When the server runs as several processes, presence moves to Redis hashes with a TTL heartbeat.

## 7. Protocol additions

| Message | Direction |
|---|---|
| `ChatSend{channel, to?, text}` / `ChatMessage{channel, from, from_name, text, at}` | C→S / S→C |
| `ChatReport{message_ref}`, `Block{name}` | C→S |
| `FriendRequest`, `FriendRespond`, `FriendRemove`, `FriendList`, `FriendStatus` | both |
| `PartyInvite`, `PartyRespond`, `PartyLeave`, `PartyKick`, `PartyState` | both |
| `MailList`, `MailRead`, `MailSend`, `MailClaim` | both |
| `ClanCreate`, `ClanInvite`, `ClanApply`, `ClanRespond`, `ClanKick`, `ClanSetRole`, `ClanDonate`, `ClanBuySkill`, `ClanInfo`, `ClanEvent` | both |

## 8. Tests

- **Chat:** rate limits per channel; filtering; that block hides messages; a fan-out benchmark (1,000 online, world chat at the rate limit).
- **Party:** share math in test vectors; loot ownership; keeping the party across transfers; disbanding.
- **Clan:** the permission matrix as a table-driven test; the concurrent join race (the clan is full at N); fund spending never goes below zero; the leave cooldown.
- **Mail:** claiming twice is idempotent; expired mail returns items to the sender.

## 9. Open questions

M4 charges 100 Gold for world chat. M5 leaves clan alliances outside v1 scope. [Decision checklist](../plans/2026-12-02-decision-checklist.md#recorded-plan-decisions)

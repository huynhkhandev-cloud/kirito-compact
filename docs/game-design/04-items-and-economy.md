# 04 — Items and Economy

> Part of [Kirito Game Design](README.md). Milestones: M2 (inventory, equipment, consumables, Gold, shops, drops), M4 (trading), M7 (Seed Tree), M8 (Refine, Infuse, consignment).

## 1. Currencies

| Currency | Earned from | Spent on | Notes |
|---|---|---|---|
| **Gold** | Mob drops, quests, selling to NPCs, events | Gear, skill levels, Refine, Warp Stones, Seed Tree upgrades | int64; can be traded between players |
| **Gems** | Daily login, achievements, events, gift codes, bosses | Revive here, bag slots, stat reset, cosmetic items, Refine protection | int64; **never tradable**; real-money purchase is out of scope |

Every change writes a `ledger` row ([§9](#9-persistence-and-safety)). The server tracks a daily "Gold created minus Gold destroyed" metric to watch inflation ([08](08-liveops-and-meta.md)).

For the M2 balance report, group entries by reason. A mob awarding 80 Gold adds 80 to supply. A player paying another player 500 Gold moves 500 between wallets and changes total supply by zero. An NPC charging 25 Gold for postage removes 25. Across these three examples the net supply change is +55. Include balances held in escrow in the reconciliation. Show a separate median sale price and trade count once consignment opens, since supply alone cannot tell a designer what a new player can afford. Machinations describes sources, pools and sinks. EVE's economic reports illustrate reporting currency creation alongside price trends. [Machinations framework basics](https://machinations.io/docs/framework-basics) · [EVE Online Economic Council, May 2026](https://www.eveonline.com/news/view/monthly-economic-report-may-2026)

## 2. Item model

```jsonc
// data/items.json (templates)
{ "id": 2103, "name_key": "item.ember_gloves", "icon": "gloves_ember",
  "kind": "equipment",            // equipment | consumable | material | skill_book | quest | relic | cosmetic
  "slot": "gloves",               // armor | pants | gloves | boots | amulet
  "tier": 3, "rarity": "rare",    // common | fine | rare | epic | legendary
  "race": null,                   // null = any race
  "req_power": 1500000,
  "stats": { "atk": 120, "crit": 10 },
  "random_options": { "pool": "gloves_t3", "count": [0, 2] },
  "sockets": [0, 2],
  "stack": 1, "tradable": true, "bind_on_equip": false,
  "sell_gold": 3000 }
```

An **item instance** is one row per item held by a player, with its own rolls:

| Field | Meaning |
|---|---|
| `id` (uuid v7) | Unique and permanent. Used in trade, mail and ledger references |
| `template_id`, `qty` | Stackables share one row up to `stack` |
| `refine` | 0–8 (§7) |
| `options` | Random affixes rolled on drop, e.g. `[{"k":"hp_max_pct","v":30}]` |
| `sockets` | Array of crystal template IDs or null for an empty socket |
| `bound` | Bound items cannot be traded or mailed |

## 3. Containers

| Container | Size | Where |
|---|---|---|
| Bag | 40 slots at start, up to 100 (+10 per 20 Gems) | Always |
| Equipment | 5 slots: armor, pants, gloves, boots, amulet | Always |
| Storage | 30 slots | Home chest or a storage NPC |
| Apprentice gear | 5 slots | [07](07-companions-bosses-events.md) |

Moves between containers are one `MoveItem{item_id, to_container, to_slot}` intent. Stacking and splitting use `qty`.

## 4. Equipment

- **Equip rules:** the player meets `req_power` and the race restriction; equip and unequip are not allowed while downed.
  Equipping recomputes derived stats ([02](02-characters-and-progression.md)) and sends `StatsChanged`. Visible slots (armor, pants) change the sprite on other clients.
- **Tiers:** 12 tiers across 4 realms. Each realm's shop sells common gear for its tiers. Rare and higher gear comes only from drops, bosses and events.
- **Race sets:** wearing 5 pieces from one race set (tiers 6, 9 and 12) gives a set bonus, e.g. Warrior tier 9: +10% crit damage and Primal Fury lasts 20% longer.

## 5. Consumables

| Item | Effect | Source |
|---|---|---|
| **Vital Seed** (levels 1–10) | Restore `level × 10%` of HP max and EP max right away, with a 10 s shared cooldown | Seed Tree, shops (low levels) |
| Energy Tonic | Restore 30% EP | Shop |
| **Warp Stone** | Teleport to a visited waystone ([01](01-world-and-maps.md)) | Shop, daily reward |
| Training Charm | +100% Power and Potential gains for 30 min | Events, Gems |
| Revive Charm | Revive here without spending a Gem | Quests, events |
| Skill Book | Learn a skill ([03](03-combat-and-skills.md)) | Shop, drops |

Using one is the intent `UseItem{item_id, target_id?}`. Consumables that touch HP/EP or buffs run on the zone actor. The M2 plan pairs the debit with a pending operation and tests recovery at the next checkpoint. A player should receive the effect once or recover the cost once. [M2 recovery proposal](../plans/2026-12-02-m2-gear-up.md#64-flows)

## 6. Seed Tree (home)

- The tree grows Vital Seeds over time, up to a capacity. Growth is computed from timestamps when the player harvests (`grown = min(cap, stored + elapsed / interval)`), so there is no background job.
- **Tree level 1–10:** upgrading costs Gold and takes real time (1 min at level 2, up to 24 h at level 10).
  Higher levels raise the capacity, shorten the interval, and produce higher-level Seeds.
- Gems can finish an upgrade or a growth cycle early.
- Data: `data/seed_tree.json`. Persistence: a `seed_trees` row per character `(level, stored, last_harvest_at, upgrade_ends_at)`.

## 7. Refine (+1 … +8)

| Target | Success | Gold | Refine Stones | On failure |
|---|---|---|---|---|
| +1 to +3 | 90% / 80% / 70% | tier × 10k × level | 1 | Stays |
| +4 to +5 | 55% / 45% | tier × 25k × level | 2 | Stays |
| +6 to +8 | 30% / 20% / 10% | tier × 60k × level | 3 | Drops by 1 unless a **Guard Charm** is used |

- Each refine level gives +8% of the item's base stats (so +8 is +64%).
- RNG runs on the server; every attempt is logged with its roll.
- At +7 and +8 the item gets an aura, and a server-wide announcement goes out at +8.

## 8. Infuse (sockets and crystals)

- Items roll 0–2 sockets on drop. A **Socket Drill** opens one more, up to 3.
- **Spirit Crystals** come in 7 kinds × 5 grades (e.g. Ruby → ATK, Jade → HP max). Each adds flat stats.
- Combine 3 crystals of the same kind and grade into 1 of the next grade (a Gold fee).
- Removing a crystal costs Gold and returns the crystal.

## 9. Persistence and safety

```sql
-- 00003_items.sql
CREATE TABLE items (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  character_id uuid NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  container    smallint NOT NULL,          -- 1 bag, 2 equip, 3 storage, 4 apprentice, 5 mail-escrow
  slot         smallint NOT NULL,
  template_id  integer  NOT NULL,
  qty          integer  NOT NULL CHECK (qty > 0),
  refine       smallint NOT NULL DEFAULT 0,
  options      jsonb    NOT NULL DEFAULT '[]',
  sockets      jsonb    NOT NULL DEFAULT '[]',
  bound        boolean  NOT NULL DEFAULT false,
  created_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (character_id, container, slot)
);
CREATE TABLE wallets (
  character_id uuid PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  gold         bigint NOT NULL DEFAULT 0 CHECK (gold >= 0),
  gems         bigint NOT NULL DEFAULT 0 CHECK (gems >= 0),
  bag_size     smallint NOT NULL DEFAULT 40 CHECK (bag_size BETWEEN 40 AND 100),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE ledger (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  at           timestamptz NOT NULL DEFAULT now(),
  character_id uuid NOT NULL,
  kind         text NOT NULL,              -- gold | gems | item
  delta        bigint NOT NULL,
  item_id      uuid,
  template_id  integer,
  reason       text NOT NULL,              -- drop | shop_buy | trade | refine | quest | admin ...
  ref          text                        -- trade id, quest id, admin ticket ...
);
CREATE INDEX ledger_character_at_idx ON ledger (character_id, at DESC);
```

Safety rules:
- **One writer per character.** Every inventory or currency use case starts with `SELECT ... FROM wallets WHERE character_id = $1 FOR UPDATE`, so two requests for the same character cannot interleave.
- **Database checks are the last line of defense:** `CHECK (gold >= 0)`, `qty > 0`, unique slots.
- **Duplication cannot happen by design:** items move by `UPDATE items SET character_id/container/slot`, never by copying.
- **The zone does not hold inventory.** The zone asks the app layer (through a port) and waits for the result off-tick, so the tick never waits on the DB.
  Example: on pickup, the zone marks the drop "claimed", sends an async command, and despawns it on commit. A confirmed rollback releases a live drop. A timeout keeps the claim held while the worker resolves the transaction.

## 10. Shops

```jsonc
// data/shops.json
{ "id": 1, "npc": 10, "currency": "gold",
  "entries": [ { "item": 3001, "price": 500 }, { "item": 5101, "price": 20000, "req_rank": "novice_2" },
               { "item": 3101, "price": 200000, "daily_limit": 5 } ] }
```

- Buy: `ShopBuy{shop_id, entry, qty}`. The server checks the NPC is in range, the price, the limit and bag space, then commits in one transaction.
- Sell to an NPC: `ShopSell{item_id, qty}` returns `sell_gold`. Bound and quest items cannot be sold.
- Gem shop: the same structure with `currency: gems`, cosmetics and convenience items only (no direct stat items).

## 11. Drop tables

```jsonc
// data/drops.json
{ "id": 3, "rolls": 1,
  "entries": [ { "w": 600, "gold": [20, 60] },
               { "w": 300, "item": 3001, "qty": [1, 2] },
               { "w": 90,  "item": 2103 },
               { "w": 10,  "item": 9001, "server_daily_cap": 50 } ],
  "nothing_w": 200 }
```

- The zone RNG selects a weighted entry. A `server_daily_cap` limits rare grants per server day. M2 keeps reservations in PostgreSQL.
- The loader checks that every item exists and that every weight is positive.
- The drop rate is shown in-game for transparency (consumer-protection friendly).

For the single-roll example, draw one integer uniformly from 0 through 1,199. Before the cap applies, the UI and the server should agree on these outcomes.

| Inclusive roll | Result | Chance per roll |
|---|---|---:|
| 0–599 | Gold | 50% |
| 600–899 | Item 3001 | 25% |
| 900–989 | Item 2103 | 7.5% |
| 990–999 | Item 9001 | 1/120 ≈ 0.83% |
| 1000–1199 | Empty | 1/6 ≈ 16.67% |

Reserve a capped unit in PostgreSQL at roll time, before showing the drop. An exhausted roll gives the empty result and leaves other weights fixed. Pickup retains the consumed unit. Expiry of an unclaimed drop releases its own reservation once. [M2 pickup and cap transactions](../plans/2026-12-02-m2-gear-up.md#65-persistence-00003_itemssql)

## 12. Trading (player to player)

1. `TradeRequest{player}` → the other player accepts. Both must be in the same zone, within 200 px, and have Power ≥ 1.5M (anti-bot gate).
2. Both add items and Gold (`TradeOffer`). Any change resets both "locked" flags.
3. Both press **Lock**, then **Confirm**. The server runs one transaction: lock both wallets in character ID order (no deadlock), re-validate everything, move the rows, write the ledger, commit.
4. The trade cancels on moving away, logout, entering combat or a 120 s timeout.

Limits: bound items and Gems cannot be traded; at most 10 items and 2B Gold per trade. A trade has a 3 s confirm delay after the last change (anti-scam).

**Confirmation and recovery.** Both confirmations refer to the same offer revision. Increment it whenever either player changes a quantity, item or price. Begin the database transaction only after both confirm that revision. If the server commits and the reply is lost, a retry with the same trade ID reads its committed receipt and ledger references. Test this by disconnecting immediately after commit and comparing both bags and wallets on reconnect. PostgreSQL recommends acquiring locks in a consistent order and keeping user input outside a locking transaction. [PostgreSQL 18 explicit locking](https://www.postgresql.org/docs/18/explicit-locking.html)

**Consignment board (M8):** list an item for a fixed Gold price for 48 h, with a 5% fee as a Gold sink. Same transaction rules.

## 13. Protocol additions

| Message | Direction |
|---|---|
| `Inventory` (full) / `InventoryChanged` (diff) | S→C |
| `MoveItem`, `UseItem`, `EquipItem`, `UnequipItem`, `DropItem` (destroy), `SplitStack` | C→S |
| `ShopOpen` / `ShopList`, `ShopBuy`, `ShopSell` | C→S / S→C |
| `Refine`, `RefineResult`, `Infuse`, `Uninfuse`, `CombineCrystals` | C→S / S→C |
| `TradeRequest`, `TradeRespond`, `TradeOffer`, `TradeLock`, `TradeConfirm`, `TradeCancel`, `TradeState` | both |
| `WalletChanged{gold, gems}` | S→C |

## 14. Tests

- **Integration (Postgres):** concurrent buy, use and trade on the same character never break `gold ≥ 0` or duplicate items (run 100 goroutines).
- **Trade:** every cancel path; deadlock-free locking with a two-way trade storm.
- **Drop tables:** before applying caps, enumerate all 1,200 integer draws for the example and check each bucket width exactly. Keep the roadmap’s ±1% check over 1M rolls and record the seed. M2 measures the tolerance in absolute percentage points. To see how much natural variation to expect in a rare bucket, compare the observed count with `Np ± 5√(Np(1−p))`, where `p` includes the empty weight. Exercise the cap separately with concurrent claims for the final unit.
- **Ledger:** the sum of ledger deltas equals the current balance for each character after a test run.

## 15. Open questions

M2 uses shared drops with a 15-second owner window. Decided: no durability or repair in v1; sink prices are tuned against a measured guard (sinks ≥ 70% of sources at Vanguard and above, binding from M8a) ([M2 D15](../plans/2026-12-02-m2-gear-up.md#3-decisions-made-in-this-plan)). The market fee is floored once ([M8 D30](../plans/2026-12-02-m8-live-service.md#31-m8a)).

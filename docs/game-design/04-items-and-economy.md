# 04 — Items and Economy

> Part of [Kirito Game Design](README.md). Milestones: M2 (inventory, equipment, consumables, Gold, shops, drops), M4 (trading), M7 (Seed Tree), M8 (Refine, Infuse, consignment).

## 1. Currencies

| Currency | Earned from | Spent on | Notes |
|---|---|---|---|
| **Gold** | Mob drops, quests, selling to NPCs, events | Gear, skill levels, Refine, Warp Stones, Seed Tree upgrades | int64; can be traded between players |
| **Gems** | Daily login, achievements, events, gift codes, bosses | Revive here, bag slots, stat reset, cosmetic items, Refine protection | int64; **never tradable**; real-money purchase is out of scope |

Every change writes a `ledger` row ([§9](#9-persistence-and-safety)). The server tracks a daily "Gold created minus Gold destroyed" metric to watch inflation ([08](08-liveops-and-meta.md)).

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

Using one is the intent `UseItem{item_id, target_id?}`. Consumables that touch HP/EP or buffs run on the zone actor. The item is removed in a DB transaction first, and only then is the effect applied (no free effect if the DB fails).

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
ALTER TABLE characters ADD COLUMN gold bigint NOT NULL DEFAULT 0 CHECK (gold >= 0),
                       ADD COLUMN gems bigint NOT NULL DEFAULT 0 CHECK (gems >= 0),
                       ADD COLUMN bag_size smallint NOT NULL DEFAULT 40;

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
- **One writer per character.** Every inventory or currency use case starts with `SELECT ... FROM characters WHERE id = $1 FOR UPDATE`, so two requests for the same character cannot interleave.
- **Database checks are the last line of defense:** `CHECK (gold >= 0)`, `qty > 0`, unique slots.
- **Duplication cannot happen by design:** items move by `UPDATE items SET character_id/container/slot`, never by copying.
- **The zone does not hold inventory.** The zone asks the app layer (through a port) and waits for the result off-tick, so the tick never waits on the DB.
  Example: on pickup, the zone marks the drop "claimed", sends an async command, and on success despawns the drop; on failure it releases the claim.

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

- Weighted random using the zone's RNG. A `server_daily_cap` protects rare items (tracked in Redis with a counter that expires at midnight).
- The loader checks that every item exists and that every weight is positive.
- The drop rate is shown in-game for transparency (consumer-protection friendly).

## 12. Trading (player to player)

1. `TradeRequest{player}` → the other player accepts. Both must be in the same zone, within 200 px, and have Power ≥ 1.5M (anti-bot gate).
2. Both add items and Gold (`TradeOffer`). Any change resets both "locked" flags.
3. Both press **Lock**, then **Confirm**. The server runs one transaction: lock both characters in ID order (no deadlock), re-validate everything, move the rows, write the ledger, commit.
4. The trade cancels on moving away, logout, entering combat or a 120 s timeout.

Limits: bound items and Gems cannot be traded; at most 10 items and 2B Gold per trade. A trade has a 3 s confirm delay after the last change (anti-scam).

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
- **Drop tables:** a statistical test over 1M rolls stays within ±1% of the weights; daily caps are enforced.
- **Ledger:** the sum of ledger deltas equals the current balance for each character after a test run.

## 15. Open questions

- Should drops be personal (each player sees their own) instead of shared ground drops? Proposal: shared with a 15 s owner window, as in the genre.
- Should we add item durability or repair as a Gold sink? Proposal: no, Refine and fees are enough.

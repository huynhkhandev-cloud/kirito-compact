# 01 — World and Maps

> Part of [Kirito Game Design](README.md). Milestones: M1 (multi-map, portals), M3 (NPCs, Warp Stones), M7 (home).

## 1. Player-facing rules

- The world has **4 realms**. Each realm is a chain of **6–10 side-view maps** joined by portals at the map edges.
- A map has several **zones** (parallel copies). The player sees a zone picker when entering a map and may switch zones (5-second cooldown, not allowed in combat).
- Each race starts in its own village in the first realm. The paths meet at a shared hub town (map 5).
- The world map UI shows the realms and the maps the player has visited. The player can travel with a **Warp Stone**
  (consumable) to any visited map that has a **waystone**: hubs and villages.
- Each player has a **Home**, a small private map with their **Seed Tree** ([04](04-items-and-economy.md)) and a storage chest.

### Realm outline

| Realm | Maps | Power gate to enter | Theme |
|---|---|---|---|
| Verdant Isles | 1–10 | 0 | Grassland, forests, the 3 starting villages, the hub town |
| Ember Wastes | 11–19 | 1.5M | Volcanic desert, mines |
| Azure Peaks | 20–28 | 40M | Snowy mountains, temples |
| Hollow Moon | 29–36 | 1.2B | Low-gravity ruins, endgame bosses |

The proposed realm gates apply when crossing into a realm. M1 would add the thresholds to map content so the balance pass can tune them.

## 2. Map definition (data)

`data/maps.json` grows from the M0 format. New fields are optional, so M0 maps still load.

```jsonc
{
  "id": 5,
  "name": "Hub Town",                  // retain the display-name fallback used by M0
  "name_key": "map.hub_town",          // i18n key, not display text
  "realm": 1,
  "width": 3200, "height": 720,
  "spawn": { "x": 300, "y": 600 },
  "zones": 4, "capacity": 20,
  "kind": "town",                       // town | field | dungeon | home | event
  "pvp": "off",                         // off | flagged | free
  "min_power": 0,
  "waystone": true,
  "ground_y": 600,                      // walkable floor line (side view); flying is free above it
  "portals": [
    { "id": 1, "x": 0,    "y": 600, "w": 64, "h": 160, "to_map": 4, "to_portal": 2 },
    { "id": 2, "x": 3136, "y": 600, "w": 64, "h": 160, "to_map": 6, "to_portal": 1 }
  ],
  "npcs":  [ { "npc": 10, "x": 900, "y": 600 } ],
  "spawns":[ { "mob": 3, "count": 6, "area": { "x": 1200, "y": 400, "w": 1600, "h": 200 }, "respawn_s": 8 } ],
  "music": "hub_theme",
  "background": "hub_town"
}
```

The loader validates:
- Every portal's `to_map` and `to_portal` exist and point back (two-way links).
- Spawn areas and NPCs are inside the map bounds.
- NPC and mob IDs exist in their own files.

## 3. Movement in a side-view world

M0 lets the player move freely in 2D. That stays, because the genre allows flying:
- Characters can **fly** anywhere inside the map bounds. Flying costs Energy at 1 EP/s (tunable); with 0 EP the character drifts down to `ground_y`.
- Walking on the ground is free.
- The existing integer `Step` formula is unchanged. A shared `world.ApplyGravity` rule is added, with test vectors.

## 4. Portals and map transfer

Portal transfer is a server-side flow:

1. The client walks into a portal rectangle and sends `UsePortal{portal_id}`. The client does not decide the destination; the zone checks the player overlaps the portal (with ±16 px tolerance).
2. In the proposed M1 flow, validate the Power gate and exit point while the player still occupies the source slot. Reserve capacity in the destination zone. A refusal leaves the player at the original coordinates with their slot intact.
3. Freeze source inputs for this transfer, retain the source slot until commit, and persist the destination map and exit point together. Keep the reserved slot through the location write. Cancel and resume the source after a confirmed rollback. Resolve an unknown result against the saved revision before accepting movement. Once the write commits, retire the source entity, activate the reserved destination and send its snapshot. Version the location write so delayed cleanup from the source cannot overwrite it. A reconnect after the commit loads the destination even if the client missed the snapshot.
4. Identify the transfer by session and request ID. A repeat returns the existing outcome. Bind subsequent movement to the new zone membership so a delayed command from the old map cannot move the new entity.

The online-account lock from ISSUE-001 is kept for the whole transfer. Transfer is a move between zones, not a leave-and-enter.

Zone switch (`SwitchZone{zone}`) uses the same flow with the same map.

M0's registry already retries another zone when two joins race for the last place. A transfer reservation is future work. For the M1 acceptance test, fill the destination while a player stands in the portal, attempt the transfer, then free one place and retry. Assert the map and coordinates on both clients and on reconnect. At each outcome only one zone can accept movement for that character. [Current registry](../../servers/internal/app/zone/registry.go)

## 5. NPCs

NPCs are static entities that live in the zone. They have no AI.

```jsonc
// data/npcs.json
{ "id": 10, "name_key": "npc.elder_rowan", "sprite": "elder", "dialog": "elder_root",
  "services": ["quest", "shop:1", "warp"] }
```

- The server sends NPCs in `WorldSnapshot` as `EntitySpawned{kind: NPC}`.
- Talking requires distance ≤ 96 px. The server checks this when the client sends `NpcInteract{npc_entity_id, option}`.
- Services: `quest` ([05](05-quests-and-npcs.md)), `shop:<id>` ([04](04-items-and-economy.md)), `warp` (waystone travel), `storage`, `clan` ([06](06-social.md)), `refine` ([04](04-items-and-economy.md)).

## 6. Entity kinds and Area of Interest (AOI)

The `EntitySpawned` message gets a `kind` field: `PLAYER | NPC | MOB | DROP | APPRENTICE | BOSS`.

Maps are at most 3200 px wide with at most 20 players and about 40 mobs, so every zone member still gets every entity (no AOI).
If a map grows past 4000 px or 60 entities, add 1D grid AOI along the x axis, in 800 px cells, subscribing to the player's cell and its neighbours.
This is a performance item tracked in the roadmap, not a launch requirement.

At a cell boundary, take the difference between the old and new sets of visible entity IDs. Send a spawn with a full position for each newcomer and a despawn for each departure. Keep the interpolation history for IDs in both sets. After a map transfer, discard the whole old history because IDs are local to a zone. Buffering snapshots smooths uneven arrival times by adding display delay. Kirito's 100 ms is a local baseline to measure on crowded maps. [Snapshot Interpolation, Glenn Fiedler](https://www.gafferongames.com/post/snapshot_interpolation/)

## 7. Home

- Each player has a private map instance (`kind: home`), created lazily on the player's first visit. It has no other players unless invited (M7+).
- Contents: Seed Tree (§04), a storage chest of 30 slots, and a bed (full HP/EP restore, with a 10-minute cooldown).
- Implementation: home zones are created on demand by `Registry.Home(accountID)` and stopped 60 s after they become empty.

## 8. Protocol additions

| Message | Direction | Fields |
|---|---|---|
| `UsePortal` | C→S | `portal_id` |
| `SwitchZone` | C→S | `zone` |
| `ZoneList` / `ZoneListResult` | C→S / S→C | per zone: `zone`, `players`, `capacity` |
| `WarpTo` | C→S | `map_id` (uses a Warp Stone) |
| `NpcInteract` | C→S | `entity_id`, `option` |
| `EntitySpawned.kind`, `.template_id` | S→C | new fields |

## 9. Tests

- **Unit:** map validation (broken portal links, out-of-bounds spawns), gravity vectors, portal overlap check.
- **App:** a transfer to a full or gated map rolls back; the account lock is held during the transfer.
- **e2e:** a bot walks through 3 portals and ends on the expected map with a matching snapshot.

## 10. Open questions

M6 uses flagged Ember fields, with towns safe and free PvP in Clan War. M8a adds free PvP in Hollow Moon fields. M3 spends a Warp Stone per successful waystone trip. Supply is decided: 5 from chapter 1, 2,000 Gold in hub shops, and 1 + 2 per week from the login calendar, with no free daily stone ([M3 D19](../plans/2026-12-02-m3-the-path.md#3-decisions-made-in-this-plan)).

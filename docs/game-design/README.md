# Kirito Game Design

> Status: Draft v1 (2026-12-02)
> Scope: the full feature set of a classic 2D side-view martial-arts MMORPG, rebuilt as an original game.
> Roadmap: [../plans/2026-12-02-feature-roadmap.md](../plans/2026-12-02-feature-roadmap.md)
> Decision checklist: [remaining questions by milestone](../plans/2026-12-02-decision-checklist.md)
> Architecture baseline: [../plans/2026-12-02-codebase-scaffold.md](../plans/2026-12-02-codebase-scaffold.md)

## 1. What we are building

Kirito is a 2D side-view online action RPG. Players fight together in shared map zones. They grow a character
by gaining **Power** and spending **Potential** on stats. They also collect gear, complete a long main quest
line, raise an **Apprentice**, join a **Clan**, and gather for world bosses and events.

The genre reference is the long-running mobile martial-arts MMOs from the feature-phone era. We copy **mechanics
and the feel of the game loop only**. Everything the player sees and reads is original.

### Design pillars

1. **Always progressing.** Every session ends stronger. Power never goes down. Gear and stats grow in visible steps.
2. **Crowded worlds.** Zones are small (about 20 players), so other players are always on screen.
3. **Fair, server-authoritative.** The server decides every hit, drop and trade. The client only predicts movement.
4. **Low-end friendly.** Runs on cheap Android phones and in a browser. Sprites are 2D, the UI is simple, network traffic is small.
5. **Data-driven content.** Maps, mobs, items, skills, quests and drop tables live in `data/*.json`. Designers can add content without changing code.

## 2. Original IP policy (mandatory)

| Allowed | Not allowed |
|---|---|
| Genre mechanics: power/potential growth, race-based skills, healing consumables grown at home, collecting relics to make a wish, apprentice companions, clans, world bosses | Any name, character, place, item, art, sound, UI layout or text from Dragon Ball or from TeaMobi's game |
| Original names from the glossary below | Names that are close imitations (e.g. "Saiyan-like", "Senzu", "Capsule Corp", "Scouter", "Namek") |
| Our own sprites, tiles, audio and fonts, or assets with a license that allows commercial use | Ripped client assets, packet formats or server code |

Every new content name goes through review. If it reminds a reviewer of a specific franchise, rename it.

## 3. Glossary (genre concept → Kirito term)

| Genre concept | Kirito term | Notes |
|---|---|---|
| Races (3) | **Human**, **Sage**, **Warrior** | Already in `proto` (`Race`) |
| Experience / power level | **Power** (`power`, int64) | Cumulative, never decreases |
| Spendable training points | **Potential** (`potential`, int64) | Earned with Power, spent on stats |
| Energy / ki | **Energy** (EP) | Resource for skills |
| Soft currency | **Gold** | Earned in game |
| Hard currency | **Gems** | Earned in small amounts; purchase is out of scope (§6) |
| Healing bean + home tree | **Vital Seed**, **Seed Tree** | Restores HP/EP; the tree grows at the player's home |
| Teleport capsule | **Warp Stone** | Teleport to a known map |
| 7 wish orbs | **Star Relics** (5 kinds) | Collect all 5 to summon **the Oracle** for one wish |
| Disciple / pet fighter | **Apprentice** | AI companion that fights and levels up |
| Transformation | **Awakening** | Race-specific temporary power state |
| Guild | **Clan** | |
| Planets / regions | **Realms**: Verdant Isles, Ember Wastes, Azure Peaks, Hollow Moon | Each realm has 6–10 maps |
| Mount | **Mount** | Movement speed only |
| Gear upgrade (+1…+N) | **Refine** | |
| Gem/stone socketing | **Infuse** (Spirit Crystals) | |

## 4. Document map

The playable baseline has registration, login, movement and one Starter Village map with three zones of 20 places each. The eight chapters below describe proposed milestones. A JSON or SQL example in a chapter is an authoring sketch until its loader or migration exists in the repository. Check the [shipped map](../../data/maps.json), [wire messages](../../proto/kirito/v1/protocol.proto) and [milestone acceptance scenarios](../plans/2026-12-02-feature-roadmap.md#4-milestones) when estimating a change.

| # | Document | Covers |
|---|---|---|
| 01 | [World and maps](01-world-and-maps.md) | Realms, maps, zones, portals, Warp Stones, NPC placement, home |
| 02 | [Characters and progression](02-characters-and-progression.md) | Races, stats, Power, Potential, ranks, death, training |
| 03 | [Combat and skills](03-combat-and-skills.md) | Targeting, damage, skills per race, mobs and AI, Awakening, PvP |
| 04 | [Items and economy](04-items-and-economy.md) | Inventory, equipment, consumables, Gold/Gems, shops, drops, Refine, Infuse, trading |
| 05 | [Quests and NPCs](05-quests-and-npcs.md) | Main quest line, side and daily tasks, NPC dialogue |
| 06 | [Social systems](06-social.md) | Chat, friends, party, mail, clans |
| 07 | [Companions, bosses and events](07-companions-bosses-events.md) | Apprentice, mounts, world bosses, Star Relics, timed events |
| 08 | [Live-ops and meta](08-liveops-and-meta.md) | Rankings, daily login, gift codes, admin tools, anti-cheat, telemetry |

## 5. Cross-cutting rules for every feature

These rules extend the Milestone 0 architecture. They apply to every document above.

- **Authority.** The client sends *intents* (`UseSkill`, `BuyItem`) and the server validates and applies them. The client never sends results such as damage, drops or gold.
- **Zone actor first.** Anything inside a zone (combat, mobs, drops on the ground, NPC range checks) runs on the zone goroutine as a command. Anything outside a zone (inventory, shops, mail, clan, friends) is a use case in `app/*` that runs a Postgres transaction.
- **Integer math.** All gameplay formulas use integers: fixed-point per-mille (‰) for percentages and int64 for Power, Potential and Gold. Shared formulas get JSON test vectors in `data/test_vectors/`, as movement does today.
- **Content as data.** Each content type has a JSON file and a Go loader that validates on startup (unknown IDs, broken references and bad ranges stop the server).
  The client gets display data (names, icons, descriptions) from the same files, exported at build time.
- **Economy safety.** Every change to Gold, Gems or items runs in one DB transaction and writes a row to `ledger` (who, what, delta, reason, ref). Item instances are never duplicated; trades move rows.
- **Protocol growth.** New messages are added to `ClientMessage`/`ServerMessage` oneofs in the planned field ranges (see the roadmap §3). Fields are never renumbered.
- **Rate limits.** Per-session token buckets per intent class (combat 20/s, economy 5/s, chat 1/s with burst 3).
- **Localization.** Player-facing strings live in `data/i18n/<lang>.json`. Launch languages: Vietnamese and English.

### First-session playtest for M3

Give a new player one objective in their chosen language. Ask them to leave the village, find the indicated enemy, buy their first affordable stat upgrade and return to the quest giver. Let them close the tracker and resume after reconnecting. Record where they needed help, the last objective they saw and whether they could explain what changed after training. Run the same route on touch and keyboard. This tests the join between navigation, combat, progression and dialogue. Microsoft's objective-clarity guidance motivates letting the player perform the action and revisit the instruction. [Xbox Accessibility Guideline 109](https://learn.microsoft.com/en-us/xbox/accessibility/xbox-accessibility-guidelines/109)

## 6. Out of scope for this design version

- Real-money purchase of Gems (needs store integration, tax and legal review). Gems come only from gameplay and gift codes.
- Multiple characters per account. Still one per account, as in M0.
- Cross-server play and horizontal scaling. One process handles every map. Sharding is a later architecture plan.

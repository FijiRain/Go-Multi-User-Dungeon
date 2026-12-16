# Multiplayer Playtest Notes

## 1. Playtest Overview & Party Recap

- **Target:** TAP MUD TCP server (`localhost:6767`, line-delimited UTF-8, `proto=1`)
- **Concurrency:** Peak **5 simultaneous players** (`scout`, `brawler`, `explorer`, `gremlin`, and human player `JIm`)
- **Stability:** **Zero server crashes**; all 4 automated playtesters completed their runs and disconnected cleanly (`QUIT` -> `OK bye`).

### Party Summary

| Player | Role | Route & Highlights |
|---|---|---|
| **scout** | Explorer & NPC/Northern route tester | Toured all Main City rooms (City Square, Guild Hall, Market—all 5 vendors, Tavern, Northern Security Gate) talking to every NPC, then pushed north through Zone 1 (Village, Cave, Prairie) into Zone 2 Magical Forest (Luminous Threshold, Starleaf Clearing, Blighted Canopy). Fought `npc.troll` in the Cave unarmed (`ATTACK`, `DEFEND`, failed 1st `FLEE`, escaped on 2nd `FLEE` at 72/100 HP) and engaged `npc.blighted_sprite` in Blighted Canopy before fleeing at 46/100 HP (`"Injured"`). |
| **brawler** | Combat stress-tester | Talked to Honest Vex (`npc.shady_merchant`) in the Alleys (`loc.alleys`) and fought him to test `ATTACK`, `DEFEND`, failed `FLEE`, and mid-combat `MOVE` lockout (`302 IN_COMBAT`). Triggered a `MOVE north` ambush (`npc.blighted_sprite`) out of Starleaf Clearing and escaped via `FLEE` into Rootbound Arch (`loc.z2_forest_6`). Defeated `npc.goblin` (30 HP) unarmed at Goblin Camp (`loc.z1_north_branch_2`) at 64/100 HP (`"Tired"`), auto-looting `item.goblin_ear` and verifying `EQUIP` rejection (`408 ITEM_NOT_EQUIPPABLE`). |
| **explorer** | Eastern expedition & item round-trip tester | Traveled City Square -> Eastern Security Gate (`npc.east_gate_guard`) -> Abandoned Road (`loc.z1_east_outskirts_1`) -> survived a `MOVE north` goblin ambush (victory at 64/100 HP, looted `item.goblin_ear`) -> Old Shack (`loc.z1_east_branch_1`, talked to Hermit Silas `npc.shack_old_man`) -> Ruined Wall (`loc.z1_east_outskirts_2`), where `npc.ruin_scavenger` (50 HP) guarded the breach to Zone 3 (`loc.z3_ruins_1`). Tested `ATTACK`/`FLEE`, escaped a second goblin ambush, and verified `DROP`/`TAKE`/`USE`/`UNEQUIP`/`EQUIP` item flows. |
| **gremlin** | QA & protocol edge-case tester | Tested pre-auth gates, duplicate `CONNECT`, unobtainable/equipped item rules, friendly NPC attack rejection (`npc.greeter`), invalid/empty commands, missing arguments, `QUEST`/`GROUP` stubs, case-insensitivity, and global/room banter across City Square, Tavern, Market, and Guild Hall. |
| **JIm** | Live human player | Overlapped in City Square (`WHO`/`LOOK`) and exchanged live `EVT GLOBAL CHAT` broadcasts with the party. |

---

## 2. Verified Behaviors

### Auth & Connection Lifecycle
- Initial greeting: `OK hello proto=1`.
- Pre-auth enforcement: `LOOK` before login -> `ERR 203 NOT_AUTHENTICATED`.
- Username validation: `CONNECT` and `CONNECT   ` -> `ERR 202 MISSING_USERNAME`.
- Duplicate login guard: second `CONNECT gremlin` on an authenticated session -> `ERR 204 ALREADY_CONNECTED`.
- Clean disconnect: `QUIT` -> `OK bye` and clean TCP close.

### Multiplayer Sync & Chat
- `WHO` accurately tracked room rosters and total server player count (`server: 5` at peak).
- `LOOK` accurately reflected players entering/leaving rooms and items dropped/picked up on the floor.
- Live async events (`EVT GLOBAL CHAT`, `EVT ROOM CHAT`, `EVT STATS`) delivered smoothly across concurrent sessions without drops or deadlocks.

### World, NPCs & Navigation
- Room transitions via `MOVE <direction>` worked across Main City, Zone 1 (North & East Outskirts), and Zone 2 (Magical Forest); invalid exits returned `ERR 301 NO_EXIT`.
- `TALK <npc_id>` returned full dialogue for Main City NPCs (`npc.greeter`, all 5 Market vendors, `npc.east_gate_guard`, `npc.shack_old_man`, `npc.shady_merchant`, etc.).
- Attacking a friendly NPC (`ATTACK npc.greeter`) properly returned `ERR 405 NPC_NOT_HOSTILE`.
- Commands and directions are case-insensitive (`look`, `MOVE NORTH`).

### Inventory, Equipment & Items
- Unobtainable scenery: `TAKE item.ancient_monument` -> `ERR 407 ITEM_NOT_OBTAINABLE`.
- Equipped item protection: `DROP item.odd_attire` while equipped -> `ERR 410 ITEM_EQUIPPED`.
- Full equipment round-trip: `UNEQUIP armor` -> `OK item.odd_attire unequipped`, `DROP item.odd_attire` -> `OK dropped=item.odd_attire` (visible in `LOOK`), `TAKE item.odd_attire` -> `OK taken=item.odd_attire`, `EQUIP item.odd_attire` -> `OK item.odd_attire equipped`.
- Repeated/invalid item actions: second `UNEQUIP armor` -> `ERR 409 ITEM_NOT_EQUIPPED`; re-`EQUIP item.odd_attire` -> `ERR 404 ITEM_NOT_IN_INVENTORY`; `EQUIP item.goblin_ear` -> `ERR 408 ITEM_NOT_EQUIPPABLE`; `USE item.goblin_ear` -> `ERR 411 ITEM_NOT_CONSUMABLE`.

### Combat
- `ATTACK` deals damage and receives counter-attacks; `DEFEND` mitigates incoming damage (e.g., 5 -> 3 vs `npc.shady_merchant`, 5–6 -> 2 vs `npc.goblin`).
- `MOVE` is properly blocked during active combat (`ERR 302 IN_COMBAT`).
- `FLEE` supports both failure (`ERR 417 FLEE_FAILED`) and escape (`combat_status: "escaped"`).
- Defeating enemies (`npc.goblin`) transitions to `combat_status: "victory"` and awards drops (`item.goblin_ear`).

### Command Parsing
- Empty/whitespace lines -> `ERR 400 EMPTY_LINE`.
- Unrecognized commands (`BLARGLEFLARGLE`, `GO`, `HELP`, `EXAMINE`) -> `ERR 400 UNKNOWN_COMMAND`.
- Chat validation: `CHAT` / `CHAT INVALID hi` -> `ERR 400 INVALID_SCOPE`; `CHAT GLOBAL` / `CHAT ROOM` with no body -> `ERR 400 EMPTY_MESSAGE`.

---

## 3. Bugs & UX Quirks

### `server/dispatch.go`
1. **`QUEST` command silently drops with no response:** Sending `QUEST` or `QUEST list` produces zero output (no `OK`, `ERR`, or placeholder), which will hang synchronous request/response clients waiting for a reply line.
2. **`GROUP` stub breaks wire protocol framing:** Sending `GROUP` or `GROUP invite scout` returns raw `TODO` instead of a valid `OK ...` or `ERR <code> ...` response.
3. **`STATUS` serializes unset `group_id` as string `"None"`:** `STATUS` returns `"group_id":"None"` rather than JSON `null` (or omitting the field), and does not indicate active combat state (e.g., still reports `"status":"Healthy"` mid-fight at 80/100 HP).
4. **Bare `OK ambush` omits ambusher details:** Triggering an ambush on `MOVE north` returns plain `OK ambush` without naming the spawned enemy (e.g., `npc.blighted_sprite`), forcing the client to run `LOOK` to discover who attacked.

### `internal/game`
1. **`DEFEND` zeroes out target fields (`combat.go`):** `DEFEND` responses return `"target_id":"","target_hp":0,"target_max_hp":0` instead of reporting the active enemy's ID and current/max HP.
2. **Failed `FLEE` applies silent damage (`combat.go`):** `ERR 417 FLEE_FAILED` deducts HP (e.g., 84 -> 72 against `npc.troll`; 87 -> 80 against `npc.shady_merchant`) without reporting the damage taken or updated HP in the response (only discoverable via `STATUS`).
3. **Silent room changes on `FLEE` and ambush victory (`combat.go` / `movement.go`):** Successful `FLEE` moves the player to an adjacent room, and winning a travel ambush completes the deferred `MOVE`, but neither JSON payload includes the new `room` ID (requiring an extra `LOOK` to detect relocation).
4. **Silent combat lock on room entry (`movement.go` / `combat.go`):** Entering `loc.z1_east_outskirts_2` (guarded by `npc.ruin_scavenger`) returns `OK room=loc.z1_east_outskirts_2` with no combat-start notification and still permits `DROP`/`TAKE`/`UNEQUIP`/`EQUIP`, only surfacing the combat lock when `MOVE east` fails with `ERR 302 IN_COMBAT`.
5. **Silent auto-loot on victory (`combat.go`):** Defeating `npc.goblin` automatically adds `item.goblin_ear` to `INVENTORY`, but the `victory` JSON payload has no loot field notifying the player.
6. **Target-mismatch error while locked in combat (`combat.go`):** Running `ATTACK npc.glowstag` while already locked in combat with `npc.blighted_sprite` returns `ERR 404 ENEMY_NOT_FOUND` instead of `ERR 405 NPC_NOT_HOSTILE` or a dedicated target-mismatch error.
7. **Unarmed progression gate to Zone 3 (game balance):** `npc.ruin_scavenger` (50 HP, ~10 dmg/turn) auto-locks `loc.z1_east_outskirts_2` and blocks `MOVE east` to `loc.z3_ruins_1`, making the passage unwinnable unarmed (4–5 dmg/turn) without gearing up first.

### `protocol` / Argument Validation
1. **Inconsistent missing-argument error codes:**
   - `UNEQUIP` (no args) -> `ERR 400 MISSING_ARGUMENT`
   - `TAKE`, `DROP`, `EQUIP` (no args) -> `ERR 404 ITEM_NOT_FOUND`
   - `MOVE` (no args) -> `ERR 301 NO_EXIT`
   - `ATTACK` (no args) -> `ERR 404 ENEMY_NOT_FOUND`
   - `TALK` (no args) -> `ERR 404 NPC_NOT_FOUND`
2. **Invalid slot on `UNEQUIP` misclassified:** `UNEQUIP banana` returns `ERR 404 ITEM_NOT_FOUND` rather than an invalid-slot error (e.g., `ERR 400 INVALID_SLOT`).

*This project has been created as part of the 42 curriculum by alsimoni, tmoga, chehir.*

# TAP
A multiplayer retro text adventure (MUD) in Go with a TCP server implementing RFC 42TAP, a terminal CLI client, and a browser-based GUI client.

## Quickstart
Requires Go (see `go.mod`). From the repository root, start the server in one terminal:
```bash
make run-server
```
Then connect using either client in a second terminal:
```bash
# Terminal CLI client (connects to localhost:6767 by default)
make run-client

# Web GUI client (opens on http://localhost:6969)
make run-client-gui
```
Once connected in the CLI, authenticate with `CONNECT <username>` and type `HELP` or `LOOK` to start exploring.



## Introduction
A long time ago, before GTA VI was even a twinkle in Rockstar's eye, university students were still looking for a way to satisfy their innate urge to skip class and sit in front of a screen for hours on end doing absolutely nothing productive. This desire eventually gave birth to *MUD* in 1978 at the University of Essex, and no, I don't mean the stuff you roll around in when you want to feel more in touch with nature (which would not be given digital form until the release of *The Lord of the Rings: Gollum* in 2023).

MUD actually stands for Multi-User Dungeon, and refers to text-based multiplayer RPGs set in a persistent virtual world with which players could interact by typing commands and reading descriptions. People could log in and beat up goblins, trade with NPCs, and socialize with other players, all from the comfort of a beautiful CRT screen.

In the spirit of tradition, we built a MUD of our own complete with 43 rooms, 34 NPCs, 29 items, 8 quests, turn-based combat, and both a CLI and a web GUI client.



## Table of Contents
- [Quickstart](#quickstart)
- [Introduction](#introduction)
- [Description](#description)
- [Instructions](#instructions)
- [Architecture](#architecture)
- [Protocol Implementation](#protocol-implementation)
- [Combat System](#combat-system)
- [Quest System](#quest-system)
- [World Design](#world-design)
- [Server Logging](#server-logging)
- [Group Contributions](#group-contributions)
- [Building and Running](#building-and-running)
- [Testing](#testing)
- [Resources](#resources)



## Description
**TAP (The Answer Protocol)** is a multiplayer text adventure written in Go. Players connect over TCP to a shared virtual world where they can explore interconnected rooms, chat across different scopes, form groups, pick up or trade items, talk to NPCs, complete quests, and fight enemies.

The project is split into a shared TCP server implementing **RFC 42TAP**, a game/world engine (`internal/`), a shared protocol package (`protocol/`), a CLI client (`cli/`), and a GUI client (`gui/`).



## Instructions

### Running the Project
- **Server**: Run `make run-server` (or build with `make build-server` and run `./tap-server`). The server loads world data from `data/`, validates it, and listens on TCP port `6767`.
- **CLI Client**: Run `make run-client` to connect to `localhost:6767`, or build with `make build-cli` and pass a custom address (`./tap-cli <host:port>`).
  - **Command Interface Choice**: The CLI uses direct RFC 42TAP command syntax (Approach 1 in the subject) paired with a response parser (`cli/parsing/`) that formats `OK`, `EVT`, and `ERR` frames into readable text, automatically sends `LOOK` after moving to a new room, and uses `golang.org/x/term` so incoming asynchronous events do not disrupt the active `> ` input line.
- **GUI Client**: Run `make run-client-gui` (or `./tap-gui` after `make build-gui`) and open `http://localhost:6969` in your browser. The Go binary serves the embedded frontend (`gui/web/`) and bridges WebSocket traffic to the TCP server.

### Save Data & Persistence
When the server shuts down gracefully (`Ctrl+C` / `SIGINT` or `SIGTERM`), it automatically writes snapshots to `data/save/`:
- `data/save/saved_world.json`: Dynamic world state (items picked up or dropped in rooms, NPC state).
- `data/save/saved_players.json`: Saved player profiles (room location, last safe room, HP/stats, inventory, equipment, gold balance, enemy respawn timers, and ongoing/completed quests).

On startup, the server loads `data/save/saved_world.json` and `data/save/saved_players.json` if they exist, falling back to the static files in `data/` otherwise. To reset all progress and start from a fresh world, delete the `data/save/` directory before launching the server.

### Modifying the Project
- **World Content**: Edit the static JSON files in `data/` (`rooms.json`, `npcs.json`, `items.json`, `quests.json`). Delete `data/save/saved_world.json` afterward so the server reloads your edits instead of the previous snapshot. On startup, `internal/world/validator.go` checks all IDs, exits, reachability from the start room, map topology, item/NPC/quest references, and circular quest prerequisites, failing fast with clear error messages if anything is invalid.
- **Game & Protocol Logic**:
  - `protocol/`: Wire-protocol parser and ABNF error definitions.
  - `internal/world/`: Core structs, JSON loader, and world validator.
  - `internal/game/`: Gameplay engine (movement, combat, quests, inventory, dialogue, groups, persistence).
  - `server/`: TCP listener, command dispatcher, broadcasts, rate limiting, and logging.
  - `cli/` and `gui/`: Terminal and web clients.
- After making changes, run `make lint` and `make test` to verify formatting, static checks, and race-free unit tests.



## Architecture

### Package Layout (Server Side)
- **`protocol/`**: Shared wire-protocol layer.
  - `parser.go`: Validates UTF-8 encoding, rejects control characters (other than `\r` and `\n`), trims whitespace, and splits incoming lines into an uppercase command name and raw arguments.
  - `errors.go`: Defines sentinel errors formatted directly as ABNF error payloads (`<3DIGIT> <MESSAGE>`) so both `server/` and `internal/game/` share the exact same error definitions.
- **`server/`**: TCP server, session lifecycle, command routing, broadcasting, and logging.
  - `main.go`: Loads and validates world data from `data/`, initializes `Server`, starts the chat dispatcher goroutine, listens on TCP (`:6767`), and enforces connection rate limiting.
  - `client.go`: Connection state machine (`DISCONNECTED`, `CONNECTED`, `AUTHENTICATED`, `TERMINATED`), 1024-byte line reading, per-client command rate limiting, and cleanup on disconnect.
  - `dispatch.go`: Central `dispatcher` routing parsed commands to `internal/game` methods or specialized handlers (`handleChat`, `handleGroup`, `handleQuest`).
  - `chat.go`, `group.go`, `handle_quest.go`: Subcommand parsing and event delivery for chat scopes, groups, and quests.
  - `broadcast.go`: Helper methods (`broadcastRoom`, `broadcastGroup`, `broadcastAll`, `broadcastStats`) to push asynchronous `EVT` messages.
  - `utils.go`: `log/slog` JSON loggers (`InfLogger`, `ErrLogger`), thread-safe socket writing (`logAndClient`), and the `HELP` command table.


### Routing Choice: Dispatcher + Sub-Handlers
We chose a central `switch`-based dispatcher in `server/dispatch.go` combined with dedicated handler functions for multi-action domains (`CHAT`, `GROUP`, `QUEST`). For ~25 commands, this keeps command routing straightforward to read and debug while avoiding a single monolithic file by isolating subcommand parsing into `chat.go`, `group.go`, and `handle_quest.go`.


### Concurrency Model
- **One goroutine per client**: `main()` accepts incoming TCP connections and spawns `go s.clientConnection(client)` so slow or idle clients never block other players.
- **Dedicated chat goroutine**: `CHAT` commands push a `Chat` struct onto `Server.chatStream` (`chan Chat`), consumed by a single `go s.chatDispatch()` goroutine that fans out messages to `GLOBAL`, `ROOM`, or `GROUP` recipients. This decouples the sender's request/response (`OK`) from broadcast delivery.
- **Locking strategy**:
  - `Server.mu` (`sync.RWMutex`) protects the `allClients` map. Broadcasts and player lookups use `RLock()` so multiple broadcasts can read concurrently, while login, `QUIT`, and disconnection take `Lock()`.
  - `Client.clientMu` (`sync.Mutex`) wraps every write to `clientCon` inside `logAndClient()`. Because a client goroutine (command reply) and another goroutine (room/global/group event) can write to the same socket at the same time, this mutex prevents interleaved TCP lines. Write errors are logged (`901 SEND_FAILED`) and ignored during broadcasts so one broken connection never interrupts delivery to other players.
  - `internal/game.Game` manages its own `sync.RWMutex` independently. The server avoids calling `s.game` while holding `Server.mu` to prevent lock-ordering deadlocks.
- **Graceful & abrupt disconnects**: Every client goroutine registers `defer s.clientDisconnection(client)`. On exit (whether via `QUIT`, EOF, read error, or rate-limit kick), the server removes the connection from `allClients`, fetches the player's room and group, removes the player from game state (`RemovePlayer`), and only then broadcasts `EVT ROOM PRESENCE LEAVE`, `EVT GROUP LEAVE` (if other group members remain), and `EVT STATS`.



## Protocol Implementation
The server follows **RFC 42TAP** (UTF-8, line-delimited TCP messages terminated by `\n`, ABNF error syntax `ERR <3DIGIT> <ERROR_MESSAGE>`).

### RFC Deviations and Extensions
RFC 42TAP intentionally leaves input-validation codes and extended gameplay mechanics (equipment, consumables, combat states, NPC states) unspecified (see RFC §6.1). To maintain strict ABNF compatibility with any RFC-compliant client while providing precise feedback, we introduced the following non-fatal error codes in `protocol/errors.go`:

| Code | Message | Category | Justification |
|---|---|---|---|
| `202` | `MISSING_USERNAME` | Authentication | Rejects `CONNECT` commands sent without a username argument. |
| `203` | `NOT_AUTHENTICATED` | Authentication | Rejects gameplay commands sent before completing `CONNECT <username>` (RFC §2.2). |
| `204` | `ALREADY_CONNECTED` | Authentication | Rejects a second `CONNECT` command from an already authenticated session. |
| `205` | `SPACE_IN_USERNAME` | Authentication | Rejects usernames containing spaces so space-delimited `EVT` frames remain unambiguously parseable (RFC §4.1). |
| `302` | `IN_COMBAT` | Movement | Prevents a player from using `MOVE` while engaged in an active combat encounter (RFC §6.1.1). |
| `400` | `INVALID_UTF8` | Input / Parsing | Rejects messages containing invalid UTF-8 byte sequences (RFC §9.2). |
| `400` | `EMPTY_LINE` | Input / Parsing | Rejects empty or whitespace-only command lines (RFC §9.3). |
| `400` | `INVALID_SCOPE` | Chat | Rejects `CHAT` commands whose scope is not `GLOBAL`, `ROOM`, or `GROUP`. |
| `400` | `EMPTY_MESSAGE` | Chat | Rejects `CHAT` commands with an empty message body. |
| `400` | `MISSING_ARGUMENT` | Input / Parsing | Rejects commands missing a required target/argument. |
| `400` | `UNKNOWN_COMMAND` | Input / Parsing | Rejects unrecognized command names (RFC §9.3). |
| `400` | `UNKNOWN_GROUP_COMMAND` | Group | Rejects unknown `GROUP` subcommands (valid: `CREATE`, `INVITE`, `JOIN`, `LEAVE`, `MEMBERS`). |
| `400` | `UNKNOWN_QUEST_COMMAND` | Quest | Rejects unknown `QUEST` subcommands (valid: `STATUS`, `ACCEPT`, `SUBMIT`). |
| `400` | `FORBIDDEN_CHARACTER` | Security / Parsing | Rejects messages containing control characters other than `\r` and `\n` to prevent terminal manipulation (RFC §9.2). |
| `400` | `LINE_TOO_LONG` | Security / Limits | Rejects client input lines exceeding the 1024-byte limit and discards the remaining bytes until `\n` (RFC §9.4). |
| `404` | `PLAYER_NOT_FOUND` | Game State | Returned when a referenced player ID does not exist in active game state. |
| `404` | `ROOM_NOT_FOUND` | Game State | Returned when a referenced room ID does not exist in world data. |
| `404` | `ENEMY_NOT_FOUND` | Combat | Returned when the targeted enemy does not exist or is not part of the active encounter. |
| `404` | `GROUP_NOT_FOUND` | Group | Returned when the referenced group does not exist. |
| `407` | `ITEM_NOT_OBTAINABLE` | Inventory | Returned when attempting to `TAKE` a non-obtainable world item. |
| `408` | `ITEM_NOT_EQUIPPABLE` | Inventory | Returned when attempting to equip an item that is not a weapon, armor, or trinket. |
| `409` | `ITEM_NOT_EQUIPPED` | Inventory | Returned when attempting to unequip an item or slot that is not currently equipped. |
| `410` | `ITEM_EQUIPPED` | Inventory | Returned when attempting to `DROP` an item that is currently equipped. |
| `411` | `ITEM_NOT_CONSUMABLE` | Inventory | Returned when attempting to use an item that is not consumable. |
| `412` | `NPC_IS_HOSTILE` | Dialogue | Returned when attempting to `TALK` to a hostile NPC. |
| `413` | `NPC_IS_DEAD` | Dialogue | Returned when attempting to `TALK` to a defeated NPC. |
| `414` | `NOT_IN_COMBAT` | Combat | Returned when using a combat-only action (`ATTACK`, `DEFEND`, `FLEE`) outside an active encounter. |
| `415` | `ALREADY_IN_COMBAT` | Combat | Returned when attempting to initiate a new encounter while already in combat. |
| `416` | `NO_ENEMY_PRESENT` | Combat | Returned when no living enemies are available to start an encounter. |
| `417` | `FLEE_FAILED` | Combat | Returned when a player's `FLEE` attempt fails to find an escape exit. |
| `418` | `GROUP_ALREADY_EXISTS` | Group | Returned when attempting to create a group with a name/ID that already exists. |
| `419` | `NOT_GROUP_LEADER` | Group | Returned when a non-leader member attempts a leader-only action (such as `GROUP INVITE`). |
| `420` | `NOT_INVITED_TO_GROUP` | Group | Returned when a player attempts to `GROUP JOIN` a group without a pending invitation. |
| `421` | `NPC_NOT_MERCHANT` | Shop | Returned when attempting to trade with an NPC that is not a merchant. |
| `422` | `NO_SELLER_FOR_ITEM` | Shop | Returned when no merchant in the room sells the requested item. |
| `423` | `INSUFFICIENT_FUNDS` | Shop | Returned when a player does not have enough currency to buy the requested item. |
| `424` | `ITEM_NOT_SELLABLE` | Shop | Returned when attempting to sell a non-sellable item (such as a quest item). |
| `429` | `RATE_LIMITED` | Security / Limits | Returned before disconnecting a client that exceeds the command flooding threshold (>15 lines/sec) (RFC §9.4 & subject §V.1). |

All custom codes stay within the `2xx`/`3xx`/`4xx` ranges (never `9xx`) and are non-fatal except `429 RATE_LIMITED`, which intentionally closes the flooding client's connection after logging the abuse pattern (RFC §7.3 & §9.4).


### Additional Commands (RFC Extensions)
To support extended combat actions, equipment slots, consumables, trading, quests, inspection, and in-game help alongside RFC §6.1 mechanics, the server implements the following additional commands:

| Command | Syntax | Success Response | Error Codes | Purpose |
|---|---|---|---|---|
| `DEFEND` | `DEFEND` | `OK <combat-log-json>` | `404 PLAYER_NOT_FOUND`, `414 NOT_IN_COMBAT` | Halves incoming enemy damage for the current turn and triggers the enemy turn. |
| `FLEE` | `FLEE` | `OK <combat-log-json>` (followed by `OK room=<room-name>`) | `404 PLAYER_NOT_FOUND`, `414 NOT_IN_COMBAT`, `417 FLEE_FAILED` | Attempts to escape combat in a random cardinal direction; on failure, returns `ERR 417 FLEE_FAILED` followed by `OK <combat-log-json>` after the enemy turn. |
| `EQUIPMENT` | `EQUIPMENT` | `OK {"weapon":"...","armor":"...","trinket":"..."}` | `404 PLAYER_NOT_FOUND` | Lists the player's currently equipped items (by display name) as a JSON object. |
| `EQUIP` | `EQUIP <item-id \| name>` | `OK <item-name> equipped` | `404 ITEM_NOT_FOUND`, `404 ITEM_NOT_IN_INVENTORY`, `408 ITEM_NOT_EQUIPPABLE` | Equips a weapon, armor, or trinket from inventory (swapping any previously equipped item back to inventory) and updates player stats. |
| `UNEQUIP` | `UNEQUIP <slot \| item-id \| name>` | `OK <item-name> unequipped` | `400 MISSING_ARGUMENT`, `404 ITEM_NOT_FOUND`, `409 ITEM_NOT_EQUIPPED` | Unequips the specified slot (`weapon`, `armor`, `trinket`) or item back into inventory and recalculates player stats. |
| `USE` | `USE <item-id \| name>` | `OK <item-name> used, <amount> HP restored` | `404 ITEM_NOT_FOUND`, `404 ITEM_NOT_IN_INVENTORY`, `411 ITEM_NOT_CONSUMABLE` | Consumes a healing item from inventory and restores player HP (capped at `MaxHP`). |
| `GROUP MEMBERS` | `GROUP MEMBERS <group-name>` | `OK ["player1","player2"]` | `400 MISSING_ARGUMENT`, `404 GROUP_NOT_FOUND` | Lists the current members of the specified group as a JSON array. |
| `QUEST STATUS` | `QUEST STATUS <quest-id \| name>` | `OK {"quest_id":...,"quest_name":...,"target":...,"target_requirement":...,"current_progress":...}` | `400 MISSING_ARGUMENT`, `404 PLAYER_NOT_FOUND`, `406 NO_QUEST_AVAILABLE` | Returns the player's current progress on an accepted quest as JSON. |
| `QUEST ACCEPT` | `QUEST ACCEPT <quest-id \| npc-id \| name>` | `OK {"quest_id":...,"quest_name":...,"target":...,"target_requirement":...,"current_progress":...}` | `400 MISSING_ARGUMENT`, `404 PLAYER_NOT_FOUND`, `404 NPC_NOT_FOUND`, `406 NO_QUEST_AVAILABLE` | Accepts an available quest from a quest reference or an NPC in the current room and returns its initial status as JSON. |
| `QUEST SUBMIT` | `QUEST SUBMIT <quest-id \| npc-id \| name>` | `OK {"quest_id":...,"quest_name":...,"reward_items":[...],"reward_currency":...}` | `400 MISSING_ARGUMENT`, `404 PLAYER_NOT_FOUND`, `404 NPC_NOT_FOUND`, `406 NO_QUEST_AVAILABLE` | Completes a finished quest, consumes quest target items if applicable, grants rewards, and returns the submission summary as JSON. |
| `INSPECT` | `INSPECT <item \| npc>` | `OK {"target_type":"item\|npc","id":...,"name":...,"description":...,...}` | `400 MISSING_ARGUMENT`, `404 PLAYER_NOT_FOUND`, `404 ITEM_NOT_FOUND`, `404 NPC_NOT_FOUND`, `413 NPC_IS_DEAD` | Returns detailed stats and description of an item (in room, inventory, equipment, or merchant shop) or NPC in reach as JSON. |
| `SHOP` | `SHOP <merchant>` | `OK {"<item-name>":price,...}` | `404 PLAYER_NOT_FOUND`, `404 NPC_NOT_FOUND`, `412 NPC_IS_HOSTILE`, `413 NPC_IS_DEAD`, `421 NPC_NOT_MERCHANT` | Lists the items and prices sold by a merchant in the current room as a JSON object. |
| `BUY` | `BUY <item-id \| name>` | `OK {"merchant_id":...,"merchant_name":...,"merchant_dialogue":...,"item_id":...,"item_name":...,"player_balance":...,"gain":...}` | `404 PLAYER_NOT_FOUND`, `404 ITEM_NOT_FOUND`, `412 NPC_IS_HOSTILE`, `413 NPC_IS_DEAD`, `422 NO_SELLER_FOR_ITEM`, `423 INSUFFICIENT_FUNDS` | Purchases an item from a merchant in the current room and returns the transaction summary as JSON. |
| `SELL` | `SELL <item-id \| name>` | `OK {"merchant_id":...,"merchant_name":...,"merchant_dialogue":...,"item_id":...,"item_name":...,"player_balance":...,"gain":...}` | `404 PLAYER_NOT_FOUND`, `404 ITEM_NOT_FOUND`, `404 ITEM_NOT_IN_INVENTORY`, `412 NPC_IS_HOSTILE`, `413 NPC_IS_DEAD`, `421 NPC_NOT_MERCHANT`, `424 ITEM_NOT_SELLABLE` | Sells an item from inventory to a merchant in the current room for half its value and returns the transaction summary as JSON. |
| `BALANCE` | `BALANCE` | `OK <amount>` | `404 PLAYER_NOT_FOUND` | Returns the player's current gold balance as an integer. |
| `HELP` | `HELP` | `OK {"<command>":"<description>",...}` | None | Returns a JSON object mapping all supported commands and subcommands to brief gameplay descriptions. |


### Additional Events (RFC Extensions)
| Event Type | Format | Recipients | Purpose |
|---|---|---|---|
| `ROOM COMBAT` | `EVT ROOM COMBAT <username> <combat-log-json>` | Other players sharing the active encounter in the same room (`EncounterPeers`) | Broadcasts turn-by-turn combat results (`ATTACK`, `DEFEND`, `FLEE` success/failure) to co-combatants (groupmates or shared boss attackers) (RFC §6.1.1 & subject §V.1). |


### Response & Behavior Deviations from RFC 42TAP
* **Display names in responses:** While client inputs accept both canonical IDs and display names (RFC §8.3), server responses for `LOOK` (`exits`, `items`, `npcs`, `enemies`), `MOVE` (`OK room=<room-name>`), `TAKE` (`OK taken=<item-name>`), `DROP` (`OK dropped=<item-name>`), `INVENTORY`, `EQUIPMENT`, `EQUIP`, `UNEQUIP`, `USE`, `SHOP`, and `QUESTS` return human-readable display names rather than canonical IDs so clients can render them directly without an extra lookup table.
* **`LOOK` extra `"enemies"` field:** In addition to the RFC §5.1.2 fields (`room`, `players`, `items`, `npcs`), `LOOK` includes an optional `"enemies"` array (omitted when empty) listing hostile NPCs present in the room or active encounter so clients can distinguish combat targets from friendly NPCs.
* **`MOVE` targets, ambushes, and combat arrival:** `MOVE` accepts a destination room ID, room name, or exit path name in addition to cardinal directions (RFC §5.1.3). When traveling along a dangerous path triggers a random combat encounter (RFC §6.1.1), `MOVE` returns `OK ambush` and moves the player into the destination room upon winning. When entering a room with hostile enemies, the server sends a second `OK enemies` line after `OK room=<room-name>`.
* **`WHO` response format:** RFC §5.2.2 specifies `OK players=<count>`, whereas the project subject example (p. 12) shows `OK { "room": ["alice", "bob"], "server": 5 }` and the GUI specification (p. 11) requires both room and server player counters. We adopted the JSON format `OK {"room":[...],"server":<count>}` (counting authenticated players only, per RFC §1.2) so both CLI and GUI clients receive room and server player counts in a single response, while `EVT STATS players=<count>` continues to push live server-wide counts.
* **Named groups & invite response (`GROUP CREATE` / `GROUP INVITE` / `GROUP JOIN` / `EVT GROUP INVITE`):** Rather than anonymous leader-keyed groups (RFC §5.3), groups have explicit player-chosen names: `GROUP CREATE <group-name>`, `GROUP JOIN <group-name>`, and `EVT GROUP INVITE <leader> <group-name>` so invited players know both who invited them and which group name to join. `GROUP INVITE <username>` replies `OK invited=<username>` instead of bare `OK` (RFC §5.3.2).
* **Quest subcommands (`QUEST` & `QUESTS`):** RFC §6.1.2 leaves quest progression details to each implementation. Instead of a single overloaded `QUEST <npc-name>` command, `QUEST` is split into explicit subcommands (`STATUS`, `ACCEPT`, `SUBMIT`) returning structured single-line JSON payloads. `QUESTS` returns a sorted JSON array of the player's ongoing quest display names (`OK ["Quest Name",...]`, or `OK []` when none are active) rather than active-and-completed object entries (RFC §5.4.8).
* **`TALK` response format:** RFC §5.4.4 defines `OK <dialogue>` (plain text), whereas the subject example (p. 12) shows a JSON object. We follow RFC §5.4.4 (`OK <dialogue>`).
* **`STATUS` extended JSON fields:** Alongside RFC §5.4.6's `hp`, `max_hp`, and `status`, `STATUS` includes `attack`, `defense`, `in_combat`, and optional `group_id` so clients can display full combat and group state in one call.
* **Combat responses (`ATTACK` / `DEFEND` / `FLEE`):** Instead of the minimal example payload in RFC §5.4.5, combat commands return a unified `RFCCombatLog` JSON object (`player_hp`, `player_max_hp`, `target_id`, `target_hp`, `target_max_hp`, `damage_dealt`, `damage_received`, `target_killed`, `defended`, `combat_status`, `loot`). When a combat turn results in a room change (ambush victory, escape, or respawn), the server follows the combat JSON with `OK room=<room-name>` (and `OK enemies` if the new room has hostile NPCs). A failed `FLEE` sends `ERR 417 FLEE_FAILED` followed by `OK <combat-log-json>` so the client receives the enemy counter-attack result.



## Combat System

### Turn-Based Flow & Initiative
Combat is player-initiated turn-based:
- Entering a room with living `hostile` enemies (or triggering a road ambush) starts an active `Encounter` automatically.
- Friendly NPCs cannot be attacked (`ERR 405 NPC_NOT_HOSTILE`), while `neutral` NPCs remain passive until damaged, at which point they turn `hostile`.
- **Turn Order**: On each turn, the player's action resolves first (`ATTACK`, `DEFEND`, or a failed `FLEE`), followed immediately by every remaining living `hostile` enemy in the encounter counter-attacking (`runEnemyTurn`). If the player's attack finishes the encounter, no counter-attack occurs.


### Stats & Damage Formula
Players start with `100` HP, `5` Attack, `2` Defense, and starter armor (`item.odd_attire`). Equipping weapons, armor, or trinkets (`EQUIP` / `UNEQUIP`) recalculates stats immediately.

Damage in `internal/game/combat_helpers.go` is calculated in two steps:
1. Roll base damage with 20% variance (`variance = Attack / 5`) uniformly in `[Attack - variance, Attack + variance]`.
2. Apply diminishing-returns defense scaling: `damage = max(1, (attackRoll * 20) / (20 + defenderDefense))`


### Combat Commands
- **`ATTACK <enemy>`**: Deals damage to a target in the active encounter. Defeating an enemy grants `DropID` loot and `defeat` quest credit to all participating attackers and starts a per-player respawn timer (`RespawnTime`).
- **`DEFEND`**: Halves incoming enemy damage (`max(1, damage / 2)`) for the current enemy turn.
- **`FLEE`**: Attempts to escape in a random cardinal direction (`north`, `east`, `south`, `west`). If that exit exists, the player leaves the encounter and moves there; otherwise, `ERR 417 FLEE_FAILED` is returned and enemies take their turn.
- **`USE <item>`**: Consumes a healing item to restore HP (capped at `MaxHP`).
- **`STATUS`**: Displays current HP, stats, and combat state.


### Death, Ambushes & Multiplayer Combat
- **Respawn**: Dropping to `0` HP clears the encounter and respawns the player at their `LastSafeRoomID` with `50%` HP (`MaxHP / 2`).
- **Road Ambushes**: Paths with `Activity > 0` and `Safety < 1.0` can trigger an ambush (`OK ambush`) spawning 1 to 4 zone-specific enemies (`npc.goblin` in Zone 1, `npc.blighted_sprite` in Zone 2, `npc.ruin_scavenger` in Zone 3, `npc.void_hound` in Zone 4). Winning the ambush completes the move into the destination room.
- **Solo vs. Group & Bosses**: Solo players fight cloned copies of regular enemies so one fight does not block other players. Groupmates in the same room share the same enemy instance, and bosses (`IsBoss: true`) are shared server-wide (resetting to full HP if all attackers disengage or die). Combat turns are broadcast to the room via `EVT ROOM COMBAT`.



## Quest System

### Supported Quest Types
The engine (`internal/game/quests.go`) supports five quest types, with 8 quests implemented across `defeat` (5), `fetch` (2), and `explore` (1):
- **`defeat`**: Kill a target enemy `Count` times. Credit is awarded to every attacker who participated in the kill. Non-repeatable defeat quests initialize retroactively if the player already killed that enemy.
- **`fetch`**: Collect `Count` of a target item and return to the quest giver.
- **`deliver`**: Bring `Count` of a target item to a separate `RecipientNPCID`.
- **`explore`**: Visit a target room (updated automatically on movement, or retroactively if already there).
- **`talk`**: Speak with a target NPC via `TALK`.


### Progression, Validation & Rewards
- **Accepting (`QUEST ACCEPT <quest | npc>`)**: Verifies the giver NPC is in the current room, the quest is not already active, not already completed (unless `Repeatable: true`), and all `PrerequisiteIDs` are completed.
- **Tracking (`QUEST STATUS <quest>`, `QUESTS`)**: Returns JSON progress (`current_progress` vs. `target_requirement`) or lists all active quests. For `fetch` and `deliver` quests, progress is read live from `player.Inventory[targetID]` so dropping, trading, or pre-collecting items always reflects the true count.
- **Submitting (`QUEST SUBMIT <quest | npc>`)**: Verifies the turn-in NPC (`RecipientNPCID` for `deliver`, `GiverNPCID` otherwise) is in the room and progress meets `Target.Count`. On completion, required quest items are consumed, `RewardItemIDs` and `RewardCurrency` (gold) are granted, and the quest moves from `OngoingQuests` to `CompletedQuests`.
- **Startup Integrity**: `validateQuests` verifies all givers, recipients, targets, prerequisites, and rewards exist and runs a DFS check to reject circular prerequisite chains.


### Design Choice
Splitting quest interaction into `QUEST ACCEPT`, `QUEST STATUS`, and `QUEST SUBMIT` avoids overloading a single `QUEST <npc>` command when an NPC offers multiple quests or when a player wants to check progress without turning in.



## World Design

### Regions & Map Layout
The world (`data/rooms.json`) consists of **43 interconnected rooms** across 4 zones, forming multiple loops with optional side branches (verified automatically on startup):
- **Zone 1, Starting Area (15 rooms)**: The Main City hub (starting at `City Square`, with a Market, Tavern, Inn, Guild, Alleys, and Northern/Eastern Gates) plus the Northern Outskirts (village, cave, prairie, goblin camp) and Eastern Outskirts (abandoned road, hermit's shack, ruined wall).
- **Zone 2, Magical Forest (10 rooms)**: Located north of Zone 1. Transitions from whimsical woods into corrupted borderlands toward Zone 4, with optional branches such as the Whispering Glade and Hidden Ent Village.
- **Zone 3, Ancient City Ruins (13 rooms)**: Branches east of Zone 1, exploring the ruins of the fallen Ancient City and the Floating Island.
- **Zone 4, Dark Area (5 rooms)**: Located north of Zone 2, serving as the high-difficulty endgame zone leading to the final boss room.

**13 rooms** are designated safe zones (`SafeZone: true`) that automatically update a player's respawn checkpoint (`LastSafeRoomID`). Exits support up to 4 directions (`north`, `east`, `south`, `west`) and carry `Activity` and `Safety` weights so roads near the Main City remain safe while outer paths carry higher ambush risk.


### NPC Roles (34 NPCs)
NPCs in `data/npcs.json` span four distinct roles across `friendly` (20), `neutral` (2), and `hostile` (12) behaviors:
- **Dialogue & Lore NPCs**: Friendly townsfolk, guards, and travelers who provide world context and hints.
- **Quest-Givers (6 NPCs)**: Offer main and side quests with prerequisite chains and rewards.
- **Merchants (9 NPCs)**: Buy and sell weapons, armor, trinkets, and consumables (`SHOP`, `BUY`, `SELL`).
- **Enemies & Bosses (12 hostile + 2 neutral NPCs)**: Region-scaled monsters, including **3 bosses** (`IsBoss: true`) with shared encounters and unique drops.


### Item Distribution (29 Items)
Items in `data/items.json` include **27 obtainable items** across 6 categories: 10 weapons, 4 armor pieces, 4 trinkets, 4 consumables, 4 quest items, and 3 miscellaneous items. They are distributed through:
- **In-world room pickups (6 placed items)**: Unique instances in rooms that disappear on `TAKE` and reappear on `DROP` (no duplication), referenceable by ID or multi-word display name.
- **Merchant inventories**: Gear and healing consumables purchasable with gold.
- **Enemy drops & quest rewards**: Stronger equipment and progression items earned through combat and quests.



## Server Logging

### Format and Output Streams
The server uses Go's standard `log/slog` package with `slog.NewJSONHandler` (no third-party logging dependencies). Every entry is a single JSON object containing an automatic RFC 3339 timestamp, a level (`INFO`, `WARN`, `ERROR`), a message, and structured key-value fields:
- **`stdout` (`InfLogger`)**: `INFO`-level operational logs.
- **`stderr` (`ErrLogger`)**: `WARN` and `ERROR`-level logs (invalid inputs, abuse alerts, client `ERR` responses, internal/network errors).

Writing directly to `stdout`/`stderr` via `slog` keeps logging lightweight and avoids blocking client handling on disk I/O or extra synchronization.


### Logged Events
- **Connections & disconnections**: Client IP, timestamp, and username (once authenticated).
- **Incoming commands**: Every valid line parsed (`ip`, `player`, `action`, `args`).
- **Server responses & errors**: Centralized in `Client.logAndClient()`, logging `OK` and `EVT` deliveries at `INFO` and every `ERR` response at `WARN`, plus `901 SEND_FAILED` at `ERROR` on socket write failure.
- **World state changes**: Item movements (`TAKE`, `DROP`, `EQUIP`, `UNEQUIP`, `USE`), shop transactions (`BUY`, `SELL`), NPC interactions (`TALK`), and turn-by-turn combat logs (`ATTACK`, `DEFEND`, `FLEE`).
- **Quest events**: Quest acceptance (`quest accepted` with initial progress/requirement) and completion (`quest completed` with rewards).


### Abuse Detection & Input Limits
To protect the server from malformed inputs and spam without penalizing normal gameplay, four guards are enforced:
- **Maximum line length (1024 bytes)**: Each client reader is sized to 1024 bytes (`bufio.NewReaderSize(conn, 1024)`) and read with `ReadLine()`. When `isPrefix` is true, the server replies `ERR 400 LINE_TOO_LONG` and drains remaining bytes until `\n` in constant memory so an attacker cannot exhaust RAM with an unbounded line.
- **Control characters**: `protocol.ParseLine` rejects any Unicode control character other than `\r` and `\n` (`ERR 400 FORBIDDEN_CHARACTER`) to prevent terminal escape injection.
- **Rapid connections (`watchTCPFlood` in `server/main.go`)**: Tracks a per-IP sliding window of connection timestamps (extracting the host with `net.SplitHostPort` so ephemeral ports are ignored). Exceeding **10 connections within 5 seconds** from the same IP logs a `WARN` (`connection flooding detected`) and immediately closes the socket. This threshold still allows launching several local clients on `127.0.0.1` for multiplayer testing.
- **Command flooding (`watchCmdFlood` in `server/client.go`)**: Runs on every received line *before* `ParseLine` (so spamming empty or malformed lines is also caught) using a per-client sliding window. Exceeding **15 lines within 1 second** logs a `WARN` (`command flooding detected`), sends `ERR 429 RATE_LIMITED`, and disconnects the client. The 15/sec limit leaves room for legitimate GUI refresh bursts (e.g. `LOOK` + `WHO` + `INVENTORY` + `STATUS` sent together) while stopping spam loops immediately.


### Monitoring Server Logs
Because `stdout` and `stderr` are separated and formatted as JSON, logs can be filtered directly in the terminal:
```bash
# Separate normal logs from warnings/errors
go run ./server > server.out.jsonl 2> server.err.jsonl

# Watch only abuse warnings and errors in real time
go run ./server 2>&1 >/dev/null | jq 'select(.level == "WARN" or .level == "ERROR")'
```



## Group Contributions

### chehir - Game Engine & CLI Client
chehir designed and implemented the core game engine (`internal/world/` and `internal/game/`) as well as the world content in `data/`. This covers the world data structures, JSON loader, startup integrity validator, player state and persistence, room navigation with road ambushes, turn-based solo and shared multiplayer combat, inventory/equipment/consumables, merchant trading, NPC dialogue, group mechanics, and the quest system. In addition, chehir built the terminal CLI client (`cli/`), including the RFC 42TAP response, event, and error parser (`cli/parsing/`) and terminal input handling so incoming asynchronous server events do not interrupt the active command prompt.


### tmoga - Server
tmoga designed and implemented the concurrent TCP server (`server/`) implementing RFC 42TAP. This includes the listener and per-client goroutine lifecycle, authentication state machine, central command dispatcher (`server/dispatch.go`) and dedicated sub-handlers for chat, groups, and quests, as well as the dedicated chat goroutine and thread-safe room, group, and server-wide event broadcasting. tmoga also implemented structured JSON logging via `log/slog` and the server's abuse-prevention safeguards, including 1024-byte line-length enforcement, per-IP connection flood detection, and per-client command rate limiting.


### alsimoni - GUI Client & Assets
alsimoni designed and built the browser-based GUI client (`gui/`) and the game's visual assets (`gui/web/assets/`). On the backend side of the client, this includes the Go HTTP server and WebSocket-to-TCP bridge (`gui/main.go`, `gui/client.go`, `gui/websocket.go`) that embeds and serves the frontend while relaying RFC 42TAP commands and events to and from the game server. On the frontend, alsimoni crafted the web interface (`gui/web/index.html`, `style.css`, `app.js`) along with the room backgrounds, NPC portraits, and world artwork that bring the game's locations and characters to life.



## Building and Running

Requires Go (matching `go.mod`). From the repository root:

```bash
# Install dependencies
make install

# Format and run static checks (gofmt + go vet)
make lint

# Build all binaries (tap-server, tap-cli, tap-gui)
make build

# Build or run the server (with race detector)
make build-server
make run-server

# Run CLI or GUI clients
make run-client
make run-client-gui

# Clean generated binaries
make clean
```

By default, the server loads world data from `data/` and listens on `:6767`.



## Testing

### Automated Tests
Run all unit tests with Go's race detector enabled:
```bash
make test
# Equivalent to: go test -v -race ./...
```


### Manual Server Tests (with `nc`)
Start the server with `make run-server` and test protocol behavior directly from another terminal:
- **Multiplayer & events**: Open two terminals running `nc localhost 6767`, authenticate with `CONNECT alice` and `CONNECT bob`, and verify `LOOK`, `MOVE`, `CHAT GLOBAL/ROOM/GROUP`, `TAKE`/`DROP`, `GROUP`, and `EVT ROOM PRESENCE` / `EVT STATS` updates.
- **Combat & quests**: Move to an area with a quest-giver or enemy (for example, north from the Main City toward the Northern Outskirts), run `QUEST ACCEPT <npc>`, `QUESTS`, and `QUEST STATUS <quest>`, engage an enemy with `ATTACK <enemy>`, `DEFEND`, `FLEE`, and `STATUS`, then turn in with `QUEST SUBMIT <npc>` to verify progress tracking, combat broadcasts (`EVT ROOM COMBAT`), respawn at half HP on defeat, and rewards.
- **1024-byte line limit** *(using a pipe to bypass macOS terminal canonical buffer limits)*:
  ```bash
  printf '%01025d\n' 0 | nc localhost 6767
  ```
  Expected: a single `ERR 400 LINE_TOO_LONG` response without crashing or splitting the remainder into a second command.
- **Rapid connections**:
  ```bash
  for i in {1..12}; do nc -w 1 localhost 6767 < /dev/null; done
  ```
  Expected: the first 10 connections receive `OK hello proto=1`; the 11th and 12th are closed immediately with `connection flooding detected` logged on `stderr`.
- **Command flooding**:
  ```bash
  { printf 'CONNECT spammer\n'; yes "WHO" | head -n 20; } | nc localhost 6767
  ```
  Expected: `ERR 429 RATE_LIMITED` followed by disconnection and a `WARN` entry on `stderr`.



## Resources
- [TCP/IP Video](https://www.youtube.com/watch?v=_0thnFumSdA)
- [TCP in Golang](https://www.youtube.com/watch?v=_FU6QC3q1mk)
- [TCP in Golang II](https://www.youtube.com/watch?v=uQBpJzAyn7Y&list=WL&index=106&t=1s)
- [A quick intro to MUDs](https://www.youtube.com/watch?v=QzvqSVgc2t4&t=834s)

### AI Usage
AI tools were used as a learning and review assistant for:
- Reviewing Go concurrency patterns (`sync.RWMutex`, per-socket mutexes, channels, and race-detector debugging).
- Auditing RFC 42TAP and subject compliance (error code formatting, edge cases on disconnects and combat room transitions).
- Assisting with repetitive tasks (formatting custom ABNF error tables, generating the `HELP` command description map, and structuring documentation in this README).
- Helping create comprehensive unit tests.
- Identifying potential bugs in the game logic.
- Playtesting the game by use of an agent swarm.
- Minor code refactors in the game logic code.

All core logic, protocol parsing, rate limiting, and command handlers were implemented, tested, and reviewed by the team.

*This project has been created as part of the 42 curriculum by <login1>, <login2>, <login3>.*

# TAP

## Description
**TAP (The Answer Protocol)** is a multiplayer retro text adventure (MUD) written in Go. Multiple players connect over TCP to a shared virtual world where they can explore interconnected rooms, chat across different scopes, form groups, pick up or trade items, talk to NPCs, complete quests, and fight enemies in real time.

The project is split into a shared TCP server implementing **RFC 42TAP**, a game/world engine (`internal/`), a shared protocol package (`protocol/`), a CLI client (`cli/`), and a GUI client (`gui/`).

## Architecture

### Package Layout (Server Side)
- **`protocol/`**: Shared wire-protocol layer.
  - `parser.go`: Validates UTF-8 encoding, rejects control characters (other than `\r` and `\n`), trims whitespace, and splits incoming lines into an uppercase command name and raw arguments.
  - `errors.go`: Defines sentinel errors formatted directly as ABNF error payloads (`<3DIGIT> <MESSAGE>`) so both `server/` and `internal/game/` share the exact same error definitions.
- **`server/`**: TCP server, session lifecycle, command routing, broadcasting, and logging.
  - `main.go`: Loads and validates world data from `data/`, initializes `Server`, starts the chat dispatcher goroutine, listens on TCP (`localhost:6767`), and enforces connection rate limiting.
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

To support equipment slots, consumables, trading, quests, inspection, and in-game help alongside RFC §6.1 mechanics, the server implements the following additional commands:

| Command | Syntax | Success Response | Error Codes | Purpose |
|---|---|---|---|---|
| `EQUIPMENT` | `EQUIPMENT` | `OK {"weapon":"...","armor":"...","trinket":"..."}` | `404 PLAYER_NOT_FOUND` | Lists the player's currently equipped items as a JSON object. |
| `EQUIP` | `EQUIP <item-id \| name>` | `OK <item-id> equipped` | `404 ITEM_NOT_FOUND`, `404 ITEM_NOT_IN_INVENTORY`, `408 ITEM_NOT_EQUIPPABLE` | Equips a weapon, armor, or trinket from inventory (swapping any previously equipped item back to inventory) and updates player stats. |
| `UNEQUIP` | `UNEQUIP <slot \| item-id \| name>` | `OK <item-id> unequipped` | `400 MISSING_ARGUMENT`, `404 ITEM_NOT_FOUND`, `409 ITEM_NOT_EQUIPPED` | Unequips the specified slot (`weapon`, `armor`, `trinket`) or item back into inventory and recalculates player stats. |
| `USE` | `USE <item-id \| name>` | `OK <item-id> used, <amount> HP restored` | `404 ITEM_NOT_FOUND`, `404 ITEM_NOT_IN_INVENTORY`, `411 ITEM_NOT_CONSUMABLE` | Consumes a healing item from inventory and restores player HP (capped at `MaxHP`). |
| `GROUP MEMBERS` | `GROUP MEMBERS <group-name>` | `OK ["player1","player2"]` | `400 MISSING_ARGUMENT`, `404 GROUP_NOT_FOUND` | Lists the current members of the specified group as a JSON array. |
| `QUEST STATUS` | `QUEST STATUS <quest-id \| name>` | `OK {"quest_id":...,"quest_name":...,"target":...,"target_requirement":...,"current_progress":...}` | `400 MISSING_ARGUMENT`, `404 PLAYER_NOT_FOUND`, `406 NO_QUEST_AVAILABLE` | Returns the player's current progress on an accepted quest as JSON. |
| `QUEST ACCEPT` | `QUEST ACCEPT <quest-id \| npc-id \| name>` | `OK {"quest_id":...,"quest_name":...,"target":...,"target_requirement":...,"current_progress":...}` | `400 MISSING_ARGUMENT`, `404 PLAYER_NOT_FOUND`, `404 NPC_NOT_FOUND`, `406 NO_QUEST_AVAILABLE` | Accepts an available quest from a quest reference or an NPC in the current room and returns its initial status as JSON. |
| `QUEST SUBMIT` | `QUEST SUBMIT <quest-id \| npc-id \| name>` | `OK {"quest_id":...,"quest_name":...,"reward_items":[...],"reward_currency":...}` | `400 MISSING_ARGUMENT`, `404 PLAYER_NOT_FOUND`, `404 NPC_NOT_FOUND`, `406 NO_QUEST_AVAILABLE` | Completes a finished quest, consumes quest target items if applicable, grants rewards, and returns the submission summary as JSON. |
| `INSPECT` | `INSPECT <item \| npc>` | `OK {"target_type":"item\|npc","id":...,"name":...,"description":...,...}` | `400 MISSING_ARGUMENT`, `404 PLAYER_NOT_FOUND`, `404 ITEM_NOT_FOUND`, `404 NPC_NOT_FOUND`, `413 NPC_IS_DEAD` | Returns detailed stats and description of an item (in room, inventory, equipment, or merchant shop) or NPC in reach as JSON. |
| `SHOP` | `SHOP <merchant>` | `OK {"item_id":price,...}` | `404 PLAYER_NOT_FOUND`, `404 NPC_NOT_FOUND`, `412 NPC_IS_HOSTILE`, `413 NPC_IS_DEAD`, `421 NPC_NOT_MERCHANT` | Lists the items and prices sold by a merchant in the current room as a JSON object. |
| `BUY` | `BUY <item-id \| name>` | `OK {"merchant_id":...,"item_id":...,"player_balance":...,"gain":...}` | `404 PLAYER_NOT_FOUND`, `404 ITEM_NOT_FOUND`, `412 NPC_IS_HOSTILE`, `413 NPC_IS_DEAD`, `422 NO_SELLER_FOR_ITEM`, `423 INSUFFICIENT_FUNDS` | Purchases an item from a merchant in the current room and returns the transaction summary as JSON. |
| `SELL` | `SELL <item-id \| name>` | `OK {"merchant_id":...,"item_id":...,"player_balance":...,"gain":...}` | `404 PLAYER_NOT_FOUND`, `404 ITEM_NOT_FOUND`, `404 ITEM_NOT_IN_INVENTORY`, `412 NPC_IS_HOSTILE`, `413 NPC_IS_DEAD`, `421 NPC_NOT_MERCHANT`, `424 ITEM_NOT_SELLABLE` | Sells an item from inventory to a merchant in the current room for half its value and returns the transaction summary as JSON. |
| `BALANCE` | `BALANCE` | `OK <amount>` | `404 PLAYER_NOT_FOUND` | Returns the player's current gold balance as an integer. |
| `HELP` | `HELP` | `OK {"<command>":"<description>",...}` | — | Returns a JSON object mapping all supported commands and subcommands to brief gameplay descriptions. |

### Additional Events (RFC Extensions)

| Event Type | Format | Recipients | Purpose |
|---|---|---|---|
| `ROOM COMBAT` | `EVT ROOM COMBAT <username> <combat-log-json>` | Other authenticated players in the combat room | Broadcasts turn-by-turn combat results (`ATTACK`, `DEFEND`, `FLEE` success/failure) to relevant players in the room (RFC §6.1.1 & subject §V.1). |

### Ambiguities Resolved Between Subject Examples and RFC 42TAP
* **`WHO` response format:** RFC §5.2.2 specifies `OK players=<count>`, whereas the project subject example (p. 12) shows `OK { "room": ["alice", "bob"], "server": 5 }` and the GUI specification (p. 11) requires both room and server player counters. We adopted the JSON format `OK {"room":[...],"server":<count>}` (counting authenticated players only, per RFC §1.2) so both CLI and GUI clients receive room and server player counts in a single response, while `EVT STATS players=<count>` continues to push live server-wide counts.
* **Named groups (`GROUP CREATE` / `GROUP JOIN` / `EVT GROUP INVITE`):** Rather than anonymous leader-keyed groups (RFC §5.3), groups have explicit player-chosen names: `GROUP CREATE <group-name>`, `GROUP JOIN <group-name>`, and `EVT GROUP INVITE <leader> <group-name>` so invited players know both who invited them and which group name to join.
* **Quest subcommands (`QUEST` & `QUESTS`):** RFC §6.1.2 leaves quest progression details to each implementation. Instead of a single overloaded `QUEST <npc-name>` command, `QUEST` is split into explicit subcommands (`STATUS`, `ACCEPT`, `SUBMIT`) returning structured single-line JSON payloads, and `QUESTS` returns a sorted JSON array of the player's ongoing quest IDs (`OK ["quest_1",...]`, or `OK []` when none are active).
* **`TALK` response format:** RFC §5.4.4 defines `OK <dialogue>` (plain text), whereas the subject example (p. 12) shows a JSON object. We follow RFC §5.4.4 (`OK <dialogue>`).
* **`MOVE` ambush response:** When traveling along a dangerous path triggers a random combat encounter (RFC §6.1.1), `MOVE <direction>` returns `OK ambush` instead of `OK room=<room-id>`, and the player enters the destination room upon winning the encounter.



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

## Building and Running

Requires Go (matching `go.mod`). From the repository root:

```bash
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

By default, the server loads world data from `data/` and listens on `localhost:6767`.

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
AI tools were used as a learning and review assistant on the server side for:
- Reviewing Go concurrency patterns (`sync.RWMutex`, per-socket mutexes, channels, and race-detector debugging).
- Auditing RFC 42TAP and subject compliance (error code formatting, edge cases on disconnects and combat room transitions).
- Assisting with repetitive tasks (formatting custom ABNF error tables, generating the `HELP` command description map, and structuring documentation in this README).

All core server logic, protocol parsing, rate limiting, and command handlers were implemented, tested, and reviewed by the team.

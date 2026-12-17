# TAP
A multiplayer text adventure that unites learners in a shared virtual world with dynamic item management.



## Protocol Implementation
The server follows **RFC 42TAP** (UTF-8, line-delimited TCP messages terminated by `\n`, ABNF error syntax `ERR <3DIGIT> <ERROR_MESSAGE>`).

### RFC Deviations and Extensions
RFC 42TAP intentionally leaves input-validation codes and extended gameplay mechanics (equipment, consumables, combat states, NPC states) unspecified (see RFC §6.1). To maintain strict ABNF compatibility with any RFC-compliant client while providing precise feedback, we introduced the following non-fatal error codes in `protocol/errors.go`:

| Code | Message | Category | Justification |
|---|---|---|---|
| `202` | `MISSING_USERNAME` | Authentication | Rejects `CONNECT` commands sent without a username argument. |
| `203` | `NOT_AUTHENTICATED` | Authentication | Rejects gameplay commands sent before completing `CONNECT <username>` (RFC §2.2). |
| `204` | `ALREADY_CONNECTED` | Authentication | Rejects a second `CONNECT` command from an already authenticated session. |
| `302` | `IN_COMBAT` | Movement | Prevents a player from using `MOVE` while engaged in an active combat encounter (RFC §6.1.1). |
| `400` | `INVALID_UTF8` | Input / Parsing | Rejects messages containing invalid UTF-8 byte sequences (RFC §9.2). |
| `400` | `EMPTY_LINE` | Input / Parsing | Rejects empty or whitespace-only command lines (RFC §9.3). |
| `400` | `INVALID_SCOPE` | Chat | Rejects `CHAT` commands whose scope is not `GLOBAL`, `ROOM`, or `GROUP`. |
| `400` | `EMPTY_MESSAGE` | Chat | Rejects `CHAT` commands with an empty message body. |
| `400` | `MISSING_ARGUMENT` | Input / Parsing | Rejects commands missing a required target/argument. |
| `400` | `UNKNOWN_COMMAND` | Input / Parsing | Rejects unrecognized command names (RFC §9.3). |
| `400` | `UNKNOWN_GROUP_COMMAND` | Group | Rejects unknown `GROUP` subcommands (valid: `CREATE`, `INVITE`, `JOIN`, `LEAVE`, `MEMBERS`). |
| `400` | `UNKNOWN_QUEST_COMMAND` | Quest | Rejects unknown `QUEST` subcommands (valid: `STATUS`, `ACCEPT`, `SUBMIT`). |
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

All custom codes stay within the non-fatal `3xx`/`4xx` ranges (never `9xx`) so clients continue normal operation upon receiving them (RFC §7.3).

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



## Resources
- [TCP/IP Video](https://www.youtube.com/watch?v=_0thnFumSdA)
- [TCP in Golang](https://www.youtube.com/watch?v=_FU6QC3q1mk)
- [TCP in Golang II](https://www.youtube.com/watch?v=uQBpJzAyn7Y&list=WL&index=106&t=1s)
- [A quick intro to MUDs](https://www.youtube.com/watch?v=QzvqSVgc2t4&t=834s)

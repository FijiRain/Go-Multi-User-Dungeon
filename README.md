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
| `404` | `PLAYER_NOT_FOUND` | Game State | Returned when a referenced player ID does not exist in active game state. |
| `404` | `ROOM_NOT_FOUND` | Game State | Returned when a referenced room ID does not exist in world data. |
| `404` | `ENEMY_NOT_FOUND` | Combat | Returned when the targeted enemy does not exist or is not part of the active encounter. |
| `407` | `ITEM_NOT_OBTAINABLE` | Inventory | Returned when attempting to `TAKE` a non-obtainable world item. |
| `408` | `ITEM_NOT_EQUIPPABLE` | Inventory | Returned when attempting to equip an item that is not a weapon, armor, or trinket. |
| `409` | `ITEM_NOT_EQUIPPED` | Inventory | Returned when attempting to unequip an item or slot that is not currently equipped. |
| `410` | `ITEM_NOT_CONSUMABLE` | Inventory | Returned when attempting to use an item that is not consumable. |
| `411` | `NPC_IS_HOSTILE` | Dialogue | Returned when attempting to `TALK` to a hostile NPC. |
| `412` | `NPC_IS_DEAD` | Dialogue | Returned when attempting to `TALK` to a defeated NPC. |
| `413` | `NOT_IN_COMBAT` | Combat | Returned when using a combat-only action (`ATTACK`, `DEFEND`, `FLEE`) outside an active encounter. |
| `414` | `ALREADY_IN_COMBAT` | Combat | Returned when attempting to initiate a new encounter while already in combat. |
| `415` | `NO_ENEMY_PRESENT` | Combat | Returned when no living enemies are available to start an encounter. |
| `416` | `FLEE_FAILED` | Combat | Returned when a player's `FLEE` attempt fails its escape roll. |

All custom codes stay within the non-fatal `3xx`/`4xx` ranges (never `9xx`) so clients continue normal operation upon receiving them (RFC §7.3).

### Additional Commands (RFC Extensions)

To support equipment slots and consumable items alongside RFC §6.1.1 combat mechanics, the server implements the following additional commands:

| Command | Syntax | Success Response | Error Codes | Purpose |
|---|---|---|---|---|
| `EQUIPMENT` | `EQUIPMENT` | `OK {"weapon":"...","armor":"...","trinket":"..."}` | `404 PLAYER_NOT_FOUND` | Lists the player's currently equipped items as a JSON object. |
| `EQUIP` | `EQUIP <item-id \| name>` | `OK <item-id> equipped` | `404 ITEM_NOT_FOUND`, `404 ITEM_NOT_IN_INVENTORY`, `408 ITEM_NOT_EQUIPPABLE` | Equips a weapon, armor, or trinket from inventory (swapping any previously equipped item back to inventory) and updates player stats. |
| `UNEQUIP` | `UNEQUIP <slot \| item-id \| name>` | `OK <item-id> unequipped` | `400 MISSING_ARGUMENT`, `404 ITEM_NOT_FOUND`, `409 ITEM_NOT_EQUIPPED` | Unequips the specified slot (`weapon`, `armor`, `trinket`) or item back into inventory and recalculates player stats. |
| `USE` | `USE <item-id \| name>` | `OK <item-id> used, <amount> HP restored` | `404 ITEM_NOT_FOUND`, `404 ITEM_NOT_IN_INVENTORY`, `410 ITEM_NOT_CONSUMABLE` | Consumes a healing item from inventory and restores player HP (capped at `MaxHP`). |

### Ambiguities Resolved Between Subject Examples and RFC 42TAP
* **`WHO` response format:** Implemented strictly according to RFC §5.2.2 (`OK players=<count>`) counting authenticated players only (RFC §1.2).



## Resources
- [TCP/IP Video](https://www.youtube.com/watch?v=_0thnFumSdA)
- [TCP in Golang](https://www.youtube.com/watch?v=_FU6QC3q1mk)
- [TCP in Golang II](https://www.youtube.com/watch?v=uQBpJzAyn7Y&list=WL&index=106&t=1s)
- [A quick intro to MUDs](https://www.youtube.com/watch?v=QzvqSVgc2t4&t=834s)

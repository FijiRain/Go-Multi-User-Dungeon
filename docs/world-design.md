# World Design Document

## Groundwork
- **Genre:** Fantasy with an overarching mystery.
- **Tone:** A balance of fantastic, whimsical, and dark.
  - **Whimsical:** NPC characters, dialogue, tooltips/descriptions, and sidequests.
  - **Dark:** The overarching main questline, some sidequests, enemies, and certain locations on the map.
- **Target Scope:** ~2-3 hours of content (significantly beyond the subject's minimum requirements, with a substantial set of rooms, quests, items, and NPCs, while staying manageable).
- **Player Role:** Outsiders from another world, summoned directly to the Main City's square in front of a magical monument taken from the Ancient City.

## Premise & Central Mystery
- **Opening Hook:** Players are summoned in front of the Ancient City monument in the City Square and greeted by an NPC who treats them with great respect, yet clearly seems used to people being summoned this way. Players are told they were chosen for a grand mission because their soul yearned for adventure, briefed on the threat to the world, told to get stronger to challenge the evil, and pointed toward the Guild Hall.
- **The Zone 4 Boss:** A powerful automaton left behind by the Ancient City, now corrupted to the point of being barely recognizable as an automaton.
- **Origin & Corruption:** Its original goal was to preserve the realm, until it was corrupted by an **otherworldly entity**.
  - Like the players, the entity comes from another world (a different one than the players').
  - Its goal was to acquire the power left behind by the Ancient City.
- **Normal vs. True Ending:**
  - *Normal path:* Players confront and defeat the corrupted automaton in Zone 4.
  - *True ending path:* On the Floating Island (in Zone 3), a pickupable stone tablet hints at a `CHAT ROOM` keyword puzzle (example: a soldier/king/philosopher/wanderer story hinting at sending `CHAT ROOM` with no message or `CHAT ROOM nothing`). Solving it opens a secret passage containing old, broken items and cryptic information revealing how to uncover the otherworldly entity, unlocking the "true" final boss fight against it.
- **Storytelling / Clues:** Hints connecting the world's mysteries (such as the link between Zone 3's automatons and Zone 4's boss) are surfaced through **`LOOK` descriptions** of monsters and locations.
- **Open threads:**
  - Why did the Ancient City fall?
  - What does the clue inside the Floating Island's secret passage instruct players to do to expose the entity?

## Regions & Map Layout
- **Structure:** Open landscape that players can explore freely, with Zone 1 (Starting Area) as the hub.
- **Scale:** 4 regions total - Zone 1 (Starting Area) + 3 outer zones.
- **Macro Compass Layout:**
  - **Zone 2 (Magical Forest)** is **North** of Zone 1 (Main City).
  - **Zone 3 (Ancient City Ruins)** is **East** of Zone 1 (Main City), as its own separate branch.
  - **Zone 4 (Dark Area)** is **North** of Zone 2 (Magical Forest).
- **Exits:** Each room has up to 4 exits in code (`North`, `East`, `South`, `West`), which may have custom in-game display names (e.g., dirt path, bridge, city gate, old tavern).
- **Difficulty:** Scales up across the regions from the starting area toward the final area.
- **Reactivity:** Different possibilities/interactions depending on active questlines, player progression, and player actions (e.g., killing non-aggressive mobs).
- **Endings:** Includes a true ending (requiring access to the Floating Island).
- **Location Types:** One main city (starting arrival point), smaller villages, dungeons, ruins, monster dens (spots where players can fight enemies), other landmarks, and potentially outposts, camps, or shrines.
- **Respawn:** Players arrive in the main city and respawn at the last safe location they visited (main city, smaller villages, and potentially outposts, camps, or shrines).
- **Environment Tone:** Environments themselves lean mostly fantastical rather than dark, shifting darker in the final area.
- **Roads / Travel System:** Roads act as connections between locations rather than standard rooms. Traveling a road has a chance to trigger positive events, negative events (e.g., monster attacks), or nothing (direct arrival). The farther a road is from the Main City, the higher the chance of ambushes (roads near the city are safe).
  - *Technical note:* During a travel event, the player remains in the source room; on success they move to the destination, on failure they stay in the source room.

### Confirmed Regions / Biomes
1. **Zone 1 - Starting Area (Main City & Surroundings)**
   - **Main City** (player arrival point):
     - Tone/Role: Embodies the fun and whimsical side of the game and gives players a reason to want to protect it *(specific personality/lore TBD)*.
     - Planned rooms *(exact count & connections TBD)*: City Square, Market, Tavern, Guild, Alleys, Northern Security Gate *(placeholder name)*, Eastern Security Gate *(placeholder name)*. Gates are the rooms where players leave the city.
   - **Northern Outskirts (4 rooms):**
     - `N1` — **Village** *(Safe Zone)*: Has an inn (`Village Innkeeper`) and a `Villager` quest-giver who wants you to hunt a troll.
     - `NB1` — **Cave**: Houses a hostile `Cave Troll`.
     - `N2` — **Prairie**: Open area, no NPCs.
     - `NB2` — **Goblin Camp**: Respawning `Goblin` NPC.
   - **Eastern Outskirts (3 rooms):**
     - `E1` — **Abandoned Road**: Empty road east toward the ruins.
     - `EB1` — **Old Shack**: `Old Man` NPC warning players away from the Ancient Ruins (possibly hinting at the Floating Island).
     - `E2` — **Ruined Wall**: Houses a hostile enemy *(type TBD)*.
   - Roads near the city are safe; ambush chances increase farther from the city. Some areas may contain monster dens for fighting enemies.
2. **Zone 2 - Magical Forest** *(North of Zone 1)*
   - Magical forest biome full of whimsy, magical plants, animals, and landscapes.
   - Contains non-aggressive forest mobs. Hunting these animals could be tied to a separate quest (offering money or a powerful item), creating a tradeoff with the Hidden Village.
   - **Corruption:** Gradually corrupted toward the north as it borders Zone 4, with a large portion of the forest rooms housing evil monsters from the corruption.
   - **Hidden Village:** Inhabited by reclusive humanoid ent-like creatures *(details TBD)*. Enterable like a normal room, *unless* the player has ever killed one of the forest's non-aggressive mobs, in which case they are not allowed in.
     - *Payoff:* Grants access to a safe area, a unique quest, and a merchant selling unique items.
3. **Zone 3 - Ruins of an Ancient City** *(East of Zone 1 - separate branch)*
   - Ancient city ruins overrun by common enemies *(type TBD)*, with occasional ancient automatons.
   - **Area Boss (Ancient Automaton):** Defeating it rewards an item that helps in the final battle (part of the main quest, though nothing technically stops players from fighting the final boss without it).
   - **The Floating Island:** A room within Zone 3, only accessible under certain conditions (a magical beast flies players there; potentially multiple ways to reach it). Lifeless and without secret legendary loot; contains a pickupable stone tablet hinting at a `CHAT ROOM` puzzle (e.g., saying nothing / `"nothing"`) that opens a secret passage holding old, broken items and cryptic information revealing how to uncover the otherworldly entity for the true ending.
4. **Zone 4 - Dark Area (Final Boss)** *(North of Zone 2)*
   - A darker area where the final boss lies *(biome/details TBD)*.
   - Source of the gradual corruption spreading into Zone 2.
   - *(Optional / low-priority mechanic idea)*: Monsters from the corruption could eventually overrun the Main City if players don't kill them.

## Gameplay Systems (World-Relevant)
- **Data Format:** Static world split across 4 JSON files in `data/`, using keys that match the Go structs in [world.go](../internal/world/world.go):
  - [rooms.json](../data/rooms.json) (`StartRoom`, `Rooms`)
  - [items.json](../data/items.json) (`Items`)
  - [npcs.json](../data/npcs.json) (`NPCs`)
  - [quests.json](../data/quests.json) (`Quests`)
- **Exits & Travel Events:** Each exit (`Path`) has `DestinationID`, `Name`, `Activity` (float `0.0`–`1.0`, chance of an event occurring on travel), and `Safety` (float `0.0`–`1.0`, influences whether the event is positive or negative).
- **Currency & Shops:** The world uses **gold** as currency. Players spend gold to buy items from merchants and to sleep at inns (10 gold per night).
- **Health & Healing:** There is no passive health regeneration by default. Sleeping at inns (which are dedicated rooms) restores the player to full health (10 gold). Healing potions are expensive compared to inns (e.g., Minor Healing Potion = 50 gold).
- **Progression:** Purely equipment-based (weapons, armor, trinket).
- **Combat & Encounters:**
  - **Unified `Encounter` model:** Both room fights and road ambushes use a per-player `Encounter` (`Enemies`, `PendingDestID`). While an encounter is active, `MOVE` is blocked (players must win or `FLEE`) and `STATUS` reports combat.
  - **Instanced enemies vs. shared bosses:** Regular room enemies are cloned per player so players can't steal kills/loot or aggro neutral NPCs for bystanders; bosses point to the shared world NPC instance so groups can fight them together.
  - **Group encounters:** Group members move independently; members entering the same room share cloned non-boss enemy pointers (sharing HP, kills, drops, and encounter cleanup, even if the joining member's personal respawn cooldown hasn't expired yet).
    - *Notes:* `JoinGroup` does not retroactively merge encounters if someone joins while already in the same room as a groupmate mid-fight, and road ambushes remain solo per player since group members move independently.
  - **Road ambushes:** Triggered on `MOVE` via `Path.Activity`/`Path.Safety`; `PendingDestID` stores the target room while the player stays in the source room. Winning moves the player to `PendingDestID`; fleeing clears the encounter and leaves them in the source room.
  - **Damage formula:** `attack` with `±20%` random variance, scaled by diminishing-returns armor (`damage = max(1, (attack * 20) / (20 + defense))`).
  - **Death & loot:** Defeated enemies grant their `DropID` directly to the player (preventing loot-stealing). Players reaching `0 HP` clear their encounter and respawn at `LastSafeRoomID` with 50% `MaxHP`.

## Factions & NPCs
- **NPC Schema (`data/npcs.json`):**
  - `Behavior`: `"friendly"` | `"neutral"` | `"hostile"`
  - Role flags: `IsMerchant` (bool), `IsQuestGiver` (bool), `IsBoss` (bool)
  - Combat & loot (on all NPCs): `Stats` (`MaxHP`, `CurrentHP`, `Attack`, `Defense`), `DropID` (at most one item ID string, always drops when defeated; `""` if none)
  - Merchants store their stock list directly on the NPC (`ShopItemIDs`: array of item IDs).
  - Plus `ID`, `Name`, `Description`, `Dialogue`.
- **Zone 1 - Main City NPCs (14 total):**
  - **City Square:** Greeter (welcomes summoned outsiders by the Ancient City monument, points to Guild Hall).
  - **Guild Hall:** Guild Receptionist (main quest), Goblin Hater (repeatable quest: submit goblin ears for gold).
  - **Market:** Potion Brewer (Common potions), Bladesmith (Common/Premium swords), Armorer (Common/Premium armor), Bow Maker (Common/Premium bows), Wizard (Common/Premium staves).
  - **Inn:** Innkeeper (10g full heal).
  - **Tavern:** Barkeep (quest-giver), Drunk Old Man (insults the player).
  - **Alleys:** Shady Merchant (`neutral`; sells "Heeling Potion" for 25g; attacking him turns him `hostile`, killing him drops an item related to the Barkeep's quest).
  - **Northern & Eastern Security Gates:** Gate Guards (give lore about Zones 2 and 3).

## Items
- **Item Schema (`data/items.json`):**
  - `Type`: `"weapon"` | `"armor"` | `"trinket"` | `"consumable"` | `"quest"` | `"misc"` | `"?"`
  - `Quality`: `"Common"` | `"Premium"` | `"Special"` | `"Mythical"` (may be left blank `""` for misc/non-tiered items)
  - Equipment rules:
    - `weapon`: modifies `Attack`
    - `armor`: modifies `Defense`
    - `trinket`: can modify any stat; only one can be equipped at a time
  - All items have a `Value` (in gold) and an `Obtainable` boolean flag.
  - **Weapons (10 total):** Only **swords**, **bows**, and **staves** exist.
    - `Common`: Iron Shortsword, Maple Shortbow, Oak Staff (~9 Atk, 50g)
    - `Premium`: Tempered Steel Sword, Recurve Hunting Bow, Runed Willow Staff (~17 Atk, 175g)
    - `Special`: *(Sword TBD)*, *(Bow TBD)*, Starlight Branch (~27–30 Atk, 450g)
    - `Mythical`: Excalibur *(placeholder name; 50 Atk, 1000g)*
  - **Armor (4 total, no Mythical armor):** Class-agnostic outfits.
    - *(Starting)*: Odd Attire (2 Def, 10g)
    - `Common`: Traveler's Tunic (4 Def, 50g)
    - `Premium`: Wayfarer's Garb (9 Def, 175g)
    - `Special`: Hero's Clothes (20 Def, 500g)
  - **Trinkets (3 total, all `Special`):**
    - Wolf Fang (+15 Attack, 500g)
    - Poor Man's Shield (+20 Defense, 500g)
    - Lion Heart (+50 MaxHP, 500g)
  - **Consumables (3 potions, all `Common`):** *(Potion brewers are clearly swindlers — bigger bottles cost more gold per HP!)*
    - Minor Healing Potion (+25 HP, 50g)
    - Healing Potion (+50 HP, 125g)
    - Greater Healing Potion (+100 HP, 300g)

## Quests
- **Quest Schema (`data/quests.json`):**
  - `Type`: `"defeat"` | `"talk"` | `"explore"` | `"fetch"` | `"deliver"` | `"?"`
  - `PrerequisiteIDs`: array of quest IDs (supports chained quests)
  - `Repeatable`: bool
  - Plus `ID`, `Name`, `Description`, `GiverNPCID`, `Target` (`ID`, `Count`), `RewardItemIDs`, `RewardCurrency`.
- **Quest Structure:**
  - **Repeatable quests** in the Guild Hall (can be completed any number of times to get stronger / earn rewards).
  - **One-time quests** obtained by talking to various NPCs across the world.
- **Main Storyline Progression:**
  1. **Zone 1 (Main City):** Summoned to the City Square, briefed on the threat, directed to the Guild Hall to grow stronger.
  2. **Zone 2 (Magical Forest):** Main quest leads players north into the forest.
  3. **Zone 3 (Ancient City Ruins):** Main quest leads players east to defeat the Ancient Automaton area boss for an item that aids in the final battle *(optional in practice - players can still challenge Zone 4 without it)*.
  4. **Zone 4 (Dark Area):** Players challenge the final boss whenever they are ready *(normal ending, or true ending if they uncovered the secret on the Floating Island)*.
- **Notable Side/Conditional Quests (Planned):**
  - Ent Village unique quest *(Zone 2, requires never having killed a non-aggressive forest mob)*.
  - Forest animal hunting quest *(Zone 2, offers money or a powerful item, locks out the Ent Village)*.

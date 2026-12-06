# World Design Document

## Groundwork
- **Genre:** Fantasy with an overarching mystery.
- **Tone:** A balance of fantastic, whimsical, and dark.
  - **Whimsical:** NPC characters, dialogue, tooltips/descriptions, and sidequests.
  - **Dark:** The overarching main questline, some sidequests, enemies, and certain locations on the map.
- **Target Scope:** ~2-3 hours of content (significantly beyond the subject's minimum requirements, with a substantial set of rooms, quests, items, and NPCs, while staying manageable).
- **Player Role:** Outsiders who ended up in the area *(in-game explanation TBD)*.

## Premise & Central Mystery
*(Bookmarked - to be fleshed out in its own discussion)*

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
   - **Northern Outskirts:** Rural rooms north of the Northern Security Gate, with side branches (villages or landmarks, *TBD*), leading north into Zone 2 (Magical Forest).
   - **Eastern Outskirts:** Road/rooms east of the Eastern Security Gate, with side branches (villages or landmarks, *TBD*), leading east into Zone 3 (Ancient City Ruins).
   - Roads near the city are safe; ambush chances increase farther from the city. Some areas may contain monster dens for fighting enemies.
2. **Zone 2 - Magical Forest** *(North of Zone 1)*
   - Magical forest biome full of whimsy, magical plants, animals, and landscapes.
   - Contains non-aggressive forest mobs. Hunting these animals could be tied to a separate quest (offering money or a powerful item), creating a tradeoff with the Hidden Village.
   - **Corruption:** Gradually corrupted toward the north as it borders Zone 4, with a large portion of the forest rooms housing evil monsters from the corruption.
   - **Hidden Village:** Inhabited by reclusive humanoid ent-like creatures *(details TBD)*. Enterable like a normal room, *unless* the player has ever killed one of the forest's non-aggressive mobs, in which case they are not allowed in.
     - *Payoff:* Grants access to a safe area, a unique quest, and a merchant selling unique items.
3. **Zone 3 - Ruins of an Ancient City** *(East of Zone 1 - separate branch)*
   - Ancient city ruins overrun by common enemies *(type TBD)*, with occasional ancient automatons *(potentially the area boss)*.
   - **The Floating Island:** A room within Zone 3, only accessible under certain conditions (a magical beast flies players there; potentially multiple ways to reach it). Required to achieve the true ending of the game.
4. **Zone 4 - Dark Area (Final Boss)** *(North of Zone 2)*
   - A darker area where the final boss lies *(biome/details TBD)*.
   - Source of the gradual corruption spreading into Zone 2.
   - *(Optional / low-priority mechanic idea)*: Monsters from the corruption could eventually overrun the Main City if players don't kill them.

## Factions & NPCs
*(TBD)*

## Items
*(TBD)*

## Quests
*(TBD)*

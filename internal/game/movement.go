package game

import (
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

// TODO:
// Special room gates (Ent Village pacifist check, Floating Island access, CHAT ROOM puzzle unlock)

// Player action
func (g *Game) MovePlayer(playerID, target string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player and room
	player, ok := g.Players[playerID]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	currentRoom := g.World.Rooms[player.CurrentRoomID]

	// Validate movement
	exit, ok := currentRoom.Exits[strings.ToLower(target)]
	if !ok {
		// Check if the target is a valid RoomID, Room Name, or Path Name instead of a direction
		for _, candidate := range currentRoom.Exits {
			destRoom := g.World.Rooms[candidate.DestinationID]
			matches := (strings.EqualFold(candidate.DestinationID, target) ||
				strings.EqualFold(candidate.Name, target) ||
				strings.EqualFold(destRoom.Name, target))
			if matches {
				exit = candidate
				ok = true
				break
			}
		}
	}
	if !ok {
		return "", protocol.ErrNoExit
	}
	// Check if player is in combat
	if player.ActiveEncounter != nil {
		for _, enemy := range player.ActiveEncounter.Enemies {
			if strings.EqualFold(enemy.Behavior, "hostile") {
				return "", protocol.ErrInCombat
			}
		}
		for _, enemy := range player.ActiveEncounter.Enemies {
			enemy.RemoveAttacker(player)
		}
		player.ActiveEncounter = nil
	}
	// Check if player gets ambushed before moving
	ambush, ambushEnemies := g.checkAmbush(exit)
	if ambush {
		g.startEncounter(player, ambushEnemies, exit.DestinationID)
		return "ambushed", nil
	}
	// Move the player
	destination := g.World.Rooms[exit.DestinationID]
	g.ChangePlayerLocation(player, destination)

	// Check if destination encounter contains hostile enemies
	if hasHostileEncounter(player) {
		return "enemies", nil
	}

	return "", nil
}

// Player action
func (g *Game) GetPlayerRoomInfo(playerID string) (*world.RFCRoomInfo, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Get the player's current location
	roomID := player.CurrentRoomID
	room, ok := g.World.Rooms[roomID]
	if !ok {
		return nil, protocol.ErrRoomNotFound
	}
	// Get room exit directions
	exits := make(map[string]string, len(room.Exits))
	for dir, path := range room.Exits {
		exits[dir] = g.roomName(path.DestinationID)
	}
	// Get players present in room
	players := []string{}
	for _, p := range g.Players {
		if p.CurrentRoomID == roomID {
			players = append(players, p.Name)
		}
	}
	// Get present friendly NPCs and living enemies
	roomNPCs := []string{}
	roomEnemies := []string{}
	roomNPCCounts := make(map[string]int, len(room.NPCIDs))
	roomEnemyCounts := make(map[string]int, len(room.NPCIDs))
	for _, NPCID := range room.NPCIDs {
		NPC := g.World.NPCs[NPCID]
		if player.IsNPCAlive(NPC) {
			roomNPCs = append(roomNPCs, NPC.Name)
			roomNPCCounts[NPC.Name]++
			if strings.EqualFold(NPC.Behavior, "hostile") {
				roomEnemies = append(roomEnemies, NPC.Name)
				roomEnemyCounts[NPC.Name]++
			}
		}
	}
	// Get enemies from player encounter
	if player.ActiveEncounter != nil {
		isAmbush := player.ActiveEncounter.DestinationID != ""
		for _, enemy := range player.ActiveEncounter.Enemies {
			if isAmbush || roomNPCCounts[enemy.Name] == 0 {
				roomNPCs = append(roomNPCs, enemy.Name)
			} else {
				roomNPCCounts[enemy.Name]--
			}
			if strings.EqualFold(enemy.Behavior, "hostile") {
				if isAmbush || roomEnemyCounts[enemy.Name] == 0 {
					roomEnemies = append(roomEnemies, enemy.Name)
				} else {
					roomEnemyCounts[enemy.Name]--
				}
			}
		}
	}
	// Get item list
	roomItems := make([]string, 0, len(room.ItemIDs))
	for _, itemID := range room.ItemIDs {
		roomItems = append(roomItems, g.itemName(itemID))
	}
	// Output room information in the format defined by the RFC protocol
	roomSummary := world.RFCRoomSummary{ID: roomID, Name: room.Name, Description: room.Description, Exits: exits}
	roomInfo := world.RFCRoomInfo{Room: roomSummary, Players: players, Items: roomItems, NPCs: roomNPCs, Enemies: roomEnemies}

	return &roomInfo, nil
}

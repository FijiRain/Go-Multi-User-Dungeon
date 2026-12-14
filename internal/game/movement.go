package game

import (
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

// TODO:
// Special room gates (Ent Village pacifist check, Floating Island access, CHAT ROOM puzzle unlock)
// Hook room entry into explore quest progress tracking

// Player action
func (g *Game) MovePlayer(playerID, target string) (bool, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player and room
	player, ok := g.Players[playerID]
	if !ok {
		return false, protocol.ErrPlayerNotFound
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
		return false, protocol.ErrNoExit
	}
	// Check if player is in combat
	if player.ActiveEncounter != nil {
		for _, enemy := range player.ActiveEncounter.Enemies {
			if strings.EqualFold(enemy.Behavior, "hostile") {
				return false, protocol.ErrInCombat
			}
		}
		for _, enemy := range player.ActiveEncounter.Enemies {
			if i := slices.Index(enemy.Attackers, player); i != -1 {
				enemy.Attackers = slices.Delete(enemy.Attackers, i, i+1)
			}
		}
		player.ActiveEncounter = nil
	}
	// Check if player gets ambushed before moving
	ambush, ambushEnemies := g.runAmbushChance(exit)
	if ambush {
		g.startEncounter(player, ambushEnemies, exit.DestinationID)
		return true, nil
	}
	// Move the player
	g.ChangePlayerLocation(player, g.World.Rooms[exit.DestinationID])

	return false, nil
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
		exits[dir] = path.DestinationID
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
	for _, NPCID := range room.NPCIDs {
		NPC := g.World.NPCs[NPCID]
		if player.IsNPCAlive(NPC) {
			roomNPCs = append(roomNPCs, NPCID)
		}
	}
	// Get enemies from player encounter (without duplicating)
	if player.ActiveEncounter != nil {
		for _, enemy := range player.ActiveEncounter.Enemies {
			if !slices.Contains(roomNPCs, enemy.ID) {
				roomNPCs = append(roomNPCs, enemy.ID)
			}
		}
	}
	// Get item list
	roomItems := slices.Clone(room.ItemIDs)
	// Output room information in the format defined by the RFC protocol
	roomSummary := world.RFCRoomSummary{ID: roomID, Name: room.Name, Description: room.Description, Exits: exits}
	roomInfo := world.RFCRoomInfo{Room: roomSummary, Players: players, Items: roomItems, NPCs: roomNPCs}

	return &roomInfo, nil
}

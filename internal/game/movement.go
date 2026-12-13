package game

import (
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

// Player action
func (g *Game) MovePlayer(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player androom
	player, ok := g.Players[playerID]
	if !ok {
		return protocol.ErrPlayerNotFound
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
		return protocol.ErrNoExit
	}
	// Check if player is in combat
	if player.ActiveEncounter != nil {
		for _, enemy := range player.ActiveEncounter.Enemies {
			if strings.EqualFold(enemy.Behavior, "hostile") {
				return protocol.ErrInCombat
			}
		}
		// Move the player
		for _, enemy := range player.ActiveEncounter.Enemies {
			if i := slices.Index(enemy.Attackers, player); i != -1 {
				enemy.Attackers = slices.Delete(enemy.Attackers, i, i + 1)
			}
		}
		player.ActiveEncounter = nil
	}
	ChangePlayerLocation(player, g.World.Rooms[exit.DestinationID])
	// Attempt to start encounter
	NPCs := []*world.NPC{}
	for _, NPCID := range g.World.Rooms[player.CurrentRoomID].NPCIDs {
		NPCs = append(NPCs, g.World.NPCs[NPCID])
	}
	g.startEncounter(player, NPCs, "")

	return nil
}

// Player action
func (g *Game) GetPlayerRoomInfo(playerID string) (*world.RFCRoomInfo, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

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
	// Allow enemies to attack
	g.runEnemyTurn(player)

	return &roomInfo, nil
}

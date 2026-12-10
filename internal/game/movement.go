package game

import (
	"fmt"
	"strings"
	"tap/internal/world"
)

func (g *Game) MovePlayer(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	p, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	currentRoom := g.World.Rooms[p.CurrentRoomID]

	exit, ok := currentRoom.Exits[strings.ToLower(target)]
	if !ok {
		// Check if the target is a valid RoomID, Room Name, or Path Name instead of a direction
		for _, candidate := range currentRoom.Exits {
			destRoom := g.World.Rooms[candidate.DestinationID]
			matches := (strings.EqualFold(candidate.DestinationID, target) ||
						strings.EqualFold(candidate.Name, target)  ||
						strings.EqualFold(destRoom.Name, target))
			if matches {
				exit = candidate
				ok = true
				break
			}
		}
	}
	if !ok {
		return fmt.Errorf("Room %q has no %q exit", currentRoom.ID, target)
	}

	// Move the player
	targetRoomID := exit.DestinationID
	p.CurrentRoomID = targetRoomID
	if g.World.Rooms[targetRoomID].SafeZone {
		p.LastSafeRoomID = targetRoomID
	}

	return nil
}

func (g *Game) GetPlayerRoomInfo(playerID string) (*world.RFCRoomInfo, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	player, ok := g.Players[playerID]
	if !ok {
		return nil, fmt.Errorf("Player %q not found", playerID)
	}

	// Get the player's current location
	roomID := player.CurrentRoomID
	room, ok := g.World.Rooms[roomID]
	if !ok {
		return nil, fmt.Errorf("Room %q not found", roomID)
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

	// Output room information in the format defined by the RFC protocol
	roomSummary := world.RFCRoomSummary{ID: roomID, Name: room.Name, Description: room.Description, Exits: exits}
	roomInfo := world.RFCRoomInfo{Room: roomSummary, Players: players, Items: room.ItemIDs, NPCs: room.NPCIDs}

	return &roomInfo, nil
}

package game

import (
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

// TODO: Add correct error type for missing target in InspectTarget

func (g *Game) JoinPlayer(playerID, playerName string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Check if player name is taken
	if _, ok := g.Players[playerID]; ok {
		return protocol.ErrNameInUse
	}
	// Check if player data is saved
	player, ok := g.SavedPlayers[playerID]
	if !ok {
		player = world.CreatePlayer(playerID, playerName, g.World.StartRoomID)
	}
	// Check if player room is valid
	if _, ok := g.World.Rooms[player.CurrentRoomID]; !ok {
		return protocol.ErrRoomNotFound
	}
	// Add player to game
	delete(g.SavedPlayers, playerID)
	g.calculateStats(player)
	g.Players[player.ID] = player

	return nil
}

func (g *Game) RemovePlayer(playerID string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return
	}
	// Remove player from group
	if player.GroupID != "" {
		groupID := strings.ToLower(player.GroupID)
		if group, ok := g.Groups[groupID]; ok {
			if i := slices.Index(group.MemberIDs, playerID); i != -1 {
				group.MemberIDs = slices.Delete(group.MemberIDs, i, i+1)
			}
			if len(group.MemberIDs) == 0 {
				delete(g.Groups, groupID)
			} else if strings.EqualFold(group.LeaderID, playerID) {
				group.LeaderID = group.MemberIDs[0]
			}
		}
		player.GroupID = ""
	}
	// Remove player from pending group invites
	for _, group := range g.Groups {
		if i := slices.Index(group.InvitedIDs, playerID); i != -1 {
			group.InvitedIDs = slices.Delete(group.InvitedIDs, i, i+1)
		}
	}
	// Remove player from enemy/boss attackers
	if player.ActiveEncounter != nil {
		for _, enemy := range player.ActiveEncounter.Enemies {
			enemy.RemoveAttacker(player)
		}
		player.ActiveEncounter = nil
	}
	// Save player data
	g.SavedPlayers[player.ID] = player

	delete(g.Players, playerID)
}

func (g *Game) GetLocalPlayers(roomID string) []*world.Player {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var present []*world.Player
	for _, p := range g.Players {
		if p.CurrentRoomID == roomID {
			present = append(present, p)
		}
	}
	return present
}

// Player action
func (g *Game) GetPlayerStatus(playerID string) (*world.RFCPlayerStatus, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Get player info
	var pStatus string
	percentageHP := (player.CurrentHP * 100) / player.MaxHP
	switch {
	case player.CurrentHP == 0:
		pStatus = "Dead"
	case percentageHP <= 25:
		pStatus = "Dying"
	case percentageHP <= 50:
		pStatus = "Injured"
	case percentageHP <= 75:
		pStatus = "Tired"
	default:
		pStatus = "Healthy"
	}
	// Return the data in RFC format
	groupName := player.GroupID
	if player.GroupID != "" {
		if group, ok := g.Groups[strings.ToLower(player.GroupID)]; ok {
			groupName = group.Name
		}
	}
	inCombat := player.ActiveEncounter != nil
	status := world.RFCPlayerStatus{
		MaxHP:     player.MaxHP,
		CurrentHP: player.CurrentHP,
		Attack:    player.Attack,
		Defense:   player.Defense,
		Status:    pStatus,
		GroupID:   groupName,
		InCombat:  inCombat,
	}

	return &status, nil
}

// Player action
func (g *Game) InspectTarget(playerID, target string) (*world.RFCInspection, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player and their current room
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	room := g.World.Rooms[player.CurrentRoomID]
	// Check if target is an item
	if item, ok := g.resolveItemReference(target); ok {
		inRoom := slices.Contains(room.ItemIDs, item.ID)
		playerOwns := player.Inventory[item.ID] > 0 ||
			player.Weapon == item.ID ||
			player.Armor == item.ID ||
			player.Trinket == item.ID
		purchasable := false
		if !inRoom && !playerOwns {
			for _, npcID := range room.NPCIDs {
				npc := g.World.NPCs[npcID]
				if npc.IsMerchant &&
					player.IsNPCAlive(npc) &&
					!strings.EqualFold(npc.Behavior, "hostile") &&
					slices.Contains(npc.ShopItemIDs, item.ID) {
					purchasable = true
					break
				}
			}
		}
		if !inRoom && !playerOwns && !purchasable {
			return nil, protocol.ErrItemNotFound
		}
		// Return item information
		return buildItemInspection(item), nil
	}
	// Check if target is an NPC
	if npcDef, ok := g.resolveNPCReference(target); ok {
		var targetNPC *world.NPC
		if player.ActiveEncounter != nil {
			for _, enemy := range player.ActiveEncounter.Enemies {
				if strings.EqualFold(enemy.ID, npcDef.ID) {
					targetNPC = enemy
					break
				}
			}
		}
		if targetNPC == nil {
			if !slices.Contains(room.NPCIDs, npcDef.ID) {
				return nil, protocol.ErrNPCNotFound
			}
			if !player.IsNPCAlive(npcDef) {
				return nil, protocol.ErrNPCDead
			}
			targetNPC = npcDef
		}
		// Return NPC information
		return buildNPCInspection(targetNPC), nil
	}

	return nil, protocol.ErrMissingArg
}

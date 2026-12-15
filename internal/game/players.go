package game

import (
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

func (g *Game) AddPlayer(p *world.Player) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.Players[p.ID]; ok {
		return protocol.ErrNameInUse
	}
	if _, ok := g.World.Rooms[p.CurrentRoomID]; !ok {
		return protocol.ErrRoomNotFound
	}

	g.calculateStats(p)
	g.Players[p.ID] = p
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

// Player actions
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
	group := "None"
	if player.GroupID != "" {
		group = player.GroupID
	}
	// Return the data in RFC format
	status := world.RFCPlayerStatus{
		MaxHP: player.MaxHP,
		CurrentHP: player.CurrentHP,
		Status: pStatus,
		GroupID: group,
	}

	return &status, nil
}

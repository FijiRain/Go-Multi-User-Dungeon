package game

import (
	"slices"
	"strings"
	"tap/protocol"
)

func (g *Game) GetGroupMembers(groupID string) ([]string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	groupID = strings.ToLower(groupID)

	// Find group
	group, ok := g.Groups[groupID]
	if !ok {
		return nil, protocol.ErrGroupNotFound
	}
	// Find group members
	members := slices.Clone(group.MemberIDs)

	return members, nil
}

func (g *Game) GetPlayerGroup(playerID string) (string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	// Get player group
	if player.GroupID == "" {
		return "", protocol.ErrNotInGroup
	}
	group, ok := g.Groups[strings.ToLower(player.GroupID)]
	if !ok {
		return "", protocol.ErrGroupNotFound
	}

	return group.Name, nil
}

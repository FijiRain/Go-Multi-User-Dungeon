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

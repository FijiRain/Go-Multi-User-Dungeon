package game

import (
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

// TODO:
// Update startEncounter and room movement so group members in the same room share cloned enemy pointers
// Output correct errors (protocol/errors.go)

func (g *Game) GetGroupMembers(groupID string) ([]string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	groupID = strings.ToLower(groupID)

	// Find group
	group, ok := g.Groups[groupID]
	if !ok {
		return nil, protocol.ErrInvalidUTF8
	}
	// Find group members
	members := slices.Clone(group.MemberIDs)

	return members, nil
}

// Player action
func (g *Game) CreateGroup(playerID string, gName string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	gNameLower := strings.ToLower(gName)

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	// Check if player is already in a group
	if player.GroupID != "" {
		return protocol.ErrInvalidUTF8
	}
	// Check empty group name
	if gName == "" {
		return protocol.ErrInvalidUTF8
	}
	// Check if group already exists
	if _, ok := g.Groups[gNameLower]; ok {
		return protocol.ErrInvalidUTF8
	}
	// Create group and add player to it as leader
	group := &world.Group{ID: gNameLower, LeaderID: playerID, MemberIDs: []string{playerID}, InvitedIDs: []string{}}
	g.Groups[gNameLower] = group
	player.GroupID = group.ID

	return nil
}

// Player action
func (g *Game) InviteToGroup(inviterID, inviteeID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find players
	inviter, ok := g.Players[inviterID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	_, ok = g.Players[inviteeID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	// Check if inviter is leader of their group
	if inviter.GroupID == "" {
		return protocol.ErrInvalidUTF8
	}
	group, ok := g.Groups[inviter.GroupID]
	if !ok {
		return protocol.ErrInvalidUTF8
	}
	if !strings.EqualFold(group.LeaderID, inviterID) {
		return protocol.ErrInvalidUTF8
	}
	// Check if invitee is already in the group
	if slices.Contains(group.MemberIDs, inviteeID) {
		return protocol.ErrInvalidUTF8
	}
	// Add invitee to invited list
	if !slices.Contains(group.InvitedIDs, inviteeID) {
		group.InvitedIDs = append(group.InvitedIDs, inviteeID)
	}

	return nil
}

// Player action
func (g *Game) JoinGroup(playerID, groupID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	gNameLower := strings.ToLower(groupID)

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	// Check if player is already in a group
	if player.GroupID != "" {
		return protocol.ErrInvalidUTF8
	}
	// Find group
	group, ok := g.Groups[gNameLower]
	if !ok {
		return protocol.ErrInvalidUTF8
	}
	// Check if player has been invited to the group
	var i int
	if i = slices.Index(group.InvitedIDs, playerID); i == -1 {
		return protocol.ErrInvalidUTF8
	}
	// Add player to group
	group.MemberIDs = append(group.MemberIDs, playerID)
	group.InvitedIDs = slices.Delete(group.InvitedIDs, i, i+1)
	player.GroupID = group.ID

	return nil
}

// Player action
func (g *Game) LeaveGroup(playerID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	// Verify player is in a group
	if player.GroupID == "" {
		return protocol.ErrInvalidUTF8
	}
	groupID := strings.ToLower(player.GroupID)
	// Find group reference in groups map and player index in member list
	group, ok := g.Groups[groupID]
	if !ok {
		return protocol.ErrInvalidUTF8
	}
	i := slices.Index(group.MemberIDs, playerID)
	if i == -1 {
		player.GroupID = ""
		return protocol.ErrInvalidUTF8
	}
	// Remove player from group
	player.GroupID = ""
	group.MemberIDs = slices.Delete(group.MemberIDs, i, i+1)
	// Check if group is empty, or choose a new leader if needed
	if len(group.MemberIDs) == 0 {
		delete(g.Groups, groupID)
	} else if strings.EqualFold(group.LeaderID, playerID) {
		group.LeaderID = group.MemberIDs[0]
	}

	return nil
}

package game

// TODO:
// Add Group struct (ID, LeaderID, MemberIDs, InvitedIDs), Groups map on Game, and GroupID on Player
// CreateGroup, with an error if player is already in a group
// InviteToGroup, verify inviter is group leader is in group, add target to InvitedIDs
// JoinGroup, verify player is invited to a group and add to members, error if already in group
// LeaveGroup, remove member, disband if leader leaves, error if player not in group
// GetGroupMembers helper function
// Clean up group membership and pending invites in RemovePlayer on disconnect
// Update StartEncounter and room movement so group members in the same room share cloned enemy pointers

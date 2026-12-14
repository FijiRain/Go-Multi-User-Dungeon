package game

import (
	"slices"
	"strings"
	"tap/protocol"
)

// TODO:
// Shops:
//   Buying/selling items with merchants (ShopItemIDs + Player.Balance)
//   Resting at inns (10g full heal)

// Player action
func (g *Game) RunConversation(playerID string, NPCID string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	// Find the NPC
	NPC, ok := g.resolveNPCReference(NPCID)
	if !ok {
		return "", protocol.ErrNPCNotFound
	}
	// Verify the player is in the same room as the NPC
	playerRoomID := player.CurrentRoomID
	if !slices.Contains(g.World.Rooms[playerRoomID].NPCIDs, NPC.ID) {
		return "", protocol.ErrNPCNotFound
	}
	// Make sure the NPC (shady merchant) is not dead or hostile
	if strings.EqualFold(NPC.Behavior, "hostile") {
		return "", protocol.ErrNPCHostile
	}
	if !player.IsNPCAlive(NPC) {
		return "", protocol.ErrNPCDead
	}
	// Get NPC dialogue
	dialogue := g.getNPCDialogue(player, NPC)
	// Track quest progress
	for questID := range player.OngoingQuests {
		quest := g.World.Quests[questID]
		if quest.Type == "talk" && quest.Target.ID == NPC.ID {
			player.OngoingQuests[questID] = 1
		}
	}

	return dialogue, nil
}

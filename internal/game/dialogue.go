package game

import (
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

// TODO:
// Quest system: QUEST/QUESTS commands, accepting/submitting, tracking objectives
//   Types: defeat, fetch, explore, talk, deliver
//   Lock quests behind prerequisites
//   Implement repeatable quests
//   Implement quest rewards
// Shops:
//   Buying/selling items with merchants (ShopItemIDs + Player.Balance)
//   Resting at inns (10g full heal)

func (g *Game) getNPCDialogue(player *world.Player, NPC *world.NPC) string {
	// Check for an ongoing quest
	for _, questID := range NPC.QuestIDs {
		quest, ok := g.World.Quests[questID]
		if !ok {
			continue
		}
		// Check if quest is ready to submit or not
		if progress, ok := player.OngoingQuests[quest.ID]; ok {
			if progress >= quest.Target.Count {
				return quest.Dialogue.Submit
			}
			return quest.Dialogue.Ongoing
		}
	}
	// Check for an available quest (not completed or repeatable, with prerequisites met)
	var lastCompleted *world.Quest
	for _, questID := range NPC.QuestIDs {
		quest, ok := g.World.Quests[questID]
		if !ok {
			continue
		}
		completed := slices.Contains(player.CompletedQuests, quest.ID)
		if completed {
			lastCompleted = quest
		}
		if (!completed || quest.Repeatable) && hasCompletedPrerequisites(player, quest) {
			return quest.Dialogue.Available
		}
	}
	// Fall back to the last completed quest's dialogue if one exists
	if lastCompleted != nil {
		return lastCompleted.Dialogue.Complete
	}

	return NPC.Dialogue.Default
}

// Player action
func (g *Game) RunConversation(playerID string, NPCID string) (string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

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

	return dialogue, nil
}

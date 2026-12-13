package game

import (
	"fmt"
	"slices"
	"strings"
	"tap/internal/world"
)

// TODO:
// Item purchasing and selling
// Quest accepting and submission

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
		return "", fmt.Errorf("Player %q not found", playerID)
	}
	// Find the NPC
	NPC, ok := g.resolveNPCReference(NPCID)
	if !ok {
		return "", fmt.Errorf("NPC %q not found", NPCID)
	}
	// Verify the player is in the same room as the NPC
	playerRoomID := player.CurrentRoomID
	if !slices.Contains(g.World.Rooms[playerRoomID].NPCIDs, NPC.ID) {
		return "", fmt.Errorf("NPC %q not found in room %q", NPC.ID, playerRoomID)
	}
	// Make sure the NPC (shady merchant) is not dead or hostile
	if strings.EqualFold(NPC.Behavior, "hostile") {
		return "", fmt.Errorf("NPC %q is hostile", NPC.ID)
	}
	if !player.IsNPCAlive(NPC) {
		return "", fmt.Errorf("NPC %q is dead. They have nothing to say anymore.", NPC.ID)
	}
	// Get NPC dialogue
	dialogue := g.getNPCDialogue(player, NPC)
	// Allow enemies to attack
	g.runEnemyTurn(player)

	return dialogue, nil
}

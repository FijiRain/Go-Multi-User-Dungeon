package game

import (
	"fmt"
	"slices"
	"strings"
)

func (g *Game) GetNPCDialogue(playerID string, NPCID string) (string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return "", fmt.Errorf("Player %q not found", playerID)
	}
	// Find the NPC
	NPC, ok := g.World.NPCs[NPCID]
	if !ok {
		return "", fmt.Errorf("NPC %q not found", NPCID)
	}
	// Find highest priority dialogue
	dialogueTree := NPC.Dialogue
	quest, ok := g.World.Quests[NPC.QuestID]
	if !ok {
		// Default dialogue (no quest available)
		return dialogueTree.Default, nil
	} else {
		if slices.Contains(player.CompletedQuests, quest.ID) {
			// Player completed the NPC's quest
			return dialogueTree.QuestComplete, nil
		} else {
			for q, progress := range player.OngoingQuests {
				if strings.EqualFold(q, quest.ID) {
					// Player has accepted and can submit the NPC's quest
					if progress >= quest.Target.Count {
						return dialogueTree.QuestSubmit, nil
					}
					// Player has accepted the NPC's quest
					return dialogueTree.QuestOngoing, nil
				}
			}
			// Player has not accepted the NPC's quest
			return dialogueTree.QuestAvailable, nil
		}
	}
}

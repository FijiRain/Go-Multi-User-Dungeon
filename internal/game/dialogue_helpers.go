package game

import (
	"slices"
	"tap/internal/world"
)

func (g *Game) getNPCDialogue(player *world.Player, NPC *world.NPC) string {
	// Check for an ongoing quest
	for _, questID := range NPC.QuestIDs {
		quest, ok := g.World.Quests[questID]
		if !ok {
			continue
		}
		// Check if quest is ready to submit or not
		if _, ok := player.OngoingQuests[quest.ID]; ok {
			if getQuestProgress(player, quest) >= quest.Target.Count {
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

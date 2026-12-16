package game

import (
	"slices"
	"tap/internal/world"
	"tap/protocol"
)

func hasCompletedPrerequisites(player *world.Player, quest *world.Quest) bool {
	// Check if player is eligible for a quest
	for _, prereqID := range quest.PrerequisiteIDs {
		if !slices.Contains(player.CompletedQuests, prereqID) {
			return false
		}
	}
	return true
}

func isQuestAvailable(player *world.Player, quest *world.Quest) bool {
	if _, ok := player.OngoingQuests[quest.ID]; ok {
		return false
	}
	// Check if player has already completed the quest
	if slices.Contains(player.CompletedQuests, quest.ID) && !quest.Repeatable {
		return false
	}
	// Check if player has completed prerequisite quests
	if !hasCompletedPrerequisites(player, quest) {
		return false
	}

	return true
}

func getQuestProgress(player *world.Player, quest *world.Quest) int {
	if quest.Type == "fetch" || quest.Type == "deliver" {
		return player.Inventory[quest.Target.ID]
	}
	return player.OngoingQuests[quest.ID]
}

func canSubmitQuest(player *world.Player, quest *world.Quest) bool {
	// Check if player has accepted the quest
	if _, ok := player.OngoingQuests[quest.ID]; !ok {
		return false
	}
	// Check if player quest progress is equal to or greater than the requirement
	if getQuestProgress(player, quest) < quest.Target.Count {
		return false
	}

	return true
}

func initializeQuestProgress(player *world.Player, quest *world.Quest) int {
	switch quest.Type {
	case "defeat":
		if !quest.Repeatable && !player.DefeatedEnemies[quest.Target.ID].IsZero() {
			return 1
		}
	case "explore":
		if player.CurrentRoomID == quest.Target.ID {
			return 1
		}
	}

	return 0
}

func getQuestTurnInNPCID(quest *world.Quest) string {
	if quest.Type == "deliver" {
		return quest.RecipientNPCID
	}
	return quest.GiverNPCID
}

func (g *Game) resolveQuestTargetName(quest *world.Quest) string {
	switch quest.Type {
	case "fetch", "deliver":
		return g.itemName(quest.Target.ID)
	case "defeat", "talk":
		return g.npcName(quest.Target.ID)
	case "explore":
		return g.roomName(quest.Target.ID)
	default:
		return quest.Target.ID
	}
}

func (g *Game) resolveAcceptQuests(player *world.Player, target string) ([]*world.Quest, error) {
	roomNPCs := g.World.Rooms[player.CurrentRoomID].NPCIDs

	// Check if target refers to a quest directly
	if quest, ok := g.resolveQuestReference(target); ok {
		if !slices.Contains(roomNPCs, quest.GiverNPCID) {
			return nil, protocol.ErrNoQuest
		}
		return []*world.Quest{quest}, nil
	}
	// Otherwise check if target refers to an NPC in the current room
	NPC, ok := g.resolveNPCReference(target)
	if !ok {
		return nil, protocol.ErrNoQuest
	}
	if !slices.Contains(roomNPCs, NPC.ID) {
		return nil, protocol.ErrNPCNotFound
	}
	quests := []*world.Quest{}
	for _, questID := range NPC.QuestIDs {
		if quest, ok := g.World.Quests[questID]; ok {
			quests = append(quests, quest)
		}
	}

	return quests, nil
}

func (g *Game) resolveSubmitQuests(player *world.Player, target string) ([]*world.Quest, error) {
	roomNPCs := g.World.Rooms[player.CurrentRoomID].NPCIDs

	// Check if target refers to a quest directly
	if quest, ok := g.resolveQuestReference(target); ok {
		if !slices.Contains(roomNPCs, getQuestTurnInNPCID(quest)) {
			return nil, protocol.ErrNoQuest
		}
		return []*world.Quest{quest}, nil
	}
	// Otherwise check if target refers to an NPC in the current room
	NPC, ok := g.resolveNPCReference(target)
	if !ok {
		return nil, protocol.ErrNoQuest
	}
	if !slices.Contains(roomNPCs, NPC.ID) {
		return nil, protocol.ErrNPCNotFound
	}
	questIDs := []string{}
	for questID := range player.OngoingQuests {
		if quest, ok := g.World.Quests[questID]; ok && getQuestTurnInNPCID(quest) == NPC.ID {
			questIDs = append(questIDs, questID)
		}
	}
	slices.Sort(questIDs)
	quests := make([]*world.Quest, 0, len(questIDs))
	for _, questID := range questIDs {
		quests = append(quests, g.World.Quests[questID])
	}

	return quests, nil
}

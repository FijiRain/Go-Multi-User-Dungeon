package game

import (
	"slices"
	"tap/internal/world"
	"tap/protocol"
)

// TODO:
// Differentiate deliver and fetch quests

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

func (g *Game) resolveTargetQuests(player *world.Player, target string) ([]*world.Quest, error) {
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

// Player action
func (g *Game) GetQuestStatus(playerID, target string) (*world.RFCQuestStatus, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Find quest
	quest, ok := g.resolveQuestReference(target)
	if !ok {
		return nil, protocol.ErrNoQuest
	}
	// Check if player has accepted the quest
	if _, ok := player.OngoingQuests[quest.ID]; !ok {
		return nil, protocol.ErrNoQuest
	}

	log := &world.RFCQuestStatus{
		QuestID:           quest.ID,
		QuestName:         quest.Name,
		Target:            quest.Target.ID,
		TargetRequirement: quest.Target.Count,
		CurrentProgress:   getQuestProgress(player, quest),
	}

	return log, nil
}

// Player action
func (g *Game) GetPlayerOngoingQuests(playerID string) ([]string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Get quest list
	quests := []string{}
	for quest := range player.OngoingQuests {
		quests = append(quests, quest)
	}

	slices.Sort(quests)
	return quests, nil
}

// Player action
func (g *Game) AcceptQuest(playerID, target string) (*world.RFCQuestStatus, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Resolve candidate quests from target (quest or NPC in the current room)
	quests, err := g.resolveTargetQuests(player, target)
	if err != nil {
		return nil, err
	}
	// Find the first available quest
	var quest *world.Quest
	for _, q := range quests {
		if isQuestAvailable(player, q) {
			quest = q
			break
		}
	}
	if quest == nil {
		return nil, protocol.ErrNoQuest
	}
	// Initialize quest progress retroactively from current player state
	player.OngoingQuests[quest.ID] = initializeQuestProgress(player, quest)

	log := &world.RFCQuestStatus{
		QuestID:           quest.ID,
		QuestName:         quest.Name,
		Target:            quest.Target.ID,
		TargetRequirement: quest.Target.Count,
		CurrentProgress:   getQuestProgress(player, quest)}
	return log, nil
}

// Player action
func (g *Game) SubmitQuest(playerID, target string) (*world.RFCQuestSubmission, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Resolve candidate quests from target (quest or NPC in the current room)
	quests, err := g.resolveTargetQuests(player, target)
	if err != nil {
		return nil, err
	}
	// Find the first submittable quest
	var quest *world.Quest
	for _, q := range quests {
		if canSubmitQuest(player, q) {
			quest = q
			break
		}
	}
	if quest == nil {
		return nil, protocol.ErrNoQuest
	}
	// Player loses quest target if it was an item
	if item, ok := g.World.Items[quest.Target.ID]; ok {
		for range quest.Target.Count {
			removeFromInventory(player, item.ID)
		}
	}
	// Player gains quest rewards
	for _, itemID := range quest.RewardItemIDs {
		player.Inventory[itemID]++
	}
	player.Balance += quest.RewardCurrency
	// Quest moves from ongoing to completed
	delete(player.OngoingQuests, quest.ID)
	if !slices.Contains(player.CompletedQuests, quest.ID) {
		player.CompletedQuests = append(player.CompletedQuests, quest.ID)
	}

	log := &world.RFCQuestSubmission{
		QuestID:        quest.ID,
		QuestName:      quest.Name,
		RewardItems:    slices.Clone(quest.RewardItemIDs),
		RewardCurrency: quest.RewardCurrency}
	return log, nil
}

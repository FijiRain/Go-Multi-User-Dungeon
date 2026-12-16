package game

import (
	"slices"
	"tap/internal/world"
	"tap/protocol"
)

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
		Target:            g.resolveQuestTargetName(quest),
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
	for questID := range player.OngoingQuests {
		quests = append(quests, g.questName(questID))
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
	quests, err := g.resolveAcceptQuests(player, target)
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
		Target:            g.resolveQuestTargetName(quest),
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
	quests, err := g.resolveSubmitQuests(player, target)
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

	rewardItems := make([]string, 0, len(quest.RewardItemIDs))
	for _, itemID := range quest.RewardItemIDs {
		rewardItems = append(rewardItems, g.itemName(itemID))
	}
	log := &world.RFCQuestSubmission{
		QuestID:        quest.ID,
		QuestName:      quest.Name,
		RewardItems:    rewardItems,
		RewardCurrency: quest.RewardCurrency}
	return log, nil
}

package game

import (
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

// Player action
func (g *Game) RunConversation(playerID string, target string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	// Find the NPC
	NPC, ok := g.resolveNPCReference(target)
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

// Player action
func (g *Game) GetBalance(playerID string) (int, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return 0, protocol.ErrPlayerNotFound
	}

	return player.Balance, nil
}

// Player action
func (g *Game) WindowShop(playerID, target string) (map[string]int, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Find the NPC
	NPC, ok := g.resolveNPCReference(target)
	if !ok {
		return nil, protocol.ErrNPCNotFound
	}
	// Verify the player is in the same room as the NPC
	playerRoomID := player.CurrentRoomID
	if !slices.Contains(g.World.Rooms[playerRoomID].NPCIDs, NPC.ID) {
		return nil, protocol.ErrNPCNotFound
	}
	// Make sure the NPC (shady merchant) is not dead or hostile
	if strings.EqualFold(NPC.Behavior, "hostile") {
		return nil, protocol.ErrNPCHostile
	}
	if !player.IsNPCAlive(NPC) {
		return nil, protocol.ErrNPCDead
	}
	// Check if NPC is a merchant
	if !NPC.IsMerchant {
		return nil, protocol.ErrNPCNotMerchant
	}
	// Get merchant wares
	items := make(map[string]int)
	for _, itemID := range NPC.ShopItemIDs {
		item := g.World.Items[itemID]
		items[item.Name] = item.Value
	}

	return items, nil
}

// Player action
func (g *Game) BuyItem(playerID, target string) (*world.RFCTransaction, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Find the item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return nil, protocol.ErrItemNotFound
	}
	// Find NPC in current room who sells the item
	var vendor *world.NPC
	room := g.World.Rooms[player.CurrentRoomID]
	for _, NPCID := range room.NPCIDs {
		NPC := g.World.NPCs[NPCID]
		if NPC.IsMerchant && slices.Contains(NPC.ShopItemIDs, item.ID) {
			vendor = NPC
			break
		}
	}
	if vendor == nil {
		return nil, protocol.ErrNoSellerForItem
	}
	if strings.EqualFold(vendor.Behavior, "hostile") {
		return nil, protocol.ErrNPCHostile
	}
	if !player.IsNPCAlive(vendor) {
		return nil, protocol.ErrNPCDead
	}
	// Attempt to buy the item
	if player.Balance < item.Value {
		return nil, protocol.ErrInsufficientFunds
	}
	player.Balance -= item.Value
	// Check whether the player is buying an item or a room in an inn (healing)
	if item.ID == "item.inn_room" {
		player.CurrentHP = player.MaxHP
	} else {
		// Add item to player inventory
		player.Inventory[item.ID]++
	}

	log := &world.RFCTransaction{
		MerchantID:       vendor.ID,
		MerchantName:     vendor.Name,
		MerchantDialogue: vendor.Dialogue.BoughtItem,
		ItemID:           item.ID,
		ItemName:         item.Name,
		PlayerBalance:    player.Balance,
		Gain:             -item.Value,
	}
	return log, nil
}

// Player action
func (g *Game) SellItem(playerID, target string) (*world.RFCTransaction, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Find the item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return nil, protocol.ErrItemNotFound
	}
	// Find a merchant in current room
	var buyer *world.NPC
	room := g.World.Rooms[player.CurrentRoomID]
	for _, NPCID := range room.NPCIDs {
		NPC := g.World.NPCs[NPCID]
		if NPC.IsMerchant {
			buyer = NPC
			break
		}
	}
	if buyer == nil {
		return nil, protocol.ErrNPCNotMerchant
	}
	if strings.EqualFold(buyer.Behavior, "hostile") {
		return nil, protocol.ErrNPCHostile
	}
	if !player.IsNPCAlive(buyer) {
		return nil, protocol.ErrNPCDead
	}
	// Try to sell the item
	if player.Inventory[item.ID] == 0 {
		return nil, protocol.ErrItemNotInventory
	}
	if item.Type == "quest" {
		return nil, protocol.ErrItemNotSellable
	}
	gain := item.Value / 2
	player.Balance += gain
	removeFromInventory(player, item.ID)

	log := &world.RFCTransaction{
		MerchantID:       buyer.ID,
		MerchantName:     buyer.Name,
		MerchantDialogue: buyer.Dialogue.SoldItem,
		ItemID:           item.ID,
		ItemName:         item.Name,
		PlayerBalance:    player.Balance,
		Gain:             gain,
	}
	return log, nil
}

package game

import (
	"slices"
	"tap/internal/world"
	"tap/protocol"
)

// TODO:
// Return correct error when trying to drop an equipped item

func removeFromInventory(player *world.Player, itemID string) {
	player.Inventory[itemID]--
	if player.Inventory[itemID] < 1 {
		delete(player.Inventory, itemID)
	}
}

func unequipSlot(player *world.Player, slot *string) {
	if *slot == "" {
		return
	}
	player.Inventory[*slot]++
	*slot = ""
}

// Player action
func (g *Game) TakeItem(playerID, target string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	// Find item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return "", protocol.ErrItemNotFound
	}
	// Check that the item exists in the room and save its index in the slice
	location := g.World.Rooms[player.CurrentRoomID]
	index := slices.Index(location.ItemIDs, item.ID)
	if index == -1 {
		return "", protocol.ErrItemNotFound
	}
	// Check that the item is obtainable
	if !g.World.Items[item.ID].Obtainable {
		return "", protocol.ErrItemNotObtainable
	}
	location.ItemIDs = slices.Delete(location.ItemIDs, index, index+1)
	player.Inventory[item.ID]++
	// Track quest progress
	for questID := range player.OngoingQuests {
		quest := g.World.Quests[questID]
		if quest.Target.ID == item.ID {
			player.OngoingQuests[questID] = player.Inventory[item.ID]
		}
	}

	return item.ID, nil
}

// Player action
func (g *Game) DropItem(playerID, target string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	// Find item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return "", protocol.ErrItemNotFound
	}
	// Check that the player actually owns the item
	if nb := player.Inventory[item.ID]; nb == 0 {
		return "", protocol.ErrItemNotInventory
	}
	// Move item from player inventory to room
	location := g.World.Rooms[player.CurrentRoomID]
	location.ItemIDs = append(location.ItemIDs, item.ID)
	removeFromInventory(player, item.ID)
	// Track quest progress
	for questID := range player.OngoingQuests {
		quest := g.World.Quests[questID]
		if quest.Target.ID == item.ID {
			player.OngoingQuests[questID] = player.Inventory[item.ID]
		}
	}

	return item.ID, nil
}

// Player action
func (g *Game) EquipItem(playerID, target string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	// Find item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return "", protocol.ErrItemNotFound
	}
	_, ok = player.Inventory[item.ID]
	if !ok {
		return "", protocol.ErrItemNotInventory
	}
	// Check item type and equip it if possible
	switch item.Type {
	case "weapon":
		unequipSlot(player, &player.Weapon)
		player.Weapon = item.ID
	case "armor":
		unequipSlot(player, &player.Armor)
		player.Armor = item.ID
	case "trinket":
		unequipSlot(player, &player.Trinket)
		player.Trinket = item.ID
	default:
		return "", protocol.ErrItemNotEquippable
	}
	// Remove equipped item from inventory
	removeFromInventory(player, item.ID)
	// Recalculate total stats and cap CurrentHP at MaxHP
	g.calculateStats(player)

	return item.ID, nil
}

// Player action
func (g *Game) UnequipItem(playerID, target string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	// Check empty input
	if target == "" {
		return "", protocol.ErrMissingArg
	}
	// Find item or slot
	var input string
	item, ok := g.resolveItemReference(target)
	if ok {
		input = item.ID
	} else {
		validSlots := []string{"weapon", "armor", "trinket"}
		if slices.Contains(validSlots, target) {
			input = target
		} else {
			return "", protocol.ErrItemNotFound
		}
	}
	// Find item to unequip
	var slot *string
	switch input {
	case "weapon", player.Weapon:
		slot = &player.Weapon
	case "armor", player.Armor:
		slot = &player.Armor
	case "trinket", player.Trinket:
		slot = &player.Trinket
	default:
		return "", protocol.ErrItemNotEquipped
	}
	if *slot == "" {
		return "", protocol.ErrItemNotEquipped
	}
	output := *slot
	// Unequip the selected item
	unequipSlot(player, slot)
	// Recalculate total stats and cap CurrentHP at MaxHP
	g.calculateStats(player)

	return output, nil
}

// Player action
func (g *Game) UseItem(playerID, target string) (*world.RFCItemUse, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Find and validate item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return nil, protocol.ErrItemNotFound
	}
	if itemCount := player.Inventory[item.ID]; itemCount == 0 {
		return nil, protocol.ErrItemNotInventory
	}
	if item.Type != "consumable" {
		return nil, protocol.ErrItemNotConsumable
	}
	// Apply item effect and cap health at MaxHP
	healEffect := min(item.Heal, player.MaxHP - player.CurrentHP)
	player.CurrentHP = player.CurrentHP+healEffect
	// Remove the consumed item from player inventory
	removeFromInventory(player, item.ID)

	log := &world.RFCItemUse{ItemID: item.ID, Effect: healEffect}
	return log, nil
}

// Player action
func (g *Game) ListInventory(playerID string) ([]string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Format player inventory items
	inv := []string{}
	for itemID, count := range player.Inventory {
		for range count {
			inv = append(inv, itemID)
		}
	}
	slices.Sort(inv)

	return inv, nil
}

// Player action
func (g *Game) ListEquipment(playerID string) (map[string]string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Get player equipment info
	info := make(map[string]string)
	info["weapon"] = player.Weapon
	info["armor"] = player.Armor
	info["trinket"] = player.Trinket

	return info, nil
}

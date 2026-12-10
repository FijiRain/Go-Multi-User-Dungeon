package game

import (
	"fmt"
	"slices"
	"strings"
	"tap/internal/world"
)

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

func (g *Game) TakeItem(playerID, itemID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Check that the item exists in the room and save its index in the slice
	location := g.World.Rooms[player.CurrentRoomID]
	index := slices.Index(location.ItemIDs, itemID)
	if index == -1 {
		return fmt.Errorf("Item %q not found in room %q", itemID, player.CurrentRoomID)
	}

	// Check that the item is obtainable
	if !g.World.Items[itemID].Obtainable {
		return fmt.Errorf("Item %q cannot be picked up!", itemID)
	}

	location.ItemIDs = slices.Delete(location.ItemIDs, index, index + 1)
	player.Inventory[itemID]++
	return nil
}

func (g *Game) DropItem(playerID, itemID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Check that the player actually owns the item
	if nb := player.Inventory[itemID]; nb == 0 {
		return fmt.Errorf("Player %q does not have %q in their inventory", playerID, itemID)
	}

	location := g.World.Rooms[player.CurrentRoomID]
	location.ItemIDs = append(location.ItemIDs, itemID)
	removeFromInventory(player, itemID)
	return nil
}

func (g *Game) EquipItem(playerID, itemID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Find item
	_, ok = player.Inventory[itemID]
	if !ok {
		return fmt.Errorf("Player %q does not have %q in their inventory", playerID, itemID)
	}
	item := g.World.Items[itemID]
	// Check item type and equip it if possible
	switch item.Type {
	case "weapon":
		unequipSlot(player, &player.Weapon)
		player.Weapon = itemID
	case "armor":
		unequipSlot(player, &player.Armor)
		player.Armor = itemID
	case "trinket":
		unequipSlot(player, &player.Trinket)
		player.Trinket = itemID
	default:
		return fmt.Errorf("Item %q cannot be equipped", itemID)
	}
	// Remove equipped item from inventory
	removeFromInventory(player, itemID)

	// Recalculate total stats and cap CurrentHP at MaxHP
	g.calculateStats(player)

	return nil
}

func (g *Game) UnequipItem(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}

	if target == "" {
		return fmt.Errorf("No target item specified")
	}

	// Find item to unequip
	var slot *string
	switch strings.ToLower(target) {
	case "weapon", player.Weapon:
		slot = &player.Weapon
	case "armor", player.Armor:
		slot = &player.Armor
	case "trinket", player.Trinket:
		slot = &player.Trinket
	default:
		return fmt.Errorf("%q is not currently equipped", target)
	}
	if *slot == "" {
		return fmt.Errorf("No %q is currently equipped", target)
	}
	// Unequip the selected item
	unequipSlot(player, slot)

	// Recalculate total stats and cap CurrentHP at MaxHP
	g.calculateStats(player)

	return nil
}

func (g *Game) UseItem(playerID, itemID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Find and validate item
	if itemCount := player.Inventory[itemID]; itemCount == 0 {
		return fmt.Errorf("Player %q has no %q in their inventory", playerID, itemID)
	}
	item := g.World.Items[itemID]
	if item.Type != "consumable" {
		return fmt.Errorf("Item %q is not consumable", itemID)
	}

	// Apply item effect and cap health at MaxHP
	player.CurrentHP = min(player.MaxHP, player.CurrentHP + item.Heal)

	// Remove the consumed item from player inventory
	removeFromInventory(player, itemID)

	return nil
}

func (g *Game) ListInventory(playerID string) ([]string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, fmt.Errorf("Player %q not found", playerID)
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

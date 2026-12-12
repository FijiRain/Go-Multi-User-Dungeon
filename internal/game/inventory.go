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

func (g *Game) resolveItemReference(input string) (*world.Item, bool) {
	// Check if the input refers to an item ID
	if item, ok := g.World.Items[input]; ok {
		return item, true
	}
	// Check if the input refers to an item Name
	for _, item := range g.World.Items {
		if strings.EqualFold(item.Name, input) {
			return item, true
		}
	}

	return nil, false
}

// Player action
func (g *Game) TakeItem(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Find item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return fmt.Errorf("Item %q not found", target)
	}
	// Check that the item exists in the room and save its index in the slice
	location := g.World.Rooms[player.CurrentRoomID]
	index := slices.Index(location.ItemIDs, item.ID)
	if index == -1 {
		return fmt.Errorf("Item %q not found in room %q", item.ID, player.CurrentRoomID)
	}
	// Check that the item is obtainable
	if !g.World.Items[item.ID].Obtainable {
		return fmt.Errorf("Item %q cannot be picked up!", item.ID)
	}
	location.ItemIDs = slices.Delete(location.ItemIDs, index, index + 1)
	player.Inventory[item.ID]++

	return nil
}

// Player action
func (g *Game) DropItem(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Find item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return fmt.Errorf("Item %q not found", target)
	}
	// Check that the player actually owns the item
	if nb := player.Inventory[item.ID]; nb == 0 {
		return fmt.Errorf("Player %q does not have %q in their inventory", playerID, item.ID)
	}

	location := g.World.Rooms[player.CurrentRoomID]
	location.ItemIDs = append(location.ItemIDs, item.ID)
	removeFromInventory(player, item.ID)
	return nil
}

// Player action
func (g *Game) EquipItem(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Find item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return fmt.Errorf("Item %q not found", target)
	}
	_, ok = player.Inventory[item.ID]
	if !ok {
		return fmt.Errorf("Player %q does not have %q in their inventory", playerID, item.ID)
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
		return fmt.Errorf("Item %q cannot be equipped", item.ID)
	}
	// Remove equipped item from inventory
	removeFromInventory(player, item.ID)
	// Recalculate total stats and cap CurrentHP at MaxHP
	g.calculateStats(player)

	return nil
}

// Player action
func (g *Game) UnequipItem(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Check empty input
	if target == "" {
		return fmt.Errorf("No target item specified")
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
			return fmt.Errorf("Item %q not found", target)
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

// Player action
func (g *Game) UseItem(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Find and validate item
	item, ok := g.resolveItemReference(target)
	if !ok {
		return fmt.Errorf("Item %q not found", target)
	}
	if itemCount := player.Inventory[item.ID]; itemCount == 0 {
		return fmt.Errorf("Player %q has no %q in their inventory", playerID, item.ID)
	}
	if item.Type != "consumable" {
		return fmt.Errorf("Item %q is not consumable", item.ID)
	}
	// Apply item effect and cap health at MaxHP
	player.CurrentHP = min(player.MaxHP, player.CurrentHP + item.Heal)
	// Remove the consumed item from player inventory
	removeFromInventory(player, item.ID)

	return nil
}

// Player action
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

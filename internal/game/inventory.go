package game

import (
	"fmt"
	"slices"
)

func (g *Game) TakeItem(playerID, itemID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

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
	player.Inventory[itemID]--
	if player.Inventory[itemID] == 0 {
		delete(player.Inventory, itemID)
	}
	return nil
}

// EquipItem, UnequipItem, UseItem
// EquipItem -> Check if item exists and its type, equip it to correct slot, unequip previous gear if needed
// UnequipItem -> Check if item is currenly equipped in a slot, remove it and place it in the player's inventory
// UseItem -> Check if item is consumable, check its effect, apply the effect and remove it from inventory
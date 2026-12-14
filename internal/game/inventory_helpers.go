package game

import "tap/internal/world"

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

func (g *Game) calculateStats(p *world.Player) {
	total := p.BaseStats
	for _, itemID := range []string{p.Weapon, p.Armor, p.Trinket} {
		if item, ok := g.World.Items[itemID]; ok {
			total.Attack += item.Attack
			total.Defense += item.Defense
			total.MaxHP += item.MaxHP
		}
	}
	p.Attack = total.Attack
	p.Defense = total.Defense
	p.MaxHP = total.MaxHP
	p.CurrentHP = min(p.CurrentHP, p.MaxHP)
}

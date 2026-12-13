package game

import (
	"slices"
	"strings"
	"tap/internal/world"
)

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

func (g *Game) resolveNPCReference(input string) (*world.NPC, bool) {
	// Check if the input refers to an NPC ID
	if NPC, ok := g.World.NPCs[input]; ok {
		return NPC, true
	}
	// Check if the input refers to an NPC Name
	for _, NPC := range g.World.NPCs {
		if strings.EqualFold(NPC.Name, input) {
			return NPC, true
		}
	}

	return nil, false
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

func ChangePlayerLocation(player *world.Player, destination *world.Room) {
	player.CurrentRoomID = destination.ID
	if destination.SafeZone {
		player.LastSafeRoomID = destination.ID
	}
}

func hasCompletedPrerequisites(player *world.Player, quest *world.Quest) bool {
	// Check if player is eligible for a quest
	for _, prereqID := range quest.PrerequisiteIDs {
		if !slices.Contains(player.CompletedQuests, prereqID) {
			return false
		}
	}
	return true
}

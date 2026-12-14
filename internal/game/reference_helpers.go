package game

import (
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

func (g *Game) resolveQuestReference(input string) (*world.Quest, bool) {
	// Check if the input refers to a Quest ID
	if quest, ok := g.World.Quests[input]; ok {
		return quest, true
	}
	// Check if the input refers to a Quest Name
	for _, quest := range g.World.Quests {
		if strings.EqualFold(quest.Name, input) {
			return quest, true
		}
	}

	return nil, false
}

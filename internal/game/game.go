package game

import (
	"fmt"
	"strings"
	"sync"
	"tap/internal/world"
)

type Game struct {
	mu      sync.RWMutex
	World   *world.World
	Players map[string]*world.Player
}

func NewGame(w *world.World) *Game {
	return &Game{
		World:   w,
		Players: make(map[string]*world.Player),
	}
}

// Find item ID from item name
func (g *Game) FindItem(target string) (string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Check if target is a valid item ID
	if _, ok := g.World.Items[target]; ok {
		return target, nil
	}
	// Look through existing item IDs until the target name is found
	for itemID, item := range g.World.Items {
		if strings.EqualFold(item.Name, target) {
			return itemID, nil
		}
	}
	return "", fmt.Errorf("Item %q does not exist", target)
}

// Find NPC ID from NPC name
func (g *Game) FindNPC(target string) (string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Check if target is a valid NPC ID
	if _, ok := g.World.NPCs[target]; ok {
		return target, nil
	}
	// Look through existing NPC IDs until the target name is found
	for NPCID, NPC := range g.World.NPCs {
		if strings.EqualFold(NPC.Name, target) {
			return NPCID, nil
		}
	}
	return "", fmt.Errorf("NPC %q does not exist", target)
}

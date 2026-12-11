package game

// import (
// 	"fmt"
// )

// func (g *Game) GetNPCDialogue(playerID string, NPCID string) (string, error) {
// 	g.mu.Lock()
// 	defer g.mu.Unlock()

// 	// Find the player
// 	player, ok := g.Players[playerID]
// 	if !ok {
// 		return "", fmt.Errorf("Player %q not found", playerID)
// 	}
// 	// Find the NPC
// 	NPC, ok := g.World.NPCs[NPCID]
// 	if !ok {
// 		return "", fmt.Errorf("NPC %q not found", NPCID)
// 	}
// 	// Find highest priority dialogue
// }
package game

import (
	"slices"
	"strings"
	"math/rand"
	"tap/protocol"
	"tap/internal/world"
)

// TODO:
// Update encounters to use GROUPs of players instead of individual players
// Send RFC combat logs

func (g *Game) ResetPlayerCombat(playerID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	// Check that the player is in combat
	if player.ActiveEncounter == nil {
		return protocol.ErrNotInCombat
	}
	// Remove player from enemy attackers
	for _, enemy := range player.ActiveEncounter.Enemies {
		if i := slices.Index(enemy.Attackers, player); i != -1 {
			enemy.Attackers = slices.Delete(enemy.Attackers, i, i+1)
		}
	}
	// Reset player encounter
	player.ActiveEncounter = nil

	return nil
}

// Player action
func (g *Game) SimulatePlayerAttack(playerID, target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player and target in active encounter
	player, ok := g.Players[playerID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	if player.ActiveEncounter == nil {
		return protocol.ErrNotInCombat
	}
	// Find enemy definition
	enemyDefinition, ok := g.resolveNPCReference(target)
	if !ok {
		return protocol.ErrEnemyNotFound
	}
	// Check if target is friendly
	if strings.EqualFold(enemyDefinition.Behavior, "friendly") {
		if !slices.Contains(g.World.Rooms[player.CurrentRoomID].NPCIDs, enemyDefinition.ID) {
			return protocol.ErrNPCNotFound
		}
		return protocol.ErrNPCNotHostile
	}
	// Find enemy in player encounter
	var enemy *world.NPC
	for _, e := range player.ActiveEncounter.Enemies {
		if strings.EqualFold(e.ID, enemyDefinition.ID) {
			enemy = e
			break
		}
	}
	if enemy == nil {
		return protocol.ErrEnemyNotFound
	}
	// Calculate and apply damage
	damage := calculateDamage(player.EntityStats, enemy.EntityStats)
	enemyDied := enemy.TakeDamage(player, damage)
	if enemyDied {
		// Update player encounters
		for _, p := range enemy.Attackers {
			if p.ActiveEncounter == nil {
				continue
			}
			i := slices.Index(p.ActiveEncounter.Enemies, enemy)
			p.ActiveEncounter.Enemies = slices.Delete(p.ActiveEncounter.Enemies, i, i+1)
			// Check if the encounter is over
			if len(p.ActiveEncounter.Enemies) == 0 {
				if destID := p.ActiveEncounter.DestinationID; destID != "" {
					ChangePlayerLocation(p, g.World.Rooms[destID])
				}
				p.ActiveEncounter = nil
			}
		}
		// Set the enemy as dead
		enemy.PlayDead()
	}
	// Allow enemies to attack
	g.runEnemyTurn(player)

	return nil
}

// Player action
func (g *Game) ApplyPlayerBlock(playerID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	// Verify that the player is in combat
	if player.ActiveEncounter == nil {
		return protocol.ErrNotInCombat
	}
	player.ActiveEncounter.PlayerDefending = true
	// Allow enemies to attack
	g.runEnemyTurn(player)

	return nil
}

// Player action
func (g *Game) PlayerFleeAttempt(playerID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	// Verify that the player is in combat
	if player.ActiveEncounter == nil {
		return protocol.ErrNotInCombat
	}
	// Player attempts to flee in a random direction
	var fleeDirection string
	switch r := rand.Intn(4); r {
	case 0:
		fleeDirection = "north"
	case 1:
		fleeDirection = "east"
	case 2:
		fleeDirection = "south"
	default:
		fleeDirection = "west"
	}
	destinationRoom, ok := g.World.Rooms[g.World.Rooms[player.CurrentRoomID].Exits[fleeDirection].DestinationID]
	if !ok {
		// Allow enemies to attack
		g.runEnemyTurn(player)
		return protocol.ErrFleeFailed
	}
	// Move the player and clear encounter
	ChangePlayerLocation(player, destinationRoom)
	for _, enemy := range player.ActiveEncounter.Enemies {
		if i := slices.Index(enemy.Attackers, player); i != -1 {
			enemy.Attackers = slices.Delete(enemy.Attackers, i, i+1)
		}
	}
	player.ActiveEncounter = nil

	return nil
}

package game

import (
	"fmt"
	"math/rand"
	"slices"
	"tap/internal/world"
)

func CalculateDamage(attackerStats, defenderStats world.EntityStats) (int) {
	const damageScale = 20

	// Apply damage formula
	baseAttack := attackerStats.Attack
	variance := baseAttack / 5
	maxDamage := baseAttack + variance
	minDamage := baseAttack - variance
	attackDamage := rand.Intn(maxDamage - minDamage + 1) + minDamage

	// Apply damage scaling
	damageDealt := (attackDamage * damageScale) / (damageScale + defenderStats.Defense)

	return max(1, damageDealt)
}

func (g *Game) SimulatePlayerAttack(playerID, targetID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player and target
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	target, ok := g.World.NPCs[targetID]
	if !ok {
		return fmt.Errorf("NPC %q not found", targetID)
	}
	// Check if target is attackable
	if !slices.Contains(g.World.Rooms[player.CurrentRoomID].NPCIDs, targetID) {
		return fmt.Errorf("Invalid attack target %q", targetID)
	}
	if target.Behavior == "friendly" {
		return fmt.Errorf("Cannot attack friendly NPC %q", targetID)
	}

	// Calculate and apply damage
	damage := CalculateDamage(player.EntityStats, target.EntityStats)
	targetDied := target.TakeDamage(damage)
	if targetDied {
		// NPC death logic
	}

	return nil
}

func (g *Game) SimulateEnemyAttack(playerID, enemyID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player and enemy
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	enemy, ok := g.World.NPCs[enemyID]
	if !ok {
		return fmt.Errorf("NPC %q not found", enemyID)
	}
	// Check if player and enemy are in the same room
	if !slices.Contains(g.World.Rooms[player.CurrentRoomID].NPCIDs, enemyID) {
		return fmt.Errorf("Enemy %q cannot reach player %q", enemyID, playerID)
	}

	// Calculate and apply damage
	damage := CalculateDamage(enemy.EntityStats, player.EntityStats)
	playerDied := player.TakeDamage(damage)
	if playerDied {
		g.RespawnPlayer(playerID)
	}

	return nil
}

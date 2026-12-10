package game

import (
	"fmt"
	"strings"
	"math/rand"
	"tap/internal/world"
)

func CalculateDamage(attackerStats, defenderStats world.EntityStats) (int) {
	const damageScale = 20

	// Apply damage formula
	baseAttack := attackerStats.Attack
	variance := baseAttack / 5
	minDamage, maxDamage := baseAttack - variance, baseAttack + variance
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
	// Check if player is in an Encounter with the target
	if player.ActiveEncounter == nil {
		return fmt.Errorf("Player %q is not in combat", playerID)
	}
	var target *world.NPC
	for _, e := range player.ActiveEncounter.Enemies {
		if strings.EqualFold(e.ID, targetID) {
			target = e
			break
		}
	}
	if target == nil {
		return fmt.Errorf("Invalid attack target %q", targetID)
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
	// Check if player is in an Encounter with the target
	if player.ActiveEncounter == nil {
		return fmt.Errorf("Player %q is not in combat", playerID)
	}
	var enemy *world.NPC
	for _, e := range player.ActiveEncounter.Enemies {
		if strings.EqualFold(e.ID, enemyID) {
			enemy = e
			break
		}
	}
	if enemy == nil {
		return fmt.Errorf("Invalid attack target %q", enemyID)
	}

	// Calculate and apply damage
	damage := CalculateDamage(enemy.EntityStats, player.EntityStats)
	playerDied := player.TakeDamage(damage)
	if playerDied {
		player.Respawn()
	}

	return nil
}

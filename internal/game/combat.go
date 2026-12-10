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

// Finds player and enemy instances from their IDs and makes sure they are both in an encounter together
func (g *Game) findEncounterEnemy(playerID, enemyID string) (*world.Player, *world.NPC, error) {
	player, ok := g.Players[playerID]
	if !ok {
		return nil, nil, fmt.Errorf("Player %q not found", playerID)
	}
	if player.ActiveEncounter == nil {
		return nil, nil, fmt.Errorf("Player %q is not in combat", playerID)
	}
	for _, e := range player.ActiveEncounter.Enemies {
		if strings.EqualFold(e.ID, enemyID) {
			return player, e, nil
		}
	}
	return nil, nil, fmt.Errorf("Enemy %q not found in encounter", enemyID)
}

func (g *Game) SimulatePlayerAttack(playerID, targetID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	player, target, err := g.findEncounterEnemy(playerID, targetID)
	if err != nil {
		return err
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

	player, enemy, err := g.findEncounterEnemy(playerID, enemyID)
	if err != nil {
		return err
	}

	// Calculate and apply damage
	damage := CalculateDamage(enemy.EntityStats, player.EntityStats)
	playerDied := player.TakeDamage(damage)
	if playerDied {
		player.Respawn()
	}

	return nil
}

package game

import (
	"fmt"
	"slices"
	"strings"
	"math/rand"
	"tap/internal/world"
)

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

	// Validate encounter
	player, target, err := g.findEncounterEnemy(playerID, targetID)
	if err != nil {
		return err
	}
	// Calculate and apply damage
	damage := CalculateDamage(player.EntityStats, target.EntityStats)
	targetDied := target.TakeDamage(player, damage)
	if targetDied {
		// Update player encounters
		for _, p := range target.Attackers {
			if p.ActiveEncounter == nil {
				continue
			}
			i := slices.Index(p.ActiveEncounter.Enemies, target)
			p.ActiveEncounter.Enemies = slices.Delete(p.ActiveEncounter.Enemies, i, i + 1)
			// Check if the encounter is over
			if len(p.ActiveEncounter.Enemies) == 0 {
				if destID := p.ActiveEncounter.DestinationID; destID != "" {
					ChangePlayerLocation(p, g.World.Rooms[destID])
				}
				p.ActiveEncounter = nil
			}
		}
		// Set the target as dead
		target.PlayDead()
	}
	return nil
}

func (g *Game) SimulateEnemyAttack(playerID, enemyID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Validate encounter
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

func (g *Game) StartEncounter(playerID string, enemyIDs []string, destination string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Check that the player isn't already in combat
	if player.ActiveEncounter != nil {
		return fmt.Errorf("Player %q is already in combat", playerID)
	}
	// Make sure enemy list isn't empty
	if len(enemyIDs) == 0 {
		return fmt.Errorf("No enemies present")
	}
	// Find all enemies and add them to a new encounter
	encounter := &world.Encounter{DestinationID: destination}
	for _, enemyID := range enemyIDs {
		enemy, ok := g.World.NPCs[enemyID]
		if !ok {
			return fmt.Errorf("Enemy %q not found", enemyID)
		}
		// Don't add friendly NPCs or dead enemies to the encounter
		if strings.EqualFold(enemy.Behavior, "friendly") || (destination == "" && !player.IsNPCAlive(enemy)) {
			continue
		}
		// Send original memory address for bosses, cloned variable for regular NPCs
		if enemy.IsBoss {
			encounter.Enemies = append(encounter.Enemies, enemy)
			if !slices.Contains(enemy.Attackers, player) {
				enemy.Attackers = append(enemy.Attackers, player)
			}
		} else {
			clone := *enemy
			encounter.Enemies = append(encounter.Enemies, &clone)
			if !slices.Contains(clone.Attackers, player) {
				clone.Attackers = append(clone.Attackers, player)
			}
		}
		
	}
	if len(encounter.Enemies) == 0 {
		return fmt.Errorf("No living enemies present")
	}
	player.ActiveEncounter = encounter

	return nil
}

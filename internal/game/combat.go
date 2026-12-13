package game

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"tap/internal/world"
)

// TODO:
// Update encounters to use GROUPs of players instead of individual players
// Start the enemy encounter when moving to a new room

func CalculateDamage(attackerStats, defenderStats world.EntityStats) int {
	const damageScale = 20

	// Apply damage formula
	baseAttack := attackerStats.Attack
	variance := baseAttack / 5
	minDamage, maxDamage := baseAttack-variance, baseAttack+variance
	attackDamage := rand.Intn(maxDamage-minDamage+1) + minDamage
	// Apply damage scaling
	damageDealt := (attackDamage * damageScale) / (damageScale + defenderStats.Defense)

	return max(1, damageDealt)
}

func (g *Game) simulateEnemyAttack(player *world.Player, enemy *world.NPC) error {
	// Validate encounter
	if player.ActiveEncounter == nil {
		return fmt.Errorf("Player %q is not in combat", player.ID)
	}
	// Calculate and apply damage
	damage := CalculateDamage(enemy.EntityStats, player.EntityStats)
	if player.ActiveEncounter.PlayerDefending {
		damage = max(1, damage/2)
	}
	playerDied := player.TakeDamage(damage)
	if playerDied {
		player.Respawn()
	}

	return nil
}

func (g *Game) runEnemyTurn(player *world.Player) error {
	// Verify that the player is in combat
	if player.ActiveEncounter == nil {
		return fmt.Errorf("Player %q is not in combat", player.ID)
	}
	// Simulate each enemy's turn
	errs := []error{}
	for _, enemy := range player.ActiveEncounter.Enemies {
		if err := g.simulateEnemyAttack(player, enemy); err != nil {
			errs = append(errs, err)
		}
		if player.ActiveEncounter == nil {
			break
		}
	}
	// Remove player block
	if player.ActiveEncounter != nil && player.ActiveEncounter.PlayerDefending {
		player.ActiveEncounter.PlayerDefending = false
	}
	// Return any errors that may have occurred during enemy turn
	if len(errs) != 0 {
		return errors.Join(errs...)
	}

	return nil
}

func (g *Game) startEncounter(player *world.Player, enemies []*world.NPC, destination string) error {
	// Check that the player isn't already in combat
	if player.ActiveEncounter != nil {
		return fmt.Errorf("Player %q is already in combat", player.ID)
	}
	// Make sure enemy list isn't empty
	if len(enemies) == 0 {
		return fmt.Errorf("No enemies present")
	}
	// Find all enemies and add them to a new encounter
	encounter := &world.Encounter{DestinationID: destination}
	for _, enemy := range enemies {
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

func (g *Game) ResetPlayerCombat(playerID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Check that the player is in combat
	if player.ActiveEncounter == nil {
		return fmt.Errorf("Player %q is not in combat", playerID)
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
		return fmt.Errorf("Player %q not found", playerID)
	}
	if player.ActiveEncounter == nil {
		return fmt.Errorf("Player %q is not in combat", playerID)
	}
	// Find enemy definition
	enemyDefinition, ok := g.resolveNPCReference(target)
	if !ok {
		return fmt.Errorf("Enemy %q does not exist", target)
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
		return fmt.Errorf("Enemy %q not found in encounter", target)
	}
	// Calculate and apply damage
	damage := CalculateDamage(player.EntityStats, enemy.EntityStats)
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
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Verify that the player is in combat
	if player.ActiveEncounter == nil {
		return fmt.Errorf("Player %q is not in combat", playerID)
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
		return fmt.Errorf("Player %q not found", playerID)
	}
	// Verify that the player is in combat
	if player.ActiveEncounter == nil {
		return fmt.Errorf("Player %q is not in combat", playerID)
	}
	// Random chance for player to succeed in fleeing (50%)
	if r := rand.Intn(100); r < 50 {
		// Allow enemies to attack
		g.runEnemyTurn(player)
		return fmt.Errorf("Player %q failed to escape combat", playerID)
		
	}
	// If successful, player flees in random direction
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
	// Move the player
	destinationRoom := g.World.Rooms[g.World.Rooms[player.CurrentRoomID].Exits[fleeDirection].DestinationID]
	ChangePlayerLocation(player, destinationRoom)

	return nil
}

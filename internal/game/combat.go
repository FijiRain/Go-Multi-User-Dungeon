package game

import (
	"math/rand"
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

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
func (g *Game) SimulatePlayerAttack(playerID, target string) (*world.RFCCombatLog, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player and target in active encounter
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Find enemy definition
	enemyDefinition, ok := g.resolveNPCReference(target)
	if !ok {
		return nil, protocol.ErrEnemyNotFound
	}
	// Check if target is friendly
	if strings.EqualFold(enemyDefinition.Behavior, "friendly") {
		if !slices.Contains(g.World.Rooms[player.CurrentRoomID].NPCIDs, enemyDefinition.ID) {
			return nil, protocol.ErrNPCNotFound
		}
		return nil, protocol.ErrNPCNotHostile
	}
	if player.ActiveEncounter == nil {
		return nil, protocol.ErrNotInCombat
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
		return nil, protocol.ErrEnemyNotFound
	}
	// Log data before combat
	playerHPBefore := player.CurrentHP
	enemyHPBefore := enemy.CurrentHP
	// Calculate and apply damage
	damage := calculateDamage(player.EntityStats, enemy.EntityStats)
	enemyDied := enemy.TakeDamage(player, damage)
	enemyHPAfter := enemy.CurrentHP
	ambushWon := false
	if enemyDied {
		// Update player encounters and quest progress for all attackers
		for _, p := range enemy.Attackers {
			for questID := range p.OngoingQuests {
				quest := g.World.Quests[questID]
				if (quest.Type == "defeat" && quest.Target.ID == enemy.ID) ||
					((quest.Type == "fetch" || quest.Type == "deliver") && quest.Target.ID == enemy.DropID) {
					p.OngoingQuests[questID]++
				}
			}
			if p.ActiveEncounter == nil {
				continue
			}
			i := slices.Index(p.ActiveEncounter.Enemies, enemy)
			p.ActiveEncounter.Enemies = slices.Delete(p.ActiveEncounter.Enemies, i, i+1)
			// Check if the encounter is over
			if len(p.ActiveEncounter.Enemies) == 0 {
				destID := p.ActiveEncounter.DestinationID
				p.ActiveEncounter = nil
				if destID != "" {
					if p == player {
						ambushWon = true
					}
					g.ChangePlayerLocation(p, g.World.Rooms[destID])
				}
			}
		}
		// Set the enemy as dead
		enemy.PlayDead()
	}
	// Allow enemies to attack (skip if player just won an ambush and arrived in a new room)
	playerDied := false
	if !ambushWon {
		playerDied = g.runEnemyTurn(player)
	}
	// Determine combat status and player HP for log
	playerHP := player.CurrentHP
	var combatStatus string
	switch {
	case playerDied:
		playerHP = 0
		combatStatus = "defeat"
	case ambushWon || player.ActiveEncounter == nil:
		combatStatus = "victory"
	default:
		combatStatus = "ongoing"
	}
	// Log combat result
	log := &world.RFCCombatLog{
		PlayerHP:       playerHP,
		PlayerMaxHP:    player.MaxHP,
		TargetID:       enemy.ID,
		TargetHP:       enemyHPAfter,
		TargetMaxHP:    enemy.MaxHP,
		DamageDealt:    enemyHPBefore - enemyHPAfter,
		DamageReceived: playerHPBefore - playerHP,
		TargetKilled:   enemyDied,
		CombatStatus:   combatStatus,
	}

	return log, nil
}

// Player action
func (g *Game) ApplyPlayerBlock(playerID string) (*world.RFCCombatLog, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Verify that the player is in combat
	if player.ActiveEncounter == nil {
		return nil, protocol.ErrNotInCombat
	}
	playerHPBefore := player.CurrentHP
	player.ActiveEncounter.PlayerDefending = true
	// Allow enemies to attack
	playerDied := g.runEnemyTurn(player)
	// Determine combat status and player HP for log
	playerHP := player.CurrentHP
	combatStatus := "ongoing"
	if playerDied {
		playerHP = 0
		combatStatus = "defeat"
	}
	log := &world.RFCCombatLog{
		PlayerHP:       playerHP,
		PlayerMaxHP:    player.MaxHP,
		DamageReceived: playerHPBefore - playerHP,
		CombatStatus:   combatStatus,
	}

	return log, nil
}

// Player action
func (g *Game) PlayerFleeAttempt(playerID string) (*world.RFCCombatLog, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find the player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, protocol.ErrPlayerNotFound
	}
	// Verify that the player is in combat
	if player.ActiveEncounter == nil {
		return nil, protocol.ErrNotInCombat
	}
	playerHPBefore := player.CurrentHP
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
	// Worst line of code award
	destinationRoom, ok := g.World.Rooms[g.World.Rooms[player.CurrentRoomID].Exits[fleeDirection].DestinationID]
	if !ok {
		// Allow enemies to attack
		playerDied := g.runEnemyTurn(player)
		playerHP := player.CurrentHP
		combatStatus := "ongoing"
		if playerDied {
			playerHP = 0
			combatStatus = "defeat"
		}
		log := &world.RFCCombatLog{
			PlayerHP:       playerHP,
			PlayerMaxHP:    player.MaxHP,
			DamageReceived: playerHPBefore - playerHP,
			CombatStatus:   combatStatus,
		}
		return log, protocol.ErrFleeFailed
	}
	// Clear current encounter and move the player
	for _, enemy := range player.ActiveEncounter.Enemies {
		if i := slices.Index(enemy.Attackers, player); i != -1 {
			enemy.Attackers = slices.Delete(enemy.Attackers, i, i+1)
		}
	}
	player.ActiveEncounter = nil
	g.ChangePlayerLocation(player, destinationRoom)

	log := &world.RFCCombatLog{
		PlayerHP:     player.CurrentHP,
		PlayerMaxHP:  player.MaxHP,
		CombatStatus: "escaped",
	}

	return log, nil
}

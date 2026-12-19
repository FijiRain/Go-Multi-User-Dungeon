package game

import (
	"math"
	"math/rand"
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

func hasHostileEncounter(player *world.Player) bool {
	if player.ActiveEncounter == nil {
		return false
	}
	for _, enemy := range player.ActiveEncounter.Enemies {
		if strings.EqualFold(enemy.Behavior, "hostile") {
			return true
		}
	}
	return false
}

func encounterPeers(player *world.Player) []string {
	if player.ActiveEncounter == nil {
		return nil
	}
	var peers []string
	for _, enemy := range player.ActiveEncounter.Enemies {
		for _, attacker := range enemy.Attackers {
			if attacker.ID != player.ID && attacker.CurrentRoomID == player.CurrentRoomID && !slices.Contains(peers, attacker.ID) {
				peers = append(peers, attacker.ID)
			}
		}
	}
	return peers
}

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
		enemy.RemoveAttacker(player)
	}
	// Reset player encounter
	player.ActiveEncounter = nil

	return nil
}

func calculateDamage(attackerStats, defenderStats world.EntityStats) int {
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

func (g *Game) simulateEnemyAttack(player *world.Player, enemy *world.NPC) bool {
	// Validate encounter
	if player.ActiveEncounter == nil {
		return false
	}
	// Calculate and apply damage
	damage := calculateDamage(enemy.EntityStats, player.EntityStats)
	if player.ActiveEncounter.PlayerDefending {
		damage = max(1, damage/2)
	}
	playerDied := player.TakeDamage(damage)
	if playerDied {
		player.Respawn()
	}

	return playerDied
}

func (g *Game) runEnemyTurn(player *world.Player) bool {
	// Verify that the player is in combat
	if player.ActiveEncounter == nil {
		return false
	}
	// Simulate each enemy's turn
	playerDied := false
	for _, enemy := range player.ActiveEncounter.Enemies {
		if !strings.EqualFold(enemy.Behavior, "hostile") {
			continue
		}
		died := g.simulateEnemyAttack(player, enemy)
		if died {
			playerDied = true
			break
		}
		if player.ActiveEncounter == nil {
			break
		}
	}
	// Remove player block
	if player.ActiveEncounter != nil && player.ActiveEncounter.PlayerDefending {
		player.ActiveEncounter.PlayerDefending = false
	}

	return playerDied
}

func (g *Game) findSharedGroupEnemy(player *world.Player, enemyID string) *world.NPC {
	if player.GroupID == "" {
		return nil
	}
	group, ok := g.Groups[player.GroupID]
	if !ok {
		return nil
	}
	// Find pointer to an ally's enemy copy, if one exists
	for _, memberID := range group.MemberIDs {
		if memberID == player.ID {
			continue
		}
		member, ok := g.Players[memberID]
		if !ok || member.CurrentRoomID != player.CurrentRoomID || member.ActiveEncounter == nil {
			continue
		}
		for _, activeEnemy := range member.ActiveEncounter.Enemies {
			if activeEnemy.ID == enemyID {
				return activeEnemy
			}
		}
	}
	return nil
}

func (g *Game) startEncounter(player *world.Player, enemies []*world.NPC, destination string) error {
	// Check that the player isn't already in combat
	if player.ActiveEncounter != nil {
		return protocol.ErrAlreadyInCombat
	}
	// Make sure enemy list isn't empty
	if len(enemies) == 0 {
		return protocol.ErrNoEnemyPresent
	}
	// Find all enemies and add them to a new encounter
	encounter := &world.Encounter{DestinationID: destination}
	for _, enemy := range enemies {
		// Don't add friendly NPCs to the encounter
		if strings.EqualFold(enemy.Behavior, "friendly") {
			continue
		}
		// Check if a groupmate in the same room is already fighting this enemy (room encounters only)
		var sharedEnemy *world.NPC
		if !enemy.IsBoss && destination == "" {
			sharedEnemy = g.findSharedGroupEnemy(player, enemy.ID)
		}
		// Skip dead enemies unless joining a groupmate's active encounter
		if destination == "" && sharedEnemy == nil && !player.IsNPCAlive(enemy) {
			continue
		}
		// Use original pointer for bosses, shared pointer for group encounters, or clone for solo regular NPCs
		var target *world.NPC
		switch {
		case enemy.IsBoss:
			target = enemy
		case sharedEnemy != nil:
			target = sharedEnemy
		default:
			clone := *enemy
			target = &clone
		}
		encounter.Enemies = append(encounter.Enemies, target)
		if !slices.Contains(target.Attackers, player) {
			target.Attackers = append(target.Attackers, player)
		}
	}
	if len(encounter.Enemies) == 0 {
		return protocol.ErrNoEnemyPresent
	}
	player.ActiveEncounter = encounter

	return nil
}

func (g *Game) checkAmbush(path world.Path) (bool, []*world.NPC) {
	const maxEnemies = 4
	// Determine if an ambush occurs
	ambushOccurs := path.Activity > 0 && path.Safety < 1.0 && rand.Float64() < path.Activity
	count := 0
	if ambushOccurs {
		// Determine how many enemies spawn
		danger := 1.0 - path.Safety
		maxSpawn := 1 + int(math.Round(danger*float64(maxEnemies-1)))
		minSpawn := max(1, maxSpawn-1)
		count = rand.Intn(maxSpawn-minSpawn+1) + minSpawn
	}
	// Add enemies to encounter
	enemies := []*world.NPC{}
	if count > 0 {
		// Get correct enemy type
		room := g.World.Rooms[path.DestinationID]
		var npc *world.NPC
		var ok bool
		switch room.Area {
		case "zone_1":
			npc, ok = g.World.NPCs["npc.goblin"]
		case "zone_2":
			npc, ok = g.World.NPCs["npc.blighted_sprite"]
		case "zone_3":
			npc, ok = g.World.NPCs["npc.ruin_scavenger"]
		case "zone_4":
			npc, ok = g.World.NPCs["npc.void_hound"]
		}
		if !ok {
			return false, nil
		}
		// Add enemies to encounter
		for range count {
			enemies = append(enemies, npc)
		}
	}
	return ambushOccurs, enemies
}

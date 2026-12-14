package game

import (
	"math"
	"math/rand"
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

// TODO:
// Location-based ambush enemy pools in runAmbushChance (replace hardcoded npc.goblin)

func (g *Game) resolveItemReference(input string) (*world.Item, bool) {
	// Check if the input refers to an item ID
	if item, ok := g.World.Items[input]; ok {
		return item, true
	}
	// Check if the input refers to an item Name
	for _, item := range g.World.Items {
		if strings.EqualFold(item.Name, input) {
			return item, true
		}
	}

	return nil, false
}

func (g *Game) resolveNPCReference(input string) (*world.NPC, bool) {
	// Check if the input refers to an NPC ID
	if NPC, ok := g.World.NPCs[input]; ok {
		return NPC, true
	}
	// Check if the input refers to an NPC Name
	for _, NPC := range g.World.NPCs {
		if strings.EqualFold(NPC.Name, input) {
			return NPC, true
		}
	}

	return nil, false
}

func (g *Game) resolveQuestReference(input string) (*world.Quest, bool) {
	// Check if the input refers to a Quest ID
	if quest, ok := g.World.Quests[input]; ok {
		return quest, true
	}
	// Check if the input refers to a Quest Name
	for _, quest := range g.World.Quests {
		if strings.EqualFold(quest.Name, input) {
			return quest, true
		}
	}

	return nil, false
}

func (g *Game) calculateStats(p *world.Player) {
	total := p.BaseStats
	for _, itemID := range []string{p.Weapon, p.Armor, p.Trinket} {
		if item, ok := g.World.Items[itemID]; ok {
			total.Attack += item.Attack
			total.Defense += item.Defense
			total.MaxHP += item.MaxHP
		}
	}
	p.Attack = total.Attack
	p.Defense = total.Defense
	p.MaxHP = total.MaxHP
	p.CurrentHP = min(p.CurrentHP, p.MaxHP)
}

func (g *Game) ChangePlayerLocation(player *world.Player, destination *world.Room) {
	player.CurrentRoomID = destination.ID
	if destination.SafeZone {
		player.LastSafeRoomID = destination.ID
	}
	// Track explore quest progress
	for questID := range player.OngoingQuests {
		quest := g.World.Quests[questID]
		if quest.Type == "explore" && quest.Target.ID == destination.ID {
			player.OngoingQuests[questID] = 1
		}
	}
	// Attempt to start encounter if an enemy is in destination room
	NPCs := []*world.NPC{}
	for _, NPCID := range destination.NPCIDs {
		if npc, ok := g.World.NPCs[NPCID]; ok {
			NPCs = append(NPCs, npc)
		}
	}
	g.startEncounter(player, NPCs, "")
}

func hasCompletedPrerequisites(player *world.Player, quest *world.Quest) bool {
	// Check if player is eligible for a quest
	for _, prereqID := range quest.PrerequisiteIDs {
		if !slices.Contains(player.CompletedQuests, prereqID) {
			return false
		}
	}
	return true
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

func (g *Game) runAmbushChance(path world.Path) (bool, []*world.NPC) {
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
		// TODO: Add possible enemies depending on location
		npc, ok := g.World.NPCs["npc.goblin"]
		if !ok {
			return false, nil
		}
		for range count {
			enemies = append(enemies, npc)
		}
	}
	return ambushOccurs, enemies
}

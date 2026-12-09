package game

import (
	"fmt"
	"tap/internal/world"
)

func (g *Game) AddPlayer(p *world.Player) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.Players[p.ID]; ok {
		return fmt.Errorf("A player with the ID %q already exists", p.ID)
	}
	if _, ok := g.World.Rooms[p.CurrentRoomID]; !ok {
		return fmt.Errorf("Player %q current location %q is invalid", p.ID, p.CurrentRoomID)
	}

	g.calculateStats(p)
	g.Players[p.ID] = p
	return nil
}

func (g *Game) RemovePlayer(playerID string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	delete(g.Players, playerID)
}

func (g *Game) GetLocalPlayers(roomID string) []*world.Player {
	g.mu.Lock()
	defer g.mu.Unlock()

	var present []*world.Player
	for _, p := range g.Players {
		if p.CurrentRoomID == roomID {
			present = append(present, p)
		}
	}
	return present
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

func (g *Game) RespawnPlayer(playerID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return fmt.Errorf("Player %q not found", playerID)
	}

	// Spawn player at the last safe room with lowered HP
	player.CurrentHP = player.MaxHP / 2
	player.CurrentRoomID = player.LastSafeRoomID

	return nil
}

func (g *Game) GetPlayerStatus(playerID string) (*world.RFCPlayerStatus, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Find player
	player, ok := g.Players[playerID]
	if !ok {
		return nil, fmt.Errorf("Player %q not found", playerID)
	}

	// Get player info
	var pStatus string
	percentageHP := (player.CurrentHP * 100) / player.MaxHP
	switch {
	case percentageHP == 0:
		pStatus = "Dead"
	case percentageHP <= 25:
		pStatus = "Dying"
	case percentageHP <= 50:
		pStatus = "Injured"
	case percentageHP <= 75:
		pStatus = "Tired"
	default:
		pStatus = "Healthy"
	}

	// Return the data in RFC format
	status := world.RFCPlayerStatus{MaxHP: player.MaxHP, CurrentHP: player.CurrentHP, Status: pStatus}

	return &status, nil
}

package game

import (
	"fmt"
	"sync"
	"tap/internal/world"
)

type Game struct {
	mu      sync.RWMutex
	World   *world.World
	Players map[string]*world.Player
}

func NewGame(w *world.World) *Game {
	return &Game{
		World:   w,
		Players: make(map[string]*world.Player),
	}
}

func (g *Game) AddPlayer(p *world.Player) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.Players[p.ID]; ok {
		return fmt.Errorf("A player with the ID %q already exists", p.ID)
	}
	if _, ok := g.World.Rooms[p.CurrentRoomID]; !ok {
		return fmt.Errorf("Player %q current location %q is invalid", p.ID, p.CurrentRoomID)
	}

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

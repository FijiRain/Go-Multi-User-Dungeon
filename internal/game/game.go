package game

import (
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

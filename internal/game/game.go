package game

import (
	"sync"
	"tap/internal/world"
)

type Game struct {
	mu      sync.RWMutex
	World   *world.World
	Players map[string]*world.Player
	Groups  map[string]*world.Group
}

func NewGame(w *world.World) *Game {
	return &Game{
		World:   w,
		Players: make(map[string]*world.Player),
		Groups:  make(map[string]*world.Group),
	}
}

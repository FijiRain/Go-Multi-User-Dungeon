package game

import (
	"maps"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"tap/internal/world"
	"time"
)

type Game struct {
	mu           sync.RWMutex
	World        *world.World
	Players      map[string]*world.Player
	SavedPlayers map[string]*world.Player
	Groups       map[string]*world.Group
}

func LoadPlayers(dataFolder string) (map[string]*world.Player, error) {
	players := make(map[string]*world.Player)
	if dataFolder == "" {
		return players, nil
	}

	path := filepath.Join(dataFolder, "save", "saved_players.json")
	if err := world.LoadJSON(path, &players); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return players, nil
		}
		return nil, err
	}

	for _, p := range players {
		if p.Inventory == nil {
			p.Inventory = make(map[string]int)
		}
		if p.DefeatedEnemies == nil {
			p.DefeatedEnemies = make(map[string]time.Time)
		}
		if p.OngoingQuests == nil {
			p.OngoingQuests = make(map[string]int)
		}
	}

	return players, nil
}

func (g *Game) SavePlayers(dataFolder string) error {
	g.mu.RLock()
	snapshot := make(map[string]*world.Player, len(g.SavedPlayers)+len(g.Players))
	maps.Copy(snapshot, g.SavedPlayers)
	maps.Copy(snapshot, g.Players)
	data, err := json.MarshalIndent(snapshot, "", "  ")
	g.mu.RUnlock()

	if err != nil {
		return fmt.Errorf("error marshalling players to json: %w", err)
	}

	saveDir := filepath.Join(dataFolder, "save")
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return fmt.Errorf("error creating save directory '%s': %w", saveDir, err)
	}
	path := filepath.Join(saveDir, "saved_players.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("error writing player data to '%s': %w", path, err)
	}

	return nil
}

func NewGame(w *world.World, dataFolder string) (*Game, error) {
	savedPlayers, err := LoadPlayers(dataFolder)
	if err != nil {
		return nil, err
	}

	return &Game{
		World:        w,
		Players:      make(map[string]*world.Player),
		SavedPlayers: savedPlayers,
		Groups:       make(map[string]*world.Group),
	}, nil
}

func (g *Game) SaveWorld(dataFolder string) error {
	g.mu.RLock()
	defer g.mu.RUnlock()

	return g.World.SaveWorld(dataFolder)
}

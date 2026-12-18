package world

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func loadJSON(path string, target any) error {
	byteContent, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("error reading '%s': %w", path, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(byteContent))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("error parsing '%s': %w", path, err)
	}

	return nil
}

func LoadWorld(datafolder string) (*World, error) {
	var gameWorld World
	var path string
	var err error

	path = filepath.Join(datafolder, "rooms.json")
	err = loadJSON(path, &gameWorld.RoomData)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(datafolder, "npcs.json")
	err = loadJSON(path, &gameWorld.NPCs)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(datafolder, "quests.json")
	err = loadJSON(path, &gameWorld.Quests)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(datafolder, "items.json")
	err = loadJSON(path, &gameWorld.Items)
	if err != nil {
		return nil, err
	}
	return &gameWorld, nil
}

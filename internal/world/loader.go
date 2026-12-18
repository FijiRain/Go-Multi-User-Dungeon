package world

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func LoadJSON(path string, target any) error {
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

func LoadWorld(dataFolder string) (*World, error) {
	var gameWorld World
	var path string
	var err error

	// Check if a saved world file exists
	savedPath := filepath.Join(dataFolder, "save", "saved_world.json")
	if err = LoadJSON(savedPath, &gameWorld); err == nil {
		return &gameWorld, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	// Load world from settings
	path = filepath.Join(dataFolder, "rooms.json")
	err = LoadJSON(path, &gameWorld.RoomData)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(dataFolder, "npcs.json")
	err = LoadJSON(path, &gameWorld.NPCs)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(dataFolder, "quests.json")
	err = LoadJSON(path, &gameWorld.Quests)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(dataFolder, "items.json")
	err = LoadJSON(path, &gameWorld.Items)
	if err != nil {
		return nil, err
	}
	return &gameWorld, nil
}

func (w *World) SaveWorld(dataFolder string) error {
	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return fmt.Errorf("Error marshalling world structure to json: %w", err)
	}
	saveDir := filepath.Join(dataFolder, "save")
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return fmt.Errorf("error creating save directory '%s': %w", saveDir, err)
	}
	path := filepath.Join(saveDir, "saved_world.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("Error writing world data to '%s': %w", path, err)
	}

	return nil
}

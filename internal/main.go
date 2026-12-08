package main

import (
	"fmt"
	"tap/internal/world"
	"tap/internal/game"
)

func main () {
	// Load world
	fmt.Println("Loading world data...")
	gameWorld, err := world.LoadWorld("data/")
	if err != nil {
		fmt.Printf("Failed to load world: %v\n", err)
		return
	}
	fmt.Print("World loaded successfully.\n\n")

	// Validate world content
	fmt.Println("Validating world data...")
	if err := gameWorld.Validate(); err != nil {
		fmt.Printf("World validation failed:\n%v\n", err)
		return
	}
	fmt.Println("World is valid!")

	// Display world information
	gameWorld.DisplayWorldInfo()
	fmt.Printf("World Stats: %d rooms, %d NPCs, %d items, %d quests\n",
		len(gameWorld.Rooms), len(gameWorld.NPCs), len(gameWorld.Items), len(gameWorld.Quests))

	// Create Game instance
	fmt.Print("Creating gamestate instance...\n")
	gameData := game.NewGame(gameWorld)
	fmt.Println(gameData)
	fmt.Print("Gamestate created successfully.\n")
}

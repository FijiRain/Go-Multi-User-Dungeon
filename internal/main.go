
package main

import (
	"fmt"
	"tap/internal/world"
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
	fmt.Printf("World loaded successfully!\nContent: %d rooms, %d NPCs, %d items, %d quests\n",
		len(gameWorld.Rooms), len(gameWorld.NPCs), len(gameWorld.Items), len(gameWorld.Quests))
}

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
	fmt.Println("World is valid!\n")

	// Display world information
	fmt.Printf("World Content:\n")
	gameWorld.DisplayWorldInfo()
	fmt.Printf("World Stats:\n%d rooms, %d NPCs, %d items, %d quests\n\n",
		len(gameWorld.Rooms), len(gameWorld.NPCs), len(gameWorld.Items), len(gameWorld.Quests))

	// Create Game instance
	fmt.Print("Creating gamestate instance...\n")
	gameData := game.NewGame(gameWorld)
	fmt.Print("Gamestate created successfully.\n\n")

	// Add Player
	player := world.CreatePlayer("player_1", "Odysseus", gameData.World.StartRoomID)
	gameData.AddPlayer(player)
	fmt.Printf("Connected players: %d\n\n", len(gameData.Players))

	// Move Player
	fmt.Print("Player movement showcase:\n")
	fmt.Printf("Player location: %q\n", player.CurrentRoomID)
	fmt.Print("Moving player to the north...\n")
	if err = gameData.MovePlayer(player.ID, "north"); err != nil {
		fmt.Printf("%v\n", err)
	}
	fmt.Printf("Player location: %q\n\n", player.CurrentRoomID)

	fmt.Printf("Player location: %q\n", player.CurrentRoomID)
	fmt.Print("Moving player to target 'loc.city_square'...\n")
	if err = gameData.MovePlayer(player.ID, "loc.city_square"); err != nil {
		fmt.Printf("%v\n", err)
	}
	fmt.Printf("Player location: %q\n\n", player.CurrentRoomID)

	fmt.Printf("Player location: %q\n", player.CurrentRoomID)
	fmt.Print("Moving player to invalid location 'loc.fake_room'...\n")
	if err = gameData.MovePlayer(player.ID, "loc.fake_room"); err != nil {
		fmt.Printf("%v\n", err)
	}
	fmt.Printf("Player location: %q\n\n", player.CurrentRoomID)
}

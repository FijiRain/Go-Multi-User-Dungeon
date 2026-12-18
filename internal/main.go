package main

import (
	"fmt"
	"tap/internal/game"
	"tap/internal/world"
)

func main() {
	// World loading
	fmt.Println("Loading world data...")
	gameWorld, err := world.LoadWorld("data/")
	if err != nil {
		fmt.Printf("Failed to load world: %v\n", err)
		return
	}
	fmt.Print("World loaded successfully.\n\n")

	// World content validation
	fmt.Println("Validating world data...")
	if err := gameWorld.Validate(); err != nil {
		fmt.Printf("World validation failed:\n%v\n", err)
		return
	}
	fmt.Print("World is valid!\n\n")

	// World information display
	fmt.Printf("World Content:\n")
	gameWorld.DisplayWorldInfo()
	fmt.Printf("World Stats:\n%d rooms, %d NPCs, %d items, %d quests\n\n",
		len(gameWorld.Rooms), len(gameWorld.NPCs), len(gameWorld.Items), len(gameWorld.Quests))

	// Game instance creation
	fmt.Print("Creating gamestate instance...\n")
	gameData, err := game.NewGame(gameWorld, "data/")
	if err != nil {
		fmt.Printf("Failed to initialize game: %v\n", err)
		return
	}
	fmt.Print("Gamestate created successfully.\n\n")

	// Player creation
	if err := gameData.JoinPlayer("player_1", "Odysseus"); err != nil {
		fmt.Printf("Failed to join player: %v\n", err)
		return
	}
	player := gameData.Players["player_1"]
	fmt.Printf("Connected players: %d\n\n", len(gameData.Players))

	// Player movement
	fmt.Print("Player movement showcase:\n")
	fmt.Printf("Player location: %q\n", player.CurrentRoomID)
	fmt.Print("Moving player to the north...\n")
	if _, err = gameData.MovePlayer(player.ID, "north"); err != nil {
		fmt.Printf("%v\n", err)
	}
	fmt.Printf("Player location: %q\n\n", player.CurrentRoomID)

	fmt.Printf("Player location: %q\n", player.CurrentRoomID)
	fmt.Print("Moving player to target 'loc.city_square'...\n")
	if _, err = gameData.MovePlayer(player.ID, "loc.city_square"); err != nil {
		fmt.Printf("%v\n", err)
	}
	fmt.Printf("Player location: %q\n\n", player.CurrentRoomID)

	fmt.Printf("Player location: %q\n", player.CurrentRoomID)
	fmt.Print("Moving player to invalid location 'loc.fake_room'...\n")
	if _, err = gameData.MovePlayer(player.ID, "loc.fake_room"); err != nil {
		fmt.Printf("%v\n", err)
	}
	fmt.Printf("Player location: %q\n\n", player.CurrentRoomID)

	// Inventory management
	fmt.Print("Inventory showcase:\n")
	startRoom := gameData.World.Rooms[player.CurrentRoomID]
	startRoom.ItemIDs = append(startRoom.ItemIDs, "item.iron_shortsword", "item.minor_healing_potion")

	fmt.Print("Taking 'item.iron_shortsword' and 'item.minor_healing_potion'...\n")
	if _, err = gameData.TakeItem(player.ID, "item.iron_shortsword"); err != nil {
		fmt.Printf("%v\n", err)
	}
	if _, err = gameData.TakeItem(player.ID, "item.minor_healing_potion"); err != nil {
		fmt.Printf("%v\n", err)
	}
	inv, _ := gameData.ListInventory(player.ID)
	fmt.Printf("Player inventory: %v\n", inv)

	fmt.Printf("Equipping 'item.iron_shortsword' (Attack before: %d)...\n", player.Attack)
	if _, err = gameData.EquipItem(player.ID, "item.iron_shortsword"); err != nil {
		fmt.Printf("%v\n", err)
	}
	inv, _ = gameData.ListInventory(player.ID)
	fmt.Printf("Equipped weapon: %q (Attack after: %d), inventory: %v\n", player.Weapon, player.Attack, inv)

	fmt.Print("Dropping 'item.minor_healing_potion' and picking it back up...\n")
	if _, err = gameData.DropItem(player.ID, "item.minor_healing_potion"); err != nil {
		fmt.Printf("%v\n", err)
	}
	if _, err = gameData.TakeItem(player.ID, "item.minor_healing_potion"); err != nil {
		fmt.Printf("%v\n", err)
	}
	inv, _ = gameData.ListInventory(player.ID)
	fmt.Printf("Player inventory: %v\n\n", inv)

	// Combat system
	fmt.Print("Combat showcase:\n")
	fmt.Print("Moving to Goblin Camp ('loc.z1_north_branch_2') to trigger encounter with 'npc.goblin'...\n")
	for _, dir := range []string{"north", "west", "north", "north", "west"} {
		if _, err = gameData.MovePlayer(player.ID, dir); err != nil {
			fmt.Printf("%v\n", err)
			break
		}
	}
	fmt.Printf("Player location: %q (in combat: %v)\n", player.CurrentRoomID, player.ActiveEncounter != nil)

	fmt.Print("Attempting to move while in combat...\n")
	if _, err = gameData.MovePlayer(player.ID, "east"); err != nil {
		fmt.Printf("%v\n", err)
	}

	for player.ActiveEncounter != nil {
		goblin := player.ActiveEncounter.Enemies[0]
		fmt.Printf("Player attacks %s (HP: %d/%d)...\n", goblin.Name, goblin.CurrentHP, goblin.MaxHP)
		if _, err = gameData.SimulatePlayerAttack(player.ID, goblin.ID); err != nil {
			fmt.Printf("%v\n", err)
			break
		}
		if player.ActiveEncounter == nil {
			fmt.Printf("%s defeated! Encounter ended.\n", goblin.Name)
			break
		}
		fmt.Printf("After enemy counter-attack: Player HP: %d/%d, %s HP: %d/%d\n",
			player.CurrentHP, player.MaxHP, goblin.Name, goblin.CurrentHP, goblin.MaxHP)
	}

	status, _ := gameData.GetPlayerStatus(player.ID)
	fmt.Printf("Status after combat: %d/%d HP (%s)\n", status.CurrentHP, status.MaxHP, status.Status)

	fmt.Print("Using 'item.minor_healing_potion'...\n")
	if _, err = gameData.UseItem(player.ID, "item.minor_healing_potion"); err != nil {
		fmt.Printf("%v\n", err)
	}
	status, _ = gameData.GetPlayerStatus(player.ID)
	fmt.Printf("Status after healing: %d/%d HP (%s)\n", status.CurrentHP, status.MaxHP, status.Status)
}

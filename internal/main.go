package main

import (
	"encoding/json"
	"fmt"
	"os"

	"tap/internal/world"
)


func main () {
	data_folder := "data/"
	files := []string{"items.json", "npcs.json", "quests.json", "rooms.json"}

	var roomContent world.RoomData
	var NPCs map[string]*world.NPC
	var items map[string]*world.Item
	var quests map[string]*world.Quest

	for _, file := range files {
		path := data_folder + file

		// Extract file content
		byteContent, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("Error reading file '%s': %s\n", path, err.Error())
			return
		}

		// Format the file content as a structure
		switch file {
		case "rooms.json":
			err = json.Unmarshal(byteContent, &roomContent)
		case "npcs.json":
			err = json.Unmarshal(byteContent, &NPCs)
		case "items.json":
			err = json.Unmarshal(byteContent, &items)
		case "quests.json":
			err = json.Unmarshal(byteContent, &quests)
		default:
			fmt.Printf("Error parsing json files: unexpected file '%s'\n", path)
			return
		}
		if err != nil {
			fmt.Printf("Error unmarshalling json content from '%s': %s\n", path, err.Error())
			return
		}
	}

	fmt.Printf("Starting location: %s\n", roomContent.Rooms[roomContent.StartRoomID].Name)
	fmt.Print("\nRoom names:\n")
	for id, room := range roomContent.Rooms {
		fmt.Printf("%s (%s)\n", room.Name, id)
	}
	fmt.Print("\nNPC names:\n")
	for id, npc := range NPCs {
		fmt.Printf("%s (%s)\n", npc.Name, id)
	}
	fmt.Print("\nItem names:\n")
	for id, item := range items {
		fmt.Printf("%s (%s)\n", item.Name, id)
	}
	fmt.Print("\nQuests:\n")
	for id, quest := range quests {
		fmt.Printf("%s (%s)\n", quest.Name, id)
	}
	fmt.Print("\n")

	gameWorld := world.World{
		MapContent: roomContent,
		NPCs: NPCs,
		Quests: quests,
		Items: items,
	}

	fmt.Printf("Loaded world: %d rooms, %d NPCs, %d items, %d quests\n",
		len(gameWorld.MapContent.Rooms), len(gameWorld.NPCs), len(gameWorld.Items), len(gameWorld.Quests))
}

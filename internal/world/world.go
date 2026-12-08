package world

import (
	"fmt"
)

type World struct {
	RoomData
	NPCs   map[string]*NPC
	Quests map[string]*Quest
	Items  map[string]*Item
}

func (w *World) DisplayWorldInfo() {
	fmt.Printf("Starting location: %s\n", w.Rooms[w.StartRoomID].Name)
	fmt.Print("\nRoom names:\n")
	for id, room := range w.Rooms {
		fmt.Printf("%s (%s)\n", room.Name, id)
	}
	fmt.Print("\nNPC names:\n")
	for id, npc := range w.NPCs {
		fmt.Printf("%s (%s)\n", npc.Name, id)
	}
	fmt.Print("\nItem names:\n")
	for id, item := range w.Items {
		fmt.Printf("%s (%s)\n", item.Name, id)
	}
	fmt.Print("\nQuests:\n")
	for id, quest := range w.Quests {
		fmt.Printf("%s (%s)\n", quest.Name, id)
	}
	fmt.Print("\n")
}



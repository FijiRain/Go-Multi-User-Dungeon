package world


type World struct {
	MapContent RoomData
	NPCs map[string]*NPC
	Quests map[string]*Quest
	Items map[string]*Item
}

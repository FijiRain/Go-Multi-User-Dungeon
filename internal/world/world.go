package world


type World struct {
	StartRoomID string
	Rooms map[string]*Room
	NPCs map[string]*NPC
	Quests map[string]*Quest
	Items map[string]*Item
}

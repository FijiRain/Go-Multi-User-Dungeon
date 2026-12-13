package world

type Room struct {
	ID          string
	Name        string
	Area        string
	Description string
	SafeZone    bool
	NPCIDs      []string
	ItemIDs     []string
	Exits       map[string]Path
}

type Path struct {
	DestinationID string
	Name          string
	Activity      float64
	Safety        float64
}

type RoomData struct {
	StartRoomID string
	Rooms       map[string]*Room
}

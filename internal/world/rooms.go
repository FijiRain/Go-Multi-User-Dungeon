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

type RFCRoomSummary struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

type RFCRoomInfo struct {
	Room    RFCRoomSummary `json:"room"`
	Players []string       `json:"players"`
	Items   []string       `json:"items"`
	NPCs    []string       `json:"npcs"`
}

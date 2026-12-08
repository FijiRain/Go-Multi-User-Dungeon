package world

type EntityStats struct {
	MaxHP int
	CurrentHP int
	Attack int
	Defense int
}

type NPC struct {
	ID string
	Name string
	Description string
	Behavior string
	IsMerchant bool
	IsQuestGiver bool
	Dialogue []string

	EntityStats

	DropID string
	ShopItemIDs []string
}

type Player struct {
	ID string
	Name string

	Inventory map[string]int
	Balance int

	Level int
	Experience int

	Weapon string
	Armor string
	Trinket string

	EntityStats

	CurrentRoomID string

	OngoingQuests []string
	CompletedQuests []string
}


func CreatePlayer(playerID string, playerName string) Player {
	return Player {
		ID: playerID,
		Name: playerName,
		Inventory: make(map[string]int),
		Level: 1,
		Armor: "odd_attire",
		MaxHP: 100,
		CurrentHP: 100,
		Attack: 5,
		Defense: 2,
		CurrentRoomID: "loc.city_square",
	}
}

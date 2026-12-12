package world

type EntityStats struct {
	MaxHP     int
	CurrentHP int
	Attack    int
	Defense   int
}

type NPC struct {
	ID           string
	Name         string
	Description  string
	Behavior     string
	IsMerchant   bool
	IsQuestGiver bool
	Dialogue     []string

	EntityStats

	DropID      string
	ShopItemIDs []string
}

type Player struct {
	ID   string
	Name string

	Inventory map[string]int
	Balance   int

	Level      int
	Experience int

	Weapon  string
	Armor   string
	Trinket string

	EntityStats

	CurrentRoomID  string
	LastSafeRoomID string

	OngoingQuests   map[string]int
	CompletedQuests []string
}

func CreatePlayer(playerID, playerName, startRoomID string) *Player {
	return &Player{
		ID:             playerID,
		Name:           playerName,
		Inventory:      make(map[string]int),
		Level:          1,
		Armor:          "item.odd_attire",
		MaxHP:          100,
		CurrentHP:      100,
		Attack:         5,
		Defense:        2,
		CurrentRoomID:  startRoomID,
		LastSafeRoomID: startRoomID,
		OngoingQuests:  make(map[string]int),
	}
}

func (p *Player) TotalStats(items map[string]*Item) EntityStats {
	total := p.EntityStats

	for _, itemID := range []string{p.Weapon, p.Armor, p.Trinket} {
		if item, ok := items[itemID]; ok {
			total.Attack += item.Attack
			total.Defense += item.Defense
			total.MaxHP += item.MaxHP
		}
	}
	return total
}

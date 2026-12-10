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
	IsBoss bool
	Dialogue []string

	EntityStats

	DropID string
	ShopItemIDs []string
}

func (n *NPC) TakeDamage(damage int) bool {
	if n.Behavior == "neutral" {
		n.Behavior = "hostile"
	}
	n.CurrentHP = max(0, n.CurrentHP - damage)
	return n.CurrentHP == 0
}

type RFCPlayerStatus struct {
	MaxHP int     `json:"max_hp"`
	CurrentHP int `json:"hp"`
	Status string `json:"status"`
}

type Encounter struct {
	Enemies []*NPC
	DestinationID string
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

	BaseStats EntityStats
	EntityStats

	CurrentRoomID string
	LastSafeRoomID string

	ActiveEncounter *Encounter `json:"-"`

	OngoingQuests map[string]int
	CompletedQuests []string
}


func CreatePlayer(playerID, playerName, startRoomID string) *Player {
	base := EntityStats{
		MaxHP:     100,
		CurrentHP: 100,
		Attack:    5,
		Defense:   2,
	}
	return &Player{
		ID:             playerID,
		Name:           playerName,
		Inventory:      make(map[string]int),
		Level:          1,
		Armor:          "item.odd_attire",
		BaseStats:      base,
		EntityStats:    base,
		CurrentRoomID:  startRoomID,
		LastSafeRoomID: startRoomID,
		OngoingQuests:  make(map[string]int),
	}
}

func (p *Player) TakeDamage(damage int) bool {
	p.CurrentHP = max(0, p.CurrentHP - damage)
	return p.CurrentHP == 0
}

func (p *Player) Respawn() {
	// Spawn player at the last safe room with lowered HP
	p.CurrentHP = p.MaxHP / 2
	p.CurrentRoomID = p.LastSafeRoomID
	p.ActiveEncounter = nil
}

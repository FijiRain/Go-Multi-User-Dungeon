package world

import (
	"slices"
	"strings"
	"time"
)

type EntityStats struct {
	MaxHP     int
	CurrentHP int
	Attack    int
	Defense   int
}

type NCPDialogue struct {
	Default         string
	BoughtItem      string
	SoldItem        string
	QuestAvailable  string
	QuestOngoing    string
	QuestSubmit     string
	QuestComplete   string
}

type NPC struct {
	ID           string
	Name         string
	Description  string
	Behavior     string

	QuestID      string
	Dialogue     NCPDialogue

	IsBoss       bool
	EntityStats

	DropID       string

	IsMerchant   bool
	ShopItemIDs  []string

	Attackers    []*Player `json:"-"`
	RespawnTime  int
}

func (n *NPC) TakeDamage(player *Player, damage int) bool {
	if n.Behavior == "neutral" {
		n.Behavior = "hostile"
	}
	n.CurrentHP = max(0, n.CurrentHP-damage)
	return n.CurrentHP == 0
}

func (n *NPC) PlayDead() {
	// Add NPC to player's defeated enemies and give the player the NPC's drop item
	currentTime := time.Now()
	for _, killer := range n.Attackers {
		killer.DefeatedEnemies[n.ID] = currentTime
		if n.DropID != "" {
			killer.Inventory[n.DropID]++
		}
	}
	n.Attackers = nil
}

type RFCPlayerStatus struct {
	MaxHP     int    `json:"max_hp"`
	CurrentHP int    `json:"hp"`
	Status    string `json:"status"`
}

type Encounter struct {
	Enemies         []*NPC
	DestinationID   string
	PlayerDefending bool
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

	BaseStats EntityStats
	EntityStats

	CurrentRoomID  string
	LastSafeRoomID string

	ActiveEncounter *Encounter `json:"-"`
	DefeatedEnemies map[string]time.Time

	OngoingQuests   map[string]int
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
		ID:              playerID,
		Name:            playerName,
		Inventory:       make(map[string]int),
		Level:           1,
		Armor:           "item.odd_attire",
		BaseStats:       base,
		EntityStats:     base,
		CurrentRoomID:   startRoomID,
		LastSafeRoomID:  startRoomID,
		OngoingQuests:   make(map[string]int),
		DefeatedEnemies: make(map[string]time.Time),
	}
}

func (p *Player) TakeDamage(damage int) bool {
	p.CurrentHP = max(0, p.CurrentHP-damage)
	return p.CurrentHP == 0
}

func (p *Player) Respawn() {
	// Spawn player at the last safe room with lowered HP
	p.CurrentHP = p.MaxHP / 2
	p.CurrentRoomID = p.LastSafeRoomID
	if p.ActiveEncounter != nil {
		for _, enemy := range p.ActiveEncounter.Enemies {
			i := slices.Index(enemy.Attackers, p)
			enemy.Attackers = slices.Delete(enemy.Attackers, i, i + 1)
		}
	}
	p.ActiveEncounter = nil
}

func (p *Player) IsNPCAlive(enemy *NPC) bool {
	// Check if the NPC is friendly
	if strings.EqualFold(enemy.Behavior, "friendly") {
		return true
	}
	// Check if NPC has never been defeated before
	if p.DefeatedEnemies[enemy.ID].IsZero() {
		return true
	}
	// Check if NPC has respawned yet
	currentTime := time.Now()
	respawnMoment := p.DefeatedEnemies[enemy.ID].Add(time.Duration(enemy.RespawnTime) * time.Second)
	if respawnMoment.Before(currentTime) {
		return true
	}

	// Enemy is either not an enemy, or is dead and hasn't respawned
	return false
}

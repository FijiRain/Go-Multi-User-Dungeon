package world

import (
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

	QuestAvailable  string
	QuestOngoing    string
	QuestSubmit     string
	QuestComplete   string

	BoughtItem      string
	SoldItem        string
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

type Encounter struct {
	Enemies         []*NPC
	DestinationID   string
	PlayerDefending bool
}

package world

import (
	"slices"
	"time"
)

type EntityStats struct {
	MaxHP     int
	CurrentHP int
	Attack    int
	Defense   int
}

type NPCDialogue struct {
	Default string

	BoughtItem string
	SoldItem   string
}

type NPC struct {
	ID          string
	Name        string
	Description string
	Behavior    string

	QuestIDs []string
	Dialogue NPCDialogue

	IsBoss bool
	EntityStats

	DropID string

	IsMerchant  bool
	ShopItemIDs []string

	Attackers   []*Player `json:"-"`
	RespawnTime int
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
	killers := slices.Clone(n.Attackers)
	for _, killer := range killers {
		killer.DefeatedEnemies[n.ID] = currentTime
		if n.DropID != "" {
			killer.Inventory[n.DropID]++
		}
	}
	n.Attackers = nil
	// Reset boss
	if n.IsBoss {
		n.CurrentHP = n.MaxHP
	}
}

func (n *NPC) RemoveAttacker(player *Player) {
	if i := slices.Index(n.Attackers, player); i != -1 {
		n.Attackers = slices.Delete(n.Attackers, i, i+1)
	}
	if n.IsBoss && len(n.Attackers) == 0 {
		n.CurrentHP = n.MaxHP
	}
}

package game

import (
	"strings"
	"tap/internal/world"
)

func buildItemInspection(item *world.Item) *world.RFCInspection {
	return &world.RFCInspection{
		TargetType:  "item",
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		ItemDetails: &world.RFCItemDetails{
			Quality:    item.Quality,
			Type:       item.Type,
			Value:      item.Value,
			Obtainable: item.Obtainable,
			Stats: world.RFCItemStats{
				Attack:  item.Attack,
				Defense: item.Defense,
				MaxHP:   item.MaxHP,
				Heal:    item.Heal,
			},
		},
	}
}

func buildNPCInspection(npc *world.NPC) *world.RFCInspection {
	details := &world.RFCNPCDetails{
		Behavior:   npc.Behavior,
		IsBoss:     npc.IsBoss,
		IsMerchant: npc.IsMerchant,
	}
	if !strings.EqualFold(npc.Behavior, "friendly") {
		details.Stats = &world.RFCEntityStats{
			MaxHP:     npc.MaxHP,
			CurrentHP: npc.CurrentHP,
			Attack:    npc.Attack,
			Defense:   npc.Defense,
		}
	}

	return &world.RFCInspection{
		TargetType:  "npc",
		ID:          npc.ID,
		Name:        npc.Name,
		Description: npc.Description,
		NPCDetails:  details,
	}
}

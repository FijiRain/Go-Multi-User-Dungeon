package game

import "tap/internal/world"

func (g *Game) ChangePlayerLocation(player *world.Player, destination *world.Room) {
	player.CurrentRoomID = destination.ID
	if destination.SafeZone {
		player.LastSafeRoomID = destination.ID
	}
	// Track explore quest progress
	for questID := range player.OngoingQuests {
		quest := g.World.Quests[questID]
		if quest.Type == "explore" && quest.Target.ID == destination.ID {
			player.OngoingQuests[questID] = 1
		}
	}
	// Attempt to start encounter if an enemy is in destination room
	NPCs := []*world.NPC{}
	for _, NPCID := range destination.NPCIDs {
		if npc, ok := g.World.NPCs[NPCID]; ok {
			NPCs = append(NPCs, npc)
		}
	}
	g.startEncounter(player, NPCs, "")
}

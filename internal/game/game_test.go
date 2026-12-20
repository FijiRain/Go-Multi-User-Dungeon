package game

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"tap/internal/world"
	"tap/protocol"
	"testing"
	"time"
)

func newTestGame() *Game {
	w := &world.World{
		RoomData: world.RoomData{
			StartRoomID: "room.town",
			Rooms: map[string]*world.Room{
				"room.town": {
					ID:          "room.town",
					Name:        "Main Town",
					Area:        "zone_1",
					Description: "A bustling starting town.",
					SafeZone:    true,
					NPCIDs:      []string{"npc.guide", "npc.shady_merchant"},
					ItemIDs:     []string{"item.sword", "item.potion", "item.statue"},
					Exits: map[string]world.Path{
						"north": {DestinationID: "room.forest", Name: "Forest Trail", Activity: 0.0, Safety: 1.0},
						"east":  {DestinationID: "room.cave", Name: "Cave Mouth", Activity: 0.0, Safety: 1.0},
					},
				},
				"room.forest": {
					ID:          "room.forest",
					Name:        "Dark Forest",
					Area:        "zone_1",
					Description: "Tall trees block the sunlight.",
					SafeZone:    false,
					NPCIDs:      []string{"npc.goblin"},
					ItemIDs:     []string{},
					Exits: map[string]world.Path{
						"south": {DestinationID: "room.town", Name: "Town Road"},
						"north": {DestinationID: "room.village", Name: "Village Path"},
					},
				},
				"room.village": {
					ID:          "room.village",
					Name:        "Quiet Village",
					Area:        "zone_1",
					Description: "A peaceful outpost.",
					SafeZone:    true,
					NPCIDs:      []string{},
					ItemIDs:     []string{},
					Exits: map[string]world.Path{
						"south": {DestinationID: "room.forest", Name: "Forest Edge"},
					},
				},
				"room.cave": {
					ID:          "room.cave",
					Name:        "Boss Cavern",
					Area:        "zone_1",
					Description: "An ominous cavern.",
					SafeZone:    false,
					NPCIDs:      []string{"npc.boss"},
					ItemIDs:     []string{},
					Exits: map[string]world.Path{
						"west": {DestinationID: "room.town", Name: "Cavern Exit"},
					},
				},
			},
		},
		NPCs: map[string]*world.NPC{
			"npc.guide": {
				ID:          "npc.guide",
				Name:        "Town Guide",
				Behavior:    "friendly",
				EntityStats: world.EntityStats{MaxHP: 20, CurrentHP: 20},
				RespawnTime: 0,
			},
			"npc.shady_merchant": {
				ID:          "npc.shady_merchant",
				Name:        "Shady Merchant",
				Behavior:    "neutral",
				EntityStats: world.EntityStats{MaxHP: 10, CurrentHP: 10, Attack: 5, Defense: 0},
				DropID:      "item.potion",
				RespawnTime: 60,
			},
			"npc.goblin": {
				ID:          "npc.goblin",
				Name:        "Goblin",
				Behavior:    "hostile",
				EntityStats: world.EntityStats{MaxHP: 10, CurrentHP: 10, Attack: 6, Defense: 0},
				DropID:      "item.goblin_ear",
				RespawnTime: 60,
			},
			"npc.boss": {
				ID:          "npc.boss",
				Name:        "Ancient Automaton",
				Behavior:    "hostile",
				IsBoss:      true,
				EntityStats: world.EntityStats{MaxHP: 30, CurrentHP: 30, Attack: 15, Defense: 0},
				DropID:      "item.boss_core",
				RespawnTime: 300,
			},
		},
		Items: map[string]*world.Item{
			"item.odd_attire": {
				ID:         "item.odd_attire",
				Name:       "Odd Attire",
				Type:       "armor",
				Obtainable: true,
				ItemStats:  world.ItemStats{Defense: 2},
			},
			"item.sword": {
				ID:         "item.sword",
				Name:       "Iron Shortsword",
				Type:       "weapon",
				Obtainable: true,
				ItemStats:  world.ItemStats{Attack: 10},
			},
			"item.armor": {
				ID:         "item.armor",
				Name:       "Traveler's Tunic",
				Type:       "armor",
				Obtainable: true,
				ItemStats:  world.ItemStats{Defense: 6},
			},
			"item.ring": {
				ID:         "item.ring",
				Name:       "Lion Heart",
				Type:       "trinket",
				Obtainable: true,
				ItemStats:  world.ItemStats{MaxHP: 50},
			},
			"item.potion": {
				ID:         "item.potion",
				Name:       "Minor Healing Potion",
				Type:       "consumable",
				Obtainable: true,
				ItemStats:  world.ItemStats{Heal: 25},
			},
			"item.statue": {
				ID:         "item.statue",
				Name:       "Ancient Monument",
				Type:       "misc",
				Obtainable: false,
			},
			"item.goblin_ear": {
				ID:         "item.goblin_ear",
				Name:       "Goblin Ear",
				Type:       "misc",
				Obtainable: true,
			},
			"item.boss_core": {
				ID:         "item.boss_core",
				Name:       "Automaton Core",
				Type:       "quest",
				Obtainable: true,
			},
		},
	}

	g, err := NewGame(w, "")
	if err != nil {
		panic(err)
	}
	return g
}

func addTestPlayer(t *testing.T, g *Game, id, name, roomID string) *world.Player {
	t.Helper()
	if err := g.JoinPlayer(id, name); err != nil {
		t.Fatalf("JoinPlayer(%q) unexpected error: %v", id, err)
	}
	p := g.Players[id]
	p.CurrentRoomID = roomID
	p.LastSafeRoomID = roomID
	return p
}

func testNPCs(g *Game, ids ...string) []*world.NPC {
	res := make([]*world.NPC, 0, len(ids))
	for _, id := range ids {
		res = append(res, g.World.NPCs[id])
	}
	return res
}

// --- Players & Lookup ---

func TestJoinAndRemovePlayer(t *testing.T) {
	g := newTestGame()

	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	// Base Defense (2) + starting item.odd_attire (2) = 4
	if p.Defense != 4 {
		t.Errorf("expected Defense 4 after JoinPlayer stat calculation, got %d", p.Defense)
	}

	// Duplicate player ID should fail
	if err := g.JoinPlayer("p1", "Alice2"); !errors.Is(err, protocol.ErrNameInUse) {
		t.Errorf("expected ErrNameInUse when joining duplicate player ID, got %v", err)
	}

	// Saved player with invalid room ID should fail without losing saved data
	g.SavedPlayers["p2"] = world.CreatePlayer("p2", "Bob", "room.nowhere")
	if err := g.JoinPlayer("p2", "Bob"); !errors.Is(err, protocol.ErrRoomNotFound) {
		t.Errorf("expected ErrRoomNotFound when joining player in invalid room, got %v", err)
	}
	if _, ok := g.SavedPlayers["p2"]; !ok {
		t.Error("expected saved player p2 to remain in SavedPlayers after ErrRoomNotFound")
	}

	// Removing a player saves them; rejoining restores their state
	p.Balance = 99
	p.CurrentRoomID = "room.village"
	g.RemovePlayer("p1")
	if _, ok := g.Players["p1"]; ok {
		t.Error("expected player p1 to be removed")
	}
	if _, ok := g.SavedPlayers["p1"]; !ok {
		t.Error("expected player p1 to be stored in SavedPlayers")
	}
	if err := g.JoinPlayer("p1", "Alice"); err != nil {
		t.Fatalf("rejoining saved player p1 failed: %v", err)
	}
	if rejoined := g.Players["p1"]; rejoined == nil || rejoined.Balance != 99 || rejoined.CurrentRoomID != "room.village" {
		t.Errorf("expected restored player state, got %+v", rejoined)
	}
	if _, ok := g.SavedPlayers["p1"]; ok {
		t.Error("expected p1 to be removed from SavedPlayers after rejoining")
	}
}

func TestGetLocalPlayers(t *testing.T) {
	g := newTestGame()
	addTestPlayer(t, g, "p1", "Alice", "room.town")
	addTestPlayer(t, g, "p2", "Bob", "room.town")
	addTestPlayer(t, g, "p3", "Cara", "room.forest")

	local := g.GetLocalPlayers("room.town")
	if len(local) != 2 {
		t.Fatalf("expected 2 players in room.town, got %d", len(local))
	}
}

func TestGetPlayerStatus(t *testing.T) {
	tests := []struct {
		hp         int
		wantStatus string
	}{
		{100, "Healthy"},
		{76, "Healthy"},
		{75, "Tired"},
		{51, "Tired"},
		{50, "Injured"},
		{26, "Injured"},
		{25, "Dying"},
		{1, "Dying"},
		{0, "Dead"},
	}

	for _, tc := range tests {
		g := newTestGame()
		p := addTestPlayer(t, g, "p1", "Alice", "room.town")
		p.CurrentHP = tc.hp

		status, err := g.GetPlayerStatus("p1")
		if err != nil {
			t.Fatalf("GetPlayerStatus failed: %v", err)
		}
		if status.Status != tc.wantStatus || status.CurrentHP != tc.hp || status.MaxHP != p.MaxHP {
			t.Errorf("HP=%d: got (%d/%d %q), want (%d/%d %q)",
				tc.hp, status.CurrentHP, status.MaxHP, status.Status, tc.hp, p.MaxHP, tc.wantStatus)
		}
	}

	g := newTestGame()
	if _, err := g.GetPlayerStatus("missing"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound for missing player, got %v", err)
	}
}

func TestGetPlayerStatusInCombat(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.village")

	// No encounter
	status, err := g.GetPlayerStatus("p1")
	if err != nil {
		t.Fatalf("GetPlayerStatus failed: %v", err)
	}
	if status.InCombat {
		t.Errorf("expected InCombat=false with no encounter, got true")
	}

	// Neutral NPC encounter should not report in combat
	if err := g.startEncounter(p, testNPCs(g, "npc.shady_merchant"), ""); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}
	status, err = g.GetPlayerStatus("p1")
	if err != nil {
		t.Fatalf("GetPlayerStatus failed: %v", err)
	}
	if status.InCombat {
		t.Errorf("expected InCombat=false for neutral NPC encounter, got true")
	}

	// Attacking the neutral NPC makes it hostile (give enough HP to survive the hit)
	p.ActiveEncounter.Enemies[0].CurrentHP = 100
	p.ActiveEncounter.Enemies[0].MaxHP = 100
	if _, err := g.SimulatePlayerAttack("p1", "npc.shady_merchant"); err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
	}
	status, err = g.GetPlayerStatus("p1")
	if err != nil {
		t.Fatalf("GetPlayerStatus failed: %v", err)
	}
	if !status.InCombat {
		t.Errorf("expected InCombat=true after provoking neutral NPC, got false")
	}

	// Hostile NPC encounter should report in combat
	p.ActiveEncounter = nil
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), ""); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}
	status, err = g.GetPlayerStatus("p1")
	if err != nil {
		t.Fatalf("GetPlayerStatus failed: %v", err)
	}
	if !status.InCombat {
		t.Errorf("expected InCombat=true for hostile NPC encounter, got false")
	}
}

func TestResolveItemAndNPCReference(t *testing.T) {
	g := newTestGame()

	// resolveItemReference by ID and case-insensitive multi-word name
	if item, ok := g.resolveItemReference("item.potion"); !ok || item.ID != "item.potion" {
		t.Errorf("resolveItemReference by ID: got (%v, %v), want (item.potion, true)", item, ok)
	}
	if item, ok := g.resolveItemReference("minor healing potion"); !ok || item.ID != "item.potion" {
		t.Errorf("resolveItemReference by name: got (%v, %v), want (item.potion, true)", item, ok)
	}
	if _, ok := g.resolveItemReference("nonexistent"); ok {
		t.Error("expected resolveItemReference to return false for unknown item")
	}

	// resolveNPCReference by ID and case-insensitive multi-word name
	if npc, ok := g.resolveNPCReference("npc.shady_merchant"); !ok || npc.ID != "npc.shady_merchant" {
		t.Errorf("resolveNPCReference by ID: got (%v, %v), want (npc.shady_merchant, true)", npc, ok)
	}
	if npc, ok := g.resolveNPCReference("SHADY MERCHANT"); !ok || npc.ID != "npc.shady_merchant" {
		t.Errorf("resolveNPCReference by name: got (%v, %v), want (npc.shady_merchant, true)", npc, ok)
	}
	if _, ok := g.resolveNPCReference("ghost"); ok {
		t.Error("expected resolveNPCReference to return false for unknown NPC")
	}
}

// --- Movement & LOOK ---

func TestMovePlayer(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	// Move by direction (case-insensitive) into room.forest (starts encounter with goblin)
	if _, err := g.MovePlayer("p1", "NORTH"); err != nil {
		t.Fatalf("MovePlayer north failed: %v", err)
	}
	if p.CurrentRoomID != "room.forest" {
		t.Errorf("expected room.forest, got %q", p.CurrentRoomID)
	}
	// Non-safe room should not overwrite LastSafeRoomID
	if p.LastSafeRoomID != "room.town" {
		t.Errorf("expected LastSafeRoomID to stay room.town, got %q", p.LastSafeRoomID)
	}
	// Entering room.forest starts an encounter, so moving is blocked while in combat
	if _, err := g.MovePlayer("p1", "quiet village"); !errors.Is(err, protocol.ErrInCombat) {
		t.Errorf("expected ErrInCombat when moving while in combat, got %v", err)
	}
	if err := g.ResetPlayerCombat("p1"); err != nil {
		t.Fatalf("ResetPlayerCombat failed: %v", err)
	}

	// Move by destination room name into a safe zone
	if _, err := g.MovePlayer("p1", "quiet village"); err != nil {
		t.Fatalf("MovePlayer by room name failed: %v", err)
	}
	if p.CurrentRoomID != "room.village" || p.LastSafeRoomID != "room.village" {
		t.Errorf("expected CurrentRoomID and LastSafeRoomID to be room.village, got (%q, %q)", p.CurrentRoomID, p.LastSafeRoomID)
	}

	// Move by exit path name
	if _, err := g.MovePlayer("p1", "Forest Edge"); err != nil {
		t.Fatalf("MovePlayer by path name failed: %v", err)
	}
	if p.CurrentRoomID != "room.forest" {
		t.Errorf("expected room.forest, got %q", p.CurrentRoomID)
	}
	_ = g.ResetPlayerCombat("p1")

	// Move by destination room ID
	if _, err := g.MovePlayer("p1", "room.town"); err != nil {
		t.Fatalf("MovePlayer by room ID failed: %v", err)
	}
	if p.CurrentRoomID != "room.town" {
		t.Errorf("expected room.town, got %q", p.CurrentRoomID)
	}

	// Invalid exit should fail
	if _, err := g.MovePlayer("p1", "west"); !errors.Is(err, protocol.ErrNoExit) {
		t.Errorf("expected ErrNoExit for invalid exit, got %v", err)
	}
}

func TestGetPlayerRoomInfo(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	info, err := g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "Town Guide") || !slices.Contains(info.NPCs, "Shady Merchant") {
		t.Errorf("expected both friendly and living neutral NPCs, got %v", info.NPCs)
	}

	// Mutating returned Items slice must not mutate the room's slice
	info.Items[0] = "tampered"
	if g.World.Rooms["room.town"].ItemIDs[0] == "tampered" {
		t.Error("GetPlayerRoomInfo returned uncloned room.ItemIDs slice")
	}

	// Defeated neutral NPC should be hidden while on respawn cooldown, while friendly stays visible
	p.DefeatedEnemies["npc.shady_merchant"] = time.Now()
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if slices.Contains(info.NPCs, "Shady Merchant") {
		t.Error("expected defeated neutral NPC to be hidden during respawn cooldown")
	}
	if !slices.Contains(info.NPCs, "Town Guide") {
		t.Error("expected friendly NPC to remain visible")
	}

	// Once RespawnTime has elapsed, the NPC should appear again
	p.DefeatedEnemies["npc.shady_merchant"] = time.Now().Add(-61 * time.Second)
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "Shady Merchant") {
		t.Error("expected neutral NPC to reappear after RespawnTime elapsed")
	}

	// Road ambush enemy should appear in LOOK even if that enemy ID is on room cooldown
	p.DefeatedEnemies["npc.goblin"] = time.Now()
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), "room.forest"); err != nil {
		t.Fatalf("startEncounter road ambush failed: %v", err)
	}
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "Goblin") {
		t.Errorf("expected road ambush enemy Goblin to appear in LOOK, got %v", info.NPCs)
	}

	// Room fight enemy must not be listed twice
	p.ActiveEncounter = nil
	p.CurrentRoomID = "room.forest"
	delete(p.DefeatedEnemies, "npc.goblin")
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), ""); err != nil {
		t.Fatalf("startEncounter room fight failed: %v", err)
	}
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	count := 0
	for _, name := range info.NPCs {
		if name == "Goblin" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected Goblin to appear exactly once, got %d in %v", count, info.NPCs)
	}

	// Multi-enemy road ambush should include every ambush enemy
	p.ActiveEncounter = nil
	p.CurrentRoomID = "room.town"
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin", "npc.goblin", "npc.goblin"), "room.forest"); err != nil {
		t.Fatalf("startEncounter multi-enemy road ambush failed: %v", err)
	}
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	count = 0
	for _, name := range info.NPCs {
		if name == "Goblin" {
			count++
		}
	}
	if count != 3 {
		t.Errorf("expected 3 Goblins in multi-enemy ambush, got %d in %v", count, info.NPCs)
	}
}

// --- Inventory, Equipment & Consumables ---

func TestTakeDropAndListInventory(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	// Unobtainable item should fail
	if _, err := g.TakeItem("p1", "item.statue"); err == nil {
		t.Error("expected error taking unobtainable item")
	}

	// Take valid items
	if name, err := g.TakeItem("p1", "item.sword"); err != nil || name != "Iron Shortsword" {
		t.Fatalf("TakeItem sword failed: name=%q err=%v", name, err)
	}
	if name, err := g.TakeItem("p1", "item.potion"); err != nil || name != "Minor Healing Potion" {
		t.Fatalf("TakeItem potion failed: name=%q err=%v", name, err)
	}
	if slices.Contains(g.World.Rooms["room.town"].ItemIDs, "item.sword") {
		t.Error("expected item.sword to be removed from room")
	}

	// Stack another potion and verify sorted ListInventory
	p.Inventory["item.potion"]++
	inv, err := g.ListInventory("p1")
	if err != nil {
		t.Fatalf("ListInventory failed: %v", err)
	}
	want := []string{"Iron Shortsword", "Minor Healing Potion", "Minor Healing Potion"}
	if !slices.Equal(inv, want) {
		t.Errorf("ListInventory got %v, want %v", inv, want)
	}

	// Drop sword back into room
	if name, err := g.DropItem("p1", "item.sword"); err != nil || name != "Iron Shortsword" {
		t.Fatalf("DropItem failed: name=%q err=%v", name, err)
	}
	if _, exists := p.Inventory["item.sword"]; exists {
		t.Error("expected item.sword key to be deleted from inventory after dropping last copy")
	}
	if !slices.Contains(g.World.Rooms["room.town"].ItemIDs, "item.sword") {
		t.Error("expected item.sword to be back in room.town")
	}
	if _, err := g.DropItem("p1", "item.sword"); err == nil {
		t.Error("expected error dropping item player no longer owns")
	}
}

func TestConcurrentTakeItem(t *testing.T) {
	g := newTestGame()
	const numPlayers = 20
	for i := range numPlayers {
		id := string(rune('a' + i))
		addTestPlayer(t, g, id, id, "room.town")
	}

	var successes atomic.Int32
	var wg sync.WaitGroup
	wg.Add(numPlayers)

	for i := range numPlayers {
		id := string(rune('a' + i))
		go func(playerID string) {
			defer wg.Done()
			if _, err := g.TakeItem(playerID, "item.sword"); err == nil {
				successes.Add(1)
			}
		}(id)
	}
	wg.Wait()

	if successes.Load() != 1 {
		t.Fatalf("expected exactly 1 player to take item.sword, got %d", successes.Load())
	}
}

func TestEquipAndUnequipItem(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p.Inventory["item.sword"] = 1
	p.Inventory["item.armor"] = 1
	p.Inventory["item.ring"] = 1
	p.Inventory["item.potion"] = 1

	// Equip weapon, armor (swapping out odd_attire), and trinket
	if name, err := g.EquipItem("p1", "item.sword"); err != nil || name != "Iron Shortsword" {
		t.Fatalf("EquipItem sword failed: name=%q err=%v", name, err)
	}
	if name, err := g.EquipItem("p1", "item.armor"); err != nil || name != "Traveler's Tunic" {
		t.Fatalf("EquipItem armor failed: name=%q err=%v", name, err)
	}
	if name, err := g.EquipItem("p1", "item.ring"); err != nil || name != "Lion Heart" {
		t.Fatalf("EquipItem ring failed: name=%q err=%v", name, err)
	}

	if p.Attack != 15 || p.Defense != 8 || p.MaxHP != 150 {
		t.Errorf("unexpected stats after equipping: Atk=%d Def=%d MaxHP=%d (want 15, 8, 150)",
			p.Attack, p.Defense, p.MaxHP)
	}
	if p.Inventory["item.odd_attire"] != 1 {
		t.Error("expected previous armor item.odd_attire to return to inventory")
	}

	// Non-equippable item should fail
	if _, err := g.EquipItem("p1", "item.potion"); err == nil {
		t.Error("expected error equipping consumable item")
	}

	// Unequip weapon by slot name
	if name, err := g.UnequipItem("p1", "weapon"); err != nil || name != "Iron Shortsword" {
		t.Fatalf("UnequipItem weapon failed: name=%q err=%v", name, err)
	}
	if p.Weapon != "" || p.Attack != 5 || p.Inventory["item.sword"] != 1 {
		t.Errorf("unexpected state after unequipping weapon: Weapon=%q Atk=%d InvCount=%d",
			p.Weapon, p.Attack, p.Inventory["item.sword"])
	}

	// Unequip trinket by item ID and verify CurrentHP is capped to new MaxHP
	p.CurrentHP = 140
	if name, err := g.UnequipItem("p1", "item.ring"); err != nil || name != "Lion Heart" {
		t.Fatalf("UnequipItem ring failed: name=%q err=%v", name, err)
	}
	if p.MaxHP != 100 || p.CurrentHP != 100 {
		t.Errorf("expected HP to be capped at 100/100 after unequipping +MaxHP trinket, got %d/%d",
			p.CurrentHP, p.MaxHP)
	}
}

func TestUseItem(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p.Inventory["item.potion"] = 1
	p.Inventory["item.sword"] = 1
	p.CurrentHP = 85

	if _, err := g.UseItem("p1", "item.sword"); err == nil {
		t.Error("expected error using non-consumable item")
	}

	useLog, err := g.UseItem("p1", "item.potion")
	if err != nil {
		t.Fatalf("UseItem potion failed: %v", err)
	}
	if useLog.ItemID != "Minor Healing Potion" || useLog.Effect != 15 {
		t.Errorf("unexpected RFCItemUse: got %+v, want ItemID=\"Minor Healing Potion\" Effect=15", useLog)
	}
	// 85 + 25 should cap at MaxHP (100)
	if p.CurrentHP != 100 {
		t.Errorf("expected CurrentHP capped at 100, got %d", p.CurrentHP)
	}
	if p.Inventory["item.potion"] != 0 {
		t.Error("expected potion to be consumed from inventory")
	}
}

// --- Combat & Encounters ---

func TestCalculateDamage(t *testing.T) {
	attacker := world.EntityStats{Attack: 20}
	defender := world.EntityStats{Defense: 20}

	for range 100 {
		dmg := calculateDamage(attacker, defender)
		// Base attack 20 +/- 20% = [16, 24]; scaled by 20/(20+20) = 0.5 -> [8, 12]
		if dmg < 8 || dmg > 12 {
			t.Fatalf("CalculateDamage out of expected range [8, 12]: got %d", dmg)
		}
	}

	// Minimum damage is always at least 1
	if dmg := calculateDamage(world.EntityStats{Attack: 1}, world.EntityStats{Defense: 500}); dmg != 1 {
		t.Errorf("expected minimum damage 1, got %d", dmg)
	}
}

func TestStartEncounterValidation(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	if err := g.startEncounter(p, []*world.NPC{}, ""); !errors.Is(err, protocol.ErrNoEnemyPresent) {
		t.Errorf("expected ErrNoEnemyPresent for empty enemy list, got %v", err)
	}
	if err := g.startEncounter(p, testNPCs(g, "npc.guide"), ""); !errors.Is(err, protocol.ErrNoEnemyPresent) {
		t.Errorf("expected ErrNoEnemyPresent when only friendly NPCs are passed, got %v", err)
	}

	// Dead room enemy on cooldown cannot start a room encounter
	p.DefeatedEnemies["npc.goblin"] = time.Now()
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), ""); !errors.Is(err, protocol.ErrNoEnemyPresent) {
		t.Errorf("expected ErrNoEnemyPresent starting room encounter with dead enemy on cooldown, got %v", err)
	}

	// Same enemy ID CAN start a road ambush (destination != "")
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), "room.forest"); err != nil {
		t.Fatalf("expected road ambush to succeed despite room cooldown, got: %v", err)
	}

	// Already in combat should fail
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), ""); !errors.Is(err, protocol.ErrAlreadyInCombat) {
		t.Errorf("expected ErrAlreadyInCombat starting second encounter while already in combat, got %v", err)
	}
}

func TestStartEncounterCloningVsBoss(t *testing.T) {
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.forest")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.forest")

	// Regular mobs must be cloned independently per player
	if err := g.startEncounter(p1, testNPCs(g, "npc.goblin"), ""); err != nil {
		t.Fatalf("p1 startEncounter failed: %v", err)
	}
	if err := g.startEncounter(p2, testNPCs(g, "npc.goblin"), ""); err != nil {
		t.Fatalf("p2 startEncounter failed: %v", err)
	}
	e1 := p1.ActiveEncounter.Enemies[0]
	e2 := p2.ActiveEncounter.Enemies[0]
	if e1 == e2 || e1 == g.World.NPCs["npc.goblin"] {
		t.Fatal("expected regular enemies to be distinct clones, not shared pointers")
	}
	if !slices.Contains(e1.Attackers, p1) || slices.Contains(e1.Attackers, p2) {
		t.Error("expected p1's cloned goblin to only track p1 in Attackers")
	}

	// Bosses must share the same world pointer across players
	p1.ActiveEncounter = nil
	p2.ActiveEncounter = nil
	if err := g.startEncounter(p1, testNPCs(g, "npc.boss"), ""); err != nil {
		t.Fatalf("p1 startEncounter boss failed: %v", err)
	}
	if err := g.startEncounter(p2, testNPCs(g, "npc.boss"), ""); err != nil {
		t.Fatalf("p2 startEncounter boss failed: %v", err)
	}
	b1 := p1.ActiveEncounter.Enemies[0]
	b2 := p2.ActiveEncounter.Enemies[0]
	if b1 != b2 || b1 != g.World.NPCs["npc.boss"] {
		t.Fatal("expected boss to be the shared world NPC pointer")
	}
	if len(b1.Attackers) != 2 {
		t.Errorf("expected 2 attackers on shared boss, got %d", len(b1.Attackers))
	}
}

func TestSimulatePlayerAttack_NeutralAndKillLoot(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p.Attack = 5 // Small hit first so neutral NPC survives 1 hit

	if err := g.startEncounter(p, testNPCs(g, "npc.shady_merchant"), ""); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}
	clone := p.ActiveEncounter.Enemies[0]

	firstLog, err := g.SimulatePlayerAttack("p1", "npc.shady_merchant")
	if err != nil {
		t.Fatalf("first attack failed: %v", err)
	}
	if firstLog.Loot != "" {
		t.Errorf("expected empty Loot on non-lethal hit, got %q", firstLog.Loot)
	}
	if clone.Behavior != "hostile" {
		t.Errorf("expected neutral clone to turn hostile after taking damage, got %q", clone.Behavior)
	}
	if g.World.NPCs["npc.shady_merchant"].Behavior != "neutral" {
		t.Error("expected world template NPC behavior to remain neutral")
	}

	// Finish off the enemy
	p.Attack = 50
	killLog, err := g.SimulatePlayerAttack("p1", "npc.shady_merchant")
	if err != nil {
		t.Fatalf("killing attack failed: %v", err)
	}
	if killLog.Loot != "Minor Healing Potion" {
		t.Errorf("expected Loot %q on kill, got %q", "Minor Healing Potion", killLog.Loot)
	}
	if p.ActiveEncounter != nil {
		t.Error("expected ActiveEncounter to be nil after killing last enemy")
	}
	if p.Inventory["item.potion"] != 1 {
		t.Errorf("expected DropID item.potion in inventory, got count %d", p.Inventory["item.potion"])
	}
	if p.DefeatedEnemies["npc.shady_merchant"].IsZero() {
		t.Error("expected npc.shady_merchant to be recorded in DefeatedEnemies")
	}
}

func TestSimulatePlayerAttack_RoadAmbushVictory(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.forest")
	p.Attack = 50

	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), "room.village"); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}
	if _, err := g.SimulatePlayerAttack("p1", "npc.goblin"); err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
	}
	if p.ActiveEncounter != nil {
		t.Error("expected encounter to end after defeating ambush enemy")
	}
	if p.CurrentRoomID != "room.village" || p.LastSafeRoomID != "room.village" {
		t.Errorf("expected player moved to safe room.village, got Current=%q LastSafe=%q",
			p.CurrentRoomID, p.LastSafeRoomID)
	}
}

func TestSimulatePlayerAttack_SharedBossKill(t *testing.T) {
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.cave")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.cave")
	p1.Attack = 100

	if err := g.startEncounter(p1, testNPCs(g, "npc.boss"), ""); err != nil {
		t.Fatalf("p1 startEncounter failed: %v", err)
	}
	if err := g.startEncounter(p2, testNPCs(g, "npc.boss"), ""); err != nil {
		t.Fatalf("p2 startEncounter failed: %v", err)
	}
	boss := g.World.NPCs["npc.boss"]

	log, err := g.SimulatePlayerAttack("p1", "npc.boss")
	if err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
	}
	if log.TargetHP != 0 || log.DamageDealt != boss.MaxHP || !log.TargetKilled {
		t.Errorf("unexpected boss kill log: %+v", log)
	}
	if boss.CurrentHP != boss.MaxHP {
		t.Errorf("expected boss CurrentHP to reset to MaxHP (%d), got %d", boss.MaxHP, boss.CurrentHP)
	}

	for _, p := range []*world.Player{p1, p2} {
		if p.ActiveEncounter != nil {
			t.Errorf("expected %s ActiveEncounter to be nil after boss death", p.ID)
		}
		if p.Inventory["item.boss_core"] != 1 {
			t.Errorf("expected %s to receive boss DropID item.boss_core", p.ID)
		}
		if p.DefeatedEnemies["npc.boss"].IsZero() {
			t.Errorf("expected %s DefeatedEnemies to record npc.boss", p.ID)
		}
	}
	if len(boss.Attackers) != 0 {
		t.Errorf("expected boss.Attackers to be cleared after death, got %d", len(boss.Attackers))
	}
}

func TestRunEnemyTurn_PlayerDeathAndRespawn(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	if _, err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer failed: %v", err)
	}
	p.CurrentHP = 1

	// MovePlayer into room.forest automatically starts the encounter with npc.goblin
	if p.ActiveEncounter == nil {
		t.Fatal("expected MovePlayer into room.forest to start an encounter")
	}
	goblin := p.ActiveEncounter.Enemies[0]

	if !g.runEnemyTurn(p) {
		t.Error("expected runEnemyTurn to report player death")
	}
	if p.ActiveEncounter != nil {
		t.Error("expected ActiveEncounter to be nil after player death")
	}
	if p.CurrentRoomID != "room.town" {
		t.Errorf("expected player to respawn at LastSafeRoomID room.town, got %q", p.CurrentRoomID)
	}
	if p.CurrentHP != p.MaxHP/2 {
		t.Errorf("expected respawn HP %d, got %d", p.MaxHP/2, p.CurrentHP)
	}
	if slices.Contains(goblin.Attackers, p) {
		t.Error("expected dead player to be removed from enemy.Attackers")
	}
}

func TestApplyPlayerBlock_HalvesDamageAndResets(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.cave")
	p.Defense = 0

	// Validation errors when missing or not in combat
	if _, err := g.ApplyPlayerBlock("missing"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound blocking for missing player, got %v", err)
	}
	if _, err := g.ApplyPlayerBlock("p1"); !errors.Is(err, protocol.ErrNotInCombat) {
		t.Errorf("expected ErrNotInCombat blocking while not in combat, got %v", err)
	}

	if err := g.startEncounter(p, testNPCs(g, "npc.boss"), ""); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}

	// Boss has Attack 15 (+/- 3 -> [12, 18]); ApplyPlayerBlock triggers runEnemyTurn automatically -> blocked damage in [6, 9]
	hpBefore := p.CurrentHP
	log, err := g.ApplyPlayerBlock("p1")
	if err != nil {
		t.Fatalf("ApplyPlayerBlock failed: %v", err)
	}
	blockedDmg := hpBefore - p.CurrentHP
	if blockedDmg < 6 || blockedDmg > 9 {
		t.Errorf("expected blocked damage in [6, 9], got %d", blockedDmg)
	}
	if log.CombatStatus != "ongoing" || log.DamageReceived != blockedDmg || log.PlayerHP != p.CurrentHP {
		t.Errorf("unexpected block combat log: %+v", log)
	}
	if p.ActiveEncounter.PlayerDefending {
		t.Error("expected PlayerDefending to reset to false after ApplyPlayerBlock enemy turn")
	}

	// Next enemy turn without blocking should deal full damage in [12, 18]
	hpBefore = p.CurrentHP
	if g.runEnemyTurn(p) {
		t.Error("expected player to survive second runEnemyTurn")
	}
	unblockedDmg := hpBefore - p.CurrentHP
	if unblockedDmg < 12 || unblockedDmg > 18 {
		t.Errorf("expected unblocked damage in [12, 18], got %d", unblockedDmg)
	}

	// Blocking a 1-damage hit still deals at least 1 damage
	p.Defense = 500
	hpBefore = p.CurrentHP
	if _, err := g.ApplyPlayerBlock("p1"); err != nil {
		t.Fatalf("ApplyPlayerBlock failed: %v", err)
	}
	if hpBefore-p.CurrentHP != 1 {
		t.Errorf("expected minimum blocked damage of 1, got %d", hpBefore-p.CurrentHP)
	}
}

func TestRunEnemyTurn_MultiEnemyAndMidTurnDeath(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	if _, err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer failed: %v", err)
	}
	_ = g.ResetPlayerCombat("p1")
	p.Defense = 0

	if err := g.startEncounter(p, testNPCs(g, "npc.goblin", "npc.goblin"), ""); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}

	// Both goblins (Attack 6 +/- 1 -> [5, 7] each) should attack when player survives
	hpBefore := p.CurrentHP
	if g.runEnemyTurn(p) {
		t.Error("expected player to survive 2 goblin attacks")
	}
	dmg := hpBefore - p.CurrentHP
	if dmg < 10 || dmg > 14 {
		t.Errorf("expected combined damage from 2 goblins in [10, 14], got %d", dmg)
	}

	// Dying on the first goblin's attack should stop the loop cleanly with no error
	p.CurrentHP = 1
	if !g.runEnemyTurn(p) {
		t.Error("expected runEnemyTurn to report player death mid-turn")
	}
	if p.ActiveEncounter != nil {
		t.Error("expected ActiveEncounter to be nil after player death")
	}
	if p.CurrentRoomID != "room.town" || p.CurrentHP != p.MaxHP/2 {
		t.Errorf("expected respawn at room.town with %d HP, got %q with %d HP",
			p.MaxHP/2, p.CurrentRoomID, p.CurrentHP)
	}
}

func TestRespawnAtNewSafeZone(t *testing.T) {
	t.Log("Check that a killed player respawns at the most recently visited safe zone rather than the start room")
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	// Travel town (safe) -> forest (unsafe) -> village (safe) -> forest (unsafe)
	for _, dir := range []string{"north", "north", "south"} {
		if _, err := g.MovePlayer("p1", dir); err != nil {
			t.Fatalf("MovePlayer(%q) failed: %v", dir, err)
		}
		if p.ActiveEncounter != nil && dir != "south" {
			_ = g.ResetPlayerCombat("p1")
		}
	}
	if p.CurrentRoomID != "room.forest" || p.LastSafeRoomID != "room.village" {
		t.Fatalf("unexpected pre-death state: Current=%q LastSafe=%q", p.CurrentRoomID, p.LastSafeRoomID)
	}

	p.CurrentHP = 1
	if !g.runEnemyTurn(p) {
		t.Error("expected runEnemyTurn to report player death")
	}

	if p.CurrentRoomID != "room.village" {
		t.Errorf("expected player to respawn at last safe room room.village, got %q", p.CurrentRoomID)
	}
	if p.LastSafeRoomID != "room.village" {
		t.Errorf("expected LastSafeRoomID to remain room.village, got %q", p.LastSafeRoomID)
	}
	if p.CurrentHP != p.MaxHP/2 {
		t.Errorf("expected respawn HP %d, got %d", p.MaxHP/2, p.CurrentHP)
	}
	if p.ActiveEncounter != nil {
		t.Error("expected ActiveEncounter to be nil after death")
	}
	info, err := g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if info.Room.ID != "room.village" {
		t.Errorf("expected LOOK room to be room.village after respawn, got %q", info.Room.ID)
	}
}

func TestRespawnAfterReturningToSafeZone(t *testing.T) {
	t.Log("Check that returning to an earlier safe zone updates the player's respawn location")
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	// Visit village (safe), then return to town (safe), then enter cave (unsafe)
	for _, dir := range []string{"north", "north", "south", "south", "east"} {
		if _, err := g.MovePlayer("p1", dir); err != nil {
			t.Fatalf("MovePlayer(%q) failed: %v", dir, err)
		}
		if p.ActiveEncounter != nil && dir != "east" {
			_ = g.ResetPlayerCombat("p1")
		}
	}
	if p.CurrentRoomID != "room.cave" || p.LastSafeRoomID != "room.town" {
		t.Fatalf("unexpected pre-death state: Current=%q LastSafe=%q", p.CurrentRoomID, p.LastSafeRoomID)
	}

	p.CurrentHP = 1
	if !g.runEnemyTurn(p) {
		t.Error("expected runEnemyTurn to report player death")
	}

	if p.CurrentRoomID != "room.town" {
		t.Errorf("expected player to respawn at room.town, got %q", p.CurrentRoomID)
	}
	if p.LastSafeRoomID != "room.town" {
		t.Errorf("expected LastSafeRoomID to remain room.town, got %q", p.LastSafeRoomID)
	}
}

func TestRespawnAfterRoadAmbushDeath(t *testing.T) {
	t.Log("Check that dying in a road ambush respawns the player at their last safe zone instead of the ambush destination")
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	if _, err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer north failed: %v", err)
	}
	_ = g.ResetPlayerCombat("p1")
	p.CurrentHP = 1

	// Ambushed on the road to safe room.village
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), "room.village"); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}
	if !g.runEnemyTurn(p) {
		t.Error("expected runEnemyTurn to report player death")
	}

	if p.CurrentRoomID != "room.town" {
		t.Errorf("expected player to respawn at last safe room room.town, got %q", p.CurrentRoomID)
	}
	if p.LastSafeRoomID != "room.town" {
		t.Errorf("expected LastSafeRoomID to stay room.town, got %q", p.LastSafeRoomID)
	}
	if p.ActiveEncounter != nil {
		t.Error("expected ActiveEncounter to be nil after death")
	}
}

// --- Multiplayer Edge Cases ---

func TestMultiplayer_PerPlayerMobIsolation(t *testing.T) {
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.forest")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.forest")
	p1.Attack = 50

	// Player 1 kills the room's goblin
	if err := g.startEncounter(p1, testNPCs(g, "npc.goblin"), ""); err != nil {
		t.Fatalf("p1 startEncounter failed: %v", err)
	}
	if _, err := g.SimulatePlayerAttack("p1", "npc.goblin"); err != nil {
		t.Fatalf("p1 SimulatePlayerAttack failed: %v", err)
	}

	// Player 1 should no longer see the goblin in LOOK
	info1, err := g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("p1 GetPlayerRoomInfo failed: %v", err)
	}
	if slices.Contains(info1.NPCs, "Goblin") {
		t.Error("expected Goblin to be hidden from p1 after p1 killed it")
	}

	// Player 2 should still see the goblin and be able to fight a fresh full-HP copy
	info2, err := g.GetPlayerRoomInfo("p2")
	if err != nil {
		t.Fatalf("p2 GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info2.NPCs, "Goblin") {
		t.Error("expected Goblin to remain visible to p2")
	}
	if err := g.startEncounter(p2, testNPCs(g, "npc.goblin"), ""); err != nil {
		t.Fatalf("p2 startEncounter failed: %v", err)
	}
	if p2.ActiveEncounter.Enemies[0].CurrentHP != g.World.NPCs["npc.goblin"].MaxHP {
		t.Errorf("expected p2's goblin to spawn with full HP %d, got %d",
			g.World.NPCs["npc.goblin"].MaxHP, p2.ActiveEncounter.Enemies[0].CurrentHP)
	}
}

func TestMultiplayer_BossFightAttackerDiesMidFight(t *testing.T) {
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.cave")

	if _, err := g.MovePlayer("p1", "east"); err != nil {
		t.Fatalf("p1 MovePlayer to cave failed: %v", err)
	}
	p1.CurrentHP = 1
	p2.Attack = 100

	// p1 already engaged the boss upon entering room.cave; p2 engages the shared boss too
	if err := g.startEncounter(p2, testNPCs(g, "npc.boss"), ""); err != nil {
		t.Fatalf("p2 startEncounter failed: %v", err)
	}

	// Player 1 dies, respawns in town, and enters a different fight
	if !g.runEnemyTurn(p1) {
		t.Error("expected runEnemyTurn on p1 to report player death")
	}
	if err := g.startEncounter(p1, testNPCs(g, "npc.shady_merchant"), ""); err != nil {
		t.Fatalf("p1 startEncounter shady_merchant failed: %v", err)
	}

	// Player 2 finishes the boss
	if _, err := g.SimulatePlayerAttack("p2", "npc.boss"); err != nil {
		t.Fatalf("p2 SimulatePlayerAttack failed: %v", err)
	}

	// Player 2 gets loot and exits combat
	if p2.ActiveEncounter != nil {
		t.Error("expected p2 ActiveEncounter to be nil after killing boss")
	}
	if p2.Inventory["item.boss_core"] != 1 {
		t.Errorf("expected p2 to receive item.boss_core, got %d", p2.Inventory["item.boss_core"])
	}

	// Player 1 did not receive boss loot and their new fight is intact
	if p1.Inventory["item.boss_core"] != 0 {
		t.Errorf("expected dead/respawned p1 not to receive boss loot, got %d", p1.Inventory["item.boss_core"])
	}
	if p1.ActiveEncounter == nil || len(p1.ActiveEncounter.Enemies) != 1 || p1.ActiveEncounter.Enemies[0].ID != "npc.shady_merchant" {
		t.Error("expected p1's new encounter with npc.shady_merchant to remain untouched")
	}
	if len(g.World.NPCs["npc.boss"].Attackers) != 0 {
		t.Error("expected boss.Attackers to be cleared after death")
	}
}

func TestMultiplayer_ConcurrentSharedBossFight(t *testing.T) {
	g := newTestGame()
	const numPlayers = 5
	players := make([]*world.Player, numPlayers)

	for i := range numPlayers {
		id := string(rune('a' + i))
		p := addTestPlayer(t, g, id, id, "room.cave")
		p.Attack = 10
		players[i] = p
		if err := g.startEncounter(p, testNPCs(g, "npc.boss"), ""); err != nil {
			t.Fatalf("startEncounter(%q) failed: %v", id, err)
		}
	}

	var wg sync.WaitGroup
	wg.Add(numPlayers)
	for i := range numPlayers {
		id := string(rune('a' + i))
		go func(playerID string) {
			defer wg.Done()
			for {
				if _, err := g.SimulatePlayerAttack(playerID, "npc.boss"); err != nil {
					return
				}
			}
		}(id)
	}
	wg.Wait()

	boss := g.World.NPCs["npc.boss"]
	if boss.CurrentHP != boss.MaxHP {
		t.Errorf("expected boss HP to reset to MaxHP (%d), got %d", boss.MaxHP, boss.CurrentHP)
	}
	if len(boss.Attackers) != 0 {
		t.Errorf("expected boss.Attackers to be empty, got %d", len(boss.Attackers))
	}
	for _, p := range players {
		if p.ActiveEncounter != nil {
			t.Errorf("expected %s ActiveEncounter to be nil", p.ID)
		}
		if p.Inventory["item.boss_core"] != 1 {
			t.Errorf("expected %s to receive exactly 1 item.boss_core, got %d", p.ID, p.Inventory["item.boss_core"])
		}
		if p.DefeatedEnemies["npc.boss"].IsZero() {
			t.Errorf("expected %s DefeatedEnemies to record npc.boss", p.ID)
		}
	}
}

func TestMultiplayer_ConcurrentTakeDropAndLook(t *testing.T) {
	g := newTestGame()
	addTestPlayer(t, g, "p1", "Alice", "room.town")
	addTestPlayer(t, g, "p2", "Bob", "room.town")

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for range 50 {
			if _, err := g.TakeItem("p1", "item.sword"); err == nil {
				_, _ = g.DropItem("p1", "item.sword")
			}
		}
	}()

	go func() {
		defer wg.Done()
		for range 50 {
			info, err := g.GetPlayerRoomInfo("p2")
			if err != nil {
				t.Errorf("GetPlayerRoomInfo failed: %v", err)
				return
			}
			// Read every item in the returned slice to catch any data race under -race
			for _, itemID := range info.Items {
				_ = len(itemID)
			}
		}
	}()

	wg.Wait()
}

func TestMultiplayer_MovementVisibility(t *testing.T) {
	g := newTestGame()
	addTestPlayer(t, g, "p1", "Alice", "room.town")
	addTestPlayer(t, g, "p2", "Bob", "room.town")

	// Both players visible in room.town initially
	info, err := g.GetPlayerRoomInfo("p2")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.Players, "Alice") || !slices.Contains(info.Players, "Bob") {
		t.Fatalf("expected Alice and Bob in room.town, got %v", info.Players)
	}

	// Alice moves north to room.forest
	if _, err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer failed: %v", err)
	}

	infoTown, err := g.GetPlayerRoomInfo("p2")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if slices.Contains(infoTown.Players, "Alice") {
		t.Errorf("expected Alice to no longer appear in room.town, got %v", infoTown.Players)
	}

	infoForest, err := g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(infoForest.Players, "Alice") || slices.Contains(infoForest.Players, "Bob") {
		t.Errorf("expected only Alice in room.forest, got %v", infoForest.Players)
	}
}

func TestEnemyRespawnAndLook(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.forest")
	p.Attack = 50

	// 1. Before killing: goblin is visible in LOOK
	info, err := g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "Goblin") {
		t.Fatal("expected Goblin to be visible before killing it")
	}

	// 2. Kill the goblin through normal combat
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), ""); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}
	if _, err := g.SimulatePlayerAttack("p1", "npc.goblin"); err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
	}

	// 3. Immediately after death: hidden in LOOK and cannot be re-engaged
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if slices.Contains(info.NPCs, "Goblin") {
		t.Error("expected Goblin to be hidden immediately after death")
	}
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), ""); !errors.Is(err, protocol.ErrNoEnemyPresent) {
		t.Errorf("expected ErrNoEnemyPresent while npc.goblin is on respawn cooldown, got %v", err)
	}

	// 4. Just before RespawnTime (60s) expires: still hidden and still blocked
	p.DefeatedEnemies["npc.goblin"] = time.Now().Add(-59 * time.Second)
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if slices.Contains(info.NPCs, "Goblin") {
		t.Error("expected Goblin to still be hidden at 59s of a 60s respawn timer")
	}
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), ""); !errors.Is(err, protocol.ErrNoEnemyPresent) {
		t.Errorf("expected ErrNoEnemyPresent at 59s of a 60s respawn timer, got %v", err)
	}

	// 5. After RespawnTime (60s) expires: visible in LOOK and can be fought again at full HP
	p.DefeatedEnemies["npc.goblin"] = time.Now().Add(-61 * time.Second)
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "Goblin") {
		t.Error("expected Goblin to reappear in LOOK after 60s respawn timer elapsed")
	}
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin"), ""); err != nil {
		t.Fatalf("expected startEncounter to succeed after respawn, got: %v", err)
	}
	if p.ActiveEncounter.Enemies[0].CurrentHP != g.World.NPCs["npc.goblin"].MaxHP {
		t.Errorf("expected respawned goblin to have full HP %d, got %d",
			g.World.NPCs["npc.goblin"].MaxHP, p.ActiveEncounter.Enemies[0].CurrentHP)
	}
}

func TestGroupSharedEncounter(t *testing.T) {
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.town")
	p3 := addTestPlayer(t, g, "p3", "Solo", "room.town")

	if name, err := g.CreateGroup("p1", "MyParty"); err != nil || name != "MyParty" {
		t.Fatalf("CreateGroup failed: name=%q err=%v", name, err)
	}
	if err := g.InviteToGroup("p1", "p2"); err != nil {
		t.Fatalf("InviteToGroup failed: %v", err)
	}
	if name, err := g.JoinGroup("p2", "myparty"); err != nil || name != "MyParty" {
		t.Fatalf("JoinGroup failed: name=%q err=%v", name, err)
	}

	// p2 recently defeated the goblin, so it's on p2's personal respawn cooldown
	p2.DefeatedEnemies["npc.goblin"] = time.Now()

	// p1 enters the forest and starts an encounter with a cloned goblin
	if _, err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("p1 MovePlayer failed: %v", err)
	}
	if p1.ActiveEncounter == nil || len(p1.ActiveEncounter.Enemies) != 1 {
		t.Fatalf("expected p1 to have 1 enemy in encounter")
	}

	// p2 enters the forest and should join p1's active goblin encounter despite respawn cooldown
	if _, err := g.MovePlayer("p2", "north"); err != nil {
		t.Fatalf("p2 MovePlayer failed: %v", err)
	}
	if p2.ActiveEncounter == nil || len(p2.ActiveEncounter.Enemies) != 1 {
		t.Fatalf("expected p2 to join p1's encounter")
	}
	if p1.ActiveEncounter.Enemies[0] != p2.ActiveEncounter.Enemies[0] {
		t.Fatal("expected group members in the same room to share the same cloned enemy pointer")
	}
	if len(p1.ActiveEncounter.Enemies[0].Attackers) != 2 {
		t.Fatalf("expected 2 attackers on shared enemy, got %d", len(p1.ActiveEncounter.Enemies[0].Attackers))
	}

	// Solo player p3 enters the same room and must get an independent clone
	if _, err := g.MovePlayer("p3", "north"); err != nil {
		t.Fatalf("p3 MovePlayer failed: %v", err)
	}
	if p3.ActiveEncounter.Enemies[0] == p1.ActiveEncounter.Enemies[0] {
		t.Fatal("expected non-grouped player to receive an independent enemy clone")
	}

	// p1 kills the shared goblin -> both p1 and p2 exit combat and get the drop
	p1.Attack = 50
	if _, err := g.SimulatePlayerAttack("p1", "npc.goblin"); err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
	}
	if p1.ActiveEncounter != nil || p2.ActiveEncounter != nil {
		t.Error("expected both group members' encounters to end when shared enemy dies")
	}
	if p1.Inventory["item.goblin_ear"] != 1 || p2.Inventory["item.goblin_ear"] != 1 {
		t.Errorf("expected both group members to receive drop, got p1=%d p2=%d",
			p1.Inventory["item.goblin_ear"], p2.Inventory["item.goblin_ear"])
	}
	if p3.ActiveEncounter == nil {
		t.Error("expected solo player's independent encounter to remain active")
	}
}

func TestRemovePlayerCleansUpGroupAndEncounter(t *testing.T) {
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.town")
	_ = addTestPlayer(t, g, "p3", "Charlie", "room.town")

	if name, err := g.CreateGroup("p1", "MyParty"); err != nil || name != "MyParty" {
		t.Fatalf("CreateGroup failed: name=%q err=%v", name, err)
	}
	if err := g.InviteToGroup("p1", "p2"); err != nil {
		t.Fatalf("InviteToGroup failed: %v", err)
	}
	if name, err := g.JoinGroup("p2", "myparty"); err != nil || name != "MyParty" {
		t.Fatalf("JoinGroup failed: name=%q err=%v", name, err)
	}
	if err := g.InviteToGroup("p1", "p3"); err != nil {
		t.Fatalf("InviteToGroup p3 failed: %v", err)
	}

	if _, err := g.MovePlayer("p1", "east"); err != nil {
		t.Fatalf("p1 MovePlayer to boss failed: %v", err)
	}
	if _, err := g.MovePlayer("p2", "east"); err != nil {
		t.Fatalf("p2 MovePlayer to boss failed: %v", err)
	}

	// p3 disconnects -> scrubbed from pending invites
	g.RemovePlayer("p3")
	if slices.Contains(g.Groups["myparty"].InvitedIDs, "p3") {
		t.Error("expected disconnected player p3 to be removed from pending invites")
	}

	// Leader p1 disconnects -> removed from boss attackers, p2 promoted to leader
	g.RemovePlayer("p1")
	if slices.Contains(g.World.NPCs["npc.boss"].Attackers, p1) {
		t.Error("expected disconnected player p1 to be removed from boss attackers")
	}
	if !slices.Contains(g.World.NPCs["npc.boss"].Attackers, p2) {
		t.Error("expected p2 to remain in boss attackers")
	}
	if g.Groups["myparty"].LeaderID != "p2" {
		t.Errorf("expected p2 to be promoted to leader, got %q", g.Groups["myparty"].LeaderID)
	}

	// Last member p2 disconnects -> group deleted
	g.RemovePlayer("p2")
	if _, ok := g.Groups["myparty"]; ok {
		t.Error("expected empty group to be deleted after last member disconnects")
	}
}

func TestSimulatePlayerAttack_CombatLog(t *testing.T) {
	// 1. Ongoing -> TargetKilled while still ongoing -> Victory
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.forest")
	p.Attack = 5 // Goblin has 10 HP, survives 1 hit
	if err := g.startEncounter(p, testNPCs(g, "npc.goblin", "npc.goblin"), ""); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}

	log, err := g.SimulatePlayerAttack("p1", "npc.goblin")
	if err != nil {
		t.Fatalf("first attack failed: %v", err)
	}
	if log.TargetKilled || log.CombatStatus != "ongoing" {
		t.Errorf("expected TargetKilled=false CombatStatus=ongoing, got %+v", log)
	}
	if log.PlayerMaxHP != p.MaxHP || log.TargetMaxHP != g.World.NPCs["npc.goblin"].MaxHP {
		t.Errorf("expected PlayerMaxHP=%d TargetMaxHP=%d, got %+v", p.MaxHP, g.World.NPCs["npc.goblin"].MaxHP, log)
	}
	if log.DamageDealt <= 0 || log.DamageReceived <= 0 {
		t.Errorf("expected positive DamageDealt and DamageReceived, got %+v", log)
	}

	// Kill first goblin while second goblin is still alive -> TargetKilled=true, CombatStatus="ongoing"
	p.Attack = 50
	log, err = g.SimulatePlayerAttack("p1", "npc.goblin")
	if err != nil {
		t.Fatalf("second attack failed: %v", err)
	}
	if !log.TargetKilled || log.CombatStatus != "ongoing" || log.TargetHP != 0 {
		t.Errorf("expected TargetKilled=true CombatStatus=ongoing TargetHP=0, got %+v", log)
	}

	// Kill second (last) goblin -> TargetKilled=true, CombatStatus="victory"
	log, err = g.SimulatePlayerAttack("p1", "npc.goblin")
	if err != nil {
		t.Fatalf("third attack failed: %v", err)
	}
	if !log.TargetKilled || log.CombatStatus != "victory" || log.DamageReceived != 0 {
		t.Errorf("expected TargetKilled=true CombatStatus=victory DamageReceived=0, got %+v", log)
	}

	// 2. Defeat -> PlayerHP=0, DamageReceived=playerHPBefore, CombatStatus="defeat"
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.cave")
	p2.Attack = 5
	p2.CurrentHP = 5
	if err := g.startEncounter(p2, testNPCs(g, "npc.boss"), ""); err != nil {
		t.Fatalf("p2 startEncounter failed: %v", err)
	}
	log, err = g.SimulatePlayerAttack("p2", "npc.boss")
	if err != nil {
		t.Fatalf("p2 attack failed: %v", err)
	}
	if log.CombatStatus != "defeat" || log.PlayerHP != 0 || log.DamageReceived != 5 {
		t.Errorf("expected CombatStatus=defeat PlayerHP=0 DamageReceived=5, got %+v", log)
	}
}

func TestApplyPlayerBlockAndFlee_CombatLog(t *testing.T) {
	// 1. Block resulting in defeat
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.cave")
	p.CurrentHP = 1
	if err := g.startEncounter(p, testNPCs(g, "npc.boss"), ""); err != nil {
		t.Fatalf("startEncounter failed: %v", err)
	}
	log, err := g.ApplyPlayerBlock("p1")
	if err != nil {
		t.Fatalf("ApplyPlayerBlock failed: %v", err)
	}
	if log.CombatStatus != "defeat" || log.PlayerHP != 0 || log.PlayerMaxHP != p.MaxHP || log.DamageReceived != 1 {
		t.Errorf("expected block defeat log (PlayerHP=0, PlayerMaxHP=%d, DamageReceived=1), got %+v", p.MaxHP, log)
	}

	// 2. Flee attempt: run until we observe both escaped and failed outcomes
	var sawEscaped, sawFailed bool
	for range 100 {
		if sawEscaped && sawFailed {
			break
		}
		g2 := newTestGame()
		p2 := addTestPlayer(t, g2, "p2", "Bob", "room.forest")
		if err := g2.startEncounter(p2, testNPCs(g2, "npc.goblin"), ""); err != nil {
			t.Fatalf("startEncounter failed: %v", err)
		}
		fleeLog, err := g2.PlayerFleeAttempt("p2")
		if err == nil {
			sawEscaped = true
			if fleeLog.CombatStatus != "escaped" || fleeLog.DamageReceived != 0 || fleeLog.PlayerHP != p2.CurrentHP || fleeLog.PlayerMaxHP != p2.MaxHP {
				t.Errorf("unexpected escaped flee log: %+v", fleeLog)
			}
		} else if errors.Is(err, protocol.ErrFleeFailed) {
			sawFailed = true
			if fleeLog == nil || fleeLog.CombatStatus != "ongoing" || fleeLog.PlayerMaxHP != p2.MaxHP || fleeLog.DamageReceived <= 0 {
				t.Errorf("unexpected failed flee log: %+v", fleeLog)
			}
		} else {
			t.Fatalf("unexpected flee error: %v", err)
		}
	}
	if !sawEscaped || !sawFailed {
		t.Errorf("expected to observe both escaped (%v) and failed (%v) flee outcomes", sawEscaped, sawFailed)
	}
}

func TestMovePlayer_RoadAmbush(t *testing.T) {
	g := newTestGame()
	// Configure a guaranteed ambush path from town -> forest
	g.World.Rooms["room.town"].Exits["north"] = world.Path{
		DestinationID: "room.forest",
		Name:          "Forest Trail",
		Activity:      1.0,
		Safety:        0.9, // spawns 1 goblin
	}

	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p.Attack = 50

	moveStatus, err := g.MovePlayer("p1", "north")
	if err != nil {
		t.Fatalf("MovePlayer failed: %v", err)
	}
	if moveStatus != "ambushed" {
		t.Fatalf("expected moveStatus=%q on Activity=1.0 path, got %q", "ambushed", moveStatus)
	}
	if p.CurrentRoomID != "room.town" {
		t.Errorf("expected player to remain in room.town during ambush, got %q", p.CurrentRoomID)
	}
	if p.ActiveEncounter == nil || p.ActiveEncounter.DestinationID != "room.forest" {
		t.Fatalf("expected active ambush encounter targeting room.forest, got %+v", p.ActiveEncounter)
	}
	if len(p.ActiveEncounter.Enemies) != 1 {
		t.Fatalf("expected 1 ambush enemy at Safety=0.9, got %d", len(p.ActiveEncounter.Enemies))
	}

	// Kill the ambush enemy -> victory, moved to room.forest, and forest's goblin encounter starts
	log, err := g.SimulatePlayerAttack("p1", "npc.goblin")
	if err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
	}
	if log.CombatStatus != "victory" || !log.TargetKilled {
		t.Errorf("expected CombatStatus=victory TargetKilled=true, got %+v", log)
	}
	if p.CurrentRoomID != "room.forest" {
		t.Errorf("expected player moved to room.forest after ambush victory, got %q", p.CurrentRoomID)
	}
	// Note: because the ambush enemy was also npc.goblin, p's DefeatedEnemies cooldown now hides room.forest's goblin.
	// Verify arrival into a room with a different enemy (room.cave -> npc.boss) starts the room encounter!
	g2 := newTestGame()
	g2.World.Rooms["room.town"].Exits["east"] = world.Path{
		DestinationID: "room.cave",
		Name:          "Cave Mouth",
		Activity:      1.0,
		Safety:        0.9,
	}
	p2 := addTestPlayer(t, g2, "p2", "Bob", "room.town")
	p2.Attack = 50
	moveStatus, err = g2.MovePlayer("p2", "east")
	if err != nil || moveStatus != "ambushed" {
		t.Fatalf("expected ambushed on east road, moveStatus=%q err=%v", moveStatus, err)
	}
	log, err = g2.SimulatePlayerAttack("p2", "npc.goblin")
	if err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
	}
	if log.CombatStatus != "victory" || p2.CurrentRoomID != "room.cave" {
		t.Fatalf("expected victory and arrival in room.cave, log=%+v room=%q", log, p2.CurrentRoomID)
	}
	if p2.ActiveEncounter == nil || len(p2.ActiveEncounter.Enemies) != 1 || p2.ActiveEncounter.Enemies[0].ID != "npc.boss" {
		t.Errorf("expected ChangePlayerLocation to start room.cave boss encounter upon arrival, got %+v", p2.ActiveEncounter)
	}
}

// --- Quests ---

func newQuestTestGame() *Game {
	g := newTestGame()

	g.World.Quests = map[string]*world.Quest{
		"quest.fetch_potions": {
			ID:             "quest.fetch_potions",
			Name:           "Potion Run",
			Type:           "fetch",
			GiverNPCID:     "npc.guide",
			Target:         world.QuestTarget{ID: "item.potion", Count: 2},
			RewardItemIDs:  []string{"item.ring"},
			RewardCurrency: 50,
			Dialogue: world.QuestDialogue{
				Available: "Bring me two potions.",
				Ongoing:   "Still waiting on those potions.",
				Submit:    "You have the potions! Turn them in.",
				Complete:  "Thanks again for the potions.",
			},
		},
		"quest.defeat_goblin": {
			ID:              "quest.defeat_goblin",
			Name:            "Goblin Hunt",
			Type:            "defeat",
			GiverNPCID:      "npc.guide",
			PrerequisiteIDs: []string{"quest.fetch_potions"},
			Target:          world.QuestTarget{ID: "npc.goblin", Count: 1},
			RewardCurrency:  30,
		},
		"quest.repeatable_ears": {
			ID:             "quest.repeatable_ears",
			Name:           "Ear Bounty",
			Type:           "fetch",
			GiverNPCID:     "npc.guide",
			Repeatable:     true,
			Target:         world.QuestTarget{ID: "item.goblin_ear", Count: 1},
			RewardCurrency: 15,
		},
		"quest.explore_village": {
			ID:         "quest.explore_village",
			Name:       "Scout the Village",
			Type:       "explore",
			GiverNPCID: "npc.guide",
			Target:     world.QuestTarget{ID: "room.village", Count: 1},
		},
		"quest.talk_merchant": {
			ID:         "quest.talk_merchant",
			Name:       "Word with the Merchant",
			Type:       "talk",
			GiverNPCID: "npc.guide",
			Target:     world.QuestTarget{ID: "npc.shady_merchant", Count: 1},
		},
		"quest.defeat_boss": {
			ID:         "quest.defeat_boss",
			Name:       "Slay the Automaton",
			Type:       "defeat",
			GiverNPCID: "npc.guide",
			Repeatable: true,
			Target:     world.QuestTarget{ID: "npc.boss", Count: 1},
		},
	}

	g.World.NPCs["npc.guide"].QuestIDs = []string{
		"quest.fetch_potions",
		"quest.defeat_goblin",
		"quest.repeatable_ears",
		"quest.explore_village",
		"quest.talk_merchant",
		"quest.defeat_boss",
	}

	return g
}

func TestAcceptQuest_ByQuestOrNPCAndValidation(t *testing.T) {
	g := newQuestTestGame()
	addTestPlayer(t, g, "p1", "Alice", "room.town")

	// Unknown player
	if _, err := g.AcceptQuest("missing", "npc.guide"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound, got %v", err)
	}
	// Unknown target
	if _, err := g.AcceptQuest("p1", "quest.nonexistent"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest for unknown target, got %v", err)
	}
	// Prerequisite not met
	if _, err := g.AcceptQuest("p1", "quest.defeat_goblin"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest when prerequisite is unmet, got %v", err)
	}

	// Accept first available quest via NPC name (case-insensitive)
	status, err := g.AcceptQuest("p1", "town guide")
	if err != nil {
		t.Fatalf("AcceptQuest by NPC name failed: %v", err)
	}
	if status.QuestID != "quest.fetch_potions" || status.TargetRequirement != 2 || status.CurrentProgress != 0 {
		t.Errorf("unexpected quest status: %+v", status)
	}

	// Re-accepting an already ongoing quest should fail
	if _, err := g.AcceptQuest("p1", "quest.fetch_potions"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest when re-accepting ongoing quest, got %v", err)
	}

	// Accept another quest by case-insensitive quest name
	status, err = g.AcceptQuest("p1", "scout the village")
	if err != nil {
		t.Fatalf("AcceptQuest by quest name failed: %v", err)
	}
	if status.QuestID != "quest.explore_village" {
		t.Errorf("expected quest.explore_village, got %q", status.QuestID)
	}

	// GetPlayerOngoingQuests returns sorted names
	ongoing, err := g.GetPlayerOngoingQuests("p1")
	if err != nil {
		t.Fatalf("GetPlayerOngoingQuests failed: %v", err)
	}
	want := []string{"Potion Run", "Scout the Village"}
	if !slices.Equal(ongoing, want) {
		t.Errorf("ongoing quests = %v, want %v", ongoing, want)
	}

	// Accepting when giver NPC is not in player's current room fails
	addTestPlayer(t, g, "p2", "Bob", "room.village")
	if _, err := g.AcceptQuest("p2", "npc.guide"); !errors.Is(err, protocol.ErrNPCNotFound) {
		t.Errorf("expected ErrNPCNotFound when giver NPC is in another room, got %v", err)
	}
	if _, err := g.AcceptQuest("p2", "quest.fetch_potions"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest when quest giver is in another room, got %v", err)
	}
}

func TestAcceptQuest_RetroactiveProgress(t *testing.T) {
	g := newQuestTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	// Fetch quest sees items already in inventory
	p.Inventory["item.potion"] = 1
	status, err := g.AcceptQuest("p1", "quest.fetch_potions")
	if err != nil {
		t.Fatalf("AcceptQuest fetch failed: %v", err)
	}
	if status.CurrentProgress != 1 {
		t.Errorf("expected retroactive fetch progress 1, got %d", status.CurrentProgress)
	}

	// Non-repeatable defeat quest credits a prior kill; repeatable defeat quest does not
	p.CompletedQuests = append(p.CompletedQuests, "quest.fetch_potions")
	p.DefeatedEnemies["npc.goblin"] = time.Now()
	p.DefeatedEnemies["npc.boss"] = time.Now()

	status, err = g.AcceptQuest("p1", "quest.defeat_goblin")
	if err != nil {
		t.Fatalf("AcceptQuest defeat failed: %v", err)
	}
	if status.CurrentProgress != 1 {
		t.Errorf("expected retroactive defeat progress 1, got %d", status.CurrentProgress)
	}

	status, err = g.AcceptQuest("p1", "quest.defeat_boss")
	if err != nil {
		t.Fatalf("AcceptQuest repeatable defeat failed: %v", err)
	}
	if status.CurrentProgress != 0 {
		t.Errorf("expected repeatable defeat quest to start at 0, got %d", status.CurrentProgress)
	}

	// Explore quest credits being in the target room already
	g.World.Quests["quest.explore_town"] = &world.Quest{
		ID:         "quest.explore_town",
		Name:       "Explore Town",
		Type:       "explore",
		GiverNPCID: "npc.guide",
		Target:     world.QuestTarget{ID: "room.town", Count: 1},
	}
	status, err = g.AcceptQuest("p1", "quest.explore_town")
	if err != nil {
		t.Fatalf("AcceptQuest explore failed: %v", err)
	}
	if status.CurrentProgress != 1 {
		t.Errorf("expected retroactive explore progress 1, got %d", status.CurrentProgress)
	}
}

func TestQuestTracking_FetchStaysInSyncWithInventory(t *testing.T) {
	g := newQuestTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	g.World.Rooms["room.town"].ItemIDs = append(g.World.Rooms["room.town"].ItemIDs, "item.potion")

	if _, err := g.AcceptQuest("p1", "quest.fetch_potions"); err != nil {
		t.Fatalf("AcceptQuest failed: %v", err)
	}

	// Picking up two potions makes the quest ready to submit
	for range 2 {
		if _, err := g.TakeItem("p1", "item.potion"); err != nil {
			t.Fatalf("TakeItem failed: %v", err)
		}
	}
	status, err := g.GetQuestStatus("p1", "quest.fetch_potions")
	if err != nil {
		t.Fatalf("GetQuestStatus failed: %v", err)
	}
	if status.CurrentProgress != 2 {
		t.Errorf("expected progress 2 after taking potions, got %d", status.CurrentProgress)
	}
	dialogue, err := g.RunConversation("p1", "npc.guide")
	if err != nil {
		t.Fatalf("RunConversation failed: %v", err)
	}
	if dialogue != "You have the potions! Turn them in." {
		t.Errorf("expected Submit dialogue, got %q", dialogue)
	}

	// Consuming one potion drops progress back to 1 and prevents submission
	p.CurrentHP = 50
	if _, err := g.UseItem("p1", "item.potion"); err != nil {
		t.Fatalf("UseItem failed: %v", err)
	}
	status, _ = g.GetQuestStatus("p1", "quest.fetch_potions")
	if status.CurrentProgress != 1 {
		t.Errorf("expected progress 1 after consuming potion, got %d", status.CurrentProgress)
	}
	if _, err := g.SubmitQuest("p1", "quest.fetch_potions"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest after consuming required potion, got %v", err)
	}
	dialogue, _ = g.RunConversation("p1", "npc.guide")
	if dialogue != "Still waiting on those potions." {
		t.Errorf("expected Ongoing dialogue, got %q", dialogue)
	}

	// Dropping the last potion brings progress to 0
	if _, err := g.DropItem("p1", "item.potion"); err != nil {
		t.Fatalf("DropItem failed: %v", err)
	}
	status, _ = g.GetQuestStatus("p1", "quest.fetch_potions")
	if status.CurrentProgress != 0 {
		t.Errorf("expected progress 0 after dropping potion, got %d", status.CurrentProgress)
	}
}

func TestQuestTracking_DefeatExploreTalkAndEnemyDrop(t *testing.T) {
	g := newQuestTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.town")
	p1.Attack = 50
	p2.Attack = 50

	// Unlock defeat_goblin for p1
	p1.CompletedQuests = append(p1.CompletedQuests, "quest.fetch_potions")

	for _, qid := range []string{"quest.defeat_goblin", "quest.repeatable_ears", "quest.explore_village", "quest.talk_merchant", "quest.defeat_boss"} {
		if _, err := g.AcceptQuest("p1", qid); err != nil {
			t.Fatalf("AcceptQuest(%q) failed: %v", qid, err)
		}
	}
	if _, err := g.AcceptQuest("p2", "quest.defeat_boss"); err != nil {
		t.Fatalf("AcceptQuest boss for p2 failed: %v", err)
	}

	// Talk quest
	if _, err := g.RunConversation("p1", "npc.shady_merchant"); err != nil {
		t.Fatalf("RunConversation failed: %v", err)
	}
	if st, _ := g.GetQuestStatus("p1", "quest.talk_merchant"); st.CurrentProgress != 1 {
		t.Errorf("expected talk quest progress 1, got %d", st.CurrentProgress)
	}

	// Move to forest -> triggers goblin encounter, kill goblin -> advances defeat + goblin_ear fetch quest
	if _, err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer to forest failed: %v", err)
	}
	if _, err := g.SimulatePlayerAttack("p1", "npc.goblin"); err != nil {
		t.Fatalf("SimulatePlayerAttack goblin failed: %v", err)
	}
	if st, _ := g.GetQuestStatus("p1", "quest.defeat_goblin"); st.CurrentProgress != 1 {
		t.Errorf("expected defeat quest progress 1, got %d", st.CurrentProgress)
	}
	if st, _ := g.GetQuestStatus("p1", "quest.repeatable_ears"); st.CurrentProgress != 1 {
		t.Errorf("expected goblin_ear fetch quest progress 1 from enemy drop, got %d", st.CurrentProgress)
	}

	// Explore quest: move to village
	if _, err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer to village failed: %v", err)
	}
	if st, _ := g.GetQuestStatus("p1", "quest.explore_village"); st.CurrentProgress != 1 {
		t.Errorf("expected explore quest progress 1, got %d", st.CurrentProgress)
	}

	// Shared boss kill credits both attackers
	p1.CurrentRoomID = "room.cave"
	p2.CurrentRoomID = "room.cave"
	g.startEncounter(p1, testNPCs(g, "npc.boss"), "")
	g.startEncounter(p2, testNPCs(g, "npc.boss"), "")
	if _, err := g.SimulatePlayerAttack("p1", "npc.boss"); err != nil {
		t.Fatalf("SimulatePlayerAttack boss failed: %v", err)
	}
	for _, pid := range []string{"p1", "p2"} {
		if st, _ := g.GetQuestStatus(pid, "quest.defeat_boss"); st.CurrentProgress != 1 {
			t.Errorf("expected boss defeat quest progress 1 for %s, got %d", pid, st.CurrentProgress)
		}
	}
}

func TestSubmitQuest_RewardsPrerequisitesAndRepeatable(t *testing.T) {
	g := newQuestTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	if _, err := g.AcceptQuest("p1", "quest.fetch_potions"); err != nil {
		t.Fatalf("AcceptQuest failed: %v", err)
	}
	// Cannot submit without required items
	if _, err := g.SubmitQuest("p1", "npc.guide"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest when requirements unmet, got %v", err)
	}

	// Give 3 potions (quest requires 2 -> 1 should remain)
	p.Inventory["item.potion"] = 3
	sub, err := g.SubmitQuest("p1", "npc.guide")
	if err != nil {
		t.Fatalf("SubmitQuest failed: %v", err)
	}
	if sub.QuestID != "quest.fetch_potions" || sub.RewardCurrency != 50 || !slices.Equal(sub.RewardItems, []string{"Lion Heart"}) {
		t.Errorf("unexpected RFCQuestSubmission: %+v", sub)
	}
	if p.Inventory["item.potion"] != 1 {
		t.Errorf("expected 1 potion remaining, got %d", p.Inventory["item.potion"])
	}
	if p.Inventory["item.ring"] != 1 || p.Balance != 50 {
		t.Errorf("expected reward item and 50 balance, got ring=%d balance=%d", p.Inventory["item.ring"], p.Balance)
	}
	if _, ongoing := p.OngoingQuests["quest.fetch_potions"]; ongoing {
		t.Error("expected quest to be removed from OngoingQuests")
	}
	if !slices.Contains(p.CompletedQuests, "quest.fetch_potions") {
		t.Error("expected quest to be recorded in CompletedQuests")
	}

	// Non-repeatable quest cannot be re-accepted
	if _, err := g.AcceptQuest("p1", "quest.fetch_potions"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest re-accepting non-repeatable quest, got %v", err)
	}

	// Prerequisite quest is now unlocked
	if _, err := g.AcceptQuest("p1", "quest.defeat_goblin"); err != nil {
		t.Errorf("expected prerequisite quest to be unlocked, got %v", err)
	}

	// Repeatable quest can be completed twice without duplicating CompletedQuests entry
	for range 2 {
		p.Inventory["item.goblin_ear"] = 1
		if _, err := g.AcceptQuest("p1", "quest.repeatable_ears"); err != nil {
			t.Fatalf("AcceptQuest repeatable failed: %v", err)
		}
		if _, err := g.SubmitQuest("p1", "quest.repeatable_ears"); err != nil {
			t.Fatalf("SubmitQuest repeatable failed: %v", err)
		}
	}
	count := 0
	for _, id := range p.CompletedQuests {
		if id == "quest.repeatable_ears" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected repeatable quest to appear once in CompletedQuests, appeared %d times", count)
	}
}

func TestGetQuestStatus_ErrorsAndRemoteAccess(t *testing.T) {
	g := newQuestTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	if _, err := g.GetQuestStatus("missing", "quest.fetch_potions"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound, got %v", err)
	}
	if _, err := g.GetQuestStatus("p1", "quest.missing"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest for unknown quest, got %v", err)
	}
	if _, err := g.GetQuestStatus("p1", "quest.fetch_potions"); !errors.Is(err, protocol.ErrNoQuest) {
		t.Errorf("expected ErrNoQuest for unaccepted quest, got %v", err)
	}

	if _, err := g.AcceptQuest("p1", "quest.fetch_potions"); err != nil {
		t.Fatalf("AcceptQuest failed: %v", err)
	}
	// Checking status from a different room should still succeed
	p.CurrentRoomID = "room.village"
	status, err := g.GetQuestStatus("p1", "Potion Run")
	if err != nil {
		t.Fatalf("GetQuestStatus from another room failed: %v", err)
	}
	if status.QuestID != "quest.fetch_potions" || status.QuestName != "Potion Run" {
		t.Errorf("unexpected status: %+v", status)
	}
}

// --- Groups ---

func TestGroups_LifecycleAndValidation(t *testing.T) {
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.town")
	addTestPlayer(t, g, "p3", "Charlie", "room.town")

	// Unknown player errors
	if _, err := g.CreateGroup("missing", "MyParty"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound on CreateGroup, got %v", err)
	}
	if err := g.InviteToGroup("missing", "p2"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound on InviteToGroup inviter, got %v", err)
	}
	if err := g.InviteToGroup("p1", "missing"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound on InviteToGroup invitee, got %v", err)
	}
	if _, err := g.JoinGroup("missing", "MyParty"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound on JoinGroup, got %v", err)
	}
	if _, err := g.LeaveGroup("missing"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound on LeaveGroup, got %v", err)
	}

	// Empty name fails
	if _, err := g.CreateGroup("p1", ""); err == nil {
		t.Error("expected error creating group with empty name")
	}

	// Create group preserving capitalization in Name while storing lowercase ID
	name, err := g.CreateGroup("p1", "MyParty")
	if err != nil || name != "MyParty" {
		t.Fatalf("CreateGroup failed: name=%q err=%v", name, err)
	}
	if p1.GroupID != "myparty" || g.Groups["myparty"].Name != "MyParty" {
		t.Errorf("unexpected group state: player.GroupID=%q group=%+v", p1.GroupID, g.Groups["myparty"])
	}

	// Duplicate group name (different casing) and already-in-group fail
	if _, err := g.CreateGroup("p2", "myparty"); err == nil {
		t.Error("expected error creating duplicate group with different casing")
	}
	if _, err := g.CreateGroup("p1", "OtherParty"); err == nil {
		t.Error("expected error creating group while already in one")
	}

	// Non-member cannot invite; leader inviting self fails
	if err := g.InviteToGroup("p2", "p3"); err == nil {
		t.Error("expected error when non-member invites")
	}
	if err := g.InviteToGroup("p1", "p1"); err == nil {
		t.Error("expected error inviting existing member")
	}

	// Leader invites p2 (duplicate invite should not duplicate entry)
	if err := g.InviteToGroup("p1", "p2"); err != nil {
		t.Fatalf("InviteToGroup failed: %v", err)
	}
	if err := g.InviteToGroup("p1", "p2"); err != nil {
		t.Fatalf("duplicate InviteToGroup failed: %v", err)
	}
	if len(g.Groups["myparty"].InvitedIDs) != 1 {
		t.Errorf("expected 1 invite entry, got %v", g.Groups["myparty"].InvitedIDs)
	}

	// Uninvited player and unknown group cannot be joined
	if _, err := g.JoinGroup("p3", "MyParty"); err == nil {
		t.Error("expected error joining group without invite")
	}
	if _, err := g.JoinGroup("p2", "NoSuchGroup"); err == nil {
		t.Error("expected error joining nonexistent group")
	}

	// Invited p2 joins case-insensitively and receives preserved group Name
	joinedName, err := g.JoinGroup("p2", "MYPARTY")
	if err != nil || joinedName != "MyParty" {
		t.Fatalf("JoinGroup failed: name=%q err=%v", joinedName, err)
	}
	if p2.GroupID != "myparty" || len(g.Groups["myparty"].InvitedIDs) != 0 {
		t.Errorf("unexpected state after join: p2.GroupID=%q invited=%v", p2.GroupID, g.Groups["myparty"].InvitedIDs)
	}

	// Non-leader member cannot invite
	if err := g.InviteToGroup("p2", "p3"); err == nil {
		t.Error("expected error when non-leader invites")
	}

	// GetGroupMembers (case-insensitive, returns cloned slice)
	if _, err := g.GetGroupMembers("missing"); err == nil {
		t.Error("expected error for unknown group")
	}
	members, err := g.GetGroupMembers("MYPARTY")
	if err != nil {
		t.Fatalf("GetGroupMembers failed: %v", err)
	}
	if !slices.Equal(members, []string{"p1", "p2"}) {
		t.Errorf("members = %v, want [p1 p2]", members)
	}

	// Player not in a group cannot leave
	if _, err := g.LeaveGroup("p3"); err == nil {
		t.Error("expected error leaving when not in a group")
	}

	// Leader leaves -> p2 promoted to leader
	if _, err := g.LeaveGroup("p1"); err != nil {
		t.Fatalf("LeaveGroup leader failed: %v", err)
	}
	if p1.GroupID != "" || g.Groups["myparty"].LeaderID != "p2" {
		t.Errorf("unexpected state after leader leave: p1.GroupID=%q leader=%q", p1.GroupID, g.Groups["myparty"].LeaderID)
	}

	// Last member leaves -> group deleted
	if _, err := g.LeaveGroup("p2"); err != nil {
		t.Fatalf("LeaveGroup last member failed: %v", err)
	}
	if p2.GroupID != "" {
		t.Errorf("expected p2.GroupID cleared, got %q", p2.GroupID)
	}
	if _, exists := g.Groups["myparty"]; exists {
		t.Error("expected empty group to be deleted")
	}
}

// --- Shops & Balance ---

func newShopTestGame() *Game {
	g := newTestGame()

	g.World.Items["item.potion"].Value = 20
	g.World.Items["item.sword"].Value = 50
	g.World.Items["item.goblin_ear"].Value = 0

	merchant := g.World.NPCs["npc.shady_merchant"]
	merchant.IsMerchant = true
	merchant.ShopItemIDs = []string{"item.potion", "item.sword"}
	merchant.Dialogue = world.NPCDialogue{
		Default:    "Care to browse?",
		BoughtItem: "Pleasure doing business.",
		SoldItem:   "I'll take that off your hands.",
	}

	return g
}

func TestGetBalanceAndWindowShop(t *testing.T) {
	g := newShopTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p.Balance = 75

	// GetBalance
	if _, err := g.GetBalance("missing"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound, got %v", err)
	}
	bal, err := g.GetBalance("p1")
	if err != nil || bal != 75 {
		t.Fatalf("GetBalance = (%d, %v), want (75, nil)", bal, err)
	}

	// WindowShop validation
	if _, err := g.WindowShop("missing", "npc.shady_merchant"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound, got %v", err)
	}
	if _, err := g.WindowShop("p1", "npc.missing"); !errors.Is(err, protocol.ErrNPCNotFound) {
		t.Errorf("expected ErrNPCNotFound for unknown NPC, got %v", err)
	}
	if _, err := g.WindowShop("p1", "npc.goblin"); !errors.Is(err, protocol.ErrNPCNotFound) {
		t.Errorf("expected ErrNPCNotFound for NPC in another room, got %v", err)
	}
	if _, err := g.WindowShop("p1", "npc.guide"); err == nil {
		t.Error("expected error window shopping at non-merchant NPC")
	}

	// Valid WindowShop
	wares, err := g.WindowShop("p1", "shady merchant")
	if err != nil {
		t.Fatalf("WindowShop failed: %v", err)
	}
	if len(wares) != 2 || wares["Minor Healing Potion"] != 20 || wares["Iron Shortsword"] != 50 {
		t.Errorf("unexpected wares: %v", wares)
	}

	// Hostile and dead merchant checks
	g.World.NPCs["npc.shady_merchant"].Behavior = "hostile"
	if _, err := g.WindowShop("p1", "npc.shady_merchant"); !errors.Is(err, protocol.ErrNPCHostile) {
		t.Errorf("expected ErrNPCHostile, got %v", err)
	}
	g.World.NPCs["npc.shady_merchant"].Behavior = "neutral"
	p.DefeatedEnemies["npc.shady_merchant"] = time.Now()
	if _, err := g.WindowShop("p1", "npc.shady_merchant"); !errors.Is(err, protocol.ErrNPCDead) {
		t.Errorf("expected ErrNPCDead, got %v", err)
	}
}

func TestBuyItem(t *testing.T) {
	g := newShopTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p.Balance = 30

	// Basic validation
	if _, err := g.BuyItem("missing", "item.potion"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound, got %v", err)
	}
	if _, err := g.BuyItem("p1", "item.missing"); !errors.Is(err, protocol.ErrItemNotFound) {
		t.Errorf("expected ErrItemNotFound, got %v", err)
	}
	if _, err := g.BuyItem("p1", "item.ring"); err == nil {
		t.Error("expected error buying item not sold by any merchant in room")
	}
	if _, err := g.BuyItem("p1", "item.sword"); err == nil {
		t.Error("expected error when balance is too low")
	}
	if p.Balance != 30 || p.Inventory["item.sword"] != 0 {
		t.Errorf("failed purchase should not modify balance or inventory: bal=%d inv=%v", p.Balance, p.Inventory)
	}

	// Successful purchase by item name
	tx, err := g.BuyItem("p1", "minor healing potion")
	if err != nil {
		t.Fatalf("BuyItem failed: %v", err)
	}
	if tx.MerchantID != "npc.shady_merchant" || tx.MerchantDialogue != "Pleasure doing business." ||
		tx.ItemID != "item.potion" || tx.PlayerBalance != 10 || tx.Gain != -20 {
		t.Errorf("unexpected RFCTransaction: %+v", tx)
	}
	if p.Balance != 10 || p.Inventory["item.potion"] != 1 {
		t.Errorf("unexpected player state after buy: bal=%d inv=%v", p.Balance, p.Inventory)
	}

	// Hostile and dead merchant checks
	p.Balance = 100
	g.World.NPCs["npc.shady_merchant"].Behavior = "hostile"
	if _, err := g.BuyItem("p1", "item.potion"); !errors.Is(err, protocol.ErrNPCHostile) {
		t.Errorf("expected ErrNPCHostile, got %v", err)
	}
	g.World.NPCs["npc.shady_merchant"].Behavior = "neutral"
	p.DefeatedEnemies["npc.shady_merchant"] = time.Now()
	if _, err := g.BuyItem("p1", "item.potion"); !errors.Is(err, protocol.ErrNPCDead) {
		t.Errorf("expected ErrNPCDead, got %v", err)
	}
}

func TestBuyItem_InnRest(t *testing.T) {
	g := newShopTestGame()
	g.World.Items["item.inn_room"] = &world.Item{
		ID:         "item.inn_room",
		Name:       "Inn Room",
		Type:       "misc",
		Value:      10,
		Obtainable: false,
	}
	g.World.NPCs["npc.innkeeper"] = &world.NPC{
		ID:          "npc.innkeeper",
		Name:        "Innkeeper",
		Behavior:    "friendly",
		IsMerchant:  true,
		ShopItemIDs: []string{"item.inn_room"},
		Dialogue: world.NPCDialogue{
			BoughtItem: "Rest well!",
		},
		EntityStats: world.EntityStats{MaxHP: 20, CurrentHP: 20},
	}
	g.World.Rooms["room.town"].NPCIDs = append(g.World.Rooms["room.town"].NPCIDs, "npc.innkeeper")

	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p.CurrentHP = 25
	p.Balance = 5

	// Insufficient funds does not heal or change balance
	if _, err := g.BuyItem("p1", "item.inn_room"); !errors.Is(err, protocol.ErrInsufficientFunds) {
		t.Errorf("expected ErrInsufficientFunds, got %v", err)
	}
	if p.CurrentHP != 25 || p.Balance != 5 || p.Inventory["item.inn_room"] != 0 {
		t.Errorf("failed inn rest should not alter player state: hp=%d bal=%d inv=%v", p.CurrentHP, p.Balance, p.Inventory)
	}

	// Successful inn rest by item name restores full HP without adding item to inventory
	p.Balance = 15
	tx, err := g.BuyItem("p1", "inn room")
	if err != nil {
		t.Fatalf("BuyItem inn room failed: %v", err)
	}
	if tx.MerchantID != "npc.innkeeper" || tx.MerchantDialogue != "Rest well!" ||
		tx.ItemID != "item.inn_room" || tx.PlayerBalance != 5 || tx.Gain != -10 {
		t.Errorf("unexpected RFCTransaction: %+v", tx)
	}
	if p.CurrentHP != p.MaxHP || p.Balance != 5 || p.Inventory["item.inn_room"] != 0 {
		t.Errorf("unexpected player state after inn rest: hp=%d/%d bal=%d inv=%v", p.CurrentHP, p.MaxHP, p.Balance, p.Inventory)
	}

	// Cannot rest in a room without an innkeeper
	p.CurrentRoomID = "room.village"
	p.CurrentHP = 30
	p.Balance = 50
	if _, err := g.BuyItem("p1", "item.inn_room"); !errors.Is(err, protocol.ErrNoSellerForItem) {
		t.Errorf("expected ErrNoSellerForItem, got %v", err)
	}
	if p.CurrentHP != 30 || p.Balance != 50 {
		t.Errorf("failed inn rest in another room should not alter state: hp=%d bal=%d", p.CurrentHP, p.Balance)
	}
}

func TestSellItem(t *testing.T) {
	g := newShopTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p.Inventory["item.sword"] = 1
	p.Inventory["item.goblin_ear"] = 1
	p.Inventory["item.boss_core"] = 1

	// Basic validation
	if _, err := g.SellItem("missing", "item.sword"); !errors.Is(err, protocol.ErrPlayerNotFound) {
		t.Errorf("expected ErrPlayerNotFound, got %v", err)
	}
	if _, err := g.SellItem("p1", "item.missing"); !errors.Is(err, protocol.ErrItemNotFound) {
		t.Errorf("expected ErrItemNotFound, got %v", err)
	}
	if _, err := g.SellItem("p1", "item.potion"); !errors.Is(err, protocol.ErrItemNotInventory) {
		t.Errorf("expected ErrItemNotInventory, got %v", err)
	}

	// Quest items cannot be sold
	if _, err := g.SellItem("p1", "item.boss_core"); err == nil {
		t.Error("expected error selling quest item")
	}
	if p.Inventory["item.boss_core"] != 1 {
		t.Error("quest item should remain in inventory after rejected sale")
	}

	// Selling a normal item pays half its value
	tx, err := g.SellItem("p1", "iron shortsword")
	if err != nil {
		t.Fatalf("SellItem sword failed: %v", err)
	}
	if tx.MerchantID != "npc.shady_merchant" || tx.MerchantDialogue != "I'll take that off your hands." ||
		tx.ItemID != "item.sword" || tx.PlayerBalance != 25 || tx.Gain != 25 {
		t.Errorf("unexpected RFCTransaction: %+v", tx)
	}
	if p.Balance != 25 || p.Inventory["item.sword"] != 0 {
		t.Errorf("unexpected player state after sell: bal=%d inv=%v", p.Balance, p.Inventory)
	}

	// Selling a 0-value non-quest item is allowed
	tx, err = g.SellItem("p1", "item.goblin_ear")
	if err != nil {
		t.Fatalf("SellItem 0-value item failed: %v", err)
	}
	if tx.Gain != 0 || tx.PlayerBalance != 25 || p.Inventory["item.goblin_ear"] != 0 {
		t.Errorf("unexpected state after 0-value sell: tx=%+v inv=%v", tx, p.Inventory)
	}

	// Hostile, dead, and missing merchant checks
	p.Inventory["item.sword"] = 1
	g.World.NPCs["npc.shady_merchant"].Behavior = "hostile"
	if _, err := g.SellItem("p1", "item.sword"); !errors.Is(err, protocol.ErrNPCHostile) {
		t.Errorf("expected ErrNPCHostile, got %v", err)
	}
	g.World.NPCs["npc.shady_merchant"].Behavior = "neutral"
	p.DefeatedEnemies["npc.shady_merchant"] = time.Now()
	if _, err := g.SellItem("p1", "item.sword"); !errors.Is(err, protocol.ErrNPCDead) {
		t.Errorf("expected ErrNPCDead, got %v", err)
	}
	p.CurrentRoomID = "room.village"
	if _, err := g.SellItem("p1", "item.sword"); err == nil {
		t.Error("expected error selling in room with no merchant")
	}
}

func TestLoadAndSavePlayers(t *testing.T) {
	dir := t.TempDir()

	// Missing saved_players.json should succeed with an empty map
	players, err := LoadPlayers(dir)
	if err != nil {
		t.Fatalf("LoadPlayers on empty dir failed: %v", err)
	}
	if len(players) != 0 {
		t.Fatalf("expected 0 players, got %d", len(players))
	}

	// Save a game with both saved and active players, then reload via NewGame
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.town")
	p1.Balance = 42
	p1.Inventory["item.sword"] = 2

	p2 := world.CreatePlayer("p2", "Bob", "room.village")
	p2.Level = 3
	g.SavedPlayers[p2.ID] = p2

	if err := g.SavePlayers(dir); err != nil {
		t.Fatalf("SavePlayers failed: %v", err)
	}

	reloaded, err := NewGame(g.World, dir)
	if err != nil {
		t.Fatalf("NewGame with saved players failed: %v", err)
	}
	if len(reloaded.SavedPlayers) != 2 {
		t.Fatalf("expected 2 saved players, got %d", len(reloaded.SavedPlayers))
	}
	if got := reloaded.SavedPlayers["p1"]; got == nil || got.Balance != 42 || got.Inventory["item.sword"] != 2 {
		t.Errorf("unexpected reloaded p1: %+v", got)
	}
	if got := reloaded.SavedPlayers["p2"]; got == nil || got.Level != 3 || got.Inventory == nil || got.OngoingQuests == nil || got.DefeatedEnemies == nil {
		t.Errorf("unexpected reloaded p2: %+v", got)
	}

	// Corrupt saved_players.json should return an error
	if err := os.WriteFile(filepath.Join(dir, "save", "saved_players.json"), []byte("{not valid json"), 0644); err != nil {
		t.Fatalf("failed to write corrupt file: %v", err)
	}
	if _, err := LoadPlayers(dir); err == nil {
		t.Fatal("expected LoadPlayers to fail on corrupt JSON, got nil")
	}
}

func TestCombatLogMetadataAndRoomEnemies(t *testing.T) {
	g := newTestGame()
	addTestPlayer(t, g, "p1", "Alice", "room.town")
	addTestPlayer(t, g, "p2", "Bob", "room.town")
	addTestPlayer(t, g, "p3", "Charlie", "room.town")

	// Group p1 and p2; leave p3 solo
	if _, err := g.CreateGroup("p1", "vanguard"); err != nil {
		t.Fatalf("CreateGroup failed: %v", err)
	}
	if err := g.InviteToGroup("p1", "p2"); err != nil {
		t.Fatalf("InviteToGroup failed: %v", err)
	}
	if _, err := g.JoinGroup("p2", "vanguard"); err != nil {
		t.Fatalf("JoinGroup failed: %v", err)
	}

	// Move all three into room.forest (contains hostile npc.goblin)
	for _, id := range []string{"p1", "p2", "p3"} {
		status, err := g.MovePlayer(id, "north")
		if err != nil {
			t.Fatalf("MovePlayer(%s) failed: %v", id, err)
		}
		if status != "enemies" {
			t.Errorf("expected MovePlayer(%s) status=%q, got %q", id, "enemies", status)
		}
	}

	// GetPlayerRoomInfo should populate Enemies with hostile NPCs while keeping NPCs intact
	info, err := g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if len(info.Enemies) != 1 || info.Enemies[0] != "Goblin" {
		t.Errorf("expected Enemies=[Goblin], got %v", info.Enemies)
	}

	// ApplyPlayerBlock sets Defended=true and only includes shared encounter peers (p2, not solo p3)
	log, err := g.ApplyPlayerBlock("p1")
	if err != nil {
		t.Fatalf("ApplyPlayerBlock(p1) failed: %v", err)
	}
	if !log.Defended {
		t.Error("expected Defended=true on ApplyPlayerBlock")
	}
	if len(log.EncounterPeers) != 1 || log.EncounterPeers[0] != "p2" {
		t.Errorf("expected EncounterPeers=[p2] for grouped p1, got %v", log.EncounterPeers)
	}

	// Solo p3 fighting its own instanced goblin should have no EncounterPeers
	soloLog, err := g.ApplyPlayerBlock("p3")
	if err != nil {
		t.Fatalf("ApplyPlayerBlock(p3) failed: %v", err)
	}
	if len(soloLog.EncounterPeers) != 0 {
		t.Errorf("expected no EncounterPeers for solo p3, got %v", soloLog.EncounterPeers)
	}
}

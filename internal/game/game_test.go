package game

import (
	"slices"
	"sync"
	"sync/atomic"
	"tap/internal/world"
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
					Description: "A bustling starting town.",
					SafeZone:    true,
					NPCIDs:      []string{"npc.guide", "npc.shady_merchant"},
					ItemIDs:     []string{"item.sword", "item.potion", "item.statue"},
					Exits: map[string]world.Path{
						"north": {DestinationID: "room.forest", Name: "Forest Trail", Activity: 0.2, Safety: 0.8},
						"east":  {DestinationID: "room.cave", Name: "Cave Mouth", Activity: 0.5, Safety: 0.3},
					},
				},
				"room.forest": {
					ID:          "room.forest",
					Name:        "Dark Forest",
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

	return NewGame(w)
}

func addTestPlayer(t *testing.T, g *Game, id, name, roomID string) *world.Player {
	t.Helper()
	p := world.CreatePlayer(id, name, roomID)
	if err := g.AddPlayer(p); err != nil {
		t.Fatalf("AddPlayer(%q) unexpected error: %v", id, err)
	}
	return p
}

// --- Players & Lookup ---

func TestAddAndRemovePlayer(t *testing.T) {
	g := newTestGame()

	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	// Base Defense (2) + starting item.odd_attire (2) = 4
	if p.Defense != 4 {
		t.Errorf("expected Defense 4 after AddPlayer stat calculation, got %d", p.Defense)
	}

	// Duplicate player ID should fail
	dup := world.CreatePlayer("p1", "Alice2", "room.town")
	if err := g.AddPlayer(dup); err == nil {
		t.Error("expected error when adding duplicate player ID")
	}

	// Invalid room ID should fail
	badRoom := world.CreatePlayer("p2", "Bob", "room.nowhere")
	if err := g.AddPlayer(badRoom); err == nil {
		t.Error("expected error when adding player in invalid room")
	}

	g.RemovePlayer("p1")
	if _, ok := g.Players["p1"]; ok {
		t.Error("expected player p1 to be removed")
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
	if _, err := g.GetPlayerStatus("missing"); err == nil {
		t.Error("expected error for missing player")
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

	// Move by direction (case-insensitive)
	if err := g.MovePlayer("p1", "NORTH"); err != nil {
		t.Fatalf("MovePlayer north failed: %v", err)
	}
	if p.CurrentRoomID != "room.forest" {
		t.Errorf("expected room.forest, got %q", p.CurrentRoomID)
	}
	// Non-safe room should not overwrite LastSafeRoomID
	if p.LastSafeRoomID != "room.town" {
		t.Errorf("expected LastSafeRoomID to stay room.town, got %q", p.LastSafeRoomID)
	}

	// Move by destination room name into a safe zone
	if err := g.MovePlayer("p1", "quiet village"); err != nil {
		t.Fatalf("MovePlayer by room name failed: %v", err)
	}
	if p.CurrentRoomID != "room.village" || p.LastSafeRoomID != "room.village" {
		t.Errorf("expected CurrentRoomID and LastSafeRoomID to be room.village, got (%q, %q)", p.CurrentRoomID, p.LastSafeRoomID)
	}

	// Move by exit path name
	if err := g.MovePlayer("p1", "Forest Edge"); err != nil {
		t.Fatalf("MovePlayer by path name failed: %v", err)
	}
	if p.CurrentRoomID != "room.forest" {
		t.Errorf("expected room.forest, got %q", p.CurrentRoomID)
	}

	// Move by destination room ID
	if err := g.MovePlayer("p1", "room.town"); err != nil {
		t.Fatalf("MovePlayer by room ID failed: %v", err)
	}
	if p.CurrentRoomID != "room.town" {
		t.Errorf("expected room.town, got %q", p.CurrentRoomID)
	}

	// Invalid exit should fail
	if err := g.MovePlayer("p1", "west"); err == nil {
		t.Error("expected error for invalid exit")
	}

	// Movement blocked while in combat
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, "room.forest"); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}
	if err := g.MovePlayer("p1", "north"); err == nil {
		t.Error("expected error when moving while in combat")
	}
}

func TestGetPlayerRoomInfo(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	info, err := g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "npc.guide") || !slices.Contains(info.NPCs, "npc.shady_merchant") {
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
	if slices.Contains(info.NPCs, "npc.shady_merchant") {
		t.Error("expected defeated neutral NPC to be hidden during respawn cooldown")
	}
	if !slices.Contains(info.NPCs, "npc.guide") {
		t.Error("expected friendly NPC to remain visible")
	}

	// Once RespawnTime has elapsed, the NPC should appear again
	p.DefeatedEnemies["npc.shady_merchant"] = time.Now().Add(-61 * time.Second)
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "npc.shady_merchant") {
		t.Error("expected neutral NPC to reappear after RespawnTime elapsed")
	}

	// Road ambush enemy should appear in LOOK even if that enemy ID is on room cooldown
	p.DefeatedEnemies["npc.goblin"] = time.Now()
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, "room.forest"); err != nil {
		t.Fatalf("StartEncounter road ambush failed: %v", err)
	}
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "npc.goblin") {
		t.Errorf("expected road ambush enemy npc.goblin to appear in LOOK, got %v", info.NPCs)
	}

	// Room fight enemy must not be listed twice
	p.ActiveEncounter = nil
	p.CurrentRoomID = "room.forest"
	delete(p.DefeatedEnemies, "npc.goblin")
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("StartEncounter room fight failed: %v", err)
	}
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	count := 0
	for _, id := range info.NPCs {
		if id == "npc.goblin" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected npc.goblin to appear exactly once, got %d in %v", count, info.NPCs)
	}
}

// --- Inventory, Equipment & Consumables ---

func TestTakeDropAndListInventory(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	// Unobtainable item should fail
	if err := g.TakeItem("p1", "item.statue"); err == nil {
		t.Error("expected error taking unobtainable item")
	}

	// Take valid items
	if err := g.TakeItem("p1", "item.sword"); err != nil {
		t.Fatalf("TakeItem sword failed: %v", err)
	}
	if err := g.TakeItem("p1", "item.potion"); err != nil {
		t.Fatalf("TakeItem potion failed: %v", err)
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
	want := []string{"item.potion", "item.potion", "item.sword"}
	if !slices.Equal(inv, want) {
		t.Errorf("ListInventory got %v, want %v", inv, want)
	}

	// Drop sword back into room
	if err := g.DropItem("p1", "item.sword"); err != nil {
		t.Fatalf("DropItem failed: %v", err)
	}
	if _, exists := p.Inventory["item.sword"]; exists {
		t.Error("expected item.sword key to be deleted from inventory after dropping last copy")
	}
	if !slices.Contains(g.World.Rooms["room.town"].ItemIDs, "item.sword") {
		t.Error("expected item.sword to be back in room.town")
	}
	if err := g.DropItem("p1", "item.sword"); err == nil {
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
			if err := g.TakeItem(playerID, "item.sword"); err == nil {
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
	if err := g.EquipItem("p1", "item.sword"); err != nil {
		t.Fatalf("EquipItem sword failed: %v", err)
	}
	if err := g.EquipItem("p1", "item.armor"); err != nil {
		t.Fatalf("EquipItem armor failed: %v", err)
	}
	if err := g.EquipItem("p1", "item.ring"); err != nil {
		t.Fatalf("EquipItem ring failed: %v", err)
	}

	if p.Attack != 15 || p.Defense != 8 || p.MaxHP != 150 {
		t.Errorf("unexpected stats after equipping: Atk=%d Def=%d MaxHP=%d (want 15, 8, 150)",
			p.Attack, p.Defense, p.MaxHP)
	}
	if p.Inventory["item.odd_attire"] != 1 {
		t.Error("expected previous armor item.odd_attire to return to inventory")
	}

	// Non-equippable item should fail
	if err := g.EquipItem("p1", "item.potion"); err == nil {
		t.Error("expected error equipping consumable item")
	}

	// Unequip weapon by slot name
	if err := g.UnequipItem("p1", "weapon"); err != nil {
		t.Fatalf("UnequipItem weapon failed: %v", err)
	}
	if p.Weapon != "" || p.Attack != 5 || p.Inventory["item.sword"] != 1 {
		t.Errorf("unexpected state after unequipping weapon: Weapon=%q Atk=%d InvCount=%d",
			p.Weapon, p.Attack, p.Inventory["item.sword"])
	}

	// Unequip trinket by item ID and verify CurrentHP is capped to new MaxHP
	p.CurrentHP = 140
	if err := g.UnequipItem("p1", "item.ring"); err != nil {
		t.Fatalf("UnequipItem ring failed: %v", err)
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

	if err := g.UseItem("p1", "item.sword"); err == nil {
		t.Error("expected error using non-consumable item")
	}

	if err := g.UseItem("p1", "item.potion"); err != nil {
		t.Fatalf("UseItem potion failed: %v", err)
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
		dmg := CalculateDamage(attacker, defender)
		// Base attack 20 +/- 20% = [16, 24]; scaled by 20/(20+20) = 0.5 -> [8, 12]
		if dmg < 8 || dmg > 12 {
			t.Fatalf("CalculateDamage out of expected range [8, 12]: got %d", dmg)
		}
	}

	// Minimum damage is always at least 1
	if dmg := CalculateDamage(world.EntityStats{Attack: 1}, world.EntityStats{Defense: 500}); dmg != 1 {
		t.Errorf("expected minimum damage 1, got %d", dmg)
	}
}

func TestStartEncounterValidation(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")

	if err := g.StartEncounter("missing", []string{"npc.goblin"}, ""); err == nil {
		t.Error("expected error for missing player")
	}
	if err := g.StartEncounter("p1", []string{}, ""); err == nil {
		t.Error("expected error for empty enemy list")
	}
	if err := g.StartEncounter("p1", []string{"npc.missing"}, ""); err == nil {
		t.Error("expected error for unknown enemy ID")
	}
	if err := g.StartEncounter("p1", []string{"npc.guide"}, ""); err == nil {
		t.Error("expected error when only friendly NPCs are passed")
	}

	// Dead room enemy on cooldown cannot start a room encounter
	p.DefeatedEnemies["npc.goblin"] = time.Now()
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err == nil {
		t.Error("expected error starting room encounter with dead enemy on cooldown")
	}

	// Same enemy ID CAN start a road ambush (destination != "")
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, "room.forest"); err != nil {
		t.Fatalf("expected road ambush to succeed despite room cooldown, got: %v", err)
	}

	// Already in combat should fail
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err == nil {
		t.Error("expected error starting second encounter while already in combat")
	}
}

func TestStartEncounterCloningVsBoss(t *testing.T) {
	g := newTestGame()
	p1 := addTestPlayer(t, g, "p1", "Alice", "room.forest")
	p2 := addTestPlayer(t, g, "p2", "Bob", "room.forest")

	// Regular mobs must be cloned independently per player
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("p1 StartEncounter failed: %v", err)
	}
	if err := g.StartEncounter("p2", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("p2 StartEncounter failed: %v", err)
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
	if err := g.StartEncounter("p1", []string{"npc.boss"}, ""); err != nil {
		t.Fatalf("p1 StartEncounter boss failed: %v", err)
	}
	if err := g.StartEncounter("p2", []string{"npc.boss"}, ""); err != nil {
		t.Fatalf("p2 StartEncounter boss failed: %v", err)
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

	if err := g.StartEncounter("p1", []string{"npc.shady_merchant"}, ""); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}
	clone := p.ActiveEncounter.Enemies[0]

	if err := g.SimulatePlayerAttack("p1", "npc.shady_merchant"); err != nil {
		t.Fatalf("first attack failed: %v", err)
	}
	if clone.Behavior != "hostile" {
		t.Errorf("expected neutral clone to turn hostile after taking damage, got %q", clone.Behavior)
	}
	if g.World.NPCs["npc.shady_merchant"].Behavior != "neutral" {
		t.Error("expected world template NPC behavior to remain neutral")
	}

	// Finish off the enemy
	p.Attack = 50
	if err := g.SimulatePlayerAttack("p1", "npc.shady_merchant"); err != nil {
		t.Fatalf("killing attack failed: %v", err)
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

	if err := g.StartEncounter("p1", []string{"npc.goblin"}, "room.village"); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}
	if err := g.SimulatePlayerAttack("p1", "npc.goblin"); err != nil {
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

	if err := g.StartEncounter("p1", []string{"npc.boss"}, ""); err != nil {
		t.Fatalf("p1 StartEncounter failed: %v", err)
	}
	if err := g.StartEncounter("p2", []string{"npc.boss"}, ""); err != nil {
		t.Fatalf("p2 StartEncounter failed: %v", err)
	}
	boss := g.World.NPCs["npc.boss"]

	if err := g.SimulatePlayerAttack("p1", "npc.boss"); err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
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
	if err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer failed: %v", err)
	}
	p.CurrentHP = 1

	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}
	goblin := p.ActiveEncounter.Enemies[0]

	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("RunEnemyTurn failed: %v", err)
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
	if err := g.ApplyPlayerBlock("missing"); err == nil {
		t.Error("expected error blocking for missing player")
	}
	if err := g.ApplyPlayerBlock("p1"); err == nil {
		t.Error("expected error blocking while not in combat")
	}

	if err := g.StartEncounter("p1", []string{"npc.boss"}, ""); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}

	// Boss has Attack 15 (+/- 3 -> [12, 18]); with Defense 0, blocked damage must be in [6, 9]
	if err := g.ApplyPlayerBlock("p1"); err != nil {
		t.Fatalf("ApplyPlayerBlock failed: %v", err)
	}
	if !p.ActiveEncounter.PlayerDefending {
		t.Fatal("expected PlayerDefending to be true after ApplyPlayerBlock")
	}

	hpBefore := p.CurrentHP
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("RunEnemyTurn failed: %v", err)
	}
	blockedDmg := hpBefore - p.CurrentHP
	if blockedDmg < 6 || blockedDmg > 9 {
		t.Errorf("expected blocked damage in [6, 9], got %d", blockedDmg)
	}
	if p.ActiveEncounter.PlayerDefending {
		t.Error("expected PlayerDefending to reset to false after RunEnemyTurn")
	}

	// Next enemy turn without blocking should deal full damage in [12, 18]
	hpBefore = p.CurrentHP
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("second RunEnemyTurn failed: %v", err)
	}
	unblockedDmg := hpBefore - p.CurrentHP
	if unblockedDmg < 12 || unblockedDmg > 18 {
		t.Errorf("expected unblocked damage in [12, 18], got %d", unblockedDmg)
	}

	// Blocking a 1-damage hit still deals at least 1 damage
	p.Defense = 500
	if err := g.ApplyPlayerBlock("p1"); err != nil {
		t.Fatalf("ApplyPlayerBlock failed: %v", err)
	}
	hpBefore = p.CurrentHP
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("third RunEnemyTurn failed: %v", err)
	}
	if hpBefore-p.CurrentHP != 1 {
		t.Errorf("expected minimum blocked damage of 1, got %d", hpBefore-p.CurrentHP)
	}
}

func TestRunEnemyTurn_MultiEnemyAndMidTurnDeath(t *testing.T) {
	g := newTestGame()
	p := addTestPlayer(t, g, "p1", "Alice", "room.town")
	if err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer failed: %v", err)
	}
	p.Defense = 0

	if err := g.StartEncounter("p1", []string{"npc.goblin", "npc.goblin"}, ""); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}

	// Both goblins (Attack 6 +/- 1 -> [5, 7] each) should attack when player survives
	hpBefore := p.CurrentHP
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("RunEnemyTurn failed: %v", err)
	}
	dmg := hpBefore - p.CurrentHP
	if dmg < 10 || dmg > 14 {
		t.Errorf("expected combined damage from 2 goblins in [10, 14], got %d", dmg)
	}

	// Dying on the first goblin's attack should stop the loop cleanly with no error
	p.CurrentHP = 1
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("expected nil error when player dies mid-turn, got: %v", err)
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
		if err := g.MovePlayer("p1", dir); err != nil {
			t.Fatalf("MovePlayer(%q) failed: %v", dir, err)
		}
	}
	if p.CurrentRoomID != "room.forest" || p.LastSafeRoomID != "room.village" {
		t.Fatalf("unexpected pre-death state: Current=%q LastSafe=%q", p.CurrentRoomID, p.LastSafeRoomID)
	}

	p.CurrentHP = 1
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("RunEnemyTurn failed: %v", err)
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
		if err := g.MovePlayer("p1", dir); err != nil {
			t.Fatalf("MovePlayer(%q) failed: %v", dir, err)
		}
	}
	if p.CurrentRoomID != "room.cave" || p.LastSafeRoomID != "room.town" {
		t.Fatalf("unexpected pre-death state: Current=%q LastSafe=%q", p.CurrentRoomID, p.LastSafeRoomID)
	}

	p.CurrentHP = 1
	if err := g.StartEncounter("p1", []string{"npc.boss"}, ""); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("RunEnemyTurn failed: %v", err)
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

	if err := g.MovePlayer("p1", "north"); err != nil {
		t.Fatalf("MovePlayer north failed: %v", err)
	}
	p.CurrentHP = 1

	// Ambushed on the road to safe room.village
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, "room.village"); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("RunEnemyTurn failed: %v", err)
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
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("p1 StartEncounter failed: %v", err)
	}
	if err := g.SimulatePlayerAttack("p1", "npc.goblin"); err != nil {
		t.Fatalf("p1 SimulatePlayerAttack failed: %v", err)
	}

	// Player 1 should no longer see the goblin in LOOK
	info1, err := g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("p1 GetPlayerRoomInfo failed: %v", err)
	}
	if slices.Contains(info1.NPCs, "npc.goblin") {
		t.Error("expected npc.goblin to be hidden from p1 after p1 killed it")
	}

	// Player 2 should still see the goblin and be able to fight a fresh full-HP copy
	info2, err := g.GetPlayerRoomInfo("p2")
	if err != nil {
		t.Fatalf("p2 GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info2.NPCs, "npc.goblin") {
		t.Error("expected npc.goblin to remain visible to p2")
	}
	if err := g.StartEncounter("p2", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("p2 StartEncounter failed: %v", err)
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

	if err := g.MovePlayer("p1", "east"); err != nil {
		t.Fatalf("p1 MovePlayer to cave failed: %v", err)
	}
	p1.CurrentHP = 1
	p2.Attack = 100

	// Both players engage the shared boss
	if err := g.StartEncounter("p1", []string{"npc.boss"}, ""); err != nil {
		t.Fatalf("p1 StartEncounter failed: %v", err)
	}
	if err := g.StartEncounter("p2", []string{"npc.boss"}, ""); err != nil {
		t.Fatalf("p2 StartEncounter failed: %v", err)
	}

	// Player 1 dies, respawns in town, and enters a different fight
	if err := g.RunEnemyTurn("p1"); err != nil {
		t.Fatalf("RunEnemyTurn on p1 failed: %v", err)
	}
	if err := g.StartEncounter("p1", []string{"npc.shady_merchant"}, ""); err != nil {
		t.Fatalf("p1 StartEncounter shady_merchant failed: %v", err)
	}

	// Player 2 finishes the boss
	if err := g.SimulatePlayerAttack("p2", "npc.boss"); err != nil {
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
		if err := g.StartEncounter(id, []string{"npc.boss"}, ""); err != nil {
			t.Fatalf("StartEncounter(%q) failed: %v", id, err)
		}
	}

	var wg sync.WaitGroup
	wg.Add(numPlayers)
	for i := range numPlayers {
		id := string(rune('a' + i))
		go func(playerID string) {
			defer wg.Done()
			for {
				if err := g.SimulatePlayerAttack(playerID, "npc.boss"); err != nil {
					return
				}
			}
		}(id)
	}
	wg.Wait()

	boss := g.World.NPCs["npc.boss"]
	if boss.CurrentHP != 0 {
		t.Errorf("expected boss HP to be 0, got %d", boss.CurrentHP)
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
			if err := g.TakeItem("p1", "item.sword"); err == nil {
				_ = g.DropItem("p1", "item.sword")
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
	if err := g.MovePlayer("p1", "north"); err != nil {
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
	if !slices.Contains(info.NPCs, "npc.goblin") {
		t.Fatal("expected npc.goblin to be visible before killing it")
	}

	// 2. Kill the goblin through normal combat
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("StartEncounter failed: %v", err)
	}
	if err := g.SimulatePlayerAttack("p1", "npc.goblin"); err != nil {
		t.Fatalf("SimulatePlayerAttack failed: %v", err)
	}

	// 3. Immediately after death: hidden in LOOK and cannot be re-engaged
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if slices.Contains(info.NPCs, "npc.goblin") {
		t.Error("expected npc.goblin to be hidden immediately after death")
	}
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err == nil {
		t.Error("expected StartEncounter to fail while npc.goblin is on respawn cooldown")
	}

	// 4. Just before RespawnTime (60s) expires: still hidden and still blocked
	p.DefeatedEnemies["npc.goblin"] = time.Now().Add(-59 * time.Second)
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if slices.Contains(info.NPCs, "npc.goblin") {
		t.Error("expected npc.goblin to still be hidden at 59s of a 60s respawn timer")
	}
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err == nil {
		t.Error("expected StartEncounter to still fail at 59s of a 60s respawn timer")
	}

	// 5. After RespawnTime (60s) expires: visible in LOOK and can be fought again at full HP
	p.DefeatedEnemies["npc.goblin"] = time.Now().Add(-61 * time.Second)
	info, err = g.GetPlayerRoomInfo("p1")
	if err != nil {
		t.Fatalf("GetPlayerRoomInfo failed: %v", err)
	}
	if !slices.Contains(info.NPCs, "npc.goblin") {
		t.Error("expected npc.goblin to reappear in LOOK after 60s respawn timer elapsed")
	}
	if err := g.StartEncounter("p1", []string{"npc.goblin"}, ""); err != nil {
		t.Fatalf("expected StartEncounter to succeed after respawn, got: %v", err)
	}
	if p.ActiveEncounter.Enemies[0].CurrentHP != g.World.NPCs["npc.goblin"].MaxHP {
		t.Errorf("expected respawned goblin to have full HP %d, got %d",
			g.World.NPCs["npc.goblin"].MaxHP, p.ActiveEncounter.Enemies[0].CurrentHP)
	}
}

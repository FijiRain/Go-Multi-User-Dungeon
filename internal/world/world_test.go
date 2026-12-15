package world

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validWorld() *World {
	return &World{
		RoomData: RoomData{
			StartRoomID: "room.a",
			Rooms: map[string]*Room{
				"room.a": {
					ID:     "room.a",
					Name:   "Room A",
					NPCIDs: []string{"npc.guide"},
					Exits: map[string]Path{
						"north": {DestinationID: "room.b", Activity: 0.1, Safety: 0.9},
						"west":  {DestinationID: "room.g", Activity: 0.1, Safety: 0.9},
						"east":  {DestinationID: "room.h", Activity: 0.1, Safety: 0.9},
					},
				},
				"room.b": {
					ID:      "room.b",
					Name:    "Room B",
					ItemIDs: []string{"item.sword"},
					Exits: map[string]Path{
						"south": {DestinationID: "room.a", Activity: 0.1, Safety: 0.9},
						"north": {DestinationID: "room.c", Activity: 0.1, Safety: 0.9},
					},
				},
				"room.c": {
					ID:     "room.c",
					Name:   "Room C",
					NPCIDs: []string{"npc.merchant"},
					Exits: map[string]Path{
						"south": {DestinationID: "room.b", Activity: 0.1, Safety: 0.9},
						"west":  {DestinationID: "room.d", Activity: 0.1, Safety: 0.9},
					},
				},
				"room.d": {
					ID:   "room.d",
					Name: "Room D",
					Exits: map[string]Path{
						"east":  {DestinationID: "room.c", Activity: 0.1, Safety: 0.9},
						"south": {DestinationID: "room.e", Activity: 0.1, Safety: 0.9},
					},
				},
				"room.e": {
					ID:     "room.e",
					Name:   "Room E",
					NPCIDs: []string{"npc.goblin"},
					Exits: map[string]Path{
						"north": {DestinationID: "room.d", Activity: 0.1, Safety: 0.9},
						"south": {DestinationID: "room.f", Activity: 0.1, Safety: 0.9},
					},
				},
				"room.f": {
					ID:   "room.f",
					Name: "Room F",
					Exits: map[string]Path{
						"north": {DestinationID: "room.e", Activity: 0.1, Safety: 0.9},
						"east":  {DestinationID: "room.g", Activity: 0.1, Safety: 0.9},
					},
				},
				"room.g": {
					ID:   "room.g",
					Name: "Room G",
					Exits: map[string]Path{
						"west": {DestinationID: "room.f", Activity: 0.1, Safety: 0.9},
						"east": {DestinationID: "room.a", Activity: 0.1, Safety: 0.9},
					},
				},
				"room.h": {
					ID:   "room.h",
					Name: "Room H (Optional Branch)",
					Exits: map[string]Path{
						"west": {DestinationID: "room.a", Activity: 0.1, Safety: 0.9},
					},
				},
			},
		},
		NPCs: map[string]*NPC{
			"npc.guide": {
				ID:        "npc.guide",
				Name:      "Guide",
				Behavior:  "friendly",
				QuestIDs:  []string{"quest.explore", "quest.defeat"},
				MaxHP:     20,
				CurrentHP: 20,
			},
			"npc.merchant": {
				ID:          "npc.merchant",
				Name:        "Merchant",
				Behavior:    "friendly",
				IsMerchant:  true,
				ShopItemIDs: []string{"item.potion"},
				MaxHP:       20,
				CurrentHP:   20,
			},
			"npc.goblin": {
				ID:        "npc.goblin",
				Name:      "Goblin",
				Behavior:  "hostile",
				MaxHP:     30,
				CurrentHP: 30,
				Attack:    5,
				Defense:   2,
			},
		},
		Items: map[string]*Item{
			"item.sword": {
				ID:         "item.sword",
				Name:       "Sword",
				Type:       "weapon",
				Value:      10,
				Obtainable: true,
				Attack:     5,
			},
			"item.shield": {
				ID:         "item.shield",
				Name:       "Shield",
				Type:       "armor",
				Value:      10,
				Obtainable: true,
				Defense:    5,
			},
			"item.ring": {
				ID:         "item.ring",
				Name:       "Ring",
				Type:       "trinket",
				Value:      20,
				Obtainable: true,
				MaxHP:      10,
			},
			"item.potion": {
				ID:         "item.potion",
				Name:       "Potion",
				Type:       "consumable",
				Value:      5,
				Obtainable: true,
				Heal:       25,
			},
		},
		Quests: map[string]*Quest{
			"quest.explore": {
				ID:         "quest.explore",
				Name:       "Explore",
				Type:       "explore",
				GiverNPCID: "npc.guide",
				Target:     QuestTarget{ID: "room.b", Count: 1},
			},
			"quest.defeat": {
				ID:         "quest.defeat",
				Name:       "Defeat Goblin",
				Type:       "defeat",
				GiverNPCID: "npc.guide",
				Target:     QuestTarget{ID: "npc.goblin", Count: 1},
			},
		},
	}
}

func TestValidWorld(t *testing.T) {
	t.Log("Check that a valid world passes validation")
	w := validWorld()

	if err := w.Validate(); err != nil {
		t.Fatalf("A valid world flagged as invalid:\n%v", err)
	}
}

func TestMissingSpawn(t *testing.T) {
	t.Log("Check that a missing StartRoomID fails validation")
	w := validWorld()
	w.StartRoomID = "I don't exist :D"

	if err := w.Validate(); err == nil {
		t.Fatal("A world with a missing StartRoom passed validation")
	}
}

func TestInvalidGraph(t *testing.T) {
	t.Log("Check that an exit pointing to a missing destination room fails validation")
	w := validWorld()
	path := w.Rooms["room.a"].Exits["north"]
	path.DestinationID = "room.z"
	w.Rooms["room.a"].Exits["north"] = path

	if err := w.Validate(); err == nil {
		t.Fatal("A world with an invalid graph passed validation")
	}
}

func TestValidateRooms(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(w *World)
		wantErr string
	}{
		{
			name: "map key does not match room ID",
			mutate: func(w *World) {
				w.Rooms["room.b"].ID = "room.wrong"
			},
			wantErr: "does not match its ID",
		},
		{
			name: "undefined item in room",
			mutate: func(w *World) {
				w.Rooms["room.a"].ItemIDs = append(w.Rooms["room.a"].ItemIDs, "item.missing")
			},
			wantErr: "Undefined item",
		},
		{
			name: "undefined NPC in room",
			mutate: func(w *World) {
				w.Rooms["room.a"].NPCIDs = append(w.Rooms["room.a"].NPCIDs, "npc.missing")
			},
			wantErr: "Undefined NPC",
		},
		{
			name: "invalid exit direction",
			mutate: func(w *World) {
				w.Rooms["room.a"].Exits["up"] = Path{DestinationID: "room.b", Activity: 0.1, Safety: 0.9}
			},
			wantErr: "Invalid exit direction",
		},
		{
			name: "exit activity out of bounds",
			mutate: func(w *World) {
				p := w.Rooms["room.a"].Exits["north"]
				p.Activity = 1.5
				w.Rooms["room.a"].Exits["north"] = p
			},
			wantErr: "Invalid Path activity",
		},
		{
			name: "exit safety out of bounds",
			mutate: func(w *World) {
				p := w.Rooms["room.a"].Exits["north"]
				p.Safety = -0.2
				w.Rooms["room.a"].Exits["north"] = p
			},
			wantErr: "Invalid Path safety",
		},
		{
			name: "unreachable room",
			mutate: func(w *World) {
				w.Rooms["room.island"] = &Room{
					ID:   "room.island",
					Name: "Unreachable Island",
				}
			},
			wantErr: "is unreachable",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := validWorld()
			tc.mutate(w)

			err := w.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("expected error containing %q, got:\n%v", tc.wantErr, err)
			}
		})
	}
}

func TestValidateNPCs(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(w *World)
		wantErr string
	}{
		{
			name: "map key does not match NPC ID",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].ID = "npc.wrong"
			},
			wantErr: "does not match its ID",
		},
		{
			name: "invalid behavior",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].Behavior = "chaotic"
			},
			wantErr: "Invalid behavior",
		},
		{
			name: "MaxHP must be > 0",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].MaxHP = 0
				w.NPCs["npc.guide"].CurrentHP = 0
			},
			wantErr: "Invalid MaxHP",
		},
		{
			name: "CurrentHP exceeds MaxHP",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].CurrentHP = 999
			},
			wantErr: "Invalid CurrentHP",
		},
		{
			name: "negative Attack",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].Attack = -5
			},
			wantErr: "Invalid Attack",
		},
		{
			name: "negative Defense",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].Defense = -1
			},
			wantErr: "Invalid Defense",
		},
		{
			name: "undefined DropID",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].DropID = "item.missing"
			},
			wantErr: "Undefined drop item",
		},
		{
			name: "undefined ShopItemID",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].IsMerchant = true
				w.NPCs["npc.guide"].ShopItemIDs = []string{"item.missing"}
			},
			wantErr: "Undefined shop item",
		},
		{
			name: "merchant with no shop items",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].IsMerchant = true
			},
			wantErr: "no ShopItemIDs",
		},
		{
			name: "non-merchant with shop items",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].ShopItemIDs = []string{"item.sword"}
			},
			wantErr: "IsMerchant is false",
		},
		{
			name: "quest giver with undefined QuestID",
			mutate: func(w *World) {
				w.NPCs["npc.unused_giver"] = &NPC{
					ID:        "npc.unused_giver",
					Name:      "Unused Giver",
					Behavior:  "friendly",
					QuestIDs:  []string{"quest.unused"},
					MaxHP:     10,
					CurrentHP: 10,
				}
			},
			wantErr: "undefined QuestID",
		},
		{
			name: "quest giver has empty QuestIDs",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].QuestIDs = nil
			},
			wantErr: "does not list it in QuestIDs",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := validWorld()
			tc.mutate(w)

			err := w.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("expected error containing %q, got:\n%v", tc.wantErr, err)
			}
		})
	}
}

func TestValidateItems(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(w *World)
		wantErr string
	}{
		{
			name: "map key does not match item ID",
			mutate: func(w *World) {
				w.Items["item.sword"].ID = "item.wrong"
			},
			wantErr: "does not match its ID",
		},
		{
			name: "invalid item type",
			mutate: func(w *World) {
				w.Items["item.sword"].Type = "banana"
			},
			wantErr: "Invalid item type",
		},
		{
			name: "negative value",
			mutate: func(w *World) {
				w.Items["item.sword"].Value = -10
			},
			wantErr: "Invalid Value",
		},
		{
			name: "negative attack stat",
			mutate: func(w *World) {
				w.Items["item.sword"].Attack = -1
			},
			wantErr: "Invalid Attack",
		},
		{
			name: "negative defense stat",
			mutate: func(w *World) {
				w.Items["item.sword"].Defense = -1
			},
			wantErr: "Invalid Defense",
		},
		{
			name: "negative MaxHP stat",
			mutate: func(w *World) {
				w.Items["item.sword"].MaxHP = -1
			},
			wantErr: "Invalid MaxHP",
		},
		{
			name: "negative heal stat",
			mutate: func(w *World) {
				w.Items["item.sword"].Heal = -1
			},
			wantErr: "Invalid Heal",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := validWorld()
			tc.mutate(w)

			err := w.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("expected error containing %q, got:\n%v", tc.wantErr, err)
			}
		})
	}
}

func TestValidateQuests(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(w *World)
		wantErr string
	}{
		{
			name: "map key does not match quest ID",
			mutate: func(w *World) {
				w.Quests["quest.explore"].ID = "quest.wrong"
			},
			wantErr: "does not match its ID",
		},
		{
			name: "undefined quest giver",
			mutate: func(w *World) {
				w.Quests["quest.explore"].GiverNPCID = "npc.missing"
			},
			wantErr: "Undefined quest giver",
		},
		{
			name: "quest giver does not list quest in QuestIDs",
			mutate: func(w *World) {
				w.NPCs["npc.guide"].QuestIDs = []string{"quest.defeat"}
			},
			wantErr: "does not list it in QuestIDs",
		},
		{
			name: "invalid Target.Count",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Target.Count = 0
			},
			wantErr: "Invalid Target.Count",
		},
		{
			name: "explore quest targets missing room",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Target.ID = "room.missing"
			},
			wantErr: "undefined room",
		},
		{
			name: "defeat quest targets missing NPC",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Type = "defeat"
				w.Quests["quest.explore"].Target.ID = "npc.missing"
			},
			wantErr: "undefined NPC",
		},
		{
			name: "talk quest targets missing NPC",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Type = "talk"
				w.Quests["quest.explore"].Target.ID = "npc.missing"
			},
			wantErr: "undefined NPC",
		},
		{
			name: "fetch quest targets missing item",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Type = "fetch"
				w.Quests["quest.explore"].Target.ID = "item.missing"
			},
			wantErr: "undefined item",
		},
		{
			name: "deliver quest targets missing item",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Type = "deliver"
				w.Quests["quest.explore"].Target.ID = "item.missing"
				w.Quests["quest.explore"].RecipientNPCID = "npc.guide"
			},
			wantErr: "undefined item",
		},
		{
			name: "deliver quest missing recipient NPC",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Type = "deliver"
				w.Quests["quest.explore"].Target.ID = "item.sword"
				w.Quests["quest.explore"].RecipientNPCID = ""
			},
			wantErr: "undefined recipient NPC",
		},
		{
			name: "deliver quest targets undefined recipient NPC",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Type = "deliver"
				w.Quests["quest.explore"].Target.ID = "item.sword"
				w.Quests["quest.explore"].RecipientNPCID = "npc.missing"
			},
			wantErr: "undefined recipient NPC",
		},
		{
			name: "non-deliver quest defines recipient NPC",
			mutate: func(w *World) {
				w.Quests["quest.explore"].RecipientNPCID = "npc.guide"
			},
			wantErr: "must not define RecipientNPCID",
		},
		{
			name: "invalid quest type",
			mutate: func(w *World) {
				w.Quests["quest.explore"].Type = "dance"
			},
			wantErr: "Invalid quest type",
		},
		{
			name: "undefined prerequisite quest",
			mutate: func(w *World) {
				w.Quests["quest.explore"].PrerequisiteIDs = []string{"quest.missing"}
			},
			wantErr: "Undefined prerequisite",
		},
		{
			name: "circular prerequisite dependency",
			mutate: func(w *World) {
				w.Quests["quest.second"] = &Quest{
					ID:              "quest.second",
					Name:            "Second",
					Type:            "explore",
					GiverNPCID:      "npc.guide",
					PrerequisiteIDs: []string{"quest.explore"},
					Target:          QuestTarget{ID: "room.b", Count: 1},
				}
				w.Quests["quest.explore"].PrerequisiteIDs = []string{"quest.second"}
			},
			wantErr: "Circular prerequisite",
		},
		{
			name: "undefined reward item",
			mutate: func(w *World) {
				w.Quests["quest.explore"].RewardItemIDs = []string{"item.missing"}
			},
			wantErr: "Undefined reward item",
		},
		{
			name: "negative reward currency",
			mutate: func(w *World) {
				w.Quests["quest.explore"].RewardCurrency = -50
			},
			wantErr: "Invalid RewardCurrency",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := validWorld()
			tc.mutate(w)

			err := w.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("expected error containing %q, got:\n%v", tc.wantErr, err)
			}
		})
	}
}

func TestLoadWorld_ValidJSON(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"rooms.json": `{
			"StartRoomID": "room.a",
			"Rooms": {
				"room.a": {
					"ID": "room.a",
					"Name": "Room A",
					"NPCIDs": [],
					"ItemIDs": [],
					"Exits": {}
				}
			}
		}`,
		"npcs.json":   `{}`,
		"items.json":  `{}`,
		"quests.json": `{}`,
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
	}

	w, err := LoadWorld(dir)
	if err != nil {
		t.Fatalf("LoadWorld failed on valid JSON: %v", err)
	}
	if w.StartRoomID != "room.a" || len(w.Rooms) != 1 {
		t.Errorf("unexpected parsed world: StartRoomID=%q, len(Rooms)=%d", w.StartRoomID, len(w.Rooms))
	}
}

func TestLoadWorld_UnknownField(t *testing.T) {
	dir := t.TempDir()
	badJSON := `{"StartRoomID": "room.a", "NotARealField": 123, "Rooms": {}}`
	if err := os.WriteFile(filepath.Join(dir, "rooms.json"), []byte(badJSON), 0644); err != nil {
		t.Fatalf("failed to write rooms.json: %v", err)
	}

	if _, err := LoadWorld(dir); err == nil {
		t.Fatal("expected LoadWorld to reject unknown JSON field, got nil")
	}
}

func TestLoadWorld_MissingFile(t *testing.T) {
	dir := t.TempDir() // Empty folder, no JSON files

	if _, err := LoadWorld(dir); err == nil {
		t.Fatal("expected LoadWorld to fail on missing JSON files, got nil")
	}
}

func TestSubjectConstraints(t *testing.T) {
	t.Log("Check that the real world in data/ loads and passes all validation and subject constraints")
	w, err := LoadWorld("../../data")
	if err != nil {
		t.Fatalf("failed to load real world data: %v", err)
	}
	if err := w.Validate(); err != nil {
		t.Fatalf("real world failed validation:\n%v", err)
	}
}

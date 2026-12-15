package world

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

func loadJSON(path string, target any) error {
	byteContent, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("error reading '%s': %w", path, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(byteContent))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("error parsing '%s': %w", path, err)
	}

	return nil
}

func LoadWorld(datafolder string) (*World, error) {
	var gameWorld World
	var path string
	var err error

	path = filepath.Join(datafolder, "rooms.json")
	err = loadJSON(path, &gameWorld.RoomData)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(datafolder, "npcs.json")
	err = loadJSON(path, &gameWorld.NPCs)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(datafolder, "quests.json")
	err = loadJSON(path, &gameWorld.Quests)
	if err != nil {
		return nil, err
	}
	path = filepath.Join(datafolder, "items.json")
	err = loadJSON(path, &gameWorld.Items)
	if err != nil {
		return nil, err
	}
	return &gameWorld, nil
}

func (w *World) validateRooms() error {
	var errs []error
	validDirections := []string{"north", "east", "south", "west"}

	// Check that the StartRoomID is valid
	if _, ok := w.Rooms[w.StartRoomID]; !ok {
		errs = append(errs, fmt.Errorf("Start room ID %q not found in graph", w.StartRoomID))
	}
	// Check that the world has at least 8 rooms (subject requirement)
	if len(w.Rooms) < 8 {
		errs = append(errs, fmt.Errorf("World has only %d rooms (subject requires at least 8)", len(w.Rooms)))
	}
	// Verify room object content
	for key, r := range w.Rooms {
		// Check that every room's map key matches its ID field
		if key != r.ID {
			errs = append(errs, fmt.Errorf("Room map key %q does not match its ID %q", key, r.ID))
		}
		// Check that all items present in rooms are valid
		for _, itemID := range r.ItemIDs {
			if _, ok := w.Items[itemID]; !ok {
				errs = append(errs, fmt.Errorf("Undefined item %q found in room %q", itemID, r.ID))
			}
		}
		// Check that all NPCs present in rooms are valid
		for _, NPCID := range r.NPCIDs {
			if _, ok := w.NPCs[NPCID]; !ok {
				errs = append(errs, fmt.Errorf("Undefined NPC %q found in room %q", NPCID, r.ID))
			}
		}
		// Verify room Paths
		for dir, path := range r.Exits {
			// Check that all exit directions are valid (north, south, east, west)
			if !slices.Contains(validDirections, dir) {
				errs = append(errs, fmt.Errorf("Invalid exit direction %q found in room %q", dir, r.ID))
			}
			// Check that all exit destinations exist in Rooms
			if _, ok := w.Rooms[path.DestinationID]; !ok {
				errs = append(errs, fmt.Errorf("Invalid exit destination %q found in room %q", path.DestinationID, r.ID))
			}
			// Check that all exit Activity and Safety values are between 0.0 and 1.0
			if 0 > path.Activity || 1 < path.Activity {
				errs = append(errs, fmt.Errorf("Invalid Path activity value %g in room %q", path.Activity, r.ID))
			}
			if 0 > path.Safety || 1 < path.Safety {
				errs = append(errs, fmt.Errorf("Invalid Path safety value %g in room %q", path.Safety, r.ID))
			}
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	// Verify that every room is accessible
	visited := map[string]bool{w.StartRoomID: true}
	queue := []string{w.StartRoomID}

	for len(queue) > 0 {
		current, ok := w.Rooms[queue[0]]
		queue = queue[1:]
		if !ok {
			continue
		}

		// Queue each direction
		for _, path := range current.Exits {
			if !visited[path.DestinationID] {
				queue = append(queue, path.DestinationID)
			}
		}
		visited[current.ID] = true
	}
	for id := range w.Rooms {
		if !visited[id] {
			errs = append(errs, fmt.Errorf("Room %q is unreachable from start room %q", id, w.StartRoomID))
		}
	}

	// Check that the map has at least one loop (no line-only maps)
	// A connected graph with N rooms has a loop iff it has an least N connections
	type connection struct{ a, b string }
	connections := make(map[connection]bool)
	hasJunction := false
	hasBranchEnd := false
	for id, room := range w.Rooms {
		if len(room.Exits) >= 3 {
			hasJunction = true
		}
		if len(room.Exits) == 1 {
			hasBranchEnd = true
		}
		for _, path := range room.Exits {
			a, b := id, path.DestinationID
			if a > b {
				a, b = b, a
			}
			if a != b {
				connections[connection{a, b}] = true
			}
		}
	}
	if len(connections) < len(w.Rooms) {
		errs = append(errs, fmt.Errorf("Room graph has no loops (found %d undirected connections across %d rooms)", len(connections), len(w.Rooms)))
	}
	// Check that the map has at least one optional branch
	if !hasJunction || !hasBranchEnd {
		errs = append(errs, fmt.Errorf("Room graph must have at least one optional branch (hasJunction=%v, hasBranchEnd=%v)", hasJunction, hasBranchEnd))
	}

	return errors.Join(errs...)
}

func (w *World) validateNPCs() error {
	var errs []error
	validBehaviors := []string{"friendly", "neutral", "hostile"}

	// Track which NPCs are referenced as a giver by at least one quest
	questGivers := make(map[string]bool)
	for _, q := range w.Quests {
		questGivers[q.GiverNPCID] = true
	}

	// Track distinct NPC roles (subject requires at least 3)
	roles := make(map[string]bool)

	// Verify NPC object content
	for key, npc := range w.NPCs {
		if len(npc.QuestIDs) > 0 {
			roles["quest_giver"] = true
		}
		if npc.IsMerchant {
			roles["merchant"] = true
		}
		if npc.Behavior == "hostile" {
			roles["enemy"] = true
		}
		if len(npc.QuestIDs) == 0 && !npc.IsMerchant && npc.Behavior != "hostile" {
			roles["dialogue"] = true
		}
		// Check that every NPC's map key matches its ID field
		if key != npc.ID {
			errs = append(errs, fmt.Errorf("NPC map key %q does not match its ID %q", key, npc.ID))
		}
		// Check that all NPC Behaviors are valid (friendly, neutral, hostile)
		if !slices.Contains(validBehaviors, npc.Behavior) {
			errs = append(errs, fmt.Errorf("Invalid behavior %q for NPC %q", npc.Behavior, key))
		}
		// Check that all NPC Stats are valid
		if npc.MaxHP <= 0 {
			errs = append(errs, fmt.Errorf("Invalid MaxHP %d for NPC %q (must be > 0)", npc.MaxHP, key))
		}
		if npc.CurrentHP < 0 || npc.CurrentHP > npc.MaxHP {
			errs = append(errs, fmt.Errorf("Invalid CurrentHP %d for NPC %q (must be between 0 and MaxHP %d)", npc.CurrentHP, key, npc.MaxHP))
		}
		if npc.Attack < 0 {
			errs = append(errs, fmt.Errorf("Invalid Attack %d for NPC %q (must be >= 0)", npc.Attack, key))
		}
		if npc.Defense < 0 {
			errs = append(errs, fmt.Errorf("Invalid Defense %d for NPC %q (must be >= 0)", npc.Defense, key))
		}
		// Check that all NPC DropIDs exist
		if npc.DropID != "" {
			if _, ok := w.Items[npc.DropID]; !ok {
				errs = append(errs, fmt.Errorf("Undefined drop item %q for NPC %q", npc.DropID, key))
			}
		}
		// Check that all NPC ShopItemIDs exist
		for _, itemID := range npc.ShopItemIDs {
			if _, ok := w.Items[itemID]; !ok {
				errs = append(errs, fmt.Errorf("Undefined shop item %q for NPC %q", itemID, key))
			}
		}
		// Check that IsMerchant matches whether ShopItemIDs is non-empty
		if npc.IsMerchant && len(npc.ShopItemIDs) == 0 {
			errs = append(errs, fmt.Errorf("NPC %q is marked as a merchant but has no ShopItemIDs", key))
		}
		if !npc.IsMerchant && len(npc.ShopItemIDs) > 0 {
			errs = append(errs, fmt.Errorf("NPC %q has ShopItemIDs but IsMerchant is false", key))
		}
		// Check that all quest giver NPCs are referenced by at least one quest
		if len(npc.QuestIDs) > 0 && !questGivers[key] {
			errs = append(errs, fmt.Errorf("NPC %q is marked as a quest giver but no quest references it", key))
		}
		// Check that all quest giver NPCs have valid QuestIDs
		for _, questID := range npc.QuestIDs {
			if _, ok := w.Quests[questID]; !ok {
				errs = append(errs, fmt.Errorf("NPC %q has undefined QuestID %q", key, questID))
			}
		}
	}

	// Check that there are at least 3 distinct NPC roles (subject requirement)
	if len(roles) < 3 {
		errs = append(errs, fmt.Errorf("World has only %d distinct NPC roles (subject requires at least 3)", len(roles)))
	}

	return errors.Join(errs...)
}

func (w *World) validateItems() error {
	var errs []error
	validTypes := []string{"weapon", "armor", "trinket", "consumable", "quest", "misc", "?"}

	// Check that there are at least 4 distinct items (subject requirement)
	if len(w.Items) < 4 {
		errs = append(errs, fmt.Errorf("World has only %d items (subject requires at least 4)", len(w.Items)))
	}

	obtainable := 0

	// Verify item object content
	for key, item := range w.Items {
		if item.Obtainable {
			obtainable++
		}
		// Check that every item's map key matches its ID field
		if key != item.ID {
			errs = append(errs, fmt.Errorf("Item map key %q does not match its ID %q", key, item.ID))
		}
		// Check that all item Types are valid (weapon, armor, trinket, consumable)
		if !slices.Contains(validTypes, item.Type) {
			errs = append(errs, fmt.Errorf("Invalid item type %q for item %q", item.Type, key))
		}
		// Check that all item Values and Stats are positive
		if item.Value < 0 {
			errs = append(errs, fmt.Errorf("Invalid Value %d for item %q (must be >= 0)", item.Value, key))
		}
		if item.Attack < 0 {
			errs = append(errs, fmt.Errorf("Invalid Attack %d for item %q (must be >= 0)", item.Attack, key))
		}
		if item.Defense < 0 {
			errs = append(errs, fmt.Errorf("Invalid Defense %d for item %q (must be >= 0)", item.Defense, key))
		}
		if item.MaxHP < 0 {
			errs = append(errs, fmt.Errorf("Invalid MaxHP %d for item %q (must be >= 0)", item.MaxHP, key))
		}
		if item.Heal < 0 {
			errs = append(errs, fmt.Errorf("Invalid Heal %d for item %q (must be >= 0)", item.Heal, key))
		}
	}

	// Check that at least 2 items are obtainable (subject requirement)
	if obtainable < 2 {
		errs = append(errs, fmt.Errorf("World has only %d obtainable items (subject requires at least 2)", obtainable))
	}

	return errors.Join(errs...)
}

func (w *World) validateQuests() error {
	var errs []error

	// Check that there are at least 2 quests (subject requirement)
	if len(w.Quests) < 2 {
		errs = append(errs, fmt.Errorf("World has only %d quests (subject requires at least 2)", len(w.Quests)))
	}

	// Verify quest object content
	for key, q := range w.Quests {
		// Check that every quest's map key matches its ID field
		if key != q.ID {
			errs = append(errs, fmt.Errorf("Quest map key %q does not match its ID %q", key, q.ID))
		}
		// Check that all quests have a valid quest giver
		if giver, ok := w.NPCs[q.GiverNPCID]; !ok {
			errs = append(errs, fmt.Errorf("Undefined quest giver %q for quest %q", q.GiverNPCID, key))
		} else if !slices.Contains(giver.QuestIDs, key) {
			errs = append(errs, fmt.Errorf("Quest %q giver %q does not list it in QuestIDs", key, q.GiverNPCID))
		}
		// Check that all quests have a valid Type and matching Target
		if q.Target.Count <= 0 {
			errs = append(errs, fmt.Errorf("Invalid Target.Count %d for quest %q (must be > 0)", q.Target.Count, key))
		}
		switch q.Type {
		case "explore":
			if _, ok := w.Rooms[q.Target.ID]; !ok {
				errs = append(errs, fmt.Errorf("Explore quest %q targets undefined room %q", key, q.Target.ID))
			}
		case "defeat":
			if _, ok := w.NPCs[q.Target.ID]; !ok {
				errs = append(errs, fmt.Errorf("Defeat quest %q targets undefined NPC %q", key, q.Target.ID))
			}
		case "talk":
			if _, ok := w.NPCs[q.Target.ID]; !ok {
				errs = append(errs, fmt.Errorf("Talk quest %q targets undefined NPC %q", key, q.Target.ID))
			}
		case "fetch":
			if _, ok := w.Items[q.Target.ID]; !ok {
				errs = append(errs, fmt.Errorf("Fetch quest %q targets undefined item %q", key, q.Target.ID))
			}
		case "deliver":
			if _, ok := w.Items[q.Target.ID]; !ok {
				errs = append(errs, fmt.Errorf("Deliver quest %q targets undefined item %q", key, q.Target.ID))
			}
			if _, ok := w.NPCs[q.RecipientNPCID]; !ok {
				errs = append(errs, fmt.Errorf("Deliver quest %q has undefined recipient NPC %q", key, q.RecipientNPCID))
			}
		case "?":
			// Placeholder quest type while world data is in progress
		default:
			errs = append(errs, fmt.Errorf("Invalid quest type %q for quest %q", q.Type, key))
		}
		if q.Type != "deliver" && q.RecipientNPCID != "" {
			errs = append(errs, fmt.Errorf("Non-deliver quest %q must not define RecipientNPCID %q", key, q.RecipientNPCID))
		}
		// Check that all quest PrerequisiteIDs exist in Quests
		for _, prereqID := range q.PrerequisiteIDs {
			if _, ok := w.Quests[prereqID]; !ok {
				errs = append(errs, fmt.Errorf("Undefined prerequisite quest %q for quest %q", prereqID, key))
			}
		}
		// Check that all quest RewardItemIDs exist in Items and RewardCurrency is positive
		for _, itemID := range q.RewardItemIDs {
			if _, ok := w.Items[itemID]; !ok {
				errs = append(errs, fmt.Errorf("Undefined reward item %q for quest %q", itemID, key))
			}
		}
		if q.RewardCurrency < 0 {
			errs = append(errs, fmt.Errorf("Invalid RewardCurrency %d for quest %q (must be >= 0)", q.RewardCurrency, key))
		}
	}

	// Check for circular dependencies in quest PrerequisiteIDs
	// 0 = unvisited, 1 = currently visiting, 2 = done
	state := make(map[string]int)
	var hasCycle func(id string) bool
	hasCycle = func(id string) bool {
		state[id] = 1
		q, ok := w.Quests[id]
		if ok {
			for _, prereqID := range q.PrerequisiteIDs {
				if state[prereqID] == 1 {
					return true
				}
				if state[prereqID] == 0 && hasCycle(prereqID) {
					return true
				}
			}
		}
		state[id] = 2
		return false
	}
	for id := range w.Quests {
		if state[id] == 0 && hasCycle(id) {
			errs = append(errs, fmt.Errorf("Circular prerequisite dependency detected involving quest %q", id))
		}
	}

	return errors.Join(errs...)
}

func (w *World) Validate() error {
	return errors.Join(
		w.validateRooms(),
		w.validateNPCs(),
		w.validateItems(),
		w.validateQuests(),
	)
}

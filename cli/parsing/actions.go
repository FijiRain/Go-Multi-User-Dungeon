package parsing

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"tap/internal/world"
)

func ParseAction(actionMessage string) string {
	trimmed := strings.TrimSpace(actionMessage)
	if trimmed == "" || trimmed == "OK" {
		return ""
	}
	trimmed = strings.TrimPrefix(trimmed, "OK ")
	trimmed = strings.TrimSpace(trimmed)

	// JSON array (e.g. INVENTORY -> []string)
	if strings.HasPrefix(trimmed, "[") {
		return parseJSONArray(trimmed)
	}
	if trimmed == "null" {
		return "None."
	}

	// JSON object (RFC structs, WHO, EQUIPMENT, etc.)
	if strings.HasPrefix(trimmed, "{") {
		return parseJSONObject(trimmed)
	}

	// Plain-text OK responses
	switch trimmed {
	case "connected":
		return "Connected to the game."
	case "bye":
		return "Goodbye!"
	case "ambush":
		return "Ambush! You have entered combat."
	case "enemies":
		return "You have entered combat."
	}

	if after, ok := strings.CutPrefix(trimmed, "hello "); ok {
		return fmt.Sprintf("Connected to server (%s).", after)
	}

	if key, val, ok := strings.Cut(trimmed, "="); ok && !strings.Contains(key, " ") {
		switch key {
		case "room":
			return fmt.Sprintf("Moved to room: %s", val)
		case "taken":
			return fmt.Sprintf("Picked up: %s", val)
		case "dropped":
			return fmt.Sprintf("Dropped: %s", val)
		case "group":
			return fmt.Sprintf("Group: %s", val)
		case "invited":
			return fmt.Sprintf("Invited %s to the group.", val)
		}
	}

	if n, err := strconv.Atoi(trimmed); err == nil {
		return fmt.Sprintf("%dg", n)
	}

	return trimmed
}

func parseJSONArray(raw string) string {
	var items []any
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return raw
	}
	if len(items) == 0 {
		return "Empty."
	}
	return strings.TrimRight(formatSlice(items, 0), "\n")
}

func parseJSONObject(raw string) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return raw
	}

	// RFCRoomInfo (LOOK)
	if _, hasRoom := m["room"].(map[string]any); hasRoom {
		var info world.RFCRoomInfo
		if err := json.Unmarshal([]byte(raw), &info); err == nil {
			return formatRoomInfo(info)
		}
	}

	// WHO ({"room": [...], "server": N})
	if _, hasRoomSlice := m["room"].([]any); hasRoomSlice {
		if _, hasServer := m["server"]; hasServer {
			return formatWho(m)
		}
	}

	// RFCCombatLog (ATTACK / DEFEND / FLEE)
	if _, hasCombat := m["combat_status"]; hasCombat {
		var log world.RFCCombatLog
		if err := json.Unmarshal([]byte(raw), &log); err == nil {
			return formatCombatLog(log)
		}
	}

	// RFCPlayerStatus (STATUS)
	if _, hasMaxHP := m["max_hp"]; hasMaxHP {
		if _, hasHP := m["hp"]; hasHP {
			var status world.RFCPlayerStatus
			if err := json.Unmarshal([]byte(raw), &status); err == nil {
				return formatPlayerStatus(status)
			}
		}
	}

	// RFCInspection (INSPECT)
	if _, hasTargetType := m["target_type"]; hasTargetType {
		var insp world.RFCInspection
		if err := json.Unmarshal([]byte(raw), &insp); err == nil {
			return formatInspection(insp)
		}
	}

	// RFCQuestStatus
	if _, hasQuest := m["quest_id"]; hasQuest {
		if _, hasProgress := m["current_progress"]; hasProgress {
			var qs world.RFCQuestStatus
			if err := json.Unmarshal([]byte(raw), &qs); err == nil {
				return formatQuestStatus(qs)
			}
		}
		if _, hasReward := m["reward_currency"]; hasReward {
			var sub world.RFCQuestSubmission
			if err := json.Unmarshal([]byte(raw), &sub); err == nil {
				return formatQuestSubmission(sub)
			}
		}
	}

	// RFCTransaction (BUY / SELL)
	if _, hasMerchant := m["merchant_id"]; hasMerchant {
		var tx world.RFCTransaction
		if err := json.Unmarshal([]byte(raw), &tx); err == nil {
			return formatTransaction(tx)
		}
	}

	// Generic fallback (EQUIPMENT map, future JSON responses)
	if len(m) == 0 {
		return "None."
	}
	return strings.TrimRight(formatMap(m, 0), "\n")
}

func formatRoomInfo(info world.RFCRoomInfo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "─── %s ───\n", info.Room.Name)
	if info.Room.Description != "" {
		fmt.Fprintf(&b, "%s\n", info.Room.Description)
	}

	if len(info.Room.Exits) > 0 {
		dirs := make([]string, 0, len(info.Room.Exits))
		for dir := range info.Room.Exits {
			dirs = append(dirs, dir)
		}
		slices.Sort(dirs)
		exits := make([]string, 0, len(dirs))
		for _, dir := range dirs {
			exits = append(exits, fmt.Sprintf("%s -> %s", dir, info.Room.Exits[dir]))
		}
		fmt.Fprintf(&b, "Exits:   %s\n", strings.Join(exits, ", "))
	}

	if len(info.Players) > 0 {
		fmt.Fprintf(&b, "Players: %s\n", strings.Join(info.Players, ", "))
	}
	if len(info.NPCs) > 0 {
		npcs := info.NPCs
		if len(info.Enemies) > 0 {
			enemyCounts := make(map[string]int, len(info.Enemies))
			for _, e := range info.Enemies {
				enemyCounts[e]++
			}
			filtered := make([]string, 0, len(info.NPCs))
			for _, n := range info.NPCs {
				if enemyCounts[n] > 0 {
					enemyCounts[n]--
					continue
				}
				filtered = append(filtered, n)
			}
			npcs = filtered
		}
		if len(npcs) > 0 {
			fmt.Fprintf(&b, "NPCs:    %s\n", strings.Join(formatNPCList(npcs), ", "))
		}
	}
	if len(info.Enemies) > 0 {
		fmt.Fprintf(&b, "Enemies: %s\n", strings.Join(formatNPCList(info.Enemies), ", "))
	}
	if len(info.Items) > 0 {
		fmt.Fprintf(&b, "Items:   %s\n", strings.Join(info.Items, ", "))
	}

	return strings.TrimRight(b.String(), "\n")
}

func formatNPCList(npcs []string) []string {
	counts := make(map[string]int, len(npcs))
	order := make([]string, 0, len(npcs))
	for _, name := range npcs {
		if counts[name] == 0 {
			order = append(order, name)
		}
		counts[name]++
	}
	formatted := make([]string, 0, len(order))
	for _, name := range order {
		if counts[name] > 1 {
			formatted = append(formatted, fmt.Sprintf("%s (x%d)", name, counts[name]))
		} else {
			formatted = append(formatted, name)
		}
	}
	return formatted
}

func formatWho(m map[string]any) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Players online: %v\n", m["server"])
	if roomPlayers, ok := m["room"].([]any); ok && len(roomPlayers) > 0 {
		names := make([]string, 0, len(roomPlayers))
		for _, p := range roomPlayers {
			names = append(names, fmt.Sprint(p))
		}
		fmt.Fprintf(&b, "In this room:   %s", strings.Join(names, ", "))
	}
	return strings.TrimRight(b.String(), "\n")
}

func formatCombatLog(c world.RFCCombatLog) string {
	var b strings.Builder
	if c.Defended {
		fmt.Fprintf(&b, "You brace for impact.\n")
	}
	if c.DamageDealt > 0 {
		fmt.Fprintf(&b, "Dealt %d damage to %s.\n", c.DamageDealt, c.TargetID)
	}
	if c.DamageReceived > 0 {
		fmt.Fprintf(&b, "Received %d damage.\n", c.DamageReceived)
	}
	if c.TargetKilled {
		fmt.Fprintf(&b, "%s was defeated!\n", c.TargetID)
	}
	if c.Loot != "" {
		fmt.Fprintf(&b, "Looted: %s\n", c.Loot)
	}
	fmt.Fprintf(&b, "Your HP: %d/%d", c.PlayerHP, c.PlayerMaxHP)
	if c.TargetID != "" && c.TargetMaxHP > 0 {
		fmt.Fprintf(&b, " | %s HP: %d/%d", c.TargetID, c.TargetHP, c.TargetMaxHP)
	}
	if c.CombatStatus != "" {
		fmt.Fprintf(&b, " [%s]", c.CombatStatus)
	}
	if c.CombatStatus == "defeat" {
		fmt.Fprintf(&b, "\nYou were defeated and respawned at your last safe zone.")
	}
	return b.String()
}

func formatPlayerStatus(s world.RFCPlayerStatus) string {
	var combat string
	if s.InCombat {
		combat = "In combat"
	} else {
		combat = "Idle"
	}
	res := fmt.Sprintf("HP: %d/%d (%s) | Status: %s\n", s.CurrentHP, s.MaxHP, s.Status, combat)
	res += fmt.Sprintf("Attack: %d | Defense: %d", s.Attack, s.Defense)
	if s.GroupID != "" {
		res += fmt.Sprintf(" | Group: %s", s.GroupID)
	}
	return res
}

func formatInspection(i world.RFCInspection) string {
	var b strings.Builder
	fmt.Fprintf(&b, "─── %s (%s) ───\n", i.Name, i.TargetType)
	if i.Description != "" {
		fmt.Fprintf(&b, "%s\n", i.Description)
	}
	if i.ItemDetails != nil {
		if i.ItemDetails.Quality != "" {
			fmt.Fprintf(&b, "Type: %s | Quality: %s | Value: %d\n", i.ItemDetails.Type, i.ItemDetails.Quality, i.ItemDetails.Value)
		} else {
			fmt.Fprintf(&b, "Type: %s | Value: %d\n", i.ItemDetails.Type, i.ItemDetails.Value)
		}
		var stats []string
		if i.ItemDetails.Stats.Attack != 0 {
			stats = append(stats, fmt.Sprintf("ATK +%d", i.ItemDetails.Stats.Attack))
		}
		if i.ItemDetails.Stats.Defense != 0 {
			stats = append(stats, fmt.Sprintf("DEF +%d", i.ItemDetails.Stats.Defense))
		}
		if i.ItemDetails.Stats.MaxHP != 0 {
			stats = append(stats, fmt.Sprintf("MaxHP +%d", i.ItemDetails.Stats.MaxHP))
		}
		if i.ItemDetails.Stats.Heal != 0 {
			stats = append(stats, fmt.Sprintf("Heal +%d", i.ItemDetails.Stats.Heal))
		}
		if len(stats) > 0 {
			fmt.Fprintf(&b, "Stats: %s\n", strings.Join(stats, ", "))
		}
	}
	if i.NPCDetails != nil {
		fmt.Fprintf(&b, "Behavior: %s\n", i.NPCDetails.Behavior)
		if i.NPCDetails.Stats != nil {
			fmt.Fprintf(&b, "HP: %d/%d | ATK: %d | DEF: %d\n",
				i.NPCDetails.Stats.CurrentHP, i.NPCDetails.Stats.MaxHP, i.NPCDetails.Stats.Attack, i.NPCDetails.Stats.Defense)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func formatQuestStatus(q world.RFCQuestStatus) string {
	return fmt.Sprintf("Quest: %s - %s (%d/%d)", q.QuestName, q.Target, q.CurrentProgress, q.TargetRequirement)
}

func formatQuestSubmission(q world.RFCQuestSubmission) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Quest completed: %s!", q.QuestName)
	if q.RewardCurrency > 0 {
		fmt.Fprintf(&b, "\nReward currency: %d", q.RewardCurrency)
	}
	if len(q.RewardItems) > 0 {
		fmt.Fprintf(&b, "\nReward items: %s", strings.Join(q.RewardItems, ", "))
	}
	return b.String()
}

func formatTransaction(tx world.RFCTransaction) string {
	var b strings.Builder
	if tx.MerchantDialogue != "" {
		fmt.Fprintf(&b, "%s: \"%s\"\n", tx.MerchantName, tx.MerchantDialogue)
	}
	fmt.Fprintf(&b, "Item: %s | Change: %+d | Balance: %d", tx.ItemName, tx.Gain, tx.PlayerBalance)
	return b.String()
}

func formatMap(content map[string]any, indent int) string {
	var b strings.Builder
	pad := strings.Repeat("  ", indent)

	keys := make([]string, 0, len(content))
	for k := range content {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	for _, key := range keys {
		switch v := content[key].(type) {
		case map[string]any:
			if len(v) == 0 {
				fmt.Fprintf(&b, "%s%s: {}\n", pad, key)
			} else {
				fmt.Fprintf(&b, "%s%s:\n%s", pad, key, formatMap(v, indent+1))
			}
		case []any:
			if len(v) == 0 {
				fmt.Fprintf(&b, "%s%s: []\n", pad, key)
			} else {
				fmt.Fprintf(&b, "%s%s:\n%s", pad, key, formatSlice(v, indent+1))
			}
		case string:
			if v == "" {
				fmt.Fprintf(&b, "%s%s: none\n", pad, key)
			} else {
				fmt.Fprintf(&b, "%s%s: %s\n", pad, key, v)
			}
		case nil:
			fmt.Fprintf(&b, "%s%s: none\n", pad, key)
		default:
			fmt.Fprintf(&b, "%s%s: %v\n", pad, key, v)
		}
	}
	return b.String()
}

func formatSlice(items []any, indent int) string {
	var b strings.Builder
	pad := strings.Repeat("  ", indent)

	for _, item := range items {
		switch v := item.(type) {
		case map[string]any:
			fmt.Fprintf(&b, "%s-\n%s", pad, formatMap(v, indent+1))
		case []any:
			fmt.Fprintf(&b, "%s-\n%s", pad, formatSlice(v, indent+1))
		case nil:
			fmt.Fprintf(&b, "%s- none\n", pad)
		default:
			fmt.Fprintf(&b, "%s- %v\n", pad, v)
		}
	}
	return b.String()
}

package parsing

import (
	"encoding/json"
	"fmt"
	"strings"
	"tap/internal/world"
)

func ParseEvent(eventMessage string) string {
	trimmed := strings.TrimSpace(eventMessage)
	trimmed = strings.TrimPrefix(trimmed, "EVT ")

	parts := strings.Fields(trimmed)
	if len(parts) < 2 {
		return eventMessage
	}

	switch parts[0] {
	case "GLOBAL":
		if len(parts) >= 4 && parts[1] == "CHAT" {
			return fmt.Sprintf("[GLOBAL] %s: %s", parts[2], strings.Join(parts[3:], " "))
		}
		return eventMessage

	case "ROOM":
		switch parts[1] {
		case "CHAT":
			if len(parts) >= 4 {
				return fmt.Sprintf("[ROOM] %s: %s", parts[2], strings.Join(parts[3:], " "))
			}
		case "PRESENCE":
			if len(parts) >= 4 {
				switch parts[2] {
				case "ENTER":
					return fmt.Sprintf("[ROOM] Player %s has entered the room.", parts[3])
				case "LEAVE":
					return fmt.Sprintf("[ROOM] Player %s has left the room.", parts[3])
				}
			}
		case "COMBAT":
			if len(parts) >= 4 {
				var log world.RFCCombatLog
				if err := json.Unmarshal([]byte(strings.Join(parts[3:], " ")), &log); err == nil {
					return formatRoomCombat(parts[2], log)
				}
			}
		}
		return eventMessage

	case "STATS":
		if key, count, ok := strings.Cut(parts[1], "="); ok && key == "players" {
			return fmt.Sprintf("Players online: %s", count)
		}
		return eventMessage

	case "GROUP":
		switch parts[1] {
		case "CHAT":
			if len(parts) >= 4 {
				return fmt.Sprintf("[GROUP] %s: %s", parts[2], strings.Join(parts[3:], " "))
			}
		case "INVITE":
			if len(parts) >= 3 {
				return fmt.Sprintf("[GROUP] Group invite: %s", strings.Join(parts[2:], " "))
			}
		case "JOIN":
			if len(parts) >= 3 {
				return fmt.Sprintf("[GROUP] Player %s has joined the group.", parts[2])
			}
		case "LEAVE":
			if len(parts) >= 3 {
				return fmt.Sprintf("[GROUP] Player %s has left the group.", parts[2])
			}
		}
		return eventMessage

	default:
		return eventMessage
	}
}

func formatRoomCombat(player string, c world.RFCCombatLog) string {
	var parts []string
	if c.Defended {
		parts = append(parts, fmt.Sprintf("%s defended.", player))
	}
	if c.DamageDealt > 0 {
		parts = append(parts, fmt.Sprintf("%s dealt %d damage to %s.", player, c.DamageDealt, c.TargetID))
	}
	if c.DamageReceived > 0 {
		parts = append(parts, fmt.Sprintf("%s received %d damage.", player, c.DamageReceived))
	}
	if c.TargetKilled {
		parts = append(parts, fmt.Sprintf("%s was defeated!", c.TargetID))
	}
	if c.Loot != "" {
		parts = append(parts, fmt.Sprintf("Looted: %s.", c.Loot))
	}
	hp := fmt.Sprintf("%s HP: %d/%d", player, c.PlayerHP, c.PlayerMaxHP)
	if c.TargetID != "" && c.TargetMaxHP > 0 {
		hp += fmt.Sprintf(" | %s HP: %d/%d", c.TargetID, c.TargetHP, c.TargetMaxHP)
	}
	if c.CombatStatus != "" {
		hp += fmt.Sprintf(" [%s]", c.CombatStatus)
	}
	parts = append(parts, hp)
	return "[ROOM] " + strings.Join(parts, " ")
}

package parsing

import (
	"fmt"
	"strings"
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

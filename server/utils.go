package main

import (
	"fmt"
	"log/slog"
	"os"
	"tap/protocol"
	"time"
)

// 2 loggers parsable for StdOut and StdErr
var InfLogger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
var ErrLogger = slog.New(slog.NewJSONHandler(os.Stderr, nil))

func printLaunching() {
	fmt.Println("[LAUNCHING TAP SERVER]")
	time.Sleep(500 * time.Millisecond)
	for range 3 {
		fmt.Print(".")
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println()
	fmt.Println("[SERVER IS RUNNING]")
	fmt.Println()
}

func (c *Client) logAndClient(flag string, msg string) {
	// Mutex protects simultaneous log reception on a client socket
	c.clientMu.Lock()
	defer c.clientMu.Unlock()

	ip := c.clientCon.RemoteAddr().String()
	var err error

	switch flag {
	case "ok":
		if msg != "" {
			_, err = fmt.Fprintf(c.clientCon, "OK %s\n", msg)
		} else {
			_, err = fmt.Fprintf(c.clientCon, "OK\n")
		}
		// security if a client send a message and another one disconnect at the same time
		if err != nil {
			ErrLogger.Error(protocol.ErrSendfailed.Error(), "ip", ip, "error", err)
			return
		}
		InfLogger.Info("server response", "ip", ip, "status", "OK", "detail", msg)

	case "evt":
		_, err = fmt.Fprintf(c.clientCon, "EVT %s\n", msg)
		if err != nil {
			ErrLogger.Error(protocol.ErrSendfailed.Error(), "ip", ip, "error", err)
			return
		}
		InfLogger.Info("server response", "ip", ip, "status", "EVT", "detail", msg)

	default:
		_, err = fmt.Fprintf(c.clientCon, "ERR %s\n", msg)
		if err != nil {
			ErrLogger.Error(protocol.ErrSendfailed.Error(), "ip", ip, "error", err)
			return
		}
		ErrLogger.Warn("server response", "ip", ip, "status", "ERR", "detail", msg)
	}
}

var helpCommands = map[string]string{
	"CONNECT <username>":                 "Authenticate and enter the world with the chosen username.",
	"QUIT":                               "Disconnect from the server and leave the game.",
	"HELP":                               "List all available commands and their descriptions.",
	"WHO":                                "Show players in the current room and total players online.",
	"LOOK":                               "Describe the current room, exits, items, NPCs, and players.",
	"MOVE <direction>":                   "Travel through an exit to an adjacent room.",
	"INSPECT <target>":                   "View detailed information about an item or NPC in reach.",
	"TALK <npc>":                         "Speak with a friendly NPC in the current room.",
	"CHAT <GLOBAL|ROOM|GROUP> <message>": "Send a chat message to the server, current room, or your group.",
	"GROUP CREATE <name>":                "Create a new player group.",
	"GROUP INVITE <player>":              "Invite another player to your group (leader only).",
	"GROUP JOIN <name>":                  "Accept an invitation and join a group.",
	"GROUP LEAVE":                        "Leave your current group.",
	"GROUP MEMBERS <name>":               "List the members of a group.",
	"INVENTORY":                          "Display the items currently in your inventory.",
	"TAKE <item>":                        "Pick up an item from the current room.",
	"DROP <item>":                        "Drop an unequipped item into the current room.",
	"EQUIPMENT":                          "Show your currently equipped weapon, armor, and trinket.",
	"EQUIP <item>":                       "Equip a weapon, armor, or trinket from your inventory.",
	"UNEQUIP <slot|item>":                "Unequip an item back into your inventory.",
	"USE <item>":                         "Consume a healing item from your inventory to restore HP.",
	"SHOP <merchant>":                    "View items and prices sold by a merchant in the room.",
	"BUY <item>":                         "Buy an item from a merchant in the current room.",
	"SELL <item>":                        "Sell an item from your inventory to a merchant in the room.",
	"BALANCE":                            "Check your current gold balance.",
	"QUEST ACCEPT <target>":              "Accept an available quest from an NPC or quest reference.",
	"QUEST STATUS <quest>":               "Check your progress on an ongoing quest.",
	"QUEST SUBMIT <target>":              "Complete a ready quest and collect its rewards.",
	"QUESTS":                             "List your currently ongoing quests.",
	"ATTACK <enemy>":                     "Start combat or strike an enemy during your turn.",
	"DEFEND":                             "Brace to reduce incoming enemy damage during combat.",
	"FLEE":                               "Attempt to escape from an active combat encounter.",
	"STATUS":                             "View your HP, health state, and current group.",
}

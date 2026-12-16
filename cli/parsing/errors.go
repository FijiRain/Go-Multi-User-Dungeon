package parsing

import (
	"strings"
)

func ParseError(errorMessage string) string {
	parts := strings.Fields(errorMessage)
	if len(parts) < 2 {
		return errorMessage
	}

	msgID := parts[1]
	switch msgID {
	// Authentication / session errors
	case "NAME_IN_USE":
		return "Username is already taken."
	case "MISSING_USERNAME":
		return "Please provide a username."
	case "NOT_AUTHENTICATED":
		return "You must connect first."
	case "ALREADY_CONNECTED":
		return "You are already connected."

	// Movement / world lookup errors
	case "NO_EXIT":
		return "No exit in that direction."
	case "IN_COMBAT":
		return "You cannot do that while in combat."
	case "PLAYER_NOT_FOUND":
		return "Player not found."
	case "ROOM_NOT_FOUND":
		return "Room not found."
	case "ENEMY_NOT_FOUND":
		return "Enemy not found."
	case "GROUP_NOT_FOUND":
		return "Group not found."

	// Input / parsing errors
	case "INVALID_UTF8":
		return "Invalid input encoding."
	case "EMPTY_LINE":
		return "Please enter a command."
	case "INVALID_SCOPE":
		return "Invalid chat scope."
	case "EMPTY_MESSAGE":
		return "Message cannot be empty."
	case "MISSING_ARGUMENT":
		return "Missing required argument."
	case "UNKNOWN_COMMAND":
		return "Unknown command."
	case "UNKNOWN_GROUP_COMMAND":
		return "Unknown group command. Use CREATE, INVITE, JOIN, LEAVE, or MEMBERS."
	case "UNKNOWN_QUEST_COMMAND":
		return "Unknown quest command. Use STATUS, ACCEPT, or SUBMIT."

	// Group errors
	case "NOT_IN_GROUP":
		return "You are not in a group."
	case "ALREADY_IN_GROUP":
		return "Already in a group."
	case "GROUP_ALREADY_EXISTS":
		return "A group with that name already exists."
	case "NOT_GROUP_LEADER":
		return "Only the group leader can do that."
	case "NOT_INVITED_TO_GROUP":
		return "You have not been invited to that group."

	// Inventory, equipment, and consumable errors
	case "ITEM_NOT_FOUND":
		return "Item not found."
	case "ITEM_NOT_IN_INVENTORY":
		return "That item is not in your inventory."
	case "ITEM_NOT_OBTAINABLE":
		return "You cannot pick up that item."
	case "ITEM_NOT_EQUIPPABLE":
		return "That item cannot be equipped."
	case "ITEM_NOT_EQUIPPED":
		return "That item is not currently equipped."
	case "ITEM_EQUIPPED":
		return "Unequip that item first."
	case "ITEM_NOT_CONSUMABLE":
		return "That item cannot be consumed."

	// NPC, dialogue, and quest errors
	case "NPC_NOT_FOUND":
		return "NPC not found."
	case "NPC_NOT_HOSTILE":
		return "That NPC is not hostile."
	case "NO_QUEST_AVAILABLE":
		return "No quest available."
	case "NPC_IS_HOSTILE":
		return "That NPC is hostile and won't talk to you."
	case "NPC_IS_DEAD":
		return "That NPC is dead."

	// Combat errors
	case "NOT_IN_COMBAT":
		return "You are not in combat."
	case "ALREADY_IN_COMBAT":
		return "You are already in combat."
	case "NO_ENEMY_PRESENT":
		return "There is no enemy here."
	case "FLEE_FAILED":
		return "Failed to flee from combat."

	// Merchant and shop errors
	case "NPC_NOT_MERCHANT":
		return "That NPC is not a merchant."
	case "NO_SELLER_FOR_ITEM":
		return "No merchant here sells that item."
	case "INSUFFICIENT_FUNDS":
		return "You don't have enough currency."
	case "ITEM_NOT_SELLABLE":
		return "That item cannot be sold."

	// Connection / server errors
	case "CONNECTION_FAILED":
		return "Connection failed."
	case "SEND_FAILED":
		return "Failed to send message."

	default:
		return errorMessage
	}
}

package protocol

import (
	"errors"
)

// RFC given errors _______________________________________________
var (
	ErrNameInUse        = errors.New("201 NAME_IN_USE")
	ErrNoExit           = errors.New("301 NO_EXIT")
	ErrNotInGroup       = errors.New("401 NOT_IN_GROUP")
	ErrAlreadyInGroup   = errors.New("402 ALREADY_IN_GROUP")
	ErrItemNotFound     = errors.New("404 ITEM_NOT_FOUND")
	ErrItemNotInventory = errors.New("404 ITEM_NOT_IN_INVENTORY")
	ErrNPCNotFound      = errors.New("404 NPC_NOT_FOUND")
	ErrNPCNotHostile    = errors.New("405 NPC_NOT_HOSTILE")
	ErrNoQuest          = errors.New("406 NO_QUEST_AVAILABLE")
	ErrConnectionFailed = errors.New("900 CONNECTION_FAILED")
	ErrSendfailed       = errors.New("901 SEND_FAILED")
)

// RFC extensions _______________________________________________
// Input/parsing errors
var (
	ErrInvalidUTF8    = errors.New("400 INVALID_UTF8")
	ErrOnlySpaces     = errors.New("400 EMPTY_LINE")
	ErrScope          = errors.New("400 INVALID_SCOPE")
	ErrEmptyMsg       = errors.New("400 EMPTY_MESSAGE")
	ErrMissingArg     = errors.New("400 MISSING_ARGUMENT")
	ErrUnknownCommand = errors.New("400 UNKNOWN_COMMAND")
	ErrGroupCmd       = errors.New("400 UNKNOWN_GROUP_COMMAND")
	ErrForbChar       = errors.New("400 FORBIDDEN_CHARACTER")
	ErrTooLong        = errors.New("400 LINE_TOO_LONG")
	ErrFlood          = errors.New("429 RATE_LIMITED")
)

// Authentication/session errors
var (
	ErrMissingUsername  = errors.New("202 MISSING_USERNAME")
	ErrNotAuthenticated = errors.New("203 NOT_AUTHENTICATED")
	ErrAlreadyConnected = errors.New("204 ALREADY_CONNECTED")
	ErrSpaceInPseudo    = errors.New("205 SPACE_IN_USERNAME")
)

// Movement/world lookup errors
var (
	ErrInCombat       = errors.New("302 IN_COMBAT")
	ErrPlayerNotFound = errors.New("404 PLAYER_NOT_FOUND")
	ErrRoomNotFound   = errors.New("404 ROOM_NOT_FOUND")
	ErrEnemyNotFound  = errors.New("404 ENEMY_NOT_FOUND")
	ErrGroupNotFound  = errors.New("404 GROUP_NOT_FOUND")
)

// Inventory, equipment and consumable errors
var (
	ErrItemNotObtainable = errors.New("407 ITEM_NOT_OBTAINABLE")
	ErrItemNotEquippable = errors.New("408 ITEM_NOT_EQUIPPABLE")
	ErrItemNotEquipped   = errors.New("409 ITEM_NOT_EQUIPPED")
	ErrItemEquipped      = errors.New("410 ITEM_EQUIPPED")
	ErrItemNotConsumable = errors.New("411 ITEM_NOT_CONSUMABLE")
)

// NPC and dialogue errors
var (
	ErrNPCHostile = errors.New("412 NPC_IS_HOSTILE")
	ErrNPCDead    = errors.New("413 NPC_IS_DEAD")
)

// Combat errors
var (
	ErrNotInCombat     = errors.New("414 NOT_IN_COMBAT")
	ErrAlreadyInCombat = errors.New("415 ALREADY_IN_COMBAT")
	ErrNoEnemyPresent  = errors.New("416 NO_ENEMY_PRESENT")
	ErrFleeFailed      = errors.New("417 FLEE_FAILED")
)

// Group errors
var (
	ErrGroupAlreadyExists = errors.New("418 GROUP_ALREADY_EXISTS")
	ErrNotGroupLeader     = errors.New("419 NOT_GROUP_LEADER")
	ErrNotInvitedToGroup  = errors.New("420 NOT_INVITED_TO_GROUP")
)

// Quest errors
var (
	ErrQuestCmd = errors.New("400 UNKNOWN_QUEST_COMMAND")
)

// Merchant and shop errors
var (
	ErrNPCNotMerchant    = errors.New("421 NPC_NOT_MERCHANT")
	ErrNoSellerForItem   = errors.New("422 NO_SELLER_FOR_ITEM")
	ErrInsufficientFunds = errors.New("423 INSUFFICIENT_FUNDS")
	ErrItemNotSellable   = errors.New("424 ITEM_NOT_SELLABLE")
)

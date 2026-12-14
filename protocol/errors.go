package protocol

import (
	"errors"
)

// Custom errors
var (
	// Input & parsing errors
	ErrInvalidUTF8    = errors.New("400 INVALID_UTF8")
	ErrOnlySpaces     = errors.New("400 EMPTY_LINE")
	ErrScope          = errors.New("400 INVALID_SCOPE")
	ErrEmptyMsg       = errors.New("400 EMPTY_MESSAGE")
	ErrUnknownCommand = errors.New("400 UNKNOWN_COMMAND")

	// Auth & session custom errors
	ErrMissingUsername  = errors.New("202 MISSING_USERNAME")
	ErrNotAuthenticated = errors.New("203 NOT_AUTHENTICATED")
	ErrAlreadyConnected = errors.New("204 ALREADY_CONNECTED")

	// RFC given errors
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

	// Game logic custom errors
	ErrInCombat          = errors.New("302 IN_COMBAT")
	ErrMissingArg        = errors.New("400 MISSING_ARGUMENT")
	ErrPlayerNotFound    = errors.New("404 PLAYER_NOT_FOUND")
	ErrRoomNotFound      = errors.New("404 ROOM_NOT_FOUND")
	ErrEnemyNotFound     = errors.New("404 ENEMY_NOT_FOUND")
	ErrItemNotObtainable = errors.New("407 ITEM_NOT_OBTAINABLE")
	ErrItemNotEquippable = errors.New("408 ITEM_NOT_EQUIPPABLE")
	ErrItemNotEquipped   = errors.New("409 ITEM_NOT_EQUIPPED")
	ErrItemEquipped  	 = errors.New("410 ITEM_EQUIPPED")
	ErrItemNotConsumable = errors.New("411 ITEM_NOT_CONSUMABLE")
	ErrNPCHostile        = errors.New("412 NPC_IS_HOSTILE")
	ErrNPCDead           = errors.New("413 NPC_IS_DEAD")
	ErrNotInCombat       = errors.New("414 NOT_IN_COMBAT")
	ErrAlreadyInCombat   = errors.New("415 ALREADY_IN_COMBAT")
	ErrNoEnemyPresent    = errors.New("416 NO_ENEMY_PRESENT")
	ErrFleeFailed        = errors.New("417 FLEE_FAILED")
)

package protocol

import (
	"errors"
)

// Custom errors
var (
	ErrInvalidUTF8      = errors.New("Invalid UTF-8 format")
	ErrOnlySpaces       = errors.New("Empty line")
	ErrScope            = errors.New("Invalid Scope - Scopes: GLOBAL, GROUP, ROOM")
	ErrEmptyMsg         = errors.New("Your message is empty")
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

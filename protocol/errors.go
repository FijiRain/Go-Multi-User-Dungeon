package protocol

import (
	"errors"
)

// Custom errors
var (
	ErrInvalidUTF8      = errors.New("ERR Invalid UTF-8 format")
	ErrOnlySpaces       = errors.New("ERR Empty line")
	ErrNameInUse        = errors.New("ERR 201 NAME_IN_USE")
	ErrNoExit        	= errors.New("ERR 301 NO_EXIT")
	ErrNotInGroup		= errors.New("ERR 401 NOT_IN_GROUP")
	ErrAlreadyInGroup	= errors.New("ERR 402 ALREADY_IN_GROUP")
	ErrItemNotFound		= errors.New("ERR 404 ITEM_NOT_FOUND")
	ErrItemNotInventory	= errors.New("ERR 404 ITEM_NOT_IN_INVENTORY")
	ErrNPCNotFound		= errors.New("ERR 404 NPC_NOT_FOUND")
	ErrNPCNotHostile	= errors.New("ERR 405 NPC_NOT_HOSTILE")
	ErrNoQuest			= errors.New("ERR 406 NO_QUEST_AVAILABLE")
	ErrConnectionFailed = errors.New("ERR 900 CONNECTION_FAILED")
	ErrSendfailed		= errors.New("ERR 901 SEND_FAILED")
)

package protocol

import (
	"errors"
)

// Custom errors
var (
	ErrInvalidUTF8      = errors.New("ERR Invalid UTF-8 format")
	ErrOnlySpaces       = errors.New("ERR Empty line")
	ErrNameInUse        = errors.New("ERR 201 NAME_IN_USE")
	ErrConnectionFailed = errors.New("ERR 900 CONNECTION_FAILED") // ou le mettre mdr
)

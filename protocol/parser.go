package protocol

import (
	"strings"
	"unicode/utf8"
)

func ParseLine(l string) (string, string, error) {
	if !utf8.ValidString(l) {
		return "", "", ErrInvalidUTF8
	}
	l = strings.TrimSpace(l)
	if l == "" {
		return "", "", ErrOnlySpaces
	}
	action, msg, _ := strings.Cut(l, " ")
	msg = strings.TrimSpace(msg)

	return strings.ToUpper(action), msg, nil
}

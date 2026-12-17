package protocol

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func validChar (s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' && r != '\r'{
			return true
		}
	}
	return false
}

func ParseLine(l string) (string, string, error) {
	if !utf8.ValidString(l) {
		return "", "", ErrInvalidUTF8
	}
	if !validChar(l) {
		return "", "", ErrForbChar
	}
	l = strings.TrimSpace(l)
	if l == "" {
		return "", "", ErrOnlySpaces
	}
	action, msg, _ := strings.Cut(l, " ")
	msg = strings.TrimSpace(msg)

	return strings.ToUpper(action), msg, nil
}

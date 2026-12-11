package main

import (
	"fmt"
	"slices"
	"strings"
	"tap/protocol"
)

type Chat struct{
	scope string
	sender string
	text string
}

func (s *Server) chatDiffusion(c *Client, m string) error{
	validScopes := []string{"GLOBAL", "GROUP", "ROOM"}
	scope, msg, _ := strings.Cut(m, " ")
	scope = strings.ToUpper(scope)
	msg = strings.TrimSpace(msg)
	if !slices.Contains(validScopes, scope){
		return protocol.ErrScope
	}
	if msg == ""{
		return protocol.ErrEmptyMsg
	}
	// verifier aussi si msg n'est pas un mot interdit ? = moins rigolo

	chat := Chat()
	switch scope{
	case "GLOBAL":
		defer close(s.chatStream)
		
		s <- msg
	case "GROUP":
		fmt.Println("TODO")
	case "ROOM":
		fmt.Println("TODO")
	}
	return nil
}
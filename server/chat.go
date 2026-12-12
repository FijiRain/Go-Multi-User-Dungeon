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

func (s *Server) chatDispatch(){
	for chat := range s.chatStream{
		switch chat.scope{
			case "GLOBAL":
				chat.scope = "GLOBAL"
				s.mu.Lock()
				// Distribute msg to all clients only if they're authenticated
				for _, client := range s.allClients{
					if client.state == A{
						client.logAndClient("evt", fmt.Sprintf("GLOBAL CHAT %s %s", chat.sender, chat.text))
					}
				}
				s.mu.Unlock()
			case "GROUP":
				fmt.Println("TODO")
			case "ROOM":
				fmt.Println("TODO")
		}
	}
}

func (s *Server) handleChat(c *Client, m string) error{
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

	chat := Chat{
		sender: c.pseudo,
		text: msg,
		scope: scope,
	}
	s.chatStream <- chat
	return nil
}
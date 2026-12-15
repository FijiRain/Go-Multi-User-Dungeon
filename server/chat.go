package main

import (
	"fmt"
	"slices"
	"strings"
	"tap/protocol"
)

type Chat struct {
	scope  string
	sender string
	text   string
}

func (s *Server) chatDispatch() {
	for chat := range s.chatStream {
		switch chat.scope {
		case "GLOBAL":
			s.mu.RLock()
			// Distribute msg to all clients only if they're authenticated
			for _, client := range s.allClients {
				if client.state == A {
					client.logAndClient("evt", fmt.Sprintf("GLOBAL CHAT %s %s", chat.sender, chat.text))
				}
			}
			s.mu.RUnlock()

		case "GROUP":
			groupName, err := s.game.GetPlayerGroup(chat.sender)
			if err != nil {
				continue
			}
			members, err := s.game.GetGroupMembers(groupName)
			if err != nil {
				continue
			}
			s.broadcastGroup(members, "evt", fmt.Sprintf("GROUP CHAT %s %s", chat.sender, chat.text))

		case "ROOM":
			info, err := s.game.GetPlayerRoomInfo(chat.sender)
			if err != nil {
				continue
			}
			s.mu.RLock()
			for _, client := range s.allClients {
				if client.state == A {
					if slices.Contains(info.Players, client.pseudo) {
						client.logAndClient("evt", fmt.Sprintf("ROOM CHAT %s %s", chat.sender, chat.text))
					}
				}
			}
			s.mu.RUnlock()
		}
	}
}

func (s *Server) handleChat(c *Client, m string) error {
	validScopes := []string{"GLOBAL", "GROUP", "ROOM"}
	scope, msg, _ := strings.Cut(m, " ")
	scope = strings.ToUpper(scope)
	msg = strings.TrimSpace(msg)
	if !slices.Contains(validScopes, scope) {
		return protocol.ErrScope
	}
	if msg == "" {
		return protocol.ErrEmptyMsg
	}
	// verifier aussi si msg n'est pas un mot interdit ? = moins rigolo
	if scope == "GROUP"{
		_, err := s.game.GetPlayerGroup(c.pseudo)
		if err != nil{
			return protocol.ErrNotInGroup
		}
	}
	chat := Chat{
		sender: c.pseudo,
		text:   msg,
		scope:  scope,
	}
	s.chatStream <- chat
	return nil
}

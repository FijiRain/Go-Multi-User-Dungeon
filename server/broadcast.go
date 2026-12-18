package main

import (
	"fmt"
	"slices"
	"tap/internal/world"
)

// Broadcast event all players in a room except the one at the origin of the action
func (s *Server) broadcastRoom(info *world.RFCRoomInfo, msg string, exclude string) {
	s.mu.RLock()
	for _, client := range s.allClients {
		if client.state == A {
			if client.pseudo != exclude && slices.Contains(info.Players, client.pseudo) {
				client.logAndClient("evt", msg)
			}
		}
	}
	s.mu.RUnlock()
}

func (s *Server) broadcastGroup(members []string, flag string, msg string) {
	s.mu.RLock()
	for _, client := range s.allClients {
		if client.state == A && slices.Contains(members, client.pseudo) {
			client.logAndClient(flag, msg)
		}
	}
	s.mu.RUnlock()
}

func (s *Server) broadcastAll(flag string, msg string) {
	s.mu.RLock()
	for _, client := range s.allClients {
		if client.state == A {
			client.logAndClient(flag, msg)
		}
	}
	s.mu.RUnlock()
}

func (s *Server) broadcastStats() {
	count := 0
	s.mu.RLock()
	for _, c := range s.allClients {
		if c.state == A {
			count++
		}
	}
	for _, c := range s.allClients {
		if c.state == A {
			c.logAndClient("evt", fmt.Sprintf("STATS players=%d", count))
		}
	}
	s.mu.RUnlock()
}

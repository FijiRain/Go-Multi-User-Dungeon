package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"tap/internal/world"
	"tap/protocol"
)

func (s *Server) login(msg string, client *Client) error {
	if msg != "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, c := range s.allClients {
			if msg == c.pseudo {
				return protocol.ErrNameInUse
			}
		}
		client.pseudo = msg
		client.state = A
		InfLogger.Info("client authenticated", "ip", client.clientCon.RemoteAddr().String(), "player", client.pseudo)
		player := world.CreatePlayer(client.pseudo, client.pseudo, s.game.World.StartRoomID)
		s.game.AddPlayer(player)
		client.logAndClient("ok", "connected")
	} else {
		client.logAndClient("err", "Please login with a pseudo")
	}
	return nil
}

func (s *Server) dispatcher(action string, msg string, client *Client) error {
	if action == "QUIT" {
		client.logAndClient("ok", "bye")
		s.mu.Lock()
		client.state = T
		s.mu.Unlock()
		return nil
	}
	if client.state == C {
		if action == "CONNECT" {
			err := s.login(msg, client)
			if err != nil {
				return err
			}
			return nil
		} else {
			client.logAndClient("err", "Please login first")
			return nil
		}
	}

	switch action {

	case "WHO":
		count := 0
		s.mu.Lock()
		for _, c := range s.allClients {
			if c.state == A {
				count++
			}
		}
		s.mu.Unlock()
		client.logAndClient("ok", fmt.Sprintf("players=%d", count))
		return nil

	case "LOOK":
		info, err := s.game.GetPlayerRoomInfo(client.pseudo)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		data, err := json.Marshal(info)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", string(data)) // degueulasse mais pas le choix pour RFC

	case "MOVE":
		dirs := []string{"north", "south", "east", "west"}
		curDir := strings.ToLower(msg)
		if msg == "" {
			client.logAndClient("err", "Precise a direction")
			return nil
		} else if !slices.Contains(dirs, curDir) {
			client.logAndClient("err", "Unknown direction")
			return nil
		} else {
			err := s.game.MovePlayer(client.pseudo, curDir)
			if err != nil {
				client.logAndClient("err", err.Error()) // Attention, erreur pas a la norme RFC
				return nil
			}
		}
		info, err := s.game.GetPlayerRoomInfo(client.pseudo)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", fmt.Sprintf("room=%v", info.Room.ID))

	case "CHAT":
		// verifier si msg n'est pas un mot interdit
		// defer close(s.GlobChat)
		// s.GlobChat <- msg
		client.logAndClient("ok", "TODO")

	case "TAKE":
		client.logAndClient("ok", "TODO")

	case "DROP":
		client.logAndClient("ok", "TODO")

	case "INVENTORY":
		client.logAndClient("ok", "TODO")

	case "PENIS":
		client.logAndClient("err", "haha c'est malin ca")

	default:
		client.logAndClient("err", "Unknown command")
	}
	return nil
}

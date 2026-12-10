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
		fmt.Fprint(client.clientCon, "OK connected\n")
	} else {
		fmt.Fprint(client.clientCon, "ERR Please login with a pseudo\n")
	}
	return nil
}

func (s *Server) dispatcher(action string, msg string, client *Client) error {
	if action == "QUIT" {
		fmt.Fprintf(client.clientCon, "OK bye\n")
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
			fmt.Fprintf(client.clientCon, "ERR Please login first\n")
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
		fmt.Fprintf(client.clientCon, "OK players=%d\n", count)
		return nil

	case "LOOK":
		info, err := s.game.GetPlayerRoomInfo(client.pseudo)
		if err != nil {
			fmt.Fprintf(client.clientCon, "ERR %v\n", err)
			return nil
		}
		data, err := json.Marshal(info)
		if err != nil {
			fmt.Fprintf(client.clientCon, "ERR %v\n", err)
			return nil
		}
		fmt.Fprintf(client.clientCon, "OK %s\n", data) // degueulasse mais pas le choix pour RFC

	case "MOVE":
		dirs := []string{"north", "south", "east", "west"}
		curDir := strings.ToLower(msg)
		if msg == "" {
			fmt.Fprint(client.clientCon, "ERR Precise a direction\n")
			return nil
		} else if !slices.Contains(dirs, curDir) {
			fmt.Fprint(client.clientCon, "ERR Unknown direction\n")
			return nil
		} else {
			err := s.game.MovePlayer(client.pseudo, curDir)
			if err != nil {
				fmt.Fprintf(client.clientCon, "ERR %v\n", err) // Attention, erreur pas a la norme RFC
				return nil
			}
		}
		info, err := s.game.GetPlayerRoomInfo(client.pseudo)
		if err != nil {
			fmt.Fprintf(client.clientCon, "ERR %v\n", err)
			return nil
		}
		fmt.Fprintf(client.clientCon, "OK room=%v\n", info.Room.ID)

	case "INFO":
		fmt.Fprintln(client.clientCon, "TODO")

	case "TAKE":
		fmt.Fprintln(client.clientCon, "TODO")

	case "DROP":
		fmt.Fprintln(client.clientCon, "TODO")

	case "INVENTORY":
		fmt.Fprintln(client.clientCon, "TODO")

	case "PENIS":
		fmt.Fprintln(client.clientCon, "ERR haha c'est malin ca")

	default:
		fmt.Fprintln(client.clientCon, "ERR Unknown command")
	}
	return nil
}

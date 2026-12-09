package main

import (
	"encoding/json"
	"fmt"
	"log"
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
		log.Printf("[CLIENT AUTHENTICATED] - %v -> %v\n", client.clientCon.RemoteAddr(), client.pseudo)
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
		client.state = T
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
		}
		data, err := json.MarshalIndent(info, "", " ")
		if err != nil {
			fmt.Fprintf(client.clientCon, "ERR %v\n", err)
		}
		fmt.Fprintf(client.clientCon, "OK\n%s\n", data)

	case "INFO":
		fmt.Fprintln(client.clientCon, "TODO")

	default:
		fmt.Fprintln(client.clientCon, "ERR Unknown command")
	}
	return nil
}

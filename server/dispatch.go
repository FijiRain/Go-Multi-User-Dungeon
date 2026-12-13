package main

import (
	"encoding/json"
	"fmt"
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
		// placeholder pour le PlayerName pour future implementation avec compte, utiliser PLayerID pour le pseudo
		player := world.CreatePlayer(client.pseudo, client.pseudo, s.game.World.StartRoomID)
		s.game.AddPlayer(player)
		client.logAndClient("ok", "connected")
	} else {
		client.logAndClient("err", "Please login with a pseudo")
	}
	return nil
}

func (s *Server) dispatcher(action string, msg string, client *Client) error {
	// Server related commands ____________________________________________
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
	// Exploration commands ____________________________________________
	case "WHO":
		count := 0
		s.mu.RLock()
		for _, c := range s.allClients {
			if c.state == A {
				count++
			}
		}
		s.mu.RUnlock()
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
		client.logAndClient("ok", string(data))

	case "MOVE":
		err := s.game.MovePlayer(client.pseudo, msg)
		if err != nil {
			client.logAndClient("err", err.Error()) // Attention, erreur pas a la norme RFC ?
			return nil
		}
		info, err := s.game.GetPlayerRoomInfo(client.pseudo)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", fmt.Sprintf("room=%v", info.Room.ID))

	// Social commands ____________________________________________
	case "CHAT":
		err := s.handleChat(client, msg)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", "")

	case "TALK":
		txt, err := s.game.RunConversation(client.pseudo, msg)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		fmt.Fprintf(client.clientCon, "%v\n", txt) // tmp
		// + broadcast

	case "GROUP":
		fmt.Fprintf(client.clientCon, "TODO\n")

	// Object commands ____________________________________________
	case "INVENTORY":
		inv, err := s.game.ListInventory(client.pseudo)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		fmt.Fprintf(client.clientCon, "%v\n", inv) // tmp
		// + broadcast

	case "TAKE":
		err := s.game.TakeItem(client.pseudo, msg)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		// broadcast que l'objet a ete pris, citer le msg directement

	case "EQUIP":
		err := s.game.EquipItem(client.pseudo, msg)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		// + broadcast

	case "UNEQUIP":
		err := s.game.UnequipItem(client.pseudo, msg)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		// broadcast

	case "USE":
		err := s.game.UseItem(client.pseudo, msg)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		// broadcast + msg qui dit que le truc a ete use ?

	case "DROP":
		err := s.game.DropItem(client.pseudo, msg)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		// + broadcast

	// Combat commands ____________________________________________
	case "ATTACK":
		err := s.game.SimulatePlayerAttack(client.pseudo, msg)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		// broadcast

	case "DEFEND":
		err := s.game.ApplyPlayerBlock(client.pseudo)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		// broadcast

	case "STATUS":
		status, err := s.game.GetPlayerStatus(client.pseudo)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		fmt.Fprintf(client.clientCon, "%v\n", status) // tmp


	case "FLEE":
		err := s.game.PlayerFleeAttempt(client.pseudo)
		if err != nil{
			client.logAndClient("err", err.Error())
		}
		// broadcast

	case "PENIS":
		client.logAndClient("err", "haha c'est malin ca")

	default:
		client.logAndClient("err", "Unknown command")
	}
	return nil
}

package main

import (
	"encoding/json"
	"errors"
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
		player := world.CreatePlayer(msg, msg, s.game.World.StartRoomID)
		if err := s.game.AddPlayer(player); err != nil {
			switch {
			case errors.Is(err, protocol.ErrNameInUse):
				return protocol.ErrNameInUse
			case errors.Is(err, protocol.ErrRoomNotFound):
				ErrLogger.Error("invalid start room on login", "player", msg, "error", err)
				return protocol.ErrRoomNotFound
			default:
				ErrLogger.Error("unexpected AddPlayer error", "player", msg, "error", err)
				return err
			}
		}
		client.pseudo = msg
		client.state = A
		InfLogger.Info("client authenticated", "ip", client.clientCon.RemoteAddr().String(), "player", client.pseudo)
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
			switch {
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("LOOK player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			case errors.Is(err, protocol.ErrRoomNotFound):
				ErrLogger.Error("LOOK room not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrRoomNotFound.Error())
			default:
				ErrLogger.Error("LOOK unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		data, err := json.Marshal(info)
		if err != nil {
			ErrLogger.Error("LOOK json marshal failed", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", string(data))

	case "MOVE":
		err := s.game.MovePlayer(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrNoExit):
				client.logAndClient("err", protocol.ErrNoExit.Error())
			case errors.Is(err, protocol.ErrInCombat):
				client.logAndClient("err", protocol.ErrInCombat.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("MOVE player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("MOVE unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		info, err := s.game.GetPlayerRoomInfo(client.pseudo)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("MOVE room info player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			case errors.Is(err, protocol.ErrRoomNotFound):
				ErrLogger.Error("MOVE room info room not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrRoomNotFound.Error())
			default:
				ErrLogger.Error("MOVE room info unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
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
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrNPCNotFound):
				client.logAndClient("err", protocol.ErrNPCNotFound.Error())
			case errors.Is(err, protocol.ErrNPCHostile):
				client.logAndClient("err", protocol.ErrNPCHostile.Error())
			case errors.Is(err, protocol.ErrNPCDead):
				client.logAndClient("err", protocol.ErrNPCDead.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("TALK player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("TALK unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		fmt.Fprintf(client.clientCon, "%v\n", txt) // tmp
		// + broadcast

	case "GROUP":
		fmt.Fprintf(client.clientCon, "TODO\n")

	// Object commands ____________________________________________
	case "INVENTORY":
		inv, err := s.game.ListInventory(client.pseudo)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("INVENTORY player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("INVENTORY unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		fmt.Fprintf(client.clientCon, "%v\n", inv) // tmp
		// + broadcast

	case "TAKE":
		err := s.game.TakeItem(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrItemNotFound):
				client.logAndClient("err", protocol.ErrItemNotFound.Error())
			case errors.Is(err, protocol.ErrItemNotObtainable):
				client.logAndClient("err", protocol.ErrItemNotObtainable.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("TAKE player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("TAKE unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		// broadcast que l'objet a ete pris, citer le msg directement

	case "EQUIP":
		err := s.game.EquipItem(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrItemNotFound):
				client.logAndClient("err", protocol.ErrItemNotFound.Error())
			case errors.Is(err, protocol.ErrItemNotInventory):
				client.logAndClient("err", protocol.ErrItemNotInventory.Error())
			case errors.Is(err, protocol.ErrItemNotEquippable):
				client.logAndClient("err", protocol.ErrItemNotEquippable.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("EQUIP player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("EQUIP unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		// + broadcast

	case "UNEQUIP":
		err := s.game.UnequipItem(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrMissingArg):
				client.logAndClient("err", protocol.ErrMissingArg.Error())
			case errors.Is(err, protocol.ErrItemNotFound):
				client.logAndClient("err", protocol.ErrItemNotFound.Error())
			case errors.Is(err, protocol.ErrItemNotEquipped):
				client.logAndClient("err", protocol.ErrItemNotEquipped.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("UNEQUIP player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("UNEQUIP unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		// broadcast

	case "USE":
		err := s.game.UseItem(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrItemNotFound):
				client.logAndClient("err", protocol.ErrItemNotFound.Error())
			case errors.Is(err, protocol.ErrItemNotInventory):
				client.logAndClient("err", protocol.ErrItemNotInventory.Error())
			case errors.Is(err, protocol.ErrItemNotConsumable):
				client.logAndClient("err", protocol.ErrItemNotConsumable.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("USE player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("USE unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		// broadcast + msg qui dit que le truc a ete use ?

	case "DROP":
		err := s.game.DropItem(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrItemNotFound):
				client.logAndClient("err", protocol.ErrItemNotFound.Error())
			case errors.Is(err, protocol.ErrItemNotInventory):
				client.logAndClient("err", protocol.ErrItemNotInventory.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("DROP player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("DROP unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		// + broadcast

	// Combat commands ____________________________________________
	case "ATTACK":
		err := s.game.SimulatePlayerAttack(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrNotInCombat):
				client.logAndClient("err", protocol.ErrNotInCombat.Error())
			case errors.Is(err, protocol.ErrEnemyNotFound):
				client.logAndClient("err", protocol.ErrEnemyNotFound.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("ATTACK player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("ATTACK unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		// broadcast

	case "DEFEND":
		err := s.game.ApplyPlayerBlock(client.pseudo)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrNotInCombat):
				client.logAndClient("err", protocol.ErrNotInCombat.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("DEFEND player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("DEFEND unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		// broadcast

	case "STATUS":
		status, err := s.game.GetPlayerStatus(client.pseudo)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("STATUS player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("STATUS unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		data, err := json.Marshal(status)
		if err != nil {
			ErrLogger.Error("LOOK json marshal failed", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", string(data))

	case "FLEE":
		err := s.game.PlayerFleeAttempt(client.pseudo)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrNotInCombat):
				client.logAndClient("err", protocol.ErrNotInCombat.Error())
			case errors.Is(err, protocol.ErrFleeFailed):
				client.logAndClient("err", protocol.ErrFleeFailed.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("FLEE player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("FLEE unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		// broadcast

	case "PENIS":
		client.logAndClient("err", "haha c'est malin ca")

	default:
		client.logAndClient("err", "Unknown command")
	}
	return nil
}

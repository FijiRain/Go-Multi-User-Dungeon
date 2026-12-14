// Patch les erreur UTF-8 levee par les func dans Group
// quand on lache un objet equippé changer l'erreur en ITEM_EQUIPPED drop item.odd_attire - ERR 404 ITEM_NOT_IN_INVENTOR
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
		client.logAndClient("err", protocol.ErrMissingUsername.Error())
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
		// Ajouter broadcast EVT, EVT ROOM PRESENCE ENTER/LEAVE + EVT STATS players=<count>
		if action == "CONNECT" {
			err := s.login(msg, client)
			if err != nil {
				return err
			}
			return nil
		} else {
			client.logAndClient("err", protocol.ErrNotAuthenticated.Error())
			return nil
		}
	}

	switch action {
	case "CONNECT":
		client.logAndClient("err", protocol.ErrAlreadyConnected.Error())

// Exploration commands ____________________________________________
	// a revoir pour afficher : { "room": ["alice", "bob"], "server": 5 }, sujet n'est pas pareil a RFC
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

	// Ajouter broadcast EVT : EVT ROOM PRESENCE ENTER <pseudo> - EVT ROOM PRESENCE LEAVE <pseudo>
	// il faudra noter l'ancienne salle du joueur avant d'appeler s.game.MovePlayer(...) sinon on sait plus d'ou il vient
	case "MOVE":
		ambushed, err := s.game.MovePlayer(client.pseudo, msg)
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
		if ambushed {
			InfLogger.Info("player ambushed", "player", client.pseudo, "target", msg)
			client.logAndClient("ok", "ambush")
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

	case "QUEST":
		// TODO

	case "QUESTS":
		// TODO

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
		client.logAndClient("ok", txt)

	// TODO
	// Broadcast EVT: GROUP INVITE/JOIN/LEAVE.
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
		data, err := json.Marshal(inv)
		if err != nil {
			ErrLogger.Error("INVENTORY json marshal failed", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", string(data))

	case "TAKE":
		itemID, err := s.game.TakeItem(client.pseudo, msg)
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
		roomID := "undefined"
		room, err := s.game.GetPlayerRoomInfo(client.pseudo)
		if err != nil {
			ErrLogger.Error("room not found", "player", client.pseudo, "error", err)
		} else {
			roomID = room.Room.ID
		}
		InfLogger.Info("ITEM TAKEN", "player", client.pseudo, "room", roomID, "item", itemID)
		client.logAndClient("ok", fmt.Sprintf("taken=%s", itemID))

	case "EQUIPMENT":
		gear, err := s.game.ListEquipment(client.pseudo)
		if err != nil{
			switch {
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("EQUIPMENT player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			default:
				ErrLogger.Error("INVENTORY unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		data, err := json.Marshal(gear)
		if err != nil {
			ErrLogger.Error("EQUIPMENT json marshal failed", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", string(data))

	case "EQUIP":
		equipID, err := s.game.EquipItem(client.pseudo, msg)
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
		InfLogger.Info("ITEM EQUIPPED", "player", client.pseudo, "item", equipID)
		client.logAndClient("ok", fmt.Sprintf("%s equipped", equipID))

	case "UNEQUIP":
		equipID, err := s.game.UnequipItem(client.pseudo, msg)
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
		InfLogger.Info("ITEM UNEQUIPPED", "player", client.pseudo, "item", equipID)
		client.logAndClient("ok", fmt.Sprintf("%s unequipped", equipID))

	case "USE":
		cons, err := s.game.UseItem(client.pseudo, msg)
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
		InfLogger.Info("ITEM USED", "player", client.pseudo, "item", cons.ItemID, "HP restaured", cons.Effect)
		client.logAndClient("ok", fmt.Sprintf("%s used, %d HP restored", cons.ItemID, cons.Effect))

	case "DROP":
		item, err := s.game.DropItem(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrItemNotFound):
				client.logAndClient("err", protocol.ErrItemNotFound.Error())
			case errors.Is(err, protocol.ErrItemNotInventory):
				client.logAndClient("err", protocol.ErrItemNotInventory.Error())
			case errors.Is(err, protocol.ErrPlayerNotFound):
				ErrLogger.Error("DROP player not found", "player", client.pseudo, "error", err)
				client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			case errors.Is(err,protocol.ErrItemEquipped):
				client.logAndClient("err", protocol.ErrItemEquipped.Error())
			default:
				ErrLogger.Error("DROP unexpected error", "player", client.pseudo, "error", err)
				client.logAndClient("err", err.Error())
			}
			return nil
		}
		roomID := "undefined"
		room, err := s.game.GetPlayerRoomInfo(client.pseudo)
		if err != nil {
			ErrLogger.Error("room not found", "player", client.pseudo, "error", err)
		} else {
			roomID = room.Room.ID
		}
		InfLogger.Info("ITEM DROPPED", "player", client.pseudo, "room", roomID, "item", item)
		client.logAndClient("ok", fmt.Sprintf("dropped=%s", item))

// Combat commands ____________________________________________
	// Toujours erreur avec NCP hostile pas detecté
	case "ATTACK":
		combatLog, err := s.game.SimulatePlayerAttack(client.pseudo, msg)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrNotInCombat):
				client.logAndClient("err", protocol.ErrNotInCombat.Error())
			case errors.Is(err, protocol.ErrNPCNotFound):
				client.logAndClient("err", protocol.ErrNPCNotFound.Error())
			case errors.Is(err, protocol.ErrNPCNotHostile):
				client.logAndClient("err", protocol.ErrNPCNotHostile.Error())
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
		data, _ := json.Marshal(combatLog)
		InfLogger.Info("combat attack",
			"player", client.pseudo,
			"target", combatLog.TargetID,
			"damage_dealt", combatLog.DamageDealt,
			"damage_received", combatLog.DamageReceived,
			"target_hp", combatLog.TargetHP,
			"player_hp", combatLog.PlayerHP,
			"target_killed", combatLog.TargetKilled,
			"status", combatLog.CombatStatus,
		)
		client.logAndClient("ok", string(data))

	case "DEFEND":
		combatLog, err := s.game.ApplyPlayerBlock(client.pseudo)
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
		data, _ := json.Marshal(combatLog)
		InfLogger.Info("combat defend",
			"player", client.pseudo,
			"damage_received", combatLog.DamageReceived,
			"player_hp", combatLog.PlayerHP,
			"status", combatLog.CombatStatus,
		)
		client.logAndClient("ok", string(data))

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
			ErrLogger.Error("STATUS json marshal failed", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", string(data))

	// + broadcast EVT ROOM PRESENCE LEAVE/ENTER si ca marche
	case "FLEE":
		combatLog, err := s.game.PlayerFleeAttempt(client.pseudo)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrNotInCombat):
				client.logAndClient("err", protocol.ErrNotInCombat.Error())
			case errors.Is(err, protocol.ErrFleeFailed):
				if combatLog != nil {
					InfLogger.Info("combat flee failed",
						"player", client.pseudo,
						"damage_received", combatLog.DamageReceived,
						"player_hp", combatLog.PlayerHP,
						"status", combatLog.CombatStatus,
					)
				}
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
		data, _ := json.Marshal(combatLog)
		InfLogger.Info("combat flee escaped",
			"player", client.pseudo,
			"player_hp", combatLog.PlayerHP,
			"status", combatLog.CombatStatus,
		)
		client.logAndClient("ok", string(data))

	case "PENIS":
		client.logAndClient("err", "haha c'est malin ca")

	default:
		client.logAndClient("err", protocol.ErrUnknownCommand.Error())
	}
	return nil
}

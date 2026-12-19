// Patch les erreur UTF-8 levee par les func dans Group
// quand on lache un objet equippé changer l'erreur en ITEM_EQUIPPED drop item.odd_attire - ERR 404 ITEM_NOT_IN_INVENTOR
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"tap/protocol"
)

func (s *Server) login(msg string, client *Client) error {
	if strings.Contains(msg, " ") {
		return protocol.ErrSpaceInPseudo
	}
	if msg != "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, c := range s.allClients {
			if msg == c.pseudo {
				return protocol.ErrNameInUse
			}
		}
		if err := s.game.JoinPlayer(msg, msg); err != nil {
			switch {
			case errors.Is(err, protocol.ErrNameInUse):
				return protocol.ErrNameInUse
			case errors.Is(err, protocol.ErrRoomNotFound):
				ErrLogger.Error("invalid start room on login", "player", msg, "error", err)
				return protocol.ErrRoomNotFound
			default:
				ErrLogger.Error("unexpected JoinPlayer error", "player", msg, "error", err)
				return err
			}
		}
		client.pseudo = msg
		client.state = A
		InfLogger.Info("client authenticated", "ip", client.clientCon.RemoteAddr().String(), "player", client.pseudo)
		client.logAndClient("ok", "connected")
	} else {
		return protocol.ErrMissingUsername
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
		// Ajouter broadcast EVT, EVT ROOM PRESENCE ENTER/LEAVE + EVT STATS players=<count> a tous les joueurs
		if action == "CONNECT" {
			err := s.login(msg, client)
			if err != nil {
				return err
			}
			info, err := s.game.GetPlayerRoomInfo(client.pseudo)
			if err != nil {
				return err
			}
			s.broadcastRoom(info, fmt.Sprintf("ROOM PRESENCE ENTER %s", client.pseudo), client.pseudo)
			s.broadcastStats()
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
	case "WHO":
		count := 0
		s.mu.RLock()
		for _, c := range s.allClients {
			if c.state == A {
				count++
			}
		}
		s.mu.RUnlock()
		room, err := s.getClientRoom(client, "WHO")
		if !err {
			return nil
		}
		displayMap := make(map[string]any) // {"room": room.Players; "server": count}
		displayMap["room"] = room.Players
		displayMap["server"] = count
		// Potentiel refactor a faire pour la mise en JSON
		data, e := json.Marshal(displayMap)
		if e != nil {
			ErrLogger.Error("WHO json marshal failed", "player", client.pseudo, "error", e)
			client.logAndClient("err", e.Error())
			return nil
		}
		client.logAndClient("ok", string(data))
		return nil

	case "LOOK":
		info, ok := s.getClientRoom(client, "LOOK")
		if !ok {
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
		oldRoom, flag := s.getClientRoom(client, "MOVE")
		if !flag {
			return nil
		}
		moveStatus, err := s.game.MovePlayer(client.pseudo, msg)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		if moveStatus == "ambushed" {
			InfLogger.Info("player ambushed", "player", client.pseudo, "target", msg)
			client.logAndClient("ok", "ambush")
			return nil
		}
		// Broadcast all old room the leaving
		s.broadcastRoom(oldRoom, fmt.Sprintf("ROOM PRESENCE LEAVE %s", client.pseudo), client.pseudo)

		newRoom, ok := s.getClientRoom(client, "MOVE")
		if !ok {
			return nil
		}
		// Broadcast new room incoming
		s.broadcastRoom(newRoom, fmt.Sprintf("ROOM PRESENCE ENTER %s", client.pseudo), client.pseudo)
		client.logAndClient("ok", fmt.Sprintf("room=%s", newRoom.Room.Name))
		if moveStatus == "enemies" {
			InfLogger.Info("in combat", "player", client.pseudo, "target", msg)
			client.logAndClient("ok", "enemies")
		}

	case "QUEST":
		err := s.handleQuest(client, msg)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}

	case "QUESTS":
		quests, err := s.game.GetPlayerOngoingQuests(client.pseudo)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		// eventuellement refactor en une fonction
		data, err := json.Marshal(quests)
		if err != nil {
			ErrLogger.Error("QUESTS json marshal failed", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", string(data))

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
		InfLogger.Info("npc interaction", "player", client.pseudo, "npc", msg)
		client.logAndClient("ok", txt)

	case "GROUP":
		err := s.handleGroup(client, msg)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}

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
		if err != nil {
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
			case errors.Is(err, protocol.ErrItemEquipped):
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

	case "INSPECT":
		description, err := s.game.InspectTarget(client.pseudo, msg)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		data, jsonErr := json.Marshal(description)
		if jsonErr != nil {
			ErrLogger.Error("INSPECT json marshal failed", "player", client.pseudo, "error", jsonErr)
			client.logAndClient("err", jsonErr.Error())
			return nil
		}
		client.logAndClient("ok", string(data))

		// Merchant commands __________________________________________
	case "BUY":
		transac, err := s.game.BuyItem(client.pseudo, msg)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		data, jsonErr := json.Marshal(transac)
		if jsonErr != nil {
			ErrLogger.Error("BUY json marshal failed", "player", client.pseudo, "error", jsonErr)
			client.logAndClient("err", jsonErr.Error())
			return nil
		}
		InfLogger.Info("item bought",
			"player", client.pseudo,
			"merchant", transac.MerchantID,
			"item", transac.ItemID,
			"gain", transac.Gain,
			"balance", transac.PlayerBalance,
		)
		client.logAndClient("ok", string(data))

	case "SELL":
		transac, err := s.game.SellItem(client.pseudo, msg)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		data, jsonErr := json.Marshal(transac)
		if jsonErr != nil {
			ErrLogger.Error("SELL json marshal failed", "player", client.pseudo, "error", jsonErr)
			client.logAndClient("err", jsonErr.Error())
			return nil
		}
		InfLogger.Info("item sold",
			"player", client.pseudo,
			"merchant", transac.MerchantID,
			"item", transac.ItemID,
			"gain", transac.Gain,
			"balance", transac.PlayerBalance,
		)
		client.logAndClient("ok", string(data))

	case "SHOP":
		shop, err := s.game.WindowShop(client.pseudo, msg)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		data, jsonErr := json.Marshal(shop)
		if jsonErr != nil {
			ErrLogger.Error("SHOP json marshal failed", "player", client.pseudo, "error", jsonErr)
			client.logAndClient("err", jsonErr.Error())
			return nil
		}
		client.logAndClient("ok", string(data))

	case "BALANCE":
		bal, err := s.game.GetBalance(client.pseudo)
		if err != nil {
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", fmt.Sprintf("%d", bal))

		// Combat commands ____________________________________________
	case "ATTACK":
		// Get current room to broadcast combat info
		oldRoom, ok := s.getClientRoom(client, "ATTACK")
		if !ok {
			return nil
		}
		combatLog, err := s.game.SimulatePlayerAttack(client.pseudo, msg)
		if err != nil {
			if errors.Is(err, protocol.ErrPlayerNotFound) {
				ErrLogger.Error("ATTACK player not found", "player", client.pseudo, "error", err)
			}
			client.logAndClient("err", err.Error())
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
		s.broadcastGroup(combatLog.EncounterPeers, "evt", fmt.Sprintf("ROOM COMBAT %s %s", client.pseudo, data))
		client.logAndClient("ok", string(data))
		if newRoom, ok := s.getClientRoom(client, "ATTACK"); ok && newRoom.Room.ID != oldRoom.Room.ID {
			s.broadcastRoom(oldRoom, fmt.Sprintf("ROOM PRESENCE LEAVE %s", client.pseudo), client.pseudo)
			s.broadcastRoom(newRoom, fmt.Sprintf("ROOM PRESENCE ENTER %s", client.pseudo), client.pseudo)
			client.logAndClient("ok", fmt.Sprintf("room=%s", newRoom.Room.Name))
			if combatLog.HostileArrival {
				client.logAndClient("ok", "enemies")
			}
		}

	case "DEFEND":
		// Get current room to broadcast combat info
		oldRoom, ok := s.getClientRoom(client, "DEFEND")
		if !ok {
			return nil
		}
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
		s.broadcastGroup(combatLog.EncounterPeers, "evt", fmt.Sprintf("ROOM COMBAT %s %s", client.pseudo, data))
		client.logAndClient("ok", string(data))
		if newRoom, ok := s.getClientRoom(client, "DEFEND"); ok && newRoom.Room.ID != oldRoom.Room.ID {
			s.broadcastRoom(oldRoom, fmt.Sprintf("ROOM PRESENCE LEAVE %s", client.pseudo), client.pseudo)
			s.broadcastRoom(newRoom, fmt.Sprintf("ROOM PRESENCE ENTER %s", client.pseudo), client.pseudo)
			client.logAndClient("ok", fmt.Sprintf("room=%s", newRoom.Room.Name))
		}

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

	case "FLEE":
		oldRoom, flag := s.getClientRoom(client, "FLEE")
		if !flag {
			return nil
		}

		combatLog, err := s.game.PlayerFleeAttempt(client.pseudo)
		if err != nil {
			switch {
			case errors.Is(err, protocol.ErrNotInCombat):
				client.logAndClient("err", protocol.ErrNotInCombat.Error())
			case errors.Is(err, protocol.ErrFleeFailed):
				client.logAndClient("err", protocol.ErrFleeFailed.Error())
				if combatLog != nil {
					data, _ := json.Marshal(combatLog)
					InfLogger.Info("combat flee failed",
						"player", client.pseudo,
						"damage_received", combatLog.DamageReceived,
						"player_hp", combatLog.PlayerHP,
						"status", combatLog.CombatStatus,
					)
					s.broadcastGroup(combatLog.EncounterPeers, "evt", fmt.Sprintf("ROOM COMBAT %s %s", client.pseudo, data))
					client.logAndClient("ok", string(data))
					if newRoom, ok := s.getClientRoom(client, "FLEE"); ok && newRoom.Room.ID != oldRoom.Room.ID {
						s.broadcastRoom(oldRoom, fmt.Sprintf("ROOM PRESENCE LEAVE %s", client.pseudo), client.pseudo)
						s.broadcastRoom(newRoom, fmt.Sprintf("ROOM PRESENCE ENTER %s", client.pseudo), client.pseudo)
						client.logAndClient("ok", fmt.Sprintf("room=%s", newRoom.Room.Name))
					}
				}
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
		s.broadcastGroup(combatLog.EncounterPeers, "evt", fmt.Sprintf("ROOM COMBAT %s %s", client.pseudo, data))
		s.broadcastRoom(oldRoom, fmt.Sprintf("ROOM PRESENCE LEAVE %s", client.pseudo), client.pseudo)
		newRoom, ok := s.getClientRoom(client, "FLEE")
		if !ok {
			return nil
		}
		s.broadcastRoom(newRoom, fmt.Sprintf("ROOM PRESENCE ENTER %s", client.pseudo), client.pseudo)
		client.logAndClient("ok", string(data))
		client.logAndClient("ok", fmt.Sprintf("room=%s", newRoom.Room.Name))
		if combatLog.HostileArrival {
			client.logAndClient("ok", "enemies")
		}

		// Miscellaneous commands ____________________________________________
	case "HELP":
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(helpCommands); err != nil {
			ErrLogger.Error("HELP json marshal failed", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
			return nil
		}
		client.logAndClient("ok", string(bytes.TrimSpace(buf.Bytes())))

	default:
		client.logAndClient("err", protocol.ErrUnknownCommand.Error())
	}
	return nil
}

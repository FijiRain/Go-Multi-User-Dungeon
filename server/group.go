package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"tap/protocol"
)

func (s *Server) handleGroup(c *Client, m string) error {
	validActions := []string{"CREATE", "INVITE", "JOIN", "LEAVE", "MEMBERS"}
	cmd, msg, _ := strings.Cut(m, " ")
	cmd = strings.ToUpper(cmd)
	msg = strings.TrimSpace(msg)
	if !slices.Contains(validActions, cmd) {
		return protocol.ErrGroupCmd
	}
	switch cmd {
	case "CREATE":
		if msg == "" {
			return protocol.ErrMissingArg
		}
		name, err := s.game.CreateGroup(c.pseudo, msg)
		if err != nil {
			if errors.Is(err, protocol.ErrPlayerNotFound) {
				ErrLogger.Error("CREATE player not found", "player", c.pseudo, "error", err)
			}
			c.logAndClient("err", err.Error())
			return nil
		}
		c.logAndClient("ok", fmt.Sprintf("group=%v", name))

	case "MEMBERS":
		if msg == "" {
			return protocol.ErrMissingArg
		}
		groupMembers, err := s.game.GetGroupMembers(msg)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		data, err := json.Marshal(groupMembers)
		if err != nil {
			ErrLogger.Error("MEMBERS json marshal failed", "player", c.pseudo, "error", err)
			c.logAndClient("err", err.Error())
			return nil
		}
		c.logAndClient("ok", string(data))

	case "INVITE":
		if msg == "" {
			return protocol.ErrMissingArg
		}
		groupName, errGroup := s.game.GetPlayerGroup(c.pseudo)
		if errGroup != nil {
			c.logAndClient("err", errGroup.Error())
			return nil
		}
		err := s.game.InviteToGroup(c.pseudo, msg)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		targetPlayer, here := s.getClientByPseudo(msg)
		if !here {
			c.logAndClient("err", protocol.ErrPlayerNotFound.Error())
			return nil
		}
		c.logAndClient("ok", fmt.Sprintf("invited=%s", msg))
		targetPlayer.logAndClient("evt", fmt.Sprintf("GROUP INVITE %s %s", c.pseudo, groupName))

	case "JOIN":
		if msg == "" {
			return protocol.ErrMissingArg
		}
		groupMembers, err := s.game.GetGroupMembers(msg)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		groupName, err := s.game.JoinGroup(c.pseudo, msg)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		c.logAndClient("ok", fmt.Sprintf("group=%s", groupName))
		s.broadcastGroup(groupMembers, "evt", fmt.Sprintf("GROUP JOIN %s", c.pseudo))

	case "LEAVE":
		groupName, err := s.game.LeaveGroup(c.pseudo)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		c.logAndClient("ok", "")
		groupMembers, err := s.game.GetGroupMembers(groupName)
		if err == nil { // it means there's still members in the group
			s.broadcastGroup(groupMembers, "evt", fmt.Sprintf("GROUP LEAVE %s", c.pseudo))
		}
		return nil
	}
	return nil
}

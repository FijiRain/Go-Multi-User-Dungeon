package main

import (
	"errors"
	"slices"
	"strings"
	"tap/protocol"
	"fmt"
	"encoding/json"
)

func (s *Server) handleGroup(c *Client, m string) error {
	validActions:= []string{"CREATE", "INVITE", "JOIN", "LEAVE", "MEMBERS"}
	cmd, msg, _ := strings.Cut(m, " ")
	cmd = strings.ToUpper(cmd)
	msg = strings.TrimSpace(msg)
	if !slices.Contains(validActions, cmd) {
		return protocol.ErrGroupCmd
	}
	switch cmd{
	case "CREATE":
		if msg == "" {
			return protocol.ErrMissingArg
		}
		name, err := s.game.CreateGroup(c.pseudo, msg)
		if err != nil{
			if errors.Is(err, protocol.ErrPlayerNotFound){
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
			ErrLogger.Error("SEE json marshal failed", "player", c.pseudo, "error", err)
			c.logAndClient("err", err.Error())
			return nil
		}
		c.logAndClient("ok", string(data))

	case "INVITE": 
		if msg == "" {
			return protocol.ErrMissingArg
		}
		err := s.game.InviteToGroup(c.pseudo, msg)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		c.logAndClient("ok", "")
		c.logAndClient("evt", fmt.Sprintf("GROUP INVITE player %s invited player %s to their group: %s", c.pseudo, msg))


	case "JOIN":
		if msg == "" {
			return protocol.ErrMissingArg
		}
		s.game.JoinGroup(c.pseudo, msg) // errplayernotfound, erralreadyingroup, errgroupnotfound, errnotinvitedtogroup
		// evt, utiliser getplayergroup(psuedo)

	case "LEAVE":
		s.game.LeaveGroup(c.pseudo)// errplayernotfound, errnotingroup, errgroupnotfound
		// evt, utiliser getplayergroup(psuedo)

	}

	return nil
}
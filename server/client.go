package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"tap/internal/world"
	"tap/protocol"
	"time"
)

type State string

// C'est une enum
const (
	D State = "DISCONNECTED"
	C State = "CONNECTED"
	A State = "AUTHENTICATED"
	T State = "TERMINATED"
)

type Client struct {
	state     State
	clientCon net.Conn
	pseudo    string
	clientMu  sync.Mutex
	cmdRate   []time.Time
}

func watchCmdFlood(c *Client) bool {
	now := time.Now()

	var recent []time.Time
	window := 1 * time.Second
	for _, timestamp := range c.cmdRate {
		if now.Sub(timestamp) < window {
			recent = append(recent, timestamp)
		}
	}
	recent = append(recent, now)
	c.cmdRate = recent
	if len(recent) > 15 {
		return true
	}
	return false
}

func (s *Server) getClientRoom(client *Client, cmd string) (*world.RFCRoomInfo, bool) {
	info, err := s.game.GetPlayerRoomInfo(client.pseudo)
	if err != nil {
		switch {
		case errors.Is(err, protocol.ErrPlayerNotFound):
			ErrLogger.Error(cmd+" player not found", "player", client.pseudo, "error", err)
			client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
		case errors.Is(err, protocol.ErrRoomNotFound):
			ErrLogger.Error(cmd+" room not found", "player", client.pseudo, "error", err)
			client.logAndClient("err", protocol.ErrRoomNotFound.Error())
		default:
			ErrLogger.Error(cmd+" unexpected error", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
		}
		return nil, false
	}
	return info, true
}

func (s *Server) getClientByPseudo(pseudo string) (*Client, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, client := range s.allClients {
		if client.state == A {
			if pseudo == client.pseudo {
				return client, true
			}
		}
	}
	return nil, false
}

func (s *Server) clientConnection(client *Client) {
	defer s.clientDisconnection(client)

	InfLogger.Info("client connected", "ip", client.clientCon.RemoteAddr().String())
	reader := bufio.NewReaderSize(client.clientCon, 1024)
	for {
		line, p, err := reader.ReadLine()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				ErrLogger.Warn("read error", "ip", client.clientCon.RemoteAddr().String(), "error", err)
			}
			return
		}
		if p {
			client.logAndClient("err", protocol.ErrTooLong.Error())
			// clean all chars after 1024 btyes not to have them at the next cmd
			for p {
				_, p, err = reader.ReadLine()
				if err != nil {
					return
				}
			}
			continue
		}
		player := client.pseudo
		if player == "" {
			player = "unauthenticated"
		}

		if !watchCmdFlood(client) {
			action, msg, parseErr := protocol.ParseLine(string(line))
			if parseErr != nil {
				ErrLogger.Warn("invalid line", "ip", client.clientCon.RemoteAddr().String(), "player", player, "error", parseErr)
				client.logAndClient("err", parseErr.Error())
				continue
			}
			InfLogger.Info("command received", "ip", client.clientCon.RemoteAddr().String(), "player", player, "action", action, "args", msg)
			cmd_err := s.dispatcher(action, msg, client)
			if cmd_err != nil {
				client.logAndClient("err", cmd_err.Error())
			}
		} else {
			ErrLogger.Warn("command flooding detected", "ip", client.clientCon.RemoteAddr().String())
			client.logAndClient("err", protocol.ErrFlood.Error())
			return
		}
		if client.state == T {
			return
		}
	}
}

func (s *Server) clientDisconnection(client *Client) {
	defer client.clientCon.Close()
	// delete player from the server client list
	s.mu.Lock()
	delete(s.allClients, client.clientCon)
	s.mu.Unlock()
	if client.pseudo != "" {
		// get player current room
		currRoom, roomErr := s.game.GetPlayerRoomInfo(client.pseudo)
		// get player current group
		groupName, groupErr := s.game.GetPlayerGroup(client.pseudo)
		// remove player from the game
		s.game.RemovePlayer(client.pseudo)
		err := s.game.SavePlayers("data/")
		if err != nil {
			ErrLogger.Warn(err.Error(), "ip", client.clientCon.RemoteAddr().String(), "player", client.pseudo)
		}
		if roomErr == nil {
			s.broadcastRoom(currRoom, fmt.Sprintf("ROOM PRESENCE LEAVE %s", client.pseudo), client.pseudo)
		}
		if groupErr == nil {
			// broadcast the group members the departure if group wasn't left
			if members, err := s.game.GetGroupMembers(groupName); err == nil {
				s.broadcastGroup(members, "evt", fmt.Sprintf("GROUP LEAVE %s", client.pseudo))
			}
		}
		InfLogger.Info("client disconnected", "ip", client.clientCon.RemoteAddr().String(), "player", client.pseudo)
		s.broadcastStats()
	} else {
		InfLogger.Info("client disconnected", "ip", client.clientCon.RemoteAddr().String(), "player", client.pseudo)
	}
}

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"tap/protocol"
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
}

func (s *Server) clientConnection(client *Client) {
	defer client.clientCon.Close()
	defer func() {
		s.mu.Lock()
		delete(s.allClients, client.clientCon)
		s.mu.Unlock()
	}()
	defer func() {
		if client.pseudo != "" {
			s.game.RemovePlayer(client.pseudo)
		}
	}()
	defer func() {
		if client.pseudo == "" {
			InfLogger.Info("client disconnected", "ip", client.clientCon.RemoteAddr().String())
		} else {
			InfLogger.Info("client disconnected", "ip", client.clientCon.RemoteAddr().String(), "player", client.pseudo)
		}
	}()

	InfLogger.Info("client connected", "ip", client.clientCon.RemoteAddr().String())
	reader := bufio.NewReader(client.clientCon)
	for {
		line, err := reader.ReadBytes(byte('\n'))
		if err != nil {
			if !errors.Is(err, io.EOF) {
				ErrLogger.Warn("read error", "ip", client.clientCon.RemoteAddr().String(), "error", err)
			}
			return
		}
		player := client.pseudo
		if player == "" {
			player = "unauthenticated"
		}

		action, msg, parseErr := protocol.ParseLine(string(line))
		if parseErr != nil {
			ErrLogger.Warn("invalid line", "ip", client.clientCon.RemoteAddr().String(), "player", player, "error", parseErr)
			fmt.Fprintf(client.clientCon, "%v\n", parseErr)
			continue
		}
		InfLogger.Info("command received", "ip", client.clientCon.RemoteAddr().String(), "player", player, "action", action, "args", msg)

		cmd_err := s.dispatcher(action, msg, client)
		if cmd_err != nil {
			fmt.Fprintf(client.clientCon, "%v\n", cmd_err)
		}
		if client.state == T {
			return
		}
	}
}

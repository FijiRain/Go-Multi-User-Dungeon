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
			InfoLog.Printf("[DISCONNECTED] - %v\n", client.clientCon.RemoteAddr())
		} else {
			InfoLog.Printf("[DISCONNECTED] - %v\n", client.pseudo)	
		}
	}()

	InfoLog.Printf("[NEW CONNECTION] - %v", client.clientCon.RemoteAddr())
	reader := bufio.NewReader(client.clientCon)
	for {
		line, err := reader.ReadBytes(byte('\n'))
		if err != nil {
			if !errors.Is(err, io.EOF) {
				WarnLog.Println(err)
			}
			return
		}
		action, msg, parseErr := protocol.ParseLine(string(line))
		if parseErr != nil {
			fmt.Fprintf(client.clientCon, "%v\n", parseErr)
			continue
		}

		cmd_err := s.dispatcher(action, msg, client)
		if cmd_err != nil {
			fmt.Fprintf(client.clientCon, "%v\n", cmd_err)
		}
		if client.state == T {
			return
		}
	}
}

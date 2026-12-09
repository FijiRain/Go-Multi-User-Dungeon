package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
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
	con := client.clientCon

	defer con.Close()
	defer func() {
		s.mu.Lock()
		delete(s.allClients, con)
		s.mu.Unlock()
	}()
	defer func() {
		if client.pseudo != "" {
			s.game.RemovePlayer(client.pseudo)
		}
	}()
	defer log.Printf("[DISCONNECTED] - %v\n", con.RemoteAddr())

	log.Printf("[NEW CONNECTION] - %v", con.RemoteAddr())
	reader := bufio.NewReader(con)
	for {
		line, err := reader.ReadBytes(byte('\n'))
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Println(err)
			}
			return
		}
		action, msg, parseErr := protocol.ParseLine(string(line))
		if parseErr != nil {
			fmt.Fprintf(con, "%v\n", parseErr)
			continue
		}

		cmd_err := s.dispatcher(action, msg, client)
		if cmd_err != nil {
			fmt.Fprintf(con, "%v\n", cmd_err)
		}
		if client.state == T {
			return
		}
	}
}

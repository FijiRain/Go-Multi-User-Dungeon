package main

import (
	"tap/protocol"
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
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

func clientConnection(
	con net.Conn, client *Client,
	allClients map[net.Conn]*Client,
	mu *sync.Mutex) {

	defer con.Close()
	defer func() {
		mu.Lock()
		delete(allClients, con)
		mu.Unlock()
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

		cmd_err := dispatcher(action, msg, client, allClients, mu)
		if cmd_err != nil {
			fmt.Fprintf(con, "%v\n", cmd_err)
		}
		if client.state == T {
			return
		}
	}
}

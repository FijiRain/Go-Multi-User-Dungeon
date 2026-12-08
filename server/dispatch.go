package main

import (
	"fmt"
	"net"
	"sync"
	"tap/protocol"
)

func login(msg string, client *Client,
	allClients map[net.Conn]*Client, mu *sync.Mutex) error {
	if msg != "" {
		defer mu.Unlock()
		mu.Lock()
		for _, c := range allClients {
			if msg == c.pseudo {
				return protocol.ErrNameInUse
			}
		}
		client.pseudo = msg
		client.state = A
		fmt.Fprint(client.clientCon, "OK connected\n")
	} else {
		fmt.Fprint(client.clientCon, "ERR Please login with a pseudo\n")
	}
	return nil
}

func dispatcher(action string, msg string, client *Client,
	allClients map[net.Conn]*Client, mu *sync.Mutex) error {
	if action == "QUIT" {
		fmt.Fprintf(client.clientCon, "OK bye\n")
		client.state = T
		return nil
	}
	if client.state == C {
		if action == "CONNECT" {
			err := login(msg, client, allClients, mu)
			if err != nil {
				return err
			}
		} else {
			fmt.Fprintf(client.clientCon, "ERR Please login first\n")
			return nil
		}
	}
	return nil
}

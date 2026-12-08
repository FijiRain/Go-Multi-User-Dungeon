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
		mu.Lock()
		defer mu.Unlock()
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
			return nil
		} else {
			fmt.Fprintf(client.clientCon, "ERR Please login first\n")
			return nil
		}
	}

	switch action {
	case "WHO":
		count := 0
		mu.Lock()
		for _, c := range allClients {
			if c.state == A {
				count++
			}
		}
		mu.Unlock()
		fmt.Fprintf(client.clientCon, "OK players=%d\n", count)
		return nil
	case "INFO":
		fmt.Fprintln(client.clientCon, "TODO")
	default:
		fmt.Fprintln(client.clientCon, "ERR Unknown command")
	}
	return nil
}

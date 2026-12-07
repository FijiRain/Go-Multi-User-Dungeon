package main

import (
	"log"
	"net"
	"time"
	"fmt"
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
	state   State
	con 	net.Conn
	pseudo  string
}

func printLaunching() {
	log.Println("[LAUNCHING TAP SERVER]")
	time.Sleep(500 * time.Millisecond)
	for range 3 {
		fmt.Print(".")
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println()
	log.Println("[SERVER IS RUNNING]")
	fmt.Println()
}
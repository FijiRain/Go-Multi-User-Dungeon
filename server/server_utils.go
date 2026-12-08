package main

import (
	"log"
	"net"
	"time"
	"fmt"
	"strings"
	"errors"
	"unicode/utf8"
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
	state   	State
	clientCon 	net.Conn
	pseudo  	string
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

// Custom errors
var (
	ErrInvalidUTF8 = errors.New("ERR Invalid UTF-8 format")
	ErrOnlySpaces = errors.New("ERR Empty line")
	ErrNameInUse = errors.New("ERR 201 NAME_IN_USE")
	ErrConnectionFailed = errors.New("ERR 900 CONNECTION_FAILED") // ou le mettre mdr
)

func parseLine(l string) (string, string, error){
	if !utf8.ValidString(l) {
		return "", "", ErrInvalidUTF8
	}
	l = strings.TrimSpace(l)
	if l == "" {
		return "", "", ErrOnlySpaces
	}
	action, msg, _ := strings.Cut(l, " ")
	msg = strings.TrimSpace(msg)

	return strings.ToUpper(action), msg, nil
}
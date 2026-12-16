package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"tap/cli/parsing"
)

func parseRFC(data string) string {
	prefix, payload, _ := strings.Cut(strings.TrimSpace(data), " ")

	switch prefix {
	case "ERR":
		return parsing.ParseError(payload)
	case "EVT":
		return parsing.ParseEvent(payload)
	case "OK":
		return parsing.ParseAction(payload)
	default:
		return data
	}
}

func reader(conn net.Conn, data chan struct{}) {
	defer close(data)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		if message := parseRFC(scanner.Text()); message != "" {
			fmt.Println(message)
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, net.ErrClosed) {
		fmt.Fprintf(os.Stderr, "connection error: %v\n", err)
	}
}

func writer(conn net.Conn) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if _, err := fmt.Fprintln(conn, scanner.Text()); err != nil {
			return
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "input error: %v\n", err)
	}
	conn.Close()
}

func main() {
	// Get target server
	args := os.Args
	var ip string
	if len(args) == 1 {
		ip = "localhost:6767"
	} else if len(args) == 2 {
		ip = args[1]
	} else {
		fmt.Print("Unable to connect to server: please provide a valid ip address\n.")
		return
	}
	// Connect to server
	conn, err := net.Dial("tcp", ip)
	if err != nil {
		fmt.Print("Unable to connect to server: invalid ip address\n.")
		return
	}
	defer conn.Close()
	// Read from server
	data := make(chan struct{})
	go reader(conn, data)
	go writer(conn)
	<-data
}

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"tap/cli/parsing"

	"golang.org/x/term"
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

func reader(conn net.Conn, out, errOut io.Writer, data chan struct{}) {
	defer close(data)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		raw := strings.TrimSpace(scanner.Text())
		if message := parseRFC(raw); message != "" {
			fmt.Fprintln(out, message)
		}
		if strings.HasPrefix(raw, "OK room=") {
			_, _ = fmt.Fprintln(conn, "LOOK")
		}
		if raw == "OK bye" {
			return
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, net.ErrClosed) {
		fmt.Fprintf(errOut, "connection error: %v\n", err)
	}
}

func writer(conn net.Conn, t *term.Terminal, done <-chan struct{}) {
	defer conn.Close()

	if t != nil {
		for {
			line, err := t.ReadLine()
			if err != nil {
				if !errors.Is(err, io.EOF) {
					fmt.Fprintf(t, "input error: %v\n", err)
				}
				return
			}
			if _, err := fmt.Fprintln(conn, line); err != nil {
				return
			}
			if strings.EqualFold(strings.TrimSpace(line), "QUIT") {
				<-done
				return
			}
		}
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if _, err := fmt.Fprintln(conn, line); err != nil {
			return
		}
		if strings.EqualFold(strings.TrimSpace(line), "QUIT") {
			<-done
			return
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "input error: %v\n", err)
	}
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

	var (
		t      *term.Terminal
		out    io.Writer = os.Stdout
		errOut io.Writer = os.Stderr
	)
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) && term.IsTerminal(int(os.Stdout.Fd())) {
		if oldState, err := term.MakeRaw(fd); err == nil {
			defer term.Restore(fd, oldState)
			t = term.NewTerminal(struct {
				io.Reader
				io.Writer
			}{os.Stdin, os.Stdout}, "> ")
			if w, h, err := term.GetSize(fd); err == nil {
				_ = t.SetSize(w, h)
			}
			out = t
			errOut = t
		}
	}

	// Read from server
	data := make(chan struct{})
	go reader(conn, out, errOut, data)
	go writer(conn, t, data)
	<-data
}

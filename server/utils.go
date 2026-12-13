package main

import (
	"fmt"
	"log/slog"
	"os"
	"tap/protocol"
	"time"
)

// 2 loggers parsable for StdOut and StdErr
var InfLogger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
var ErrLogger = slog.New(slog.NewJSONHandler(os.Stderr, nil))

func printLaunching() {
	fmt.Println("[LAUNCHING TAP SERVER]")
	time.Sleep(500 * time.Millisecond)
	for range 3 {
		fmt.Print(".")
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println()
	fmt.Println("[SERVER IS RUNNING]")
	fmt.Println()
}

func (c *Client) logAndClient(flag string, msg string) {
	// Mutex protects simultaneous log reception on a client socket
	c.clientMu.Lock()
	defer c.clientMu.Unlock()

	ip := c.clientCon.RemoteAddr().String()
	var err error

	switch flag {
	case "ok":
		if msg != "" {
			_, err = fmt.Fprintf(c.clientCon, "OK %s\n", msg)
		} else {
			_, err = fmt.Fprintf(c.clientCon, "OK\n")
		}
		// security if a client send a message and another one disconnect at the same time
		if err != nil {
			ErrLogger.Error(protocol.ErrSendfailed.Error(), "ip", ip, "error", err)
			return
		}
		InfLogger.Info("server response", "ip", ip, "status", "OK", "detail", msg)

	case "evt":
		_, err = fmt.Fprintf(c.clientCon, "EVT %s\n", msg)
		if err != nil {
			ErrLogger.Error(protocol.ErrSendfailed.Error(), "ip", ip, "error", err)
			return
		}
		InfLogger.Info("server response", "ip", ip, "status", "EVT", "detail", msg)

	default:
		_, err = fmt.Fprintf(c.clientCon, "ERR %s\n", msg)
		if err != nil {
			ErrLogger.Error(protocol.ErrSendfailed.Error(), "ip", ip, "error", err)
			return
		}
		ErrLogger.Warn("server response", "ip", ip, "status", "ERR", "detail", msg)
	}
}

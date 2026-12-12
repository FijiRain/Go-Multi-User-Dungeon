package main

import (
	"fmt"
	"log/slog"
	"os"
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
	switch flag {
	case "ok":
		InfLogger.Info("server response", "ip", c.clientCon.RemoteAddr().String(), "status", "OK", "detail", msg)
		if msg != "" {
			fmt.Fprintf(c.clientCon, "OK %s\n", msg)
		} else {
			fmt.Fprintf(c.clientCon, "OK\n")
		}
	case "evt":
		InfLogger.Info("server response", "ip", c.clientCon.RemoteAddr().String(), "status", "EVT", "detail", msg)
		fmt.Fprintf(c.clientCon, "EVT %s\n", msg)

	default:
		ErrLogger.Warn("server response", "ip", c.clientCon.RemoteAddr().String(), "status", "ERR", "detail", msg)
		fmt.Fprintf(c.clientCon, "ERR %s\n", msg)
	}
}

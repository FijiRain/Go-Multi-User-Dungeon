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

func (c *Client) clientSend(flag string, msg string){

}

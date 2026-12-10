package main

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Logging format
const logFlags = log.Ldate | log.Ltime

var (
	InfoLog = log.New(os.Stdout, "INFO: ", logFlags)
	WarnLog = log.New(os.Stderr, "WARN: ", logFlags)
	ErrLog = log.New(os.Stderr, "ERR: ", logFlags)
)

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

package main

import (
	"fmt"
	"log"
	"time"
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

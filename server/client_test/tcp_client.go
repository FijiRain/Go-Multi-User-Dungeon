package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	// tcp socket
	con, err := net.Dial("tcp", "localhost:6767")
	if err != nil {
		log.Fatalln(err)
	}
	con.Close()

	// send message
	fmt.Fprintf(con, "test")

	// read answer
	buf := make([]byte, 1024)
	n, err := con.Read(buf)
	if err != nil {
		log.Println(err)
	}

	fmt.Println(string(buf[:n]))

}

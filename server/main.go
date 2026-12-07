package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
)

func dispatcher(action string, msg string, client *Client, 
	allClients map[net.Conn]*Client, mu *sync.Mutex) error {
	if action == "QUIT" {
		return nil // a voir ce qu'on fait
	}
	if client.state == C {
		if action == "CONNECT" {
			for _, c := range allClients { // mutex pendant lecture ?
				if msg == c.pseudo {
					fmt.Fprintf(client.clientCon, "ERR '%s' is already taken\n", msg)
				} else {
					client.pseudo = msg
					fmt.Fprint(client.clientCon, "OK connected\n")
				}
			}
		}
	}
	return nil
}

func clientConnection(
	con net.Conn, client *Client, 
	allClients map[net.Conn]*Client,
	mu *sync.Mutex){

	defer con.Close()
	defer func(){
		mu.Lock()
		delete(allClients, con)
		mu.Unlock()
	}()
	defer log.Printf("[DISCONNECTED] - %v\n", con.RemoteAddr())


	log.Printf("[NEW CONNECTION] - %v", con.RemoteAddr())	
	reader := bufio.NewReader(con)
	// authenticated := false
	for {
		line, err := reader.ReadBytes(byte('\n'))
		if err != nil {  // attention aux erreurs commencant par 900 qui doivent exit
			if !errors.Is(err, io.EOF) {
				log.Println(err)
			}
			return
		}
		action, msg, parseErr := parseLine(string(line))
		if parseErr != nil{
			fmt.Fprintf(con, "%v\n", parseErr)
			continue
		}

		cmd_err := dispatcher(action, msg, client, allClients, mu)
		if cmd_err != nil{
			fmt.Fprintf(con, "ERR - %v\n", cmd_err)
		}
	}
}

// Pour tester, on peut lancer le serveur et faire dans un autre terminal "nc localhost 6767"
func main() {
	printLaunching()
	allClients := make(map[net.Conn]*Client) // Sinon le dict n'a qu'une copie de la struct
	l, err := net.Listen("tcp", "localhost:6767")
	if err != nil {
		log.Fatalln(err)
	}
	defer l.Close()

	var mu sync.Mutex
	for {
		con, err := l.Accept() // handshake tcp + accepte les connexions entrantes
		if err != nil {
			log.Println(err)
			continue
		}

		client := &Client{state: C, clientCon: con}
		fmt.Fprint(con, "OK hello proto=1\n")
		mu.Lock()
		allClients[con] = client
		mu.Unlock()

		// gerer la connexion de plusieurs clients
		go clientConnection(con, client, allClients, &mu)
	}
}

package main

import (
	"fmt"
	"log"
	"net"
	"sync"
)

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
			log.Println(err) // eventuellement erreur 900 si trop de joueur dans serveur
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

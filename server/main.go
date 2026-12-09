package main

import (
	"fmt"
	"log"
	"net"
	"sync"
	"tap/internal/game"
	"tap/internal/world"
)

// Useful to pass args to function
type Server struct {
	allClients map[net.Conn]*Client // Sinon le dict n'a qu'une copie de la struct
	mu         sync.Mutex
	game       *game.Game
}

func main() {
	printLaunching()

	gameWorld, err := world.LoadWorld("data/")
	if err != nil {
		fmt.Printf("Failed to load world: %v\n", err)
		return
	}
	if err := gameWorld.Validate(); err != nil {
		fmt.Printf("World validation failed:\n%v\n", err)
		return
	}

	s := &Server{
		allClients: make(map[net.Conn]*Client),
		game:       game.NewGame(gameWorld),
	}

	l, err := net.Listen("tcp", "localhost:6767")
	if err != nil {
		log.Fatalln(err)
	}
	defer l.Close()

	for {
		con, err := l.Accept() // handshake tcp + accepte les connexions entrantes
		if err != nil {
			log.Println(err) // eventuellement erreur 900 si trop de joueur dans serveur?
			continue
		}

		client := &Client{state: C, clientCon: con}
		fmt.Fprint(con, "OK hello proto=1\n")
		s.mu.Lock()
		s.allClients[con] = client
		s.mu.Unlock()

		go s.clientConnection(client)
	}
}

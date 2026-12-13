package main

import (
	"net"
	"os"
	"sync"
	"tap/internal/game"
	"tap/internal/world"
)

// Useful to pass args to function
type Server struct {
	allClients map[net.Conn]*Client // Sinon le dict n'a qu'une copie de la struct
	mu         sync.RWMutex
	game       *game.Game
	chatStream chan Chat
}

func main() {
	printLaunching()

	gameWorld, err := world.LoadWorld("data/")
	if err != nil {
		ErrLogger.Error("failed to load world", "error", err)
		os.Exit(1)
	}
	if err := gameWorld.Validate(); err != nil {
		ErrLogger.Error("world validation failed", "error", err)
		os.Exit(1)
	}

	s := &Server{allClients: make(map[net.Conn]*Client), game: game.NewGame(gameWorld), chatStream: make(chan Chat)}

	l, err := net.Listen("tcp", "localhost:6767")
	if err != nil {
		ErrLogger.Error("failed to listen", "error", err)
		os.Exit(1)
	}
	defer l.Close()

	// Run a goroutine for chat streams
	go s.chatDispatch()
	for {
		con, err := l.Accept() // handshake tcp + accepte les connexions entrantes
		if err != nil {
			ErrLogger.Error("accept failed", "error", err) // eventuellement erreur 900 si trop de joueur dans serveur?
			continue
		}
		client := &Client{state: C, clientCon: con}
		client.logAndClient("ok", "hello proto=1")

		s.mu.Lock()
		s.allClients[con] = client
		s.mu.Unlock()
		go s.clientConnection(client)
	}
}

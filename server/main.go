package main

import (
	"net"
	"os"
	"sync"
	"tap/internal/game"
	"tap/internal/world"
	"time"
)

// Useful to pass args to function
type Server struct {
	allClients map[net.Conn]*Client // Sinon le dict n'a qu'une copie de la struct
	mu         sync.RWMutex
	game       *game.Game
	chatStream chan Chat
	recentCon  map [string][]time.Time
}

// > 10 en 10s
func watchTCPFlood(con net.Conn, s *Server) bool{
	now := time.Now()
	host, _, err := net.SplitHostPort(con.RemoteAddr().String())
	if err != nil {
		host = con.RemoteAddr().String() // by default it take the ephemeral adress
	}
	
	var recent []time.Time
	window := 10 * time.Second
	for _, timestamp := range s.recentCon[host]{
		if now.Sub(timestamp) < window{
			recent = append(recent, timestamp)
		}
	}
	recent = append(recent, now)
	s.recentCon[host] = recent
	if len(recent) > 10{
		return true
	}
	return false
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

	s := &Server{allClients: make(map[net.Conn]*Client),
				 game: game.NewGame(gameWorld),
				 chatStream: make(chan Chat),
				 recentCon: make(map[string][]time.Time),
				}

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
			ErrLogger.Error("accept failed", "error", err)
			continue
		}
		if !watchTCPFlood(con, s){
			client := &Client{state: C, clientCon: con}
			client.logAndClient("ok", "hello proto=1")
			
			s.mu.Lock()
			s.allClients[con] = client
			s.mu.Unlock()
			go s.clientConnection(client)
		} else {
			ErrLogger.Warn("connection flooding detected", "ip", con.RemoteAddr().String())
			con.Close()
		}
	}
}

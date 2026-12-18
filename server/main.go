package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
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
	recentCon  map[string][]time.Time
}

func watchTCPFlood(con net.Conn, s *Server) bool {
	now := time.Now()
	host, _, err := net.SplitHostPort(con.RemoteAddr().String())
	if err != nil {
		host = con.RemoteAddr().String() // by default it take the ephemeral adress
	}

	var recent []time.Time
	window := 5 * time.Second // 5s window
	for _, timestamp := range s.recentCon[host] {
		if now.Sub(timestamp) < window {
			recent = append(recent, timestamp)
		}
	}
	recent = append(recent, now)
	s.recentCon[host] = recent
	if len(recent) > 10 { // limit same client connection to 10 in 5s
		return true
	}
	return false
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() {
			continue
		}
		if ipv4 := ipNet.IP.To4(); ipv4 != nil {
			return ipv4.String()
		}
	}
	return "127.0.0.1"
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

	g, err := game.NewGame(gameWorld, "data/")
	if err != nil {
		ErrLogger.Error("failed to initialize game", "error", err)
		os.Exit(1)
	}

	s := &Server{allClients: make(map[net.Conn]*Client),
		game:       g,
		chatStream: make(chan Chat),
		recentCon:  make(map[string][]time.Time),
	}

	l, err := net.Listen("tcp", ":6767")
	if err != nil {
		ErrLogger.Error("failed to listen", "error", err)
		os.Exit(1)
	}
	fmt.Printf("Server listens on: %s:6767\n", getLocalIP())

	// Start a Goroutine to catch SIGTERMs
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<- sigCh
		InfLogger.Info("shutting down server...")
		l.Close()
	}()

	// Run a goroutine for chat streams
	go s.chatDispatch()
	for {
		con, err := l.Accept() // handshake tcp + accepte les connexions entrantes
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			ErrLogger.Error("accept failed", "error", err)
			continue
		}
		if !watchTCPFlood(con, s) {
			client := &Client{state: C, clientCon: con, cmdRate: make([]time.Time, 0, 15)}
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

	// Try to save data after server shutdown
	if err := g.SavePlayers("data/"); err != nil {
		ErrLogger.Error("failed to save players on shutdown", "error", err)
	}
	if err := g.SaveWorld("data/"); err != nil {
		ErrLogger.Error("failed to save world on shutdown", "error", err)
	}
}

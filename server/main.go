package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"sync"
	"tap/internal/game"
	"tap/internal/world"
	"tap/protocol"
)

// Useful to pass args to function
type Server struct {
	allClients map[net.Conn]*Client // Sinon le dict n'a qu'une copie de la struct
	mu         sync.RWMutex
	game       *game.Game
	chatStream chan Chat
}

func (s *Server) getClientRoom(client *Client, cmd string) (*world.RFCRoomInfo, bool) {
	info, err := s.game.GetPlayerRoomInfo(client.pseudo)
	if err != nil {
		switch {
		case errors.Is(err, protocol.ErrPlayerNotFound):
			ErrLogger.Error(cmd+" player not found", "player", client.pseudo, "error", err)
			client.logAndClient("err", protocol.ErrPlayerNotFound.Error())
		case errors.Is(err, protocol.ErrRoomNotFound):
			ErrLogger.Error(cmd+" room not found", "player", client.pseudo, "error", err)
			client.logAndClient("err", protocol.ErrRoomNotFound.Error())
		default:
			ErrLogger.Error(cmd+" unexpected error", "player", client.pseudo, "error", err)
			client.logAndClient("err", err.Error())
		}
		return nil, false
	}
	return info, true
}

func (s *Server) getClientByPseudo(pseudo string) (*Client, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, client := range s.allClients {
		if client.state == A {
			if pseudo == client.pseudo {
				return client, true
			}
		}
	}
	return nil, false
}

// Broadcast event all players in a room except the one at the origin of the action
func (s *Server) broadcastRoom(info *world.RFCRoomInfo, msg string, exclude string) {
	s.mu.RLock()
	for _, client := range s.allClients {
		if client.state == A {
			if client.pseudo != exclude && slices.Contains(info.Players, client.pseudo) {
				client.logAndClient("evt", msg)
			}
		}
	}
	s.mu.RUnlock()
}

func (s *Server) broadcastGroup(members []string, flag string, msg string) {
	s.mu.RLock()
	for _, client := range s.allClients {
		if client.state == A && slices.Contains(members, client.pseudo) {
			client.logAndClient(flag, msg)
		}
	}
	s.mu.RUnlock()
}

func (s *Server) broadcastAll(flag string, msg string) {
	s.mu.RLock()
	for _, client := range s.allClients {
		if client.state == A {
			client.logAndClient(flag, msg)
		}
	}
	s.mu.RUnlock()
}

func (s *Server) broadcastStats() {
	count := 0
	s.mu.RLock()
	for _, c := range s.allClients {
		if c.state == A {
			count++
		}
	}
	for _, c := range s.allClients {
		if c.state == A {
			c.logAndClient("evt", fmt.Sprintf("STATS players=%d", count))
		}
	}
	s.mu.RUnlock()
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

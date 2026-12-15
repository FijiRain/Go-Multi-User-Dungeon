package main

import (
	"github.com/gorilla/websocket"
	"log"
	"net/http"
)

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func handleWS(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("addr")
	if addr == "" {
		addr = "localhost:6767"
	}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("ws upgrade:", err)
		return
	}
	defer ws.Close()
	var client TAPClient
	client, err = NewTCPClient(addr)
	if err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte("ERR 900 "+err.Error()))
		return
	}
	defer client.Close()
	go func() {
		defer ws.Close()
		for line := range client.Lines() {
			err := ws.WriteMessage(websocket.TextMessage, []byte(line))
			if err != nil {
				return
			}
		}
	}()

	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			break
		}
		err = client.Send(string(msg))
		if err != nil {
			break
		}
	}
}

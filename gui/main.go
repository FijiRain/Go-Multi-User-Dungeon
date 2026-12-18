package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed web
var webFiles embed.FS

func main() {
	sub, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/", http.FileServer(http.FS(sub)))
	http.HandleFunc("/ws", handleWS)
	log.Println("GUI running at http://localhost:6969")
	log.Fatal(http.ListenAndServe("127.0.0.1:6969", nil))
}

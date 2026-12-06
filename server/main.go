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

func parseLine(l string) (string, string, error){
	// attention aux lignes plein d'espaces
	// virer le \n et \r en fin de ligne
	// action doit etre return en majuscule, msg en minuscule
	// entrees invalides (hors UTF-8)
}

func dispatcher(action string, msg string) error {

}

func handleConnection(
	con net.Conn, 
	client *Client, 
	allClients map[net.Conn]*Client,
	mu *sync.Mutex, // jsp pq mais il faut une virgule
) {
	defer con.Close()
	defer log.Printf("[DISCONNECTED] - %v\n", con.RemoteAddr())

	log.Printf("[NEW CONNECTION] - %v", con.RemoteAddr())	
	reader := bufio.NewReader(con)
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
			// faire un truc malin
		}
		cmd_err := dispatcher(action, msg)
		if cmd_err != nil{
			fmt.Fprint(con, "ERROR - %v\n", err)
		}
		fmt.Printf("Connection %v said: %s", con.RemoteAddr(), line)
		fmt.Fprintf(con, "Server received your message: %s", line)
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

		client := &Client{state: C, con: con}
		fmt.Fprint(con, "S: OK hello proto=1\n")
		allClients[con] = client

		// gerer la connexion de plusieurs clients
		go handleConnection(con, client, allClients, &mu)
	}
}

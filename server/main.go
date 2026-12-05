// Commandes : CONNECT,LOOK,MOVE,CHAT,TAKE,DROP,INVENTORY
// TALK, ATTACK, STATUS, QUEST, QUESTS, WHO, GROUP, QUIT

// Parser le fichier et check si UTF-8
// format avec une interface le parsing pour faire un \n ?

package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

// type serverClient struct{
// 	state string // DISCONNECTED, CONNECTED, AUTHENTICATED, TERMINATED
// }

func handleConnection(con net.Conn){
	defer con.Close()
	defer log.Printf("Client %v disconnected\n", con.RemoteAddr())

	log.Printf("Client connected! Welcome %v!\n", con.RemoteAddr())
	buf := make([]byte, 1024)

	for {
		n, err := con.Read(buf)
		if err != nil{
			if !errors.Is(err, io.EOF) {
				log.Println(err)
			}
			return
		}
		fmt.Printf("Connection %v said: %s", con.RemoteAddr(), string(buf[:n]))
		fmt.Fprint(con, "Server received your message: " + string(buf[:n]))
	}
}

func main(){
	l, err := net.Listen("tcp", "localhost:6767")
	if err != nil{
		log.Fatalln(err)
	}
	defer l.Close()

	log.Println("Launching TAP server...")
	for range 3{
		log.Println(".")
		time.Sleep(1 * time.Second)
	}
	log.Println("Server initialized!")

	for {
		con, err := l.Accept() // accepte les connexions entrantes
		if err != nil{
			log.Println(err) // attention aux erreurs commencant par 900 qui doivent exit
		}

		// gerer la connexion de plusieurs clients
		go handleConnection(con)
	}
}


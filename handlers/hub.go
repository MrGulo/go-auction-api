package handlers

import (
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

var Clients = make(map[*websocket.Conn]bool)

var ClientMU sync.Mutex

var Broadcast = make(chan []byte)

func HandleMessages() {
	for {
		msg := <-Broadcast
		ClientMU.Lock()

		for client := range Clients {
			err := client.WriteMessage(websocket.TextMessage, msg)
			if err != nil {
				log.Printf("Error sending msg, disconnecting client: %v", err)
				client.Close()
				delete(Clients, client)
			}
		}
		ClientMU.Unlock()
	}
}

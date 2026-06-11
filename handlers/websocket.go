package handlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func WsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Error for upgrade in Websocket", err)
		return
	}
	defer conn.Close()

	ClientMU.Lock()
	Clients[conn] = true
	ClientMU.Unlock()

	defer func() {
		ClientMU.Lock()
		delete(Clients, conn)
		ClientMU.Unlock()
		conn.Close()
	}()

	fmt.Println("Connected to Websocket")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("Client go out", err)
			break
		}
		fmt.Println("Received message:", msg)
	}

}

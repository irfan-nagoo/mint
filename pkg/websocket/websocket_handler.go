package websocket

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type Message struct {
	Action   string `json:action`
	Sender   string `json:sender`
	Reciever string `json:reciever`
	Text     string `json:text`
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     checkAllowedOrigin,
}

var clientConns = map[string]*websocket.Conn{}

func HandleWebsocket(writer http.ResponseWriter, request *http.Request) {

	conn, err := upgrader.Upgrade(writer, request, nil)
	if err != nil {
		log.Fatalln(err)
		return
	}

	userId := request.URL.Query().Get("userId")
	clientConns[userId] = conn

	for {

		msgType, payload, err := conn.ReadMessage()
		if err != nil {
			log.Fatalln(err)
			return
		}

		var message Message
		er := json.Unmarshal(payload, &message)
		if er != nil {
			log.Fatalln(er)
			return
		}

		// broadcast or send to destination
		for key, conn := range clientConns {

			if message.Action == "BROADCAST" && message.Sender != key {
				if err := conn.WriteMessage(msgType, payload); err != nil {
					log.Fatalln(err)
					return
				}
			} else if message.Reciever == key {
				if err := conn.WriteMessage(msgType, payload); err != nil {
					log.Fatalln(err)
					return
				}
			}
		}

	}
}

func checkAllowedOrigin(request *http.Request) bool {

	origin := request.Header.Get("Origin")
	log.Printf("Request Origin: %s", origin)

	allowedOrigins := []string{"https://hoppscotch.io", "http://localhost:8080"}
	for _, allowedOrigin := range allowedOrigins {

		if origin == allowedOrigin {
			return true
		}
	}
	return false

}

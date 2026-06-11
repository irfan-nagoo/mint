package main

import (
	"log"
	"net/http"

	"github.com/mint/pkg/web"
	"github.com/mint/pkg/websocket"
)

func main() {

	log.Println("***Http/WebSocket***")

	http.HandleFunc("/", web.HandleHttp)
	http.HandleFunc("/ws", websocket.HandleWebsocket)

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		log.Fatalln(err)
		return
	}

	log.Println("Web Server started at 8080")

}

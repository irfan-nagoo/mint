package web


import (
	"log"
	"net/http"
)


func HandleHttp(writer http.ResponseWriter, request *http.Request) {

	log.Println(request.URL)
	http.ServeFile(writer, request, "./static/index.html")
}


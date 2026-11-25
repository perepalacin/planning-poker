package main

import (
	"log"
	"net/http"

	"github.com/coder/websocket"
)

func (app *application) echoHandler(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Printf("Failed to establish a websocket connection: %v", err)
	}
}

package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

func welcome(res http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(res, "welcome to the websocket server")
}

func websocketHandler(h *hub, res http.ResponseWriter, req *http.Request) {
	conn, err := websocket.Accept(res, req, nil)
	if err != nil {
		log.Fatal("websocket accept error", err)
	}

	client := newClient(h, conn)

	h.register <- client

	defer func() {
		h.unregister <- client
		conn.CloseNow()
	}()

	go client.writePump(req.Context())

	client.readPump(req.Context())
}

func main() {
	fmt.Println("server is running")

	mux := http.NewServeMux()

	hub := newHub()
	go hub.run()

	mux.HandleFunc("/", welcome)
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocketHandler(hub, w, r)
	})

	if err := http.ListenAndServe(":1234", mux); err != nil {
		log.Fatal("server ListenAndServe was error", err)
	}
}

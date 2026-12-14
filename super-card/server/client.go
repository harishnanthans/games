package main

import (
	"context"
	"log"
	"time"

	"github.com/coder/websocket"
)

type client struct {
	hub  *hub
	conn *websocket.Conn
	send chan []byte
}

func newClient(h *hub, c *websocket.Conn) *client {
	return &client{
		hub:  h,
		conn: c,
		send: make(chan []byte, 256),
	}
}

func (c *client) readPump(ctx context.Context) {
	defer func() {
		c.hub.unregister <- c
		c.conn.CloseNow()
	}()

	for {
		_, message, err := c.conn.Read(ctx)
		if err != nil {
			log.Println("Client disconnected:", err)
			break
		}

		c.hub.broadcast <- message
	}

}

func (c *client) writePump(ctx context.Context) {
	defer c.conn.CloseNow()

	for message := range c.send {
		writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := c.conn.Write(writeCtx, websocket.MessageText, message)
		cancel()

		if err != nil {
			break
		}
	}
}

type hub struct {
	clients    map[*client]bool
	register   chan *client
	unregister chan *client
	broadcast  chan []byte
}

func newHub() *hub {
	return &hub{
		clients:    make(map[*client]bool),
		register:   make(chan *client),
		unregister: make(chan *client),
		broadcast:  make(chan []byte),
	}
}

func (h *hub) run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			for client := range h.clients {
				client.send <- message
			}
		}
	}
}

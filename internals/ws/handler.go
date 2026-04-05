package ws

import (
	"net/http"

	"github.com/gorilla/websocket"
)

type WSHandler struct {
	hub     *Hub
	publish func([]byte) error
}

func NewWSHandler(hub *Hub, publish func([]byte) error) *WSHandler {
	return &WSHandler{
		hub:     hub,
		publish: publish,
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (h *WSHandler) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := NewClient(conn, h.hub, h.publish)
	h.hub.Register(client)
	go client.writePump()
	go client.readPump()
}

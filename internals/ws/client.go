package ws

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	conn    *websocket.Conn // conexion ws con el navegador
	hub     *Hub            // referencia al hub para registrarse/desregistrarse
	send    chan []byte     // chanel para enviar mensajes
	publish func([]byte) error
}

func NewClient(conn *websocket.Conn, hub *Hub, publish func([]byte) error) *Client {
	return &Client{
		conn:    conn,
		hub:     hub,
		send:    make(chan []byte, 256),
		publish: publish,
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.Unregister(c)
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		c.publish(message)
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()
	for message := range c.send {
		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			break
		}
	}
}

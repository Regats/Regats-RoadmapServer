package handlers

import (
	"log"
	"sync"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

type Client struct {
	Conn       *websocket.Conn
	RoadmapID  string
	Send       chan []byte
}

type Hub struct {
	Clients    map[string]map[*Client]bool
	Broadcast  chan Message
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

type Message struct {
	RoadmapID string `json:"roadmap_id"`
	Type      string `json:"type"`
	Data      []byte `json:"data"`
}

var hub = &Hub{
	Clients:    make(map[string]map[*Client]bool),
	Broadcast:  make(chan Message, 256),
	Register:   make(chan *Client),
	Unregister: make(chan *Client),
}

func init() {
	go hub.Run()
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			if h.Clients[client.RoadmapID] == nil {
				h.Clients[client.RoadmapID] = make(map[*Client]bool)
			}
			h.Clients[client.RoadmapID][client] = true
			h.mu.Unlock()
			log.Printf("Client registered for roadmap %s", client.RoadmapID)

		case client := <-h.Unregister:
			h.mu.Lock()
			if clients, ok := h.Clients[client.RoadmapID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.Send)
					if len(clients) == 0 {
						delete(h.Clients, client.RoadmapID)
					}
				}
			}
			h.mu.Unlock()
			log.Printf("Client unregistered from roadmap %s", client.RoadmapID)

		case message := <-h.Broadcast:
			h.mu.RLock()
			clients := h.Clients[message.RoadmapID]
			h.mu.RUnlock()

			for client := range clients {
				select {
				case client.Send <- message.Data:
				default:
					close(client.Send)
					h.mu.Lock()
					delete(h.Clients[message.RoadmapID], client)
					h.mu.Unlock()
				}
			}
		}
	}
}

func WebSocketHandler(c *websocket.Conn) {
	roadmapID := c.Params("id")

	client := &Client{
		Conn:      c,
		RoadmapID: roadmapID,
		Send:      make(chan []byte, 256),
	}

	hub.Register <- client

	go func() {
		defer func() {
			hub.Unregister <- client
			client.Conn.Close()
		}()

		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("WebSocket error: %v", err)
				}
				break
			}

			hub.Broadcast <- Message{
				RoadmapID: roadmapID,
				Type:      "update",
				Data:      message,
			}
		}
	}()

	for message := range client.Send {
		err := c.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("Write error: %v", err)
			break
		}
	}
}

func WebSocketUpgrade(c *fiber.Ctx) error {
	if websocket.IsWebSocketUpgrade(c) {
		c.Locals("allowed", true)
		return c.Next()
	}
	return fiber.ErrUpgradeRequired
}

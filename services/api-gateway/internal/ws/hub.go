package ws

import (
	"context"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

// Configuración del upgrader de WebSocket
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // Permitir conexiones desde cualquier origen
}

// Client representa una conexión de navegador
type Client struct {
	Conn *websocket.Conn
}

// Hub gestiona todos los clientes WebSocket
type Hub struct {
	Clients map[*Client]bool
	Redis   *redis.Client
}

// NewHub crea un nuevo Hub
func NewHub(rdb *redis.Client) *Hub {
	return &Hub{
		Clients: make(map[*Client]bool),
		Redis:   rdb,
	}
}

// SuscribeToRedis escucha los cambios en Redis y los manda a los WebSockets
func (h *Hub) ListenForUpdates() {
	// Suscribirse al canal de Redis Pub/Sub
	pubsub := h.Redis.Subscribe(context.Background(), "auction_updates")

	// Crear un canal para recibir mensajes
	ch := pubsub.Channel()

	for msg := range ch {
		// Cuando llega algo de Redis, se lo mandamos a TODOS los clientes conectados
		for client := range h.Clients {
			// Enviar el mensaje al cliente WebSocket
			err := client.Conn.WriteMessage(websocket.TextMessage, []byte(msg.Payload))
			// Si hay un error, cerrar la conexión y eliminar el cliente
			if err != nil {
				client.Conn.Close()
				delete(h.Clients, client)
			}
		}
	}
}

// HandleWS maneja las conexiones WebSocket entrantes
func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[ERROR] ❌ Fallo al actualizar a WebSocket: %v", err)
		return
	}
	client := &Client{Conn: conn}
	h.Clients[client] = true
	log.Println("[INFO] 🔌 Nuevo cliente WebSocket conectado")
}

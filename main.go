package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"go-bridge/auth"
	"go-bridge/consumer"
	vehicleconsumer "go-bridge/consumer/vehicle"
	"go-bridge/producer"
	producerpkg "go-bridge/producer"
	vehicleproducer "go-bridge/producer/vehicle"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered clients.
	clients map[*Client]bool

	// Inbound messages from the Kafka consumer.
	broadcast chan []byte

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client
}

func newHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client, 16),
		unregister: make(chan *Client, 16),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) run() {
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
				select {
				case client.send <- message:
				default:
					// If client's send buffer is full, assume it is dead or slow.
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	hub             *Hub
	conn            *websocket.Conn
	send            chan []byte
	userCode        string
	vehicleProducer *vehicleproducer.TrackerProducer
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		// Produce message to Kafka via domain helper
		if err := c.vehicleProducer.Send(msg); err != nil {
			log.Printf("ws produce error: %v", err)
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel.
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Time allowed to write a message to the peer.
const writeWait = 10 * time.Second

// Time allowed to read the next pong message from the peer.
const pongWait = 60 * time.Second

// Send pings to peer with this period. Must be less than pongWait.
const pingPeriod = (pongWait * 9) / 10

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow all origins for simplicity. Adjust for production.
		return true
	},
}

func serveWs(hub *Hub, trackerProd *vehicleproducer.TrackerProducer, w http.ResponseWriter, r *http.Request) {
	// ---- JWT authentication ----
	// Accept token either as `Authorization: Bearer <token>` header or `?token=` query param.
	var tokenStr string
	if authHeader := r.Header.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
		tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
	}
	if tokenStr == "" {
		tokenStr = r.URL.Query().Get("token")
	}
	if tokenStr == "" {
		http.Error(w, "missing JWT", http.StatusUnauthorized)
		return
	}
	token, err := auth.Validate(tokenStr)
	if err != nil {
		http.Error(w, "invalid JWT", http.StatusUnauthorized)
		log.Printf("websocket auth failed: %v", err)
		return
	}
	var userCode string
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if v, ok := claims["user_code"].(string); ok {
			userCode = v
		}
	}
	log.Printf("WebSocket auth success user_code=%s", userCode)
	// ---- upgrade connection ----
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	client := &Client{hub: hub, conn: conn, send: make(chan []byte, 256), userCode: userCode, vehicleProducer: trackerProd}
	client.hub.register <- client

	// Allow collection of memory referenced by the caller by doing all work in new goroutines.
	go client.writePump()
	go client.readPump()
}

func main() {
	brokersEnv := os.Getenv("KAFKA_BROKERS")
	if brokersEnv == "" {
		log.Fatal("KAFKA_BROKERS environment variable is required (comma-separated list)")
	}
	brokers := strings.Split(brokersEnv, ",")

	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		log.Fatal("KAFKA_TOPIC environment variable is required")
	}

	groupID := os.Getenv("KAFKA_GROUP_ID")
	if groupID == "" {
		groupID = "go-bridge-group"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	hub := newHub()
	go hub.run()

	msgHandler := func(msg []byte) {
		log.Printf("[topic:%s] consumed: %s", topic, string(msg))
		hub.broadcast <- msg
	}
	msgConsumer := consumer.NewKafkaConsumer(brokers, groupID, []string{topic}, msgHandler)

	// Kafka producer (for messages coming from websocket -> Kafka)
	prod, err := producer.NewKafkaProducer(brokers)
	if err != nil {
		log.Fatalf("unable to create producer: %v", err)
	}
	defer prod.Close()

	// domain-specific consumer located in subpackage consumer/vehicle
	vehicleCreatedConsumer := vehicleconsumer.NewVehicleCreatedConsumer(
		brokers,
		groupID,
		os.Getenv("KAFKA_TOPIC_NAMESPACE"),
		func(b []byte) { hub.broadcast <- b },
	)

	var prodIface producerpkg.Producer = prod
	trackerProd := vehicleproducer.NewTrackerProducer(prodIface, os.Getenv("KAFKA_TOPIC_NAMESPACE"))

	var wg sync.WaitGroup
	wg.Add(1)
	go msgConsumer.Start(&wg)
	wg.Add(1)
	go vehicleCreatedConsumer.Start(&wg)

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, trackerProd, w, r)
	})

	server := &http.Server{
		Addr: fmt.Sprintf(":%s", port),
	}

	go func() {
		log.Printf("WebSocket server listening on :%s/ws", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe(): %v", err)
		}
	}()

	// Graceful shutdown.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server…")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Printf("HTTP Server Shutdown: %v", err)
	}

	// Cancel consumer context
	msgConsumer.Stop()
	vehicleCreatedConsumer.Stop()

	wg.Wait()
	log.Println("Bridge stopped")
}

package main

import (
	"encoding/json"
	"github.com/gorilla/websocket"
	"log"
	"net/http"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins (configure for production)
	},
}

// LocationUpdateRequest represents incoming location data
type LocationUpdateRequest struct {
	DeviceID  string  `json:"device_id"`
	UserID    string  `json:"user_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// HandleWebSocket handles WebSocket connections
func HandleWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	// Get query parameters
	query := r.URL.Query()
	deviceID := query.Get("device_id")
	userID := query.Get("user_id")

	if deviceID == "" || userID == "" {
		conn.WriteMessage(websocket.TextMessage, []byte("Missing device_id or user_id"))
		return
	}

	// Create and register client
	client := &Client{
		ID:       deviceID,
		UserID:   userID,
		Updates:  make(chan LocationUpdate, 256),
		Location: LocationUpdate{DeviceID: deviceID, UserID: userID},
	}

	hub.register <- client

	defer func() {
		hub.unregister <- client
	}()

	// Send updates to client
	go func() {
		for update := range client.Updates {
			data, _ := json.Marshal(update)
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		}
	}()

	// Receive location updates from client
	for {
		var req LocationUpdateRequest
		err := conn.ReadJSON(&req)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		hub.UpdateLocation(req.DeviceID, req.UserID, req.Latitude, req.Longitude)
	}
}

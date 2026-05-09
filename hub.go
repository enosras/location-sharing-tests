package main

import (
	"encoding/json"
	"math"
	"net/http"
	"time"
)

// NewHub creates a new location hub with a specified radius
func NewHub(radiusKM float64) *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		broadcast:  make(chan LocationUpdate, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		radius:     radiusKM,
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)
		case client := <-h.unregister:
			h.unregisterClient(client)
		case update := <-h.broadcast:
			h.broadcastUpdate(update)
		}
	}
}

// registerClient adds a client to the hub
func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client.ID] = client
	println("Client registered:", client.ID)
}

// unregisterClient removes a client from the hub
func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client.ID]; ok {
		delete(h.clients, client.ID)
		close(client.Updates)
		println("Client unregistered:", client.ID)
	}
}

// broadcastUpdate sends location updates to all clients within radius
func (h *Hub) broadcastUpdate(update LocationUpdate) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Find all clients within the specified radius
	clientsInRadius := h.getClientsInRadius(update.Latitude, update.Longitude)

	for _, client := range clientsInRadius {
		select {
		case client.Updates <- update:
		default:
			// Channel full, skip to avoid blocking
		}
	}
}

// getClientsInRadius returns all clients within the hub's radius
func (h *Hub) getClientsInRadius(lat, lon float64) []*Client {
	var nearby []*Client

	for _, client := range h.clients {
		distance := haversineDistance(lat, lon, client.Latitude, client.Longitude)
		if distance <= h.radius {
			nearby = append(nearby, client)
		}
	}

	return nearby
}

// UpdateLocation updates a client's location
func (h *Hub) UpdateLocation(deviceID, userID string, lat, lon float64) {
	update := LocationUpdate{
		DeviceID:  deviceID,
		UserID:    userID,
		Latitude:  lat,
		Longitude: lon,
		Timestamp: time.Now(),
	}

	// Update client location
	h.mu.Lock()
	if client, ok := h.clients[deviceID]; ok {
		client.Location = update
		client.Latitude = lat
		client.Longitude = lon
	}
	h.mu.Unlock()

	// Broadcast to nearby clients
	h.broadcast <- update
}

// GetNearbyClients returns all clients near a specific location
func (h *Hub) GetNearbyClients(lat, lon float64) []LocationUpdate {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var nearby []LocationUpdate

	for _, client := range h.clients {
		distance := haversineDistance(lat, lon, client.Latitude, client.Longitude)
		if distance <= h.radius {
			nearby = append(nearby, client.Location)
		}
	}

	return nearby
}

func (h *Hub) getClientsHandler(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// Set content type to JSON
	w.Header().Set("Content-Type", "application/json")
	// if h.clients == nil {
	// 	w.Write([]byte("{}"))
	// 	return
	// }
	json.NewEncoder(w).Encode(h.clients)
}

// haversineDistance calculates distance between two coordinates in kilometers
func haversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKM = 6371.0

	lat1Rad := toRadians(lat1)
	lat2Rad := toRadians(lat2)
	deltaLat := toRadians(lat2 - lat1)
	deltaLon := toRadians(lon2 - lon1)

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distance := earthRadiusKM * c

	return distance
}

func toRadians(degrees float64) float64 {
	return degrees * math.Pi / 180.0
}

package main

import (
	"sync"
	"time"
)

// LocationUpdate represents a location update from a device
type LocationUpdate struct {
	DeviceID  string
	UserID    string
	Latitude  float64
	Longitude float64
	Timestamp time.Time
}

// Client represents a connected client in the hub
type Client struct {
	ID        string
	UserID    string
	Location  LocationUpdate
	Latitude  float64
	Longitude float64
	Updates   chan LocationUpdate
}

// Hub manages all connected clients and broadcasts location updates
type Hub struct {
	clients    map[string]*Client
	broadcast  chan LocationUpdate
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
	radius     float64 // radius in kilometers
}

// package main
// import (
// 	log
// 	net/http
// )
// func main() {
// 	// 1. Initialize the Hub (e.g., 5km radius)
// 	hub := NewHub(5.0)
//
// 	// 2. Start the Hub's background loop
// 	go hub.Run()
//
// 	// 3. Define the WebSocket endpoint
// 	http.HandleFunc(/ws, func(w http.ResponseWriter, r *http.Request) {
// 		HandleWebSocket(hub, w, r)
// 	})
//
// 	// 4. Start the server
// 	log.Println(Server starting on :8080...)
// 	if err := http.ListenAndServe(:8080, nil); err != nil {
// 		log.Fatal(ListenAndServe:, err)
// 	}
//
// }

// ANOTHER GO EXAMPLE ////
// package main
//
// import (
// 	"encoding/json"
// 	"log"
// 	"net/http"
// )
//
// func main() {
// 	// Create hub with 5km radius
// 	hub := NewHub(50.0)
// 	h := &Hub{clients: make(map[string]*Client)}
//
// 	h.clients["test-devops-user"] = &Client{ID: "test-devops-user"}
// 	// Run hub in goroutine
// 	go hub.Run()
//
// 	http.HandleFunc("/api/clients", h.getClientsHandler)
//
// 	// Serve index.html at the root URL
// 	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
// 		http.ServeFile(w, r, "index5.html")
// 	})
// 	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
// 		HandleWebSocket(hub, w, r)
// 	})
//
// 	log.Println("Server starting on http://localhost:8090")
// 	log.Fatal(http.ListenAndServe(":8090", nil))

// Add this to main.go to see raw stats at http://localhost:8090/admin/stats
// http.HandleFunc("/admin/stats", func(w http.ResponseWriter, r *http.Request) {
// 	hub.mu.RLock() // Use the mutex from Snippet #2
// 	stats := map[string]interface{}{
// 		"active_clients": len(hub.clients),
// 		"radius_km":      hub.radius,
// 	}
// 	hub.mu.RUnlock()
// 	json.NewEncoder(w).Encode(stats)
// })

// 1. Serves the Admin UI
// 	http.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
// 		http.ServeFile(w, r, "admin.html")
// 	})
//
// 	// 2. Serves the raw numbers for the Admin UI to read
// 	http.HandleFunc("/admin/stats", func(w http.ResponseWriter, r *http.Request) {
// 		hub.mu.RLock()
// 		stats := map[string]interface{}{
// 			"active_clients": len(hub.clients),
// 		}
// 		hub.mu.RUnlock()
// 		json.NewEncoder(w).Encode(stats)
// 	})
//
// 	http.HandleFunc("/api/clients", h.getClientsHandler)
//
// 	// Route to serve the raw code snippet as text
// 	http.HandleFunc("/api/code", func(w http.ResponseWriter, r *http.Request) {
// 		code := `func (h *Hub) registerClient(client *Client) {
//     h.mu.Lock()
//     defer h.mu.Unlock()
//     h.clients[client.ID] = client
// }`
// 		w.Write([]byte(code))
// 	})

// Register routes
// RegisterRoutes(hub)
//
// // Start server
// log.Println("Server starting on :8090")
// if err := http.ListenAndServe(":8090", nil); err != nil {
// 	log.Fatal(err)
// }
//
// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
// 	http.ServeFile(w, r, "index.html")
// })
// }

// ///// ------ 	NEW GO --------

package main

import (
	"encoding/json"
	"net/http"
)

func main() {
	h := &Hub{clients: make(map[string]*Client)}

	// 1. Add a dummy client so the list isn't empty
	h.registerClient(&Client{ID: "Initial-DevOps-User"})

	// 2. API for the list of clients
	http.HandleFunc("/api/clients", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(h.clients)
	})

	// 3. Serve the HTML file (Make sure index.html is in the same folder)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index5.html")
	})

	println("Dashboard running at http://localhost:8080")
	http.ListenAndServe(":8090", nil)
}

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// demo-upstream is a tiny HTTP server for testing faultforge locally.
func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{"id": 1, "name": "Alice", "role": "engineer"},
			{"id": 2, "name": "Bob", "role": "designer"},
			{"id": 3, "name": "Carol", "role": "manager"},
		})
	})

	mux.HandleFunc("/api/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"order_id":   fmt.Sprintf("ORD-%d", time.Now().UnixMilli()),
				"status":     "created",
				"created_at": time.Now().UTC().Format(time.RFC3339),
			})
			return
		}
		json.NewEncoder(w).Encode([]map[string]string{
			{"order_id": "ORD-001", "status": "shipped"},
		})
	})

	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data":      []int{1, 2, 3, 4, 5},
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"service": "demo-upstream",
			"message": "This is the target server. Run faultforge in front of it!",
		})
	})

	addr := ":8080"
	log.Printf("🎯 demo-upstream listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
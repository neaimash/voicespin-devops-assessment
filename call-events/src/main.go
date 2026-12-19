package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

type Event struct {
	SessionID string `json:"session_id"`
	EventType string `json:"event_type"`
}

func newHandler() http.Handler {
	counts := make(map[string]int)
	var mu sync.Mutex

	mux := http.NewServeMux()

	mux.HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) {
		var event Event
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))

		if err != nil || json.Unmarshal(body, &event) != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(event.SessionID) == "" || strings.TrimSpace(event.EventType) == "" {
			http.Error(w, "Missing required fields", http.StatusBadRequest)
			return
		}

		mu.Lock()
		counts[strings.TrimSpace(event.EventType)]++
		mu.Unlock()

		w.WriteHeader(http.StatusAccepted)
	})

	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(counts)
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	return mux
}

func main() {
	log.Fatal(http.ListenAndServe(":8080", newHandler()))
}

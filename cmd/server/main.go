package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

type store struct {
	mu     sync.RWMutex
	byCode map[string]string
	byURL  map[string]string
}

func newStore() *store {
	return &store{
		byCode: make(map[string]string),
		byURL:  make(map[string]string),
	}
}

func main() {
	s := newStore()

	http.HandleFunc("/api/v1/shorten", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		if code, ok := s.byURL[req.URL]; ok {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"code": code,
				"url":  req.URL,
			})
			return
		}

		code := "Abc123_xYz"
		s.byURL[req.URL] = code
		s.byCode[code] = req.URL

		_ = json.NewEncoder(w).Encode(map[string]string{
			"code": code,
			"url":  req.URL,
		})
	})

	http.HandleFunc("/api/v1/resolve/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Path[len("/api/v1/resolve/"):]

		s.mu.RLock()
		defer s.mu.RUnlock()

		url, ok := s.byCode[code]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		_ = json.NewEncoder(w).Encode(map[string]string{
			"code": code,
			"url":  url,
		})
	})

	_ = http.ListenAndServe(":8080", nil)
}

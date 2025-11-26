package main

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"net/http"
	"slices"
	"time"
)

type Flag struct {
	Key         string    `json:"key"`
	Enabled     bool      `json:"enabled"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// Server encapsulates our handler state
type Server struct {
	flags map[string]*Flag
}

func NewServer() *Server {
	return &Server{
		flags: make(map[string]*Flag),
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListFlags(w http.ResponseWriter, r *http.Request) {
	valueIterator := maps.Values(s.flags)
	flags := slices.Collect(valueIterator)
	respondJSON(w, http.StatusOK, flags)
}

func (s *Server) handleCreateFlag(w http.ResponseWriter, r *http.Request) {
	var flag Flag
	if err := json.NewDecoder(r.Body).Decode(&flag); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if flag.Key == "" {
		respondError(w, http.StatusBadRequest, "key is required")
		return
	}

	if _, exists := s.flags[flag.Key]; exists {
		respondError(w, http.StatusConflict, "flag already exists")
		return
	}

	flag.CreatedAt = time.Now()
	s.flags[flag.Key] = &flag

	respondJSON(w, http.StatusCreated, &flag)
}

func (s *Server) handleGetFlag(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	flag, exists := s.flags[key]
	if !exists {
		respondError(w, http.StatusNotFound, "flag not found")
		return
	}

	respondJSON(w, http.StatusOK, flag)
}

func (s *Server) handleDeleteFlag(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	if _, exists := s.flags[key]; !exists {
		respondError(w, http.StatusNotFound, "flag not found")
		return
	}

	delete(s.flags, key)
	w.WriteHeader(http.StatusNoContent)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("error encoding response: %v", err)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}

func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /flags", s.handleListFlags)
	mux.HandleFunc("POST /flags", s.handleCreateFlag)
	mux.HandleFunc("GET /flags/{key}", s.handleGetFlag)
	mux.HandleFunc("DELETE /flags/{key}", s.handleDeleteFlag)

	return mux
}

func main() {
	server := NewServer()

	fmt.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", server.routes()); err != nil {
		log.Fatal(err)
	}
}

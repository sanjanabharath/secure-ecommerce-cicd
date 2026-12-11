package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/google/uuid"
)


type server struct {
	addr  string
	mux   *http.ServeMux
	users map[string]User
	mu    sync.RWMutex
}

func newServer(addr string) *server {
	s := &server{
		addr:  addr,
		mux:   http.NewServeMux(),
		users: make(map[string]User),
	}

	s.routes()
	return s
}

func (s *server) routes() {
	s.mux.HandleFunc("GET /users", s.getUsers)
	s.mux.HandleFunc("POST /users", s.createUser)
	s.mux.HandleFunc("GET /users/{id}", s.getUser)
}

// GET /users
func (s *server) getUsers(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	usersList := make([]User, 0, len(s.users))

	for _, user := range s.users {
		usersList = append(usersList, user)
	}

	writeJSON(w, http.StatusOK, usersList)
}

// POST /users
func (s *server) createUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserReq

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error while parsing", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	userID := uuid.New().String()

	newUser := User{
		ID:   userID,
		Name: req.Name,
	}

	s.mu.Lock()
	s.users[userID] = newUser
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, newUser)
}

// GET /users/{id}
func (s *server) getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.RLock()
	user, exists := s.users[id]
	s.mu.RUnlock()

	if !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, user)
}


// server
func (s *server) Start() error {
	log.Println("Server is listening on", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}

func main() {
	srv := newServer(":8080")

	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}

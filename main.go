package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type server struct {
	addr string
}

var users = map[string]User{}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	//GET Users
	if r.Method == "GET" && r.URL.Path == "/users"{
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		for _, user := range users {
			fmt.Fprintln(w, user)
		}

		return
	}
	//POST
	if r.Method == "POST" && r.URL.Path == "/users"{
		body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println(err)
		return
	}

	json.NewDecoder(r.Body).Decode(&req)
	if name == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}
userID := uuid.New().String()
newUser := User{
	ID: userID,
	Name: string(body),
}

	users[userID] = newUser 

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "User created")

	return
	}

	if r.Method == "GET" {
		parts := strings.Split(r.URL.Path, "/")

		if len(parts) == 3 && parts[1] == "users" {
			id := parts[2]

			user, exists := users[id]

			if !exists {
				http.Error(w, "User not found", http.StatusNotFound)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return
		}
	}

	http.Error(w, "Page not found", http.StatusBadRequest)
}

func main() {
	srv := &server{
		addr : ":8080",
	}

	log.Println("Server is listening...")
	http.ListenAndServe(srv.addr, srv)
}
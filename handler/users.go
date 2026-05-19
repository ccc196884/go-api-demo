package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// User represents a user record.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// stubUsers is an in-memory list for demo purposes.
var stubUsers = []User{
	{ID: 1, Name: "Alice Johnson", Email: "alice@example.com"},
	{ID: 2, Name: "Bob Smith", Email: "bob@example.com"},
	{ID: 3, Name: "Carol White", Email: "carol@example.com"},
}

// UsersRouter returns a chi.Router for /api/v1/users
func UsersRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/", listUsers)
	r.Post("/", createUser)
	return r
}

// listUsers returns all stub users as JSON.
func listUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stubUsers)
}

// createUser accepts a JSON body and echoes it back with HTTP 201.
func createUser(w http.ResponseWriter, r *http.Request) {
	var newUser User
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	// Assign a simple stub ID
	newUser.ID = len(stubUsers) + 1

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newUser)
}

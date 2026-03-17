package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// User represents a user entity
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// UserStore is an in-memory store for users
type UserStore struct {
	mu      sync.RWMutex
	users   map[int]User
	counter int
}

// NewUserStore creates and returns a new UserStore
func NewUserStore() *UserStore {
	store := &UserStore{
		users: make(map[int]User),
	}
	// Seed with one initial user
	store.counter = 1
	store.users[1] = User{ID: 1, Name: "Alice"}
	return store
}

// Handler holds the user store
type Handler struct {
	store *UserStore
}

// NewHandler creates a new Handler with the given user store
func NewHandler(store *UserStore) *Handler {
	return &Handler{store: store}
}

// ServeHTTP routes requests to the correct handler based on method and path
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Trim trailing slash
	path := strings.TrimRight(r.URL.Path, "/")

	// Route: /users or /users/{id}
	if path == "/users" {
		switch r.Method {
		case http.MethodGet:
			h.getUsers(w, r)
		case http.MethodPost:
			h.createUser(w, r)
		default:
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		}
		return
	}

	if strings.HasPrefix(path, "/users/") {
		idStr := strings.TrimPrefix(path, "/users/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, `{"error":"invalid user id"}`, http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.getUserByID(w, r, id)
		case http.MethodDelete:
			h.deleteUser(w, r, id)
		default:
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		}
		return
	}

	http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
}

// getUsers returns all users
func (h *Handler) getUsers(w http.ResponseWriter, r *http.Request) {
	h.store.mu.RLock()
	defer h.store.mu.RUnlock()

	users := make([]User, 0, len(h.store.users))
	for _, u := range h.store.users {
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(users)
}

// createUser creates a new user from request body
func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
		http.Error(w, `{"error":"invalid request body, 'name' is required"}`, http.StatusBadRequest)
		return
	}

	h.store.mu.Lock()
	defer h.store.mu.Unlock()

	h.store.counter++
	newUser := User{ID: h.store.counter, Name: input.Name}
	h.store.users[h.store.counter] = newUser

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newUser)
}

// getUserByID returns a single user by ID
func (h *Handler) getUserByID(w http.ResponseWriter, r *http.Request, id int) {
	h.store.mu.RLock()
	defer h.store.mu.RUnlock()

	user, ok := h.store.users[id]
	if !ok {
		http.Error(w, fmt.Sprintf(`{"error":"user %d not found"}`, id), http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(user)
}

// deleteUser removes a user by ID
func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request, id int) {
	h.store.mu.Lock()
	defer h.store.mu.Unlock()

	if _, ok := h.store.users[id]; !ok {
		http.Error(w, fmt.Sprintf(`{"error":"user %d not found"}`, id), http.StatusNotFound)
		return
	}

	delete(h.store.users, id)
	w.WriteHeader(http.StatusNoContent)
}

package main

import (
	"encoding/json"
	"net/http"
)

// ---Domain / Model
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// --- Data Layer
type UserRepository struct {
	users map[int]User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{users: map[int]User{
		1: {ID: 1, Name: "Alice"},
	}}
}

func (r *UserRepository) GetByID(id int) (User, bool) {
	u, ok := r.users[id]
	return u, ok
}

// --- Service Layer
type UserService struct {
	repo *UserRepository
}

func NewUserService(repo *UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUser(id int) (User, bool) {
	// business rules could go here (validation, permissions, etc.)
	return s.repo.GetByID(id)
}

// ---- Handler Layer (concern: HTTP / transport) ----
type UserHandler struct {
	service *UserService
}

func NewUserHandler(service *UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	user, ok := h.service.GetUser(1)
	if !ok {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(user)
}

func main1() {
	repo := NewUserRepository()
	service := NewUserService(repo)
	handler := NewUserHandler(service)

	http.HandleFunc("/user", handler.GetUser)
	http.ListenAndServe(":8080", nil)
}

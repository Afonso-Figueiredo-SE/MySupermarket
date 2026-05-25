package handler

import (
	"encoding/json"
	"net/http"
	"supermarket/handler/request"
	"supermarket/service"
)

// Define paths for user-related endpoints
const (
	LoginPath              = "POST /users/login"
	CreateUserPath         = "POST /users"
	UpdateUserPasswordPath = "PUT /users/update-password"
	DeleteUserPath         = "DELETE /users"
)

type UserHandler struct {
	service service.ServiceDriver
}

func NewUserHandler(serveMux *http.ServeMux, m *Middleware, service service.ServiceDriver) {

	var UserHandler = &UserHandler{
		service: service,
	}

	// Register handlers
	// Some routes require authentication middleware
	serveMux.HandleFunc(CreateUserPath, UserHandler.CreateUser)
	serveMux.HandleFunc(LoginPath, UserHandler.Login)
	serveMux.HandleFunc(UpdateUserPasswordPath, m.AuthenticationMiddleware(UserHandler.UpdateUserPassword))
	serveMux.HandleFunc(DeleteUserPath, m.AuthenticationMiddleware(UserHandler.DeleteUser))
}

// CreateUser decodes the request to create a new user.
// The appropriate error responses are sent in case of failure.
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {

	var req = &request.CreateUserRequest{}
	err := json.NewDecoder(r.Body).Decode(req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err = h.service.CreateUser(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// UpdateUserPassword decodes the request to update a user's password.
// The appropriate error responses are sent in case of failure.
func (h *UserHandler) UpdateUserPassword(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	var req = &request.UpdateUserPasswordRequest{}
	err := json.NewDecoder(r.Body).Decode(req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateUserPassword(userID, req.NewPassword)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// DeleteUser decodes the request to delete a user.
// The appropriate error responses are sent in case of failure.
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	err := h.service.DeleteUser(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// Login decodes the request to login a user.
// The appropriate error responses are sent in case of failure.
// It returns a JWT token upon successful login.
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {

	var req = &request.LoginRequest{}
	err := json.NewDecoder(r.Body).Decode(req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	resp, err := h.service.Login(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(resp)
	if err != nil {
		http.Error(w, "Could not write response", http.StatusInternalServerError)
		return
	}
}

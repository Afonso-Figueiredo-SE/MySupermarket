package request

// CreateUserRequest represents the payload for creating a new user.
type CreateUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UpdateUserPasswordRequest represents the payload for updating a user's password.
type UpdateUserPasswordRequest struct {
	NewPassword string `json:"newPassword"`
}

// LoginRequest represents the payload for a login request.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse represents the response payload for a login request.
type LoginResponse struct {
	Token string `json:"token"`
}

package common

// CreateUserRequest is the payload for creating a user (auth required).
type CreateUserRequest struct {
	Name     string `json:"name" binding:"required" example:"Khem"`
	Email    string `json:"email" binding:"required,email" example:"dog@gmail.com"`
	Password string `json:"password" binding:"required,min=6" example:"1234567"`
}

// UpdateUserRequest is the payload for updating a user.
// Omitted (empty) fields are left unchanged.
type UpdateUserRequest struct {
	Name     string `json:"name" example:"Khem"`
	Email    string `json:"email" binding:"omitempty,email" example:"dog@gmail.com"`
	Password string `json:"password" binding:"omitempty,min=6" example:"1234567"`
}

// RegisterRequest is the payload for /auth/register.
type RegisterRequest struct {
	Name     string `json:"name" binding:"required" example:"Khem"`
	Email    string `json:"email" binding:"required,email" example:"dog@gmail.com"`
	Password string `json:"password" binding:"required,min=6" example:"1234567"`
}

// LoginRequest is the payload for /auth/login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"dog@gmail.com"`
	Password string `json:"password" binding:"required" example:"1234567"`
}

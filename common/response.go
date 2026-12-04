package common

import "baro-backend/models"

// SuccessResponse is a generic success message.
type SuccessResponse struct {
	Message string `json:"message"`
}

// ErrorResponse is a generic error message.
type ErrorResponse struct {
	Error string `json:"error"`
}

// LoginResponse is returned after a successful login/register.
type LoginResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

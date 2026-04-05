package models

type LoginRequest struct {
	Role string `json:"role" validate:"required,oneof=admin user"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

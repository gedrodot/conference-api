package models

import "time"

type Room struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	Capacity    *int       `json:"capacity,omitempty"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
}

type CreateRoomRequest struct {
	Name        string  `json:"name" validate:"required"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

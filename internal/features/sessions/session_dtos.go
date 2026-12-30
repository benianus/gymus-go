package sessions

import "time"

type RegisterSessionRequestDto struct {
	FullName    string `json:"full_name" validate:"required"`
	SessionType string `json:"session_type" validate:"required,enum"`
}

type SessionResponseDto struct {
	Id          int       `json:"id"`
	FullName    string    `json:"full_name"`
	SessionType string    `json:"session_type"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

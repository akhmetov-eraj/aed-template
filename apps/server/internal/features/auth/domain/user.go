package domain

import "time"

type UserID string

type Email string

type User struct {
	ID           UserID
	Email        Email
	PasswordHash string
	Role         string
	CreatedAt    time.Time
}

var (
	ErrInvalidCredentials = NewDomainError("invalid_credentials")
	ErrEmailAlreadyUsed   = NewDomainError("email_already_used")
)

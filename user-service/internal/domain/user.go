package domain

import "time"

// User is the core domain entity. No framework or DB dependencies here.
type User struct {
	ID           string
	Email        string
	Name         string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

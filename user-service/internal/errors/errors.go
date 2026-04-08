package errors

import "errors"

// Sentinel errors for the user-service domain.
var (
	ErrNotFound      = errors.New("not found")
	ErrEmailTaken    = errors.New("email already taken")
	ErrInvalidCreds  = errors.New("invalid credentials")
	ErrUnauthorized  = errors.New("unauthorized")
)

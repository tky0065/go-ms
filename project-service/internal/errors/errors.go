package errors

import "errors"

var (
	ErrNotFound    = errors.New("not found")
	ErrForbidden   = errors.New("forbidden")
	ErrUserInvalid = errors.New("owner user does not exist")
)

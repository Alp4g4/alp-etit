package auth

import "errors"

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrSessionNotFound = errors.New("session not found")
	ErrEmailNotAllowed = errors.New("email is not allowed to sign in")
)

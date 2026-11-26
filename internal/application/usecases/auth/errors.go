package auth

import "errors"

// Application errors: failures of the flow, not business rules.
var (
	ErrUserNotFound    = errors.New("user not found")
	ErrSessionNotFound = errors.New("session not found")
	ErrEmailNotAllowed = errors.New("email is not allowed to sign in")
)

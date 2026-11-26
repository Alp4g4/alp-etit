package session

import (
	"time"
	"uuid"
)

// Session is a signed-in user's session. TokenHash is the sha256 of the raw
// session token the user holds in a cookie; only the hash is ever stored.
type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

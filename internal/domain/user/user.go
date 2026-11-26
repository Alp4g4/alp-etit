package user

import (
	"time"
	"uuid"
)

// User is someone who has signed in through an OAuth provider. OAuthProvider
// and OAuthSubject together identify the account on that provider; the pair
// is unique, since two providers could otherwise issue the same subject.
type User struct {
	ID            uuid.UUID
	Email         Email
	Name          string
	AvatarURL     string
	OAuthProvider string
	OAuthSubject  string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

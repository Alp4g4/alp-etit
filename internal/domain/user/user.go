package user

import (
	"time"
	"uuid"
)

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

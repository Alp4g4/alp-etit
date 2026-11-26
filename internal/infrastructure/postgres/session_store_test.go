package postgres

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	usecaseauth "github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
	"github.com/Alp4g4/alp-etit/internal/domain/session"
)

func TestSessionStore(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	users := NewUserStore(pool)
	sessions := NewSessionStore(pool)

	u := newTestUser("session-owner@example.com", "subject-session")
	if err := users.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().Truncate(time.Microsecond)

	t.Run("create and find by token hash", func(t *testing.T) {
		sess := session.Session{
			ID: uuid.NewV7(), UserID: u.ID, TokenHash: "hash-1",
			ExpiresAt: now.Add(time.Hour), CreatedAt: now, UpdatedAt: now,
		}
		if err := sessions.CreateSession(ctx, sess); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}

		got, err := sessions.FindUserBySessionTokenHash(ctx, "hash-1", now)
		if err != nil {
			t.Fatalf("FindUserBySessionTokenHash: %v", err)
		}
		if got != u {
			t.Errorf("FindUserBySessionTokenHash = %+v, want %+v", got, u)
		}
	})

	t.Run("expired session is not found", func(t *testing.T) {
		sess := session.Session{
			ID: uuid.NewV7(), UserID: u.ID, TokenHash: "hash-2",
			ExpiresAt: now.Add(-time.Minute), CreatedAt: now, UpdatedAt: now,
		}
		if err := sessions.CreateSession(ctx, sess); err != nil {
			t.Fatal(err)
		}

		_, err := sessions.FindUserBySessionTokenHash(ctx, "hash-2", now)
		if !errors.Is(err, usecaseauth.ErrSessionNotFound) {
			t.Errorf("err = %v, want ErrSessionNotFound", err)
		}
	})

	t.Run("unknown token hash", func(t *testing.T) {
		_, err := sessions.FindUserBySessionTokenHash(ctx, "no-such-hash", now)
		if !errors.Is(err, usecaseauth.ErrSessionNotFound) {
			t.Errorf("err = %v, want ErrSessionNotFound", err)
		}
	})
}

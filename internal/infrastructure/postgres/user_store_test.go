package postgres

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	usecaseauth "github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
)

func newTestUser(email, oauthSubject string) user.User {
	now := time.Now().UTC().Truncate(time.Microsecond)
	return user.User{
		ID: uuid.NewV7(), Email: user.Email(email), Name: "Ada Lovelace", AvatarURL: "https://example.com/ada.png",
		OAuthProvider: "test", OAuthSubject: oauthSubject,
		CreatedAt: now, UpdatedAt: now,
	}
}

func TestUserStore(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	store := NewUserStore(pool)

	t.Run("create and find", func(t *testing.T) {
		u := newTestUser("ada@example.com", "subject-1")
		if err := store.CreateUser(ctx, u); err != nil {
			t.Fatalf("CreateUser: %v", err)
		}

		got, err := store.FindUserByOAuthIdentity(ctx, u.OAuthProvider, u.OAuthSubject)
		if err != nil {
			t.Fatalf("FindUserByOAuthIdentity: %v", err)
		}
		if got != u {
			t.Errorf("FindUserByOAuthIdentity = %+v, want %+v", got, u)
		}
	})

	t.Run("missing identity", func(t *testing.T) {
		_, err := store.FindUserByOAuthIdentity(ctx, "test", "no-such-subject")
		if !errors.Is(err, usecaseauth.ErrUserNotFound) {
			t.Errorf("err = %v, want ErrUserNotFound", err)
		}
	})

	t.Run("update", func(t *testing.T) {
		u := newTestUser("grace@example.com", "subject-2")
		if err := store.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}

		u.Name, u.AvatarURL, u.UpdatedAt = "Ada, Countess of Lovelace", "https://example.com/ada2.png", u.UpdatedAt.Add(time.Minute)
		if err := store.UpdateUser(ctx, u); err != nil {
			t.Fatalf("UpdateUser: %v", err)
		}

		got, err := store.FindUserByOAuthIdentity(ctx, u.OAuthProvider, u.OAuthSubject)
		if err != nil {
			t.Fatal(err)
		}
		if got != u {
			t.Errorf("after UpdateUser = %+v, want %+v", got, u)
		}
	})

	t.Run("update missing user", func(t *testing.T) {
		u := newTestUser("missing@example.com", "subject-missing")
		u.ID = uuid.NewV7()
		if err := store.UpdateUser(ctx, u); !errors.Is(err, usecaseauth.ErrUserNotFound) {
			t.Errorf("err = %v, want ErrUserNotFound", err)
		}
	})
}

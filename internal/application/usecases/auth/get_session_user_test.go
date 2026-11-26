package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Alp4g4/alp-etit/internal/domain/user"
)

type fakeSessionRepo struct {
	byHash map[string]user.User
}

func (r fakeSessionRepo) FindUserBySessionTokenHash(_ context.Context, tokenHash string, _ time.Time) (user.User, error) {
	u, ok := r.byHash[tokenHash]
	if !ok {
		return user.User{}, ErrSessionNotFound
	}
	return u, nil
}

func TestGetSessionUserUC(t *testing.T) {
	want := user.User{Name: "Ada"}
	rawToken := "a-raw-token"
	repo := fakeSessionRepo{byHash: map[string]user.User{hashToken(rawToken): want}}
	uc := NewGetSessionUserUC(repo, fixedClock{now: time.Now()})

	got, err := uc.Execute(context.Background(), rawToken)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got != want {
		t.Errorf("Execute = %+v, want %+v", got, want)
	}

	_, err = uc.Execute(context.Background(), "unknown-token")
	if !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("unknown token: err = %v, want ErrSessionNotFound", err)
	}
}

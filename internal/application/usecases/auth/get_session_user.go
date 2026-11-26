package auth

import (
	"context"
	"time"

	"github.com/Alp4g4/alp-etit/internal/application/ports/clock"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
)

// getSessionUserRepository resolves a session token straight to its user,
// rejecting an expired session in the same query (the "now" it is given).
// It never touches OAuth: a session, once created, is provider-agnostic.
type getSessionUserRepository interface {
	FindUserBySessionTokenHash(ctx context.Context, tokenHash string, now time.Time) (user.User, error)
}

type GetSessionUserUC struct {
	repo  getSessionUserRepository
	clock clock.Clock
}

func NewGetSessionUserUC(repo getSessionUserRepository, clk clock.Clock) *GetSessionUserUC {
	return &GetSessionUserUC{repo: repo, clock: clk}
}

// Execute returns ErrSessionNotFound both when the token is unknown and when
// it has expired: the caller (the web auth middleware) treats both the same
// way, by sending the visitor back to /login.
func (uc *GetSessionUserUC) Execute(ctx context.Context, rawToken string) (user.User, error) {
	return uc.repo.FindUserBySessionTokenHash(ctx, hashToken(rawToken), uc.clock.Now())
}

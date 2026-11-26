package auth

import (
	"context"
	"time"

	"github.com/Alp4g4/alp-etit/internal/application/ports/clock"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
)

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

func (uc *GetSessionUserUC) Execute(ctx context.Context, rawToken string) (user.User, error) {
	return uc.repo.FindUserBySessionTokenHash(ctx, hashToken(rawToken), uc.clock.Now())
}

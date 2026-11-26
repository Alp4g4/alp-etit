package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	usecaseauth "github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
	"github.com/Alp4g4/alp-etit/internal/domain/session"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
	"github.com/Alp4g4/alp-etit/internal/infrastructure/postgres/sqlcgen"
)

type SessionStore struct {
	queries *sqlcgen.Queries
}

func NewSessionStore(pool *pgxpool.Pool) *SessionStore {
	return &SessionStore{queries: sqlcgen.New(pool)}
}

func (s *SessionStore) CreateSession(ctx context.Context, sess session.Session) error {
	// Not a cast: the entity's UserID is the session_table's user_account_id.
	err := s.queries.CreateUserSession(ctx, sqlcgen.CreateUserSessionParams{
		ID:            sess.ID,
		UserAccountID: sess.UserID,
		TokenHash:     sess.TokenHash,
		ExpiresAt:     sess.ExpiresAt,
		CreatedAt:     sess.CreatedAt,
		UpdatedAt:     sess.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("inserting session %s: %w", sess.ID, err)
	}

	return nil
}

func (s *SessionStore) FindUserBySessionTokenHash(ctx context.Context, tokenHash string, now time.Time) (user.User, error) {
	m, err := s.queries.GetUserAccountBySessionTokenHash(ctx, sqlcgen.GetUserAccountBySessionTokenHashParams{
		TokenHash: tokenHash,
		Now:       now,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, usecaseauth.ErrSessionNotFound
	}
	if err != nil {
		return user.User{}, fmt.Errorf("selecting user by session token: %w", err)
	}

	// the join selects exactly user_account's columns: a cast
	return user.User(m), nil
}

package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	usecaseauth "github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
	"github.com/Alp4g4/alp-etit/internal/infrastructure/postgres/sqlcgen"
)

type UserStore struct {
	queries *sqlcgen.Queries
}

// The pool comes from the constructor: main opens it with Open and closes it.
func NewUserStore(pool *pgxpool.Pool) *UserStore {
	return &UserStore{queries: sqlcgen.New(pool)}
}

func (s *UserStore) CreateUser(ctx context.Context, u user.User) error {
	// same fields, same order, same types as the entity: a cast.
	// A unique violation here is a race (two requests creating the same
	// identity at once): the use case has nothing more specific to do with
	// it than any other failure, so it is wrapped as-is.
	if err := s.queries.CreateUserAccount(ctx, sqlcgen.CreateUserAccountParams(u)); err != nil {
		return fmt.Errorf("inserting user %s: %w", u.ID, err)
	}

	return nil
}

func (s *UserStore) FindUserByOAuthIdentity(ctx context.Context, provider, subject string) (user.User, error) {
	m, err := s.queries.GetUserAccountByOAuthIdentity(ctx, sqlcgen.GetUserAccountByOAuthIdentityParams{
		OAuthProvider: provider,
		OAuthSubject:  subject,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, usecaseauth.ErrUserNotFound
	}
	if err != nil {
		return user.User{}, fmt.Errorf("selecting user by oauth identity: %w", err)
	}

	// stored data is trusted: the cast does not call ParseEmail again
	return user.User(m), nil
}

func (s *UserStore) UpdateUser(ctx context.Context, u user.User) error {
	// Not a cast: the UPDATE sets every column but id and created_at, and its
	// parameters end with the id of the WHERE, so the shapes differ.
	rows, err := s.queries.UpdateUserAccount(ctx, sqlcgen.UpdateUserAccountParams{
		Email:         u.Email,
		Name:          u.Name,
		AvatarURL:     u.AvatarURL,
		OAuthProvider: u.OAuthProvider,
		OAuthSubject:  u.OAuthSubject,
		UpdatedAt:     u.UpdatedAt,
		ID:            u.ID,
	})
	if err != nil {
		return fmt.Errorf("updating user %s: %w", u.ID, err)
	}

	// :execrows: no row means no user with this id, without reading it first
	if rows == 0 {
		return usecaseauth.ErrUserNotFound
	}

	return nil
}

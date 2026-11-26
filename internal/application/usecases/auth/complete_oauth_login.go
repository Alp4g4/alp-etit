package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/Alp4g4/alp-etit/internal/application/ports/clock"
	"github.com/Alp4g4/alp-etit/internal/domain/session"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
)

const sessionTTL = 30 * 24 * time.Hour

// oauthExchanger exchanges an authorization code for the provider's verified
// identity claims. Verifying the token (signature, audience, nonce, expiry)
// happens inside the adapter; this use case trusts what it returns.
type oauthExchanger interface {
	Exchange(ctx context.Context, code, expectedNonce string) (OAuthIdentity, error)
}

// OAuthIdentity is the verified identity an OAuth provider returned.
// Provider is set by whichever adapter produced it; this use case treats it
// as an opaque string and never branches on it.
type OAuthIdentity struct {
	Provider string
	Subject  string
	Email    string
	Name     string
	Picture  string
}

type completeOAuthLoginRepository interface {
	FindUserByOAuthIdentity(ctx context.Context, provider, subject string) (user.User, error)
	CreateUser(ctx context.Context, u user.User) error
	UpdateUser(ctx context.Context, u user.User) error
	CreateSession(ctx context.Context, s session.Session) error
}

type CompleteOAuthLoginUC struct {
	oauth         oauthExchanger
	repo          completeOAuthLoginRepository
	clock         clock.Clock
	allowedEmails map[string]struct{}
}

// NewCompleteOAuthLoginUC normalizes allowedEmails (trim + lowercase) once,
// at construction, so Execute only ever does a map lookup.
func NewCompleteOAuthLoginUC(oauth oauthExchanger, repo completeOAuthLoginRepository, clk clock.Clock, allowedEmails []string) *CompleteOAuthLoginUC {
	allowed := make(map[string]struct{}, len(allowedEmails))
	for _, e := range allowedEmails {
		allowed[strings.ToLower(strings.TrimSpace(e))] = struct{}{}
	}
	return &CompleteOAuthLoginUC{oauth: oauth, repo: repo, clock: clk, allowedEmails: allowed}
}

type CompleteOAuthLoginInput struct {
	Code          string
	ExpectedNonce string
}

type CompleteOAuthLoginOutput struct {
	User             user.User
	SessionToken     string
	SessionExpiresAt time.Time
}

func (uc *CompleteOAuthLoginUC) Execute(ctx context.Context, in CompleteOAuthLoginInput) (CompleteOAuthLoginOutput, error) {
	zero := CompleteOAuthLoginOutput{}

	identity, err := uc.oauth.Exchange(ctx, in.Code, in.ExpectedNonce)
	if err != nil {
		return zero, fmt.Errorf("exchanging oauth code: %w", err)
	}

	email, err := user.ParseEmail(identity.Email)
	if err != nil {
		return zero, err
	}

	if _, ok := uc.allowedEmails[string(email)]; !ok {
		return zero, ErrEmailNotAllowed
	}

	now := uc.clock.Now()

	u, err := uc.repo.FindUserByOAuthIdentity(ctx, identity.Provider, identity.Subject)
	switch {
	case errors.Is(err, ErrUserNotFound):
		u = user.User{
			ID:            uuid.NewV7(),
			Email:         email,
			Name:          identity.Name,
			AvatarURL:     identity.Picture,
			OAuthProvider: identity.Provider,
			OAuthSubject:  identity.Subject,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := uc.repo.CreateUser(ctx, u); err != nil {
			return zero, fmt.Errorf("creating user: %w", err)
		}
	case err != nil:
		return zero, fmt.Errorf("finding user by oauth identity: %w", err)
	default:
		if u.Name != identity.Name || u.AvatarURL != identity.Picture {
			u.Name = identity.Name
			u.AvatarURL = identity.Picture
			u.UpdatedAt = now
			if err := uc.repo.UpdateUser(ctx, u); err != nil {
				return zero, fmt.Errorf("updating user: %w", err)
			}
		}
	}

	token, err := randomToken()
	if err != nil {
		return zero, fmt.Errorf("generating session token: %w", err)
	}

	sess := session.Session{
		ID:        uuid.NewV7(),
		UserID:    u.ID,
		TokenHash: hashToken(token),
		ExpiresAt: now.Add(sessionTTL),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := uc.repo.CreateSession(ctx, sess); err != nil {
		return zero, fmt.Errorf("creating session: %w", err)
	}

	return CompleteOAuthLoginOutput{User: u, SessionToken: token, SessionExpiresAt: sess.ExpiresAt}, nil
}

// hashToken is shared with GetSessionUserUC so both sides of the session
// lifecycle hash a raw token the same way.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

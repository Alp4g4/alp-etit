package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// oauthAuthorizer builds the URL the browser is redirected to in order to
// start an OAuth sign-in. Building it is pure (no network call): the
// provider is encoded in the concrete adapter passed to NewStartOAuthLoginUC,
// never named here.
type oauthAuthorizer interface {
	AuthURL(state, nonce string) string
}

type StartOAuthLoginUC struct {
	oauth oauthAuthorizer
}

func NewStartOAuthLoginUC(oauth oauthAuthorizer) *StartOAuthLoginUC {
	return &StartOAuthLoginUC{oauth: oauth}
}

type StartOAuthLoginOutput struct {
	URL   string
	State string
	Nonce string
}

// Execute generates a fresh state and nonce (the use case supplies them, like
// any other identifier) and returns the URL to redirect the browser to.
// Delivery is responsible for keeping State and Nonce in short-lived cookies
// and checking them back on the callback.
func (uc *StartOAuthLoginUC) Execute(ctx context.Context) (StartOAuthLoginOutput, error) {
	state, err := randomToken()
	if err != nil {
		return StartOAuthLoginOutput{}, fmt.Errorf("generating oauth state: %w", err)
	}

	nonce, err := randomToken()
	if err != nil {
		return StartOAuthLoginOutput{}, fmt.Errorf("generating oauth nonce: %w", err)
	}

	return StartOAuthLoginOutput{
		URL:   uc.oauth.AuthURL(state, nonce),
		State: state,
		Nonce: nonce,
	}, nil
}

// randomToken returns a high-entropy, URL-safe random token: 32 bytes of
// crypto/rand, base64url-encoded. Shared by every random token this package
// needs (state, nonce, session tokens).
func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

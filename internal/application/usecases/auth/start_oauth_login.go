package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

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

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

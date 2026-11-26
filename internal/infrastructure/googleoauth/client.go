package googleoauth

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	googleendpoints "golang.org/x/oauth2/google"

	"github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
)

const (
	issuer   = "https://accounts.google.com"
	provider = "google"
)

// Client satisfies the application's oauthAuthorizer and oauthExchanger
// ports for Google. Everything Google-specific (its endpoints, scopes, and
// ID token verification) is contained here; nothing escapes beyond the
// auth.OAuthIdentity it returns.
type Client struct {
	oauth2   *oauth2.Config
	verifier *oidc.IDTokenVerifier
}

// NewClient discovers Google's OIDC configuration once, at startup, so a
// misconfigured issuer fails fast instead of on the first login.
func NewClient(ctx context.Context, clientID, clientSecret, redirectURL string) (*Client, error) {
	oidcProvider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("discovering google oidc provider: %w", err)
	}

	return &Client{
		oauth2: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     googleendpoints.Endpoint,
			Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		},
		verifier: oidcProvider.Verifier(&oidc.Config{ClientID: clientID}),
	}, nil
}

func (c *Client) AuthURL(state, nonce string) string {
	return c.oauth2.AuthCodeURL(state, oidc.Nonce(nonce))
}

func (c *Client) Exchange(ctx context.Context, code, expectedNonce string) (auth.OAuthIdentity, error) {
	token, err := c.oauth2.Exchange(ctx, code)
	if err != nil {
		return auth.OAuthIdentity{}, fmt.Errorf("exchanging code: %w", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return auth.OAuthIdentity{}, fmt.Errorf("token response has no id_token")
	}

	idToken, err := c.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return auth.OAuthIdentity{}, fmt.Errorf("verifying id token: %w", err)
	}

	if idToken.Nonce != expectedNonce {
		return auth.OAuthIdentity{}, fmt.Errorf("id token nonce does not match")
	}

	var claims struct {
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return auth.OAuthIdentity{}, fmt.Errorf("parsing id token claims: %w", err)
	}

	return auth.OAuthIdentity{
		Provider: provider,
		Subject:  idToken.Subject,
		Email:    claims.Email,
		Name:     claims.Name,
		Picture:  claims.Picture,
	}, nil
}

package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	usecaseauth "github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
	"github.com/Alp4g4/alp-etit/internal/delivery/web/views"
)

const (
	oauthStateCookie = "oauth_state"
	oauthNonceCookie = "oauth_nonce"
	sessionCookie    = "session"
	oauthCookiePath  = "/auth/google"
	oauthCookieTTL   = 5 * time.Minute
)

type oauthLoginStarter interface {
	Execute(ctx context.Context) (usecaseauth.StartOAuthLoginOutput, error)
}

type oauthLoginCompleter interface {
	Execute(ctx context.Context, in usecaseauth.CompleteOAuthLoginInput) (usecaseauth.CompleteOAuthLoginOutput, error)
}

type AuthHandler struct {
	starter      oauthLoginStarter
	completer    oauthLoginCompleter
	cookieSecure bool
	logger       *slog.Logger
}

func NewAuthHandler(starter oauthLoginStarter, completer oauthLoginCompleter, cookieSecure bool, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{starter: starter, completer: completer, cookieSecure: cookieSecure, logger: logger}
}

// loginErrorMessages maps a ?error= query value to the copy shown on the
// login page, in one place.
var loginErrorMessages = map[string]string{
	"invalid_state": "Your sign-in attempt expired or was invalid. Please try again.",
	"access_denied": "This Google account is not allowed to sign in.",
	"login_failed":  "Something went wrong signing you in. Please try again.",
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	vm := views.LoginView{ErrorMessage: loginErrorMessages[r.URL.Query().Get("error")]}
	render(w, r, http.StatusOK, views.LoginPage(vm), views.LoginCard(vm))
}

func (h *AuthHandler) StartGoogleLogin(w http.ResponseWriter, r *http.Request) {
	out, err := h.starter.Execute(r.Context())
	if err != nil {
		h.logger.Error("starting google login", "error", err)
		renderError(w, r, http.StatusInternalServerError, "Could not start sign-in. Please try again.")
		return
	}

	h.setOAuthCookie(w, oauthStateCookie, out.State)
	h.setOAuthCookie(w, oauthNonceCookie, out.Nonce)
	http.Redirect(w, r, out.URL, http.StatusFound)
}

func (h *AuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	state := readAndClearCookie(w, r, oauthStateCookie, oauthCookiePath)
	nonce := readAndClearCookie(w, r, oauthNonceCookie, oauthCookiePath)

	if code := r.URL.Query().Get("code"); code == "" || state == "" || r.URL.Query().Get("state") != state {
		http.Redirect(w, r, "/login?error=invalid_state", http.StatusSeeOther)
		return
	}

	out, err := h.completer.Execute(r.Context(), usecaseauth.CompleteOAuthLoginInput{
		Code:          r.URL.Query().Get("code"),
		ExpectedNonce: nonce,
	})
	if err != nil {
		if errors.Is(err, usecaseauth.ErrEmailNotAllowed) {
			http.Redirect(w, r, "/login?error=access_denied", http.StatusSeeOther)
			return
		}

		h.logger.Error("completing google login", "error", err)
		http.Redirect(w, r, "/login?error=login_failed", http.StatusSeeOther)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    out.SessionToken,
		Path:     "/",
		Expires:  out.SessionExpiresAt,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	redirect(w, r, "/")
}

func (h *AuthHandler) setOAuthCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     oauthCookiePath,
		MaxAge:   int(oauthCookieTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// readAndClearCookie returns a short-lived cookie's value and immediately
// expires it: state and nonce are single-use.
func readAndClearCookie(w http.ResponseWriter, r *http.Request, name, path string) string {
	c, err := r.Cookie(name)
	http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: path, MaxAge: -1})
	if err != nil {
		return ""
	}
	return c.Value
}

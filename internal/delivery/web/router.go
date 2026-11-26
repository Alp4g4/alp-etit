package web

import (
	"log/slog"
	"net/http"

	"github.com/Alp4g4/alp-etit/internal/delivery/web/static"
)

func NewRouter(auth *AuthHandler, home *HomeHandler, sessionGetter sessionUserGetter, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", static.Handler())
	mux.HandleFunc("GET /login", auth.LoginPage)
	mux.HandleFunc("GET /auth/google/login", auth.StartGoogleLogin)
	mux.HandleFunc("GET /auth/google/callback", auth.GoogleCallback)
	mux.Handle("GET /", RequireAuth(sessionGetter, logger, http.HandlerFunc(home.Home)))

	// CSRF protection from the browser's Sec-Fetch-Site and Origin headers: no token.
	return http.NewCrossOriginProtection().Handler(mux)
}

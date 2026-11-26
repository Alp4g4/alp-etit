package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	usecaseauth "github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
)

type sessionUserGetter interface {
	Execute(ctx context.Context, rawToken string) (user.User, error)
}

type userContextKey struct{}

// RequireAuth sends an anonymous or expired visitor to /login; an
// authenticated one gets the signed-in user.User in its request context.
func RequireAuth(getter sessionUserGetter, logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		u, err := getter.Execute(r.Context(), cookie.Value)
		if errors.Is(err, usecaseauth.ErrSessionNotFound) {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if err != nil {
			logger.Error("resolving session", "error", err)
			renderError(w, r, http.StatusInternalServerError, "Something went wrong. Please try again.")
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey{}, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userFromContext(ctx context.Context) (user.User, bool) {
	u, ok := ctx.Value(userContextKey{}).(user.User)
	return u, ok
}

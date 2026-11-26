package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	usecaseauth "github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
)

type fakeStarter struct {
	out usecaseauth.StartOAuthLoginOutput
	err error
}

func (f fakeStarter) Execute(context.Context) (usecaseauth.StartOAuthLoginOutput, error) {
	return f.out, f.err
}

type fakeCompleter struct {
	out usecaseauth.CompleteOAuthLoginOutput
	err error
}

func (f fakeCompleter) Execute(context.Context, usecaseauth.CompleteOAuthLoginInput) (usecaseauth.CompleteOAuthLoginOutput, error) {
	return f.out, f.err
}

type fakeSessionGetter struct {
	user user.User
	err  error
}

func (f fakeSessionGetter) Execute(context.Context, string) (user.User, error) {
	return f.user, f.err
}

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func newTestRouter(starter oauthLoginStarter, completer oauthLoginCompleter, sessionGetter sessionUserGetter) http.Handler {
	auth := NewAuthHandler(starter, completer, false, testLogger())
	home := NewHomeHandler()
	return NewRouter(auth, home, sessionGetter, testLogger())
}

func TestStartGoogleLogin_SetsCookiesAndRedirects(t *testing.T) {
	router := newTestRouter(fakeStarter{out: usecaseauth.StartOAuthLoginOutput{URL: "https://accounts.google.com/authorize", State: "s1", Nonce: "n1"}}, fakeCompleter{}, fakeSessionGetter{})

	req := httptest.NewRequest("GET", "/auth/google/login", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://accounts.google.com/authorize" {
		t.Fatalf("status=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}

	var gotState, gotNonce bool
	for _, c := range rec.Result().Cookies() {
		if c.Name == oauthStateCookie && c.Value == "s1" {
			gotState = true
		}
		if c.Name == oauthNonceCookie && c.Value == "n1" {
			gotNonce = true
		}
	}
	if !gotState || !gotNonce {
		t.Errorf("missing oauth cookies: %+v", rec.Result().Cookies())
	}
}

func TestGoogleCallback_StateMismatchIsRejected(t *testing.T) {
	router := newTestRouter(fakeStarter{}, fakeCompleter{out: usecaseauth.CompleteOAuthLoginOutput{SessionToken: "tok", SessionExpiresAt: time.Now().Add(time.Hour)}}, fakeSessionGetter{})

	req := httptest.NewRequest("GET", "/auth/google/callback?code=abc&state=attacker-state", nil)
	req.AddCookie(&http.Cookie{Name: oauthStateCookie, Value: "real-state"})
	req.AddCookie(&http.Cookie{Name: oauthNonceCookie, Value: "real-nonce"})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "error=invalid_state") {
		t.Fatalf("status=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestGoogleCallback_AccessDenied(t *testing.T) {
	router := newTestRouter(fakeStarter{}, fakeCompleter{err: usecaseauth.ErrEmailNotAllowed}, fakeSessionGetter{})

	req := httptest.NewRequest("GET", "/auth/google/callback?code=abc&state=real-state", nil)
	req.AddCookie(&http.Cookie{Name: oauthStateCookie, Value: "real-state"})
	req.AddCookie(&http.Cookie{Name: oauthNonceCookie, Value: "real-nonce"})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "error=access_denied") {
		t.Fatalf("status=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestGoogleCallback_SuccessSetsSessionCookieAndRedirects(t *testing.T) {
	expires := time.Now().Add(30 * 24 * time.Hour)
	router := newTestRouter(fakeStarter{}, fakeCompleter{out: usecaseauth.CompleteOAuthLoginOutput{SessionToken: "the-token", SessionExpiresAt: expires}}, fakeSessionGetter{})

	req := httptest.NewRequest("GET", "/auth/google/callback?code=abc&state=real-state", nil)
	req.AddCookie(&http.Cookie{Name: oauthStateCookie, Value: "real-state"})
	req.AddCookie(&http.Cookie{Name: oauthNonceCookie, Value: "real-nonce"})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("status=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}

	var sessionSet bool
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie && c.Value == "the-token" {
			sessionSet = true
		}
	}
	if !sessionSet {
		t.Errorf("session cookie was not set: %+v", rec.Result().Cookies())
	}
}

func TestRequireAuth_RedirectsAnonymous(t *testing.T) {
	router := newTestRouter(fakeStarter{}, fakeCompleter{}, fakeSessionGetter{err: usecaseauth.ErrSessionNotFound})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
		t.Fatalf("status=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestRequireAuth_PassesThroughAuthenticated(t *testing.T) {
	router := newTestRouter(fakeStarter{}, fakeCompleter{}, fakeSessionGetter{user: user.User{Name: "Ada", Email: "ada@example.com"}})

	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "any-token"})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ada") {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestCrossOriginCallbackIsNotAffected(t *testing.T) {
	// GET requests are never blocked by http.CrossOriginProtection: only
	// unsafe methods are. Login is entirely GET-based.
	router := newTestRouter(fakeStarter{out: usecaseauth.StartOAuthLoginOutput{URL: "https://accounts.google.com/authorize"}}, fakeCompleter{}, fakeSessionGetter{})

	req := httptest.NewRequest("GET", "/auth/google/login", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status=%d, want a redirect even cross-site for a GET", rec.Code)
	}
}

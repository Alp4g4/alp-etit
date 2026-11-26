package auth

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/Alp4g4/alp-etit/internal/domain/session"
	"github.com/Alp4g4/alp-etit/internal/domain/user"
)

type fakeExchanger struct {
	identity OAuthIdentity
	err      error
}

func (f fakeExchanger) Exchange(context.Context, string, string) (OAuthIdentity, error) {
	return f.identity, f.err
}

type fakeAuthRepo struct {
	usersBySubject map[string]user.User // key: provider+"/"+subject
	sessions       []session.Session
}

func newFakeAuthRepo() *fakeAuthRepo {
	return &fakeAuthRepo{usersBySubject: map[string]user.User{}}
}

func (r *fakeAuthRepo) FindUserByOAuthIdentity(_ context.Context, provider, subject string) (user.User, error) {
	u, ok := r.usersBySubject[provider+"/"+subject]
	if !ok {
		return user.User{}, ErrUserNotFound
	}
	return u, nil
}

func (r *fakeAuthRepo) CreateUser(_ context.Context, u user.User) error {
	r.usersBySubject[u.OAuthProvider+"/"+u.OAuthSubject] = u
	return nil
}

func (r *fakeAuthRepo) UpdateUser(_ context.Context, u user.User) error {
	r.usersBySubject[u.OAuthProvider+"/"+u.OAuthSubject] = u
	return nil
}

func (r *fakeAuthRepo) CreateSession(_ context.Context, s session.Session) error {
	r.sessions = append(r.sessions, s)
	return nil
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

var testIdentity = OAuthIdentity{
	Provider: "test",
	Subject:  "subject-1",
	Email:    "Ada@Example.com",
	Name:     "Ada Lovelace",
	Picture:  "https://example.com/ada.png",
}

func TestCompleteOAuthLoginUC_RejectsEmailNotOnAllowList(t *testing.T) {
	uc := NewCompleteOAuthLoginUC(fakeExchanger{identity: testIdentity}, newFakeAuthRepo(), fixedClock{now: time.Now()}, []string{"someone-else@example.com"})

	_, err := uc.Execute(context.Background(), CompleteOAuthLoginInput{Code: "code", ExpectedNonce: "nonce"})
	if !errors.Is(err, ErrEmailNotAllowed) {
		t.Fatalf("Execute error = %v, want ErrEmailNotAllowed", err)
	}
}

func TestCompleteOAuthLoginUC_FirstLoginCreatesUser(t *testing.T) {
	repo := newFakeAuthRepo()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	uc := NewCompleteOAuthLoginUC(fakeExchanger{identity: testIdentity}, repo, fixedClock{now: now}, []string{"ada@example.com"})

	out, err := uc.Execute(context.Background(), CompleteOAuthLoginInput{Code: "code", ExpectedNonce: "nonce"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if out.User.Email != "ada@example.com" {
		t.Errorf("Email = %q, want normalized lowercase", out.User.Email)
	}
	if out.User.OAuthProvider != "test" || out.User.OAuthSubject != "subject-1" {
		t.Errorf("OAuth identity not stored: %+v", out.User)
	}
	if out.User.CreatedAt != now || out.User.UpdatedAt != now {
		t.Errorf("CreatedAt/UpdatedAt not set from the clock: %+v", out.User)
	}
	if out.SessionToken == "" {
		t.Errorf("SessionToken must not be empty")
	}
	if !out.SessionExpiresAt.After(now) {
		t.Errorf("SessionExpiresAt = %v, want after %v", out.SessionExpiresAt, now)
	}
	if len(repo.sessions) != 1 {
		t.Fatalf("sessions created = %d, want 1", len(repo.sessions))
	}
	if repo.sessions[0].TokenHash == out.SessionToken {
		t.Errorf("the raw token must never be stored, only its hash")
	}
}

func TestCompleteOAuthLoginUC_LaterLoginUpdatesChangedFields(t *testing.T) {
	repo := newFakeAuthRepo()
	existing := user.User{
		ID: uuid.NewV7(), Email: "ada@example.com", Name: "Old Name", AvatarURL: "old.png",
		OAuthProvider: "test", OAuthSubject: "subject-1",
		CreatedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	repo.usersBySubject["test/subject-1"] = existing

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	uc := NewCompleteOAuthLoginUC(fakeExchanger{identity: testIdentity}, repo, fixedClock{now: now}, []string{"ada@example.com"})

	out, err := uc.Execute(context.Background(), CompleteOAuthLoginInput{Code: "code", ExpectedNonce: "nonce"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if out.User.ID != existing.ID {
		t.Errorf("a second login must reuse the existing user, got a different ID")
	}
	if out.User.Name != testIdentity.Name || out.User.AvatarURL != testIdentity.Picture {
		t.Errorf("Name/AvatarURL were not updated: %+v", out.User)
	}
	if out.User.UpdatedAt != now {
		t.Errorf("UpdatedAt = %v, want %v", out.User.UpdatedAt, now)
	}
}

func TestCompleteOAuthLoginUC_ExchangeErrorIsWrapped(t *testing.T) {
	wantErr := errors.New("provider unreachable")
	uc := NewCompleteOAuthLoginUC(fakeExchanger{err: wantErr}, newFakeAuthRepo(), fixedClock{now: time.Now()}, []string{"ada@example.com"})

	_, err := uc.Execute(context.Background(), CompleteOAuthLoginInput{Code: "code", ExpectedNonce: "nonce"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute error = %v, want it to wrap %v", err, wantErr)
	}
}

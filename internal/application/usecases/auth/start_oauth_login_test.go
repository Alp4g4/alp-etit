package auth

import (
	"context"
	"strings"
	"testing"
)

type fakeAuthorizer struct {
	gotState, gotNonce string
}

func (f *fakeAuthorizer) AuthURL(state, nonce string) string {
	f.gotState, f.gotNonce = state, nonce
	return "https://provider.example/authorize?state=" + state + "&nonce=" + nonce
}

func TestStartOAuthLoginUC(t *testing.T) {
	authorizer := &fakeAuthorizer{}
	uc := NewStartOAuthLoginUC(authorizer)

	out, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if out.State == "" || out.Nonce == "" {
		t.Fatalf("State/Nonce must not be empty: %+v", out)
	}
	if out.State == out.Nonce {
		t.Errorf("State and Nonce must differ")
	}
	if authorizer.gotState != out.State || authorizer.gotNonce != out.Nonce {
		t.Errorf("AuthURL was not called with the generated state/nonce")
	}
	if !strings.Contains(out.URL, out.State) {
		t.Errorf("URL = %q, want it to contain the state", out.URL)
	}
}

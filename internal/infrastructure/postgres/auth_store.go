package postgres

// AuthStore composes UserStore and SessionStore so a single value satisfies
// CompleteOAuthLoginUC's combined repository port, while the two stores stay
// focused on their own table for reuse by future use cases.
type AuthStore struct {
	*UserStore
	*SessionStore
}

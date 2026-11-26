package postgres

type AuthStore struct {
	*UserStore
	*SessionStore
}

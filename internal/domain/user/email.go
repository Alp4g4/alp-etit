package user

import (
	"net/mail"
	"strings"
)

type Email string

// ParseEmail validates and normalizes a raw email.
// Any Email produced by ParseEmail is known to be valid.
func ParseEmail(rawEmail string) (Email, error) {
	trimmed := strings.TrimSpace(rawEmail)
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return "", ErrInvalidEmail
	}
	return Email(strings.ToLower(addr.Address)), nil
}

func (e Email) String() string {
	return string(e)
}

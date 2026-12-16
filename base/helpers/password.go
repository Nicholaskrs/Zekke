package helpers

import "fmt"

const (
	// MinPasswordLength is the shortest password accepted for new or changed passwords.
	MinPasswordLength = 8
	// MaxPasswordLength bounds the input to the (expensive) password hash.
	MaxPasswordLength = 128
)

// ValidatePassword checks a new password against the password policy. It returns an
// error message suitable for the client, or "" when the password is acceptable.
func ValidatePassword(password string) string {
	if len(password) < MinPasswordLength {
		return fmt.Sprintf("password must be at least %d characters long", MinPasswordLength)
	}
	if len(password) > MaxPasswordLength {
		return fmt.Sprintf("password must be at most %d characters long", MaxPasswordLength)
	}
	return ""
}

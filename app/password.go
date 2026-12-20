package app

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/nbutton23/zxcvbn-go"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

// HashPassword hashes a password using bcrypt.
//
// Password policy validation, including the maximum password length,
// is intentionally handled by ValidatePassword.
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcryptCost,
	)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

// ComparePasswords compares a plaintext password with a bcrypt hash.
//
// Do not apply the application's password validation here. Login must
// verify the password exactly as supplied, including passwords from
// accounts created under an older password policy.
func ComparePasswords(storedHash, password string) error {
	return bcrypt.CompareHashAndPassword(
		[]byte(storedHash),
		[]byte(password),
	)
}

const (
	// MaxPasswordBytes is the maximum password size supported by bcrypt.
	// bcrypt operates on at most 72 bytes.
	MaxPasswordBytes = 72

	// DefaultMinPasswordLength is the minimum password length in Unicode code points.
	DefaultMinPasswordLength = 12
)

var (
	ErrPasswordTooShort      = errors.New("password is too short")
	ErrPasswordTooLong       = errors.New("password is too long")
	ErrPasswordTooWeak       = errors.New("password is too weak")
	ErrPasswordContainsEmail = errors.New("password contains the email name")
)

// ValidatePassword validates a password according to the application's
// password policy.
//
// The password itself is never modified. Whitespace, Unicode characters
// and casing are preserved exactly as supplied by the user.
func ValidatePassword(email, password string, minLength int) error {
	if minLength < 1 {
		return errors.New("invalid minimum password length")
	}

	if utf8.RuneCountInString(password) < minLength {
		return fmt.Errorf(
			"%w: minimum length is %d characters",
			ErrPasswordTooShort,
			minLength,
		)
	}

	if len(password) > MaxPasswordBytes {
		return fmt.Errorf(
			"%w: maximum length is %d bytes",
			ErrPasswordTooLong,
			MaxPasswordBytes,
		)
	}

	result := zxcvbn.PasswordStrength(password, nil)
	if result.Score < 3 {
		return ErrPasswordTooWeak
	}

	if email != "" {
		localPart := strings.ToLower(strings.SplitN(email, "@", 2)[0])

		if len(localPart) >= 3 &&
			strings.Contains(strings.ToLower(password), localPart) {
			return ErrPasswordContainsEmail
		}
	}

	return nil
}

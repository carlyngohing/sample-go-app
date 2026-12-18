package auth

import (
	"errors"
	"regexp"
	"unicode/utf8"

	"github.com/alexedwards/argon2id"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

const maxPasswordLength = 128

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,30}$`)

var passwordParams = &argon2id.Params{
	Memory:      19 * 1024,
	Iterations:  2,
	Parallelism: 1,
	SaltLength:  16,
	KeyLength:   32,
}

func validateRegistration(c credentials) error {
	if !usernamePattern.MatchString(c.Username) {
		return errors.New("username must contain 3–30 letters, numbers, or underscores")
	}

	length := utf8.RuneCountInString(c.Password)
	if length < 15 || length > maxPasswordLength {
		return errors.New("password must contain 15–128 characters")
	}

	return nil
}

func hashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, passwordParams)
}

func verifyPassword(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}

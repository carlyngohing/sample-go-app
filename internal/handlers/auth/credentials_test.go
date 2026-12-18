package auth

import (
	"strings"
	"testing"
)

func TestRegistrationPolicy(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		valid    bool
	}{
		{"valid", "Alice_123", "a long test passphrase", true},
		{"minimum lengths", "abc", strings.Repeat("x", 15), true},
		{"maximum lengths", strings.Repeat("a", 30), strings.Repeat("x", 128), true},
		{"unicode password", "alice", strings.Repeat("界", 15), true},
		{"short unicode password", "alice", strings.Repeat("界", 14), false},
		{"short username", "ab", "a long test passphrase", false},
		{"long username", strings.Repeat("a", 31), "a long test passphrase", false},
		{"invalid username", "alice@example.com", "a long test passphrase", false},
		{"short password", "alice", strings.Repeat("x", 14), false},
		{"long password", "alice", strings.Repeat("x", 129), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegistration(credentials{Username: tt.username, Password: tt.password})
			if (err == nil) != tt.valid {
				t.Fatalf("valid = %v, want %v (error: %v)", err == nil, tt.valid, err)
			}
		})
	}
}

func TestPasswordHashingPreservesPasswordAndUsesRandomSalt(t *testing.T) {
	password := "  My long passphrase 界  "
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	secondHash, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if hash == password || hash == secondHash || !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatal("passwords must be stored as independently salted Argon2id hashes")
	}
	for _, candidate := range []string{password, strings.TrimSpace(password), strings.ToLower(password)} {
		match, err := verifyPassword(candidate, hash)
		if err != nil {
			t.Fatal(err)
		}
		if match != (candidate == password) {
			t.Fatal("only the exact password should match")
		}
	}
}

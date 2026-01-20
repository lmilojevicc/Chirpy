package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWT(t *testing.T) {
	secret := "super-secret-key"
	userID := uuid.New()

	t.Run("Valid token round trip", func(t *testing.T) {
		expiresIn := time.Hour
		token, err := MakeJWT(userID, secret, expiresIn)
		if err != nil {
			t.Fatalf("failed to create JWT: %v", err)
		}

		id, err := ValidateJWT(token, secret)
		if err != nil {
			t.Fatalf("failed to validate JWT: %v", err)
		}

		if userID != id {
			t.Fatalf("expected userID: %v, got: %v", userID, id)
		}
	})

	t.Run("Expired token", func(t *testing.T) {
		expiresIn := -time.Hour
		token, err := MakeJWT(userID, secret, expiresIn)
		if err != nil {
			t.Fatalf("failed to create JWT: %v", err)
		}

		_, err = ValidateJWT(token, secret)
		if err == nil {
			t.Fatalf("expected error for expired token, got nil")
		}
	})

	t.Run("Invalid secret", func(t *testing.T) {
		token, err := MakeJWT(userID, secret, time.Hour)
		if err != nil {
			t.Fatalf("failed to create JWT: %v", err)
		}

		wrongSecret := "wrong-secret"
		_, err = ValidateJWT(token, wrongSecret)
		if err == nil {
			t.Fatalf("expected error for invalid secret, got nil")
		}
	})

	t.Run("Malformed token", func(t *testing.T) {
		_, err := ValidateJWT("not-a-token", secret)
		if err == nil {
			t.Error("Expected error for malformed token, got nil")
		}
	})
}

package auth

import (
	"errors"
	"testing"
	"time"
)

func TestNewTokenManagerValidation(t *testing.T) {
	if _, err := NewTokenManager("", time.Hour); !errors.Is(err, ErrMissingSecret) {
		t.Fatalf("expected ErrMissingSecret, got %v", err)
	}

	tm, err := NewTokenManager("super-secret", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tm.ttl != time.Hour {
		t.Fatalf("expected default 1h ttl, got %v", tm.ttl)
	}
}

func TestTokenManagerRoundtripAndValidation(t *testing.T) {
	tm, err := NewTokenManager("super-secret-key", time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	token, err := tm.GenerateToken(42, "user@example.com")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := tm.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if claims.UserID != 42 || claims.Email != "user@example.com" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	otherTM, _ := NewTokenManager("wrong-secret", time.Hour)
	if _, err := otherTM.ValidateToken(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken for wrong secret, got %v", err)
	}

	if _, err := tm.ValidateToken(""); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken for empty token, got %v", err)
	}

	expiredTM, _ := NewTokenManager("super-secret-key", time.Millisecond)
	expiredToken, err := expiredTM.GenerateToken(42, "user@example.com")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	time.Sleep(15 * time.Millisecond)
	if _, err := expiredTM.ValidateToken(expiredToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken for expired token, got %v", err)
	}
}

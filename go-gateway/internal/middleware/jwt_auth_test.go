package middleware

import (
	"testing"
	"time"
)

func TestGenerateAndParseJWT(t *testing.T) {
	secret := "test-secret-key"

	token, err := GenerateJWT(secret, 24, 1, "admin", "super_admin", "Admin")
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := ParseJWT(secret, token)
	if err != nil {
		t.Fatalf("ParseJWT failed: %v", err)
	}

	if claims.UserID != 1 {
		t.Errorf("expected UserID 1, got %d", claims.UserID)
	}
	if claims.Username != "admin" {
		t.Errorf("expected username admin, got %s", claims.Username)
	}
	if claims.Role != "super_admin" {
		t.Errorf("expected role super_admin, got %s", claims.Role)
	}
	if claims.DisplayName != "Admin" {
		t.Errorf("expected display_name Admin, got %s", claims.DisplayName)
	}
}

func TestParseJWT_InvalidToken(t *testing.T) {
	_, err := ParseJWT("secret", "invalid-token")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestParseJWT_WrongSecret(t *testing.T) {
	token, _ := GenerateJWT("correct-secret", 24, 1, "admin", "admin", "Admin")
	_, err := ParseJWT("wrong-secret", token)
	if err == nil {
		t.Error("expected error for wrong secret")
	}
}

func TestGenerateJWT_DefaultExpire(t *testing.T) {
	token, err := GenerateJWT("secret", 0, 1, "test", "viewer", "Test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	claims, err := ParseJWT("secret", token)
	if err != nil {
		t.Fatalf("ParseJWT failed: %v", err)
	}

	// Default expire should be 24 hours
	expiry := claims.ExpiresAt.Time
	expected := time.Now().Add(24 * time.Hour)
	diff := expiry.Sub(expected)
	if diff > time.Minute || diff < -time.Minute {
		t.Errorf("expected expiry ~24h from now, got %v", expiry)
	}
}

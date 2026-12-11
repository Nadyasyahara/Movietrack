package middleware_test

import (
	"testing"
	"time"

	"movietrack/internal/middleware"
)

func TestJWTGenerateAndVerify(t *testing.T) {
	mgr := middleware.NewJWTManager("test-secret-key", time.Hour)

	token, err := mgr.Generate(42, "nadya")
	if err != nil {
		t.Fatalf("expected no error generating token, got %v", err)
	}

	claims, err := mgr.Verify(token)
	if err != nil {
		t.Fatalf("expected valid token, got error %v", err)
	}

	if claims.UserID != 42 || claims.Username != "nadya" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestJWTVerifyRejectsInvalidToken(t *testing.T) {
	mgr := middleware.NewJWTManager("test-secret-key", time.Hour)

	if _, err := mgr.Verify("invalid.token.value"); err == nil {
		t.Fatal("expected error for malformed token, got nil")
	}

	otherMgr := middleware.NewJWTManager("different-secret", time.Hour)
	token, _ := otherMgr.Generate(1, "nadya")
	if _, err := mgr.Verify(token); err == nil {
		t.Fatal("expected error for token signed with wrong secret, got nil")
	}
}

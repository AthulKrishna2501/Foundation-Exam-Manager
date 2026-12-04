package auth

import "testing"

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("Secret@123")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	if !CheckPassword("Secret@123", hash) {
		t.Fatal("expected password to match hash")
	}
	if CheckPassword("WrongPass", hash) {
		t.Fatal("expected wrong password to fail")
	}
}

func TestJWTRoundTrip(t *testing.T) {
	tok, err := GenerateToken("user-123", "STUDENT_COORDINATOR", "coord@example.com", "test-secret")
	if err != nil {
		t.Fatalf("generate token failed: %v", err)
	}
	claims, err := ParseToken(tok, "test-secret")
	if err != nil {
		t.Fatalf("parse token failed: %v", err)
	}
	if claims.UserID != "user-123" || claims.Role != "STUDENT_COORDINATOR" || claims.Email != "coord@example.com" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := ParseToken(tok, "wrong-secret"); err == nil {
		t.Fatal("expected parse with wrong secret to fail")
	}
}

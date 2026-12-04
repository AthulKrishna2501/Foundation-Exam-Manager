package validation

import "testing"

func TestIsValidEmail(t *testing.T) {
	if !IsValidEmail("  User.Name+1@Example.com ") {
		t.Fatal("expected valid email")
	}
	if IsValidEmail("not-an-email") {
		t.Fatal("expected invalid email")
	}
}

func TestNormalizePhone(t *testing.T) {
	got, ok := NormalizePhone("+91 97449 48125")
	if !ok || got != "919744948125" {
		t.Fatalf("unexpected phone: %q, ok=%v", got, ok)
	}
	if _, ok := NormalizePhone("12345"); ok {
		t.Fatal("expected short phone to fail")
	}
}

func TestIsValidUUID(t *testing.T) {
	if !IsValidUUID("550e8400-e29b-41d4-a716-446655440000") {
		t.Fatal("expected valid UUID")
	}
	if IsValidUUID("not-a-uuid") {
		t.Fatal("expected invalid UUID")
	}
}

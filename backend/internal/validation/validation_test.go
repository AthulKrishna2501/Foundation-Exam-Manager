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

func TestValidatePassword(t *testing.T) {
	if ok, _ := ValidatePassword("Admin@123"); !ok {
		t.Fatal("expected valid password")
	}
	if ok, _ := ValidatePassword("onlyletters"); ok {
		t.Fatal("expected password without digits/special to fail")
	}
	if ok, _ := ValidatePassword("Letters123"); ok {
		t.Fatal("expected password without special char to fail")
	}
	if ok, _ := ValidatePassword("Ab1@"); ok {
		t.Fatal("expected short password to fail")
	}
	if ok, _ := ValidatePassword("Admin@ 123"); ok {
		t.Fatal("expected password with spaces to fail")
	}
}

func TestNormalizeAndValidateBatchName(t *testing.T) {
	got := NormalizeBatchName(" fp 138 ")
	if got != "FP138" || !IsValidBatchName(got) {
		t.Fatalf("unexpected batch name: %q", got)
	}
	if IsValidBatchName("A") {
		t.Fatal("expected single-char batch to fail")
	}
}

func TestSanitizeAndMeetLink(t *testing.T) {
	if got := SanitizeText("  hello\x00\x07world  "); got != "helloworld" {
		t.Fatalf("unexpected sanitized text: %q", got)
	}
	if !IsValidMeetLink("https://meet.google.com/abc-defg-hij") {
		t.Fatal("expected valid meet link")
	}
	if IsValidMeetLink("javascript:alert(1)") {
		t.Fatal("expected javascript url to fail")
	}
}

func TestNormalizePhoneForCountry(t *testing.T) {
	got, errMsg := NormalizePhoneForCountry("+91", "9876543210")
	if errMsg != "" || got != "919876543210" {
		t.Fatalf("unexpected India phone: %q, err=%q", got, errMsg)
	}
	if _, errMsg := NormalizePhoneForCountry("+91", "12345"); errMsg == "" {
		t.Fatal("expected short India phone to fail")
	}
	gotUAE, errMsg := NormalizePhoneForCountry("+971", "501234567")
	if errMsg != "" || gotUAE != "971501234567" {
		t.Fatalf("unexpected UAE phone: %q, err=%q", gotUAE, errMsg)
	}
	if _, errMsg := NormalizePhoneForCountry("+971", "5012345678"); errMsg == "" {
		t.Fatal("expected 10-digit UAE phone to fail")
	}
}

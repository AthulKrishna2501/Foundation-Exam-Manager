package validation

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

var (
	emailRegex     = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	digitsOnly     = regexp.MustCompile(`[^\d]`)
	uuidRegex      = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	batchNameRegex = regexp.MustCompile(`^[A-Z0-9]{2,30}$`)
	nonAlnumRegex  = regexp.MustCompile(`[^A-Z0-9]`)
)

// NormalizeEmail trims and lowercases an email address.
func NormalizeEmail(email string) string {
	return strings.ToLower(SanitizeText(email))
}

// IsValidEmail checks basic RFC-compatible email format.
func IsValidEmail(email string) bool {
	norm := NormalizeEmail(email)
	return len(norm) <= 254 && emailRegex.MatchString(norm)
}

// NormalizePhone strips non-digit characters and checks that digit count is in [10, 15].
func NormalizePhone(phone string) (string, bool) {
	trimmed := SanitizeText(phone)
	digits := digitsOnly.ReplaceAllString(trimmed, "")
	if len(digits) < 10 || len(digits) > 15 {
		return "", false
	}
	return digits, true
}

// IsValidUUID checks standard UUID string format.
func IsValidUUID(id string) bool {
	return uuidRegex.MatchString(strings.TrimSpace(id))
}

// SanitizeText trims whitespace and strips ASCII control characters and collapses internal newlines/tabs.
func SanitizeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == 0 || (unicode.IsControl(r) && r != ' ') {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// SanitizeMultiline trims whitespace and strips unsafe control characters while preserving newlines and tabs.
func SanitizeMultiline(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == 0 || (unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t') {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// NormalizeBatchName uppercases and strips any spaces or non-alphanumeric characters.
func NormalizeBatchName(s string) string {
	return nonAlnumRegex.ReplaceAllString(strings.ToUpper(SanitizeText(s)), "")
}

// IsValidBatchName checks that a batch name is 2..30 uppercase letters and numbers with no spaces.
func IsValidBatchName(s string) bool {
	return batchNameRegex.MatchString(s)
}

// ValidatePassword checks that password is at least 8 characters and contains
// at least one letter, one digit, and one special character (no spaces).
func ValidatePassword(password string) (bool, string) {
	if len(password) < 8 {
		return false, "Password must be at least 8 characters."
	}
	var hasLetter, hasDigit, hasSpecial bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsSpace(r):
			return false, "Password cannot contain spaces."
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	if !hasLetter || !hasDigit || !hasSpecial {
		return false, "Password must include letters, numbers, and at least one special character."
	}
	return true, ""
}

// IsValidURL checks that raw is a valid http/https URL with a non-empty host.
func IsValidURL(raw string) bool {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

// IsValidMeetLink checks that raw is a valid Google Meet (or http/https) URL.
func IsValidMeetLink(raw string) bool {
	cleaned := SanitizeText(raw)
	if !IsValidURL(cleaned) {
		return false
	}
	u, _ := url.ParseRequestURI(cleaned)
	host := strings.ToLower(u.Hostname())
	return host == "meet.google.com" || strings.HasSuffix(host, ".google.com")
}

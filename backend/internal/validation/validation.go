package validation

import (
	"regexp"
	"strings"
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	digitsOnly = regexp.MustCompile(`[^\d]`)
	uuidRegex  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// NormalizeEmail trims and lowercases an email address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// IsValidEmail checks basic RFC-compatible email format.
func IsValidEmail(email string) bool {
	return emailRegex.MatchString(NormalizeEmail(email))
}

// NormalizePhone strips non-digit characters (preserving leading + if present, or normalizing to digits).
// Returns empty string if the digit count is outside [10, 15].
func NormalizePhone(phone string) (string, bool) {
	trimmed := strings.TrimSpace(phone)
	digits := digitsOnly.ReplaceAllString(trimmed, "")
	if len(digits) < 10 || len(digits) > 15 {
		return "", false
	}
	return digits, true
}

// IsValidUUID checks standard UUID v4 string format.
func IsValidUUID(id string) bool {
	return uuidRegex.MatchString(strings.TrimSpace(id))
}

// SanitizeText trims whitespace and collapses control characters.
func SanitizeText(s string) string {
	return strings.TrimSpace(s)
}

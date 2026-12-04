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

type phoneRule struct {
	MinDigits int
	MaxDigits int
}

var countryPhoneRules = map[string]phoneRule{
	"+91":  {MinDigits: 10, MaxDigits: 10}, // India
	"+971": {MinDigits: 9, MaxDigits: 9},   // UAE
	"+966": {MinDigits: 9, MaxDigits: 9},   // Saudi Arabia
	"+974": {MinDigits: 8, MaxDigits: 8},   // Qatar
	"+968": {MinDigits: 8, MaxDigits: 8},   // Oman
	"+965": {MinDigits: 8, MaxDigits: 8},   // Kuwait
	"+973": {MinDigits: 8, MaxDigits: 8},   // Bahrain
	"+1":   {MinDigits: 10, MaxDigits: 10}, // US / Canada
	"+44":  {MinDigits: 10, MaxDigits: 10}, // UK
	"+65":  {MinDigits: 8, MaxDigits: 8},   // Singapore
	"+61":  {MinDigits: 9, MaxDigits: 9},   // Australia
	"+49":  {MinDigits: 10, MaxDigits: 11}, // Germany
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

// NormalizePhoneForCountry validates local phone digits against the selected country's digit rule
// and returns the combined dial-code + local digits (or an error message).
func NormalizePhoneForCountry(countryCode, phone string) (string, string) {
	cc := SanitizeText(countryCode)
	if cc == "" {
		digits, ok := NormalizePhone(phone)
		if !ok {
			return "", "Phone number must contain 10 to 15 digits."
		}
		return digits, ""
	}
	rule, ok := countryPhoneRules[cc]
	if !ok {
		return "", "Please select a valid country code."
	}
	localDigits := digitsOnly.ReplaceAllString(SanitizeText(phone), "")
	if len(localDigits) < rule.MinDigits || len(localDigits) > rule.MaxDigits {
		if rule.MinDigits == rule.MaxDigits {
			return "", "Mobile number for " + cc + " must be exactly " + itoa(rule.MinDigits) + " digits."
		}
		return "", "Mobile number for " + cc + " must be " + itoa(rule.MinDigits) + " to " + itoa(rule.MaxDigits) + " digits."
	}
	dialDigits := digitsOnly.ReplaceAllString(cc, "")
	return dialDigits + localDigits, ""
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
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

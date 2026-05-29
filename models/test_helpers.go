package models

// Test-exposed wrappers for internal functions.
// This file provides exported access to private functions for external test packages.
// It should NOT contain any production logic.

// ValidatePasswordStrength exposes the internal validatePasswordStrength for testing.
func ValidatePasswordStrength(password string) error {
	return validatePasswordStrength(password)
}

// IsMD5Hash exposes the internal isMD5Hash for testing.
func IsMD5Hash(s string) bool {
	return isMD5Hash(s)
}

// VerifyPassword exposes the internal verifyPassword for testing.
func VerifyPassword(password, salt, storedHash string) (bool, string) {
	return verifyPassword(password, salt, storedHash)
}

// HashUserPassword exposes the internal hashPassword for testing.
func HashUserPassword(rawPassword, salt string) (string, error) {
	return hashPassword(rawPassword, salt)
}

// GenerateRefreshToken exposes the internal generateRefreshToken for testing.
func GenerateRefreshToken() string {
	return generateRefreshToken()
}

// HashRefreshToken exposes the internal hashRefreshToken for testing.
func HashRefreshToken(raw string) string {
	return hashRefreshToken(raw)
}

package models

// Test-exposed wrappers for db_credential internal functions.
// This file provides exported access to private functions for external test packages.

// EncryptDBPassword exposes the internal encryptDBPassword for testing.
func EncryptDBPassword(plaintext string) (string, error) {
	return encryptDBPassword(plaintext)
}

// DecryptDBPassword exposes the internal decryptDBPassword for testing.
func DecryptDBPassword(encrypted string) (string, error) {
	return decryptDBPassword(encrypted)
}

// IsEncryptedPassword exposes the internal isEncryptedPassword for testing.
func IsEncryptedPassword(s string) bool {
	return isEncryptedPassword(s)
}

// IsValidTableName exposes the internal isValidTableName for testing.
func IsValidTableName(name string) bool {
	return isValidTableName(name)
}

// EscapeLike exposes the internal escapeLike for testing.
func EscapeLike(s string) string {
	return escapeLike(s)
}

// FormatSQLValue exposes the internal formatSQLValue for testing.
func FormatSQLValue(v any, hexStyle string) string {
	return formatSQLValue(v, hexStyle)
}

// SanitizeOutput exposes the internal sanitizeOutput for testing.
func SanitizeOutput(output, password string) string {
	return sanitizeOutput(output, password)
}

// EscapeDSNUser exposes the internal escapeDSNUser for testing.
func EscapeDSNUser(s string) string {
	return escapeDSNUser(s)
}

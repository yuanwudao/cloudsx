package models

// Test-exposed wrappers for ftp_user internal functions.
// This file provides exported access to private functions for external test packages.

// EncryptFTPPassword exposes the internal encryptFTPPassword for testing.
func EncryptFTPPassword(plaintext string) (string, error) {
	return encryptFTPPassword(plaintext)
}

// DecryptFTPPassword exposes the internal decryptFTPPassword for testing.
func DecryptFTPPassword(encrypted string) (string, error) {
	return decryptFTPPassword(encrypted)
}

// ValidateVsftpdConfig exposes the internal validateVsftpdConfig for testing.
func ValidateVsftpdConfig(content string) error {
	return validateVsftpdConfig(content)
}

// IsHashedPassword exposes the internal isHashedPassword for testing.
func IsHashedPassword(s string) bool {
	return isHashedPassword(s)
}

// HumanizeBytes exposes the internal humanizeBytes for testing.
func HumanizeBytes(bytes int64) string {
	return humanizeBytes(bytes)
}

// EscapeFtpLike exposes the internal escapeFtpLike for testing.
func EscapeFtpLike(s string) string {
	return escapeFtpLike(s)
}

// ParseXferlogLine exposes the internal parseXferlogLine for testing.
func ParseXferlogLine(line string) *FTPTransferLog {
	return parseXferlogLine(line)
}

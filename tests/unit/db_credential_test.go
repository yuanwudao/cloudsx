package tests

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nabin13862715183/cloudsx/models"
)

// ========== DatabaseType.Validate ==========

func TestDatabaseType_Validate_Valid(t *testing.T) {
	validTypes := []models.DatabaseType{
		models.MySQL, models.PostgreSQL, models.SQLite,
		models.SQLServer, models.ClickHouse, models.Oracle, models.Redis,
	}
	for _, dt := range validTypes {
		if err := dt.Validate(); err != nil {
			t.Errorf("Expected %s to be valid, got error: %v", dt, err)
		}
	}
}

func TestDatabaseType_Validate_Invalid(t *testing.T) {
	invalidTypes := []models.DatabaseType{
		"mongodb", "cassandra", "", "mysql ", "MYSQL",
	}
	for _, dt := range invalidTypes {
		if err := dt.Validate(); err == nil {
			t.Errorf("Expected %q to be invalid, got nil", dt)
		}
	}
}

// ========== ValidateMySQLCharset ==========

func TestValidateMySQLCharset_Valid(t *testing.T) {
	validCharsets := []string{"utf8", "utf8mb4", "latin1", "gbk", "ascii", "big5"}
	for _, charset := range validCharsets {
		if err := models.ValidateMySQLCharset(charset); err != nil {
			t.Errorf("Expected charset %q to be valid, got error: %v", charset, err)
		}
	}
}

func TestValidateMySQLCharset_Empty(t *testing.T) {
	if err := models.ValidateMySQLCharset(""); err != nil {
		t.Fatalf("Expected empty charset to be valid, got: %v", err)
	}
}

func TestValidateMySQLCharset_Invalid(t *testing.T) {
	invalidCharsets := []string{"utf32mb4", "binary", "unknown", "utf8mb4 ", "UTF8"}
	for _, charset := range invalidCharsets {
		if err := models.ValidateMySQLCharset(charset); err == nil {
			t.Errorf("Expected charset %q to be invalid, got nil", charset)
		}
	}
}

// ========== ValidatePostgresSSLMode ==========

func TestValidatePostgresSSLMode_Valid(t *testing.T) {
	validModes := []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"}
	for _, mode := range validModes {
		if err := models.ValidatePostgresSSLMode(mode); err != nil {
			t.Errorf("Expected SSL mode %q to be valid, got error: %v", mode, err)
		}
	}
}

func TestValidatePostgresSSLMode_Empty(t *testing.T) {
	if err := models.ValidatePostgresSSLMode(""); err != nil {
		t.Fatalf("Expected empty SSL mode to be valid, got: %v", err)
	}
}

func TestValidatePostgresSSLMode_Invalid(t *testing.T) {
	invalidModes := []string{"auto", "ssl", "tls", "require-ssl"}
	for _, mode := range invalidModes {
		if err := models.ValidatePostgresSSLMode(mode); err == nil {
			t.Errorf("Expected SSL mode %q to be invalid, got nil", mode)
		}
	}
}

// ========== DatabaseType.DefaultPort ==========

func TestDatabaseType_DefaultPort(t *testing.T) {
	tests := []struct {
		dbType models.DatabaseType
		port   int
	}{
		{models.MySQL, 3306},
		{models.PostgreSQL, 5432},
		{models.SQLServer, 1433},
		{models.ClickHouse, 8123},
		{models.Oracle, 1521},
		{models.Redis, 6379},
		{models.SQLite, 0},
		{"unknown", 0},
	}
	for _, tt := range tests {
		got := tt.dbType.DefaultPort()
		if got != tt.port {
			t.Errorf("DefaultPort(%s) = %d, want %d", tt.dbType, got, tt.port)
		}
	}
}

// ========== ConvertToView ==========

func TestConvertToView_PasswordMasking(t *testing.T) {
	credential := &models.DBCredential{
		ID:     1,
		Name:   "test-db",
		Type:   models.MySQL,
		Config: models.DBConfig{Host: "localhost", Password: "secret123"},
		Remark: "test remark",
	}
	credential.CreatedAt = time.Now()
	credential.UpdatedAt = time.Now()

	view := models.ConvertToView(credential)
	if view.Config.Password != "***" {
		t.Fatalf("Expected password '***', got '%s'", view.Config.Password)
	}
	if view.Name != "test-db" {
		t.Fatalf("Expected name 'test-db', got '%s'", view.Name)
	}
	if view.Type != models.MySQL {
		t.Fatalf("Expected type MySQL, got %s", view.Type)
	}
}

func TestConvertToView_EmptyPassword(t *testing.T) {
	credential := &models.DBCredential{
		ID:     2,
		Name:   "no-pass-db",
		Type:   models.PostgreSQL,
		Config: models.DBConfig{Host: "localhost", Password: ""},
	}
	credential.CreatedAt = time.Now()
	credential.UpdatedAt = time.Now()

	view := models.ConvertToView(credential)
	if view.Config.Password != "" {
		t.Fatalf("Expected empty password, got '%s'", view.Config.Password)
	}
}

func TestConvertToView_LastTestAt(t *testing.T) {
	testTime := time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC)
	credential := &models.DBCredential{
		ID:             3,
		Name:           "timedb",
		Type:           models.MySQL,
		Config:         models.DBConfig{Password: "secret"},
		LastTestAt:     &testTime,
		LastTestStatus: "success",
	}
	credential.CreatedAt = time.Now()
	credential.UpdatedAt = time.Now()

	view := models.ConvertToView(credential)
	if view.LastTestAt != testTime.Format("2006-01-02 15:04:05") {
		t.Fatalf("Expected LastTestAt formatted, got '%s'", view.LastTestAt)
	}
}

// ========== formatSQLValue ==========

func TestFormatSQLValue_Nil(t *testing.T) {
	result := models.FormatSQLValue(nil, "mysql")
	if result != "NULL" {
		t.Fatalf("Expected 'NULL', got '%s'", result)
	}
}

func TestFormatSQLValue_String(t *testing.T) {
	result := models.FormatSQLValue("hello", "mysql")
	if result != "'hello'" {
		t.Fatalf("Expected quoted hello, got '%s'", result)
	}
}

func TestFormatSQLValue_StringWithQuote(t *testing.T) {
	result := models.FormatSQLValue("it's", "mysql")
	if result != "'it''s'" {
		t.Fatalf("Expected escaped quote, got '%s'", result)
	}
}

func TestFormatSQLValue_Bool(t *testing.T) {
	if models.FormatSQLValue(true, "mysql") != "1" {
		t.Fatal("Expected true -> '1'")
	}
	if models.FormatSQLValue(false, "mysql") != "0" {
		t.Fatal("Expected false -> '0'")
	}
}

func TestFormatSQLValue_Int(t *testing.T) {
	tests := []struct {
		val    any
		expect string
	}{
		{42, "42"},
		{int8(8), "8"},
		{int16(16), "16"},
		{int32(32), "32"},
		{int64(64), "64"},
		{uint(100), "100"},
		{uint8(8), "8"},
		{uint16(16), "16"},
		{uint32(32), "32"},
		{uint64(64), "64"},
	}
	for _, tt := range tests {
		result := models.FormatSQLValue(tt.val, "mysql")
		if result != tt.expect {
			t.Errorf("FormatSQLValue(%v) = '%s', want '%s'", tt.val, result, tt.expect)
		}
	}
}

func TestFormatSQLValue_Float(t *testing.T) {
	result := models.FormatSQLValue(3.14, "mysql")
	if result != "3.14" {
		t.Fatalf("Expected '3.14', got '%s'", result)
	}
}

func TestFormatSQLValue_Time(t *testing.T) {
	ts := time.Date(2025, 6, 15, 10, 30, 45, 0, time.UTC)
	result := models.FormatSQLValue(ts, "mysql")
	expected := "'2025-06-15 10:30:45'"
	if result != expected {
		t.Fatalf("Expected %s, got %s", expected, result)
	}
}

func TestFormatSQLValue_Bytes_MySQL(t *testing.T) {
	data := []byte{0xAB, 0xCD}
	result := models.FormatSQLValue(data, "mysql")
	if result != "X'abcd'" {
		t.Fatalf("Expected X'abcd', got '%s'", result)
	}
}

func TestFormatSQLValue_Bytes_SQLServer(t *testing.T) {
	data := []byte{0xAB, 0xCD}
	result := models.FormatSQLValue(data, "sqlserver")
	if result != "0xabcd" {
		t.Fatalf("Expected 0xabcd, got '%s'", result)
	}
}

func TestFormatSQLValue_Bytes_Oracle(t *testing.T) {
	data := []byte{0xAB, 0xCD}
	result := models.FormatSQLValue(data, "oracle")
	if result != "HEXTORAW('abcd')" {
		t.Fatalf("Expected HEXTORAW('abcd'), got '%s'", result)
	}
}

func TestFormatSQLValue_UnsupportedType(t *testing.T) {
	result := models.FormatSQLValue(complex(1, 2), "mysql")
	if result != "NULL" {
		t.Fatalf("Expected 'NULL' for unsupported type, got '%s'", result)
	}
}

// ========== escapeDSNUser ==========

func TestEscapeDSNUser(t *testing.T) {
	// url.PathEscape does not encode @, :, etc. since they are valid in paths.
	// Verify it escapes characters that are actually encoded.
	tests := []struct {
		input  string
		expect string
	}{
		{"normaluser", "normaluser"},
		{"", ""},
		// PathEscape does NOT encode @ or : - these are valid path characters
		{"user@domain", "user@domain"},
		{"user:pass", "user:pass"},
		// PathEscape DOES encode spaces and certain special chars
		{"user name", "user%20name"},
		{"user%name", "user%25name"},
	}
	for _, tt := range tests {
		result := models.EscapeDSNUser(tt.input)
		if result != tt.expect {
			t.Errorf("EscapeDSNUser(%q) = %q, want %q", tt.input, result, tt.expect)
		}
	}
}

// ========== sanitizeOutput ==========

func TestSanitizeOutput(t *testing.T) {
	output := "Connecting to db with password=secret123 done"
	result := models.SanitizeOutput(output, "secret123")
	if strings.Contains(result, "secret123") {
		t.Fatal("Password should be redacted")
	}
	if !strings.Contains(result, "***") {
		t.Fatal("Expected password to be replaced with ***")
	}
}

func TestSanitizeOutput_EmptyPassword(t *testing.T) {
	output := "some output"
	result := models.SanitizeOutput(output, "")
	if result != output {
		t.Fatal("Output should be unchanged when password is empty")
	}
}

func TestSanitizeOutput_MultipleOccurrences(t *testing.T) {
	output := "pass=secret and pass=secret again"
	result := models.SanitizeOutput(output, "secret")
	count := strings.Count(result, "***")
	if count != 2 {
		t.Fatalf("Expected 2 replacements, got %d", count)
	}
}

// ========== encryptDBPassword / decryptDBPassword round trip ==========

func setupEncryptionConfig(t *testing.T) {
	t.Helper()
	initGlobalConfig()
}

func TestEncryptDecryptDBPassword_RoundTrip(t *testing.T) {
	setupEncryptionConfig(t)

	plaintext := "mySecretDBPassword123!"
	encrypted, err := models.EncryptDBPassword(plaintext)
	if err != nil {
		t.Fatalf("encryptDBPassword failed: %v", err)
	}
	if !strings.HasPrefix(encrypted, "enc:") {
		t.Fatalf("Expected encrypted password to start with 'enc:', got: %s", encrypted[:10])
	}
	if encrypted == "enc:"+plaintext {
		t.Fatal("Encrypted password should not be plaintext")
	}

	decrypted, err := models.DecryptDBPassword(encrypted)
	if err != nil {
		t.Fatalf("decryptDBPassword failed: %v", err)
	}
	if decrypted != plaintext {
		t.Fatalf("Expected decrypted '%s', got '%s'", plaintext, decrypted)
	}
}

func TestDecryptDBPassword_PlaintextPassthrough(t *testing.T) {
	plaintext := "plainpassword"
	decrypted, err := models.DecryptDBPassword(plaintext)
	if err != nil {
		t.Fatalf("decryptDBPassword failed for plaintext: %v", err)
	}
	if decrypted != plaintext {
		t.Fatalf("Expected plaintext passthrough, got '%s'", decrypted)
	}
}

// ========== DBCredential errors ==========

func TestErrCredentialNotFound(t *testing.T) {
	if models.ErrCredentialNotFound == nil {
		t.Fatal("ErrCredentialNotFound should be defined")
	}
	if models.ErrCredentialNotFound.Error() != "凭证不存在" {
		t.Fatalf("Unexpected error message: %s", models.ErrCredentialNotFound.Error())
	}
}

func TestErrCredentialNameExists(t *testing.T) {
	if models.ErrCredentialNameExists == nil {
		t.Fatal("ErrCredentialNameExists should be defined")
	}
	if models.ErrCredentialNameExists.Error() != "凭证名称已存在" {
		t.Fatalf("Unexpected error message: %s", models.ErrCredentialNameExists.Error())
	}
}

// ========== encryptDBPassword with different passwords ==========

func TestEncryptDBPassword_DifferentPasswords(t *testing.T) {
	setupEncryptionConfig(t)

	pwd1 := "password_one"
	pwd2 := "password_two"

	enc1, err := models.EncryptDBPassword(pwd1)
	if err != nil {
		t.Fatalf("Encrypt pwd1 failed: %v", err)
	}
	enc2, err := models.EncryptDBPassword(pwd2)
	if err != nil {
		t.Fatalf("Encrypt pwd2 failed: %v", err)
	}

	if enc1 == enc2 {
		t.Fatal("Different passwords should produce different ciphertexts")
	}

	dec1, _ := models.DecryptDBPassword(enc1)
	dec2, _ := models.DecryptDBPassword(enc2)
	if dec1 != pwd1 || dec2 != pwd2 {
		t.Fatal("Decryption mismatch")
	}
}

func TestEncryptDBPassword_SamePasswordDifferentCiphertext(t *testing.T) {
	setupEncryptionConfig(t)

	pwd := "same_password"
	enc1, _ := models.EncryptDBPassword(pwd)
	enc2, _ := models.EncryptDBPassword(pwd)

	if enc1 == enc2 {
		t.Fatal("Same password should produce different ciphertexts due to random nonce")
	}

	dec1, _ := models.DecryptDBPassword(enc1)
	dec2, _ := models.DecryptDBPassword(enc2)
	if dec1 != pwd || dec2 != pwd {
		t.Fatal("Both decryptions should match original password")
	}
}

// ========== escapeLike ==========

func TestEscapeLike(t *testing.T) {
	tests := []struct {
		input  string
		expect string
	}{
		{"normal", "normal"},
		{"100%", "100\\%"},
		{"user_name", "user\\_name"},
		{"path\\file", "path\\\\file"},
		{"%_", "\\%\\_"},
		{"a%b_c\\d", "a\\%b\\_c\\\\d"},
	}
	for _, tt := range tests {
		result := models.EscapeLike(tt.input)
		if result != tt.expect {
			t.Errorf("EscapeLike(%q) = %q, want %q", tt.input, result, tt.expect)
		}
	}
}

// ========== isValidTableName ==========

func TestIsValidTableName_ValidNames(t *testing.T) {
	validNames := []string{"users", "user_table", "UserTable", "table123", "table-name", "table$name", "table#name"}
	for _, name := range validNames {
		if !models.IsValidTableName(name) {
			t.Errorf("Expected %q to be a valid table name", name)
		}
	}
}

func TestIsValidTableName_InvalidNames(t *testing.T) {
	invalidNames := []string{
		"", "table name", "table;name", "table'name",
		"table\"name", "table(name)", "table.name",
		"DROP TABLE users", "1; DROP TABLE",
	}
	for _, name := range invalidNames {
		if models.IsValidTableName(name) {
			t.Errorf("Expected %q to be an invalid table name", name)
		}
	}
}

// ========== Encryption key validation ==========

func TestEncryptedPasswordFormat(t *testing.T) {
	setupEncryptionConfig(t)

	encrypted, err := models.EncryptDBPassword("test")
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	if !strings.HasPrefix(encrypted, "enc:") {
		t.Fatal("Encrypted password should have 'enc:' prefix")
	}

	b64Part := encrypted[4:]
	decoded, err := base64.StdEncoding.DecodeString(b64Part)
	if err != nil {
		t.Fatalf("Base64 decode failed: %v", err)
	}

	// AES-256-GCM: nonce(12) + ciphertext + tag(16) >= 28
	if len(decoded) < 28 {
		t.Fatalf("Encrypted data too short: %d bytes", len(decoded))
	}

	_ = fmt.Sprintf("checked %d bytes", len(decoded))
}

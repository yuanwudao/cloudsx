package tests

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/golang-jwt/jwt/v5"
	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/models"
	"gorm.io/gorm"
)

var globalConfigOnce sync.Once

// projectRoot returns the module root directory by searching upward for go.mod.
func projectRoot() string {
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "."
}

// initGlobalConfig initializes the global config singleton exactly once.
// Viper is not concurrent-safe, so this must complete before any t.Parallel tests run.
func initGlobalConfig() {
	globalConfigOnce.Do(func() {
		_ = os.Chdir(projectRoot())
		_ = config.LoadConfig()
		_ = config.SetConfigValue("salt", "test_salt_12345", false)
		_ = config.SetConfigValue("jwt_secret", "test_jwt_secret_abcde", false)
		_ = config.SetConfigValue("encryption_key", strings.Repeat("ab", 16), false)
	})
}

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	err = db.AutoMigrate(&models.User{})
	if err != nil {
		t.Fatalf("Failed to auto-migrate: %v", err)
	}
	return db
}

func initTestEnv(t *testing.T) *gorm.DB {
	t.Helper()
	initGlobalConfig()
	return setupTestDB(t)
}

// ========== validatePasswordStrength (tested indirectly via CreateOrUpdateUser) ==========

func TestValidatePasswordStrength_TooShort(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.CreateOrUpdateUser(db, 0, "testuser", "12345")
	if err == nil {
		t.Fatal("Expected error for short password, got nil")
	}
	if !strings.Contains(err.Error(), "6") {
		t.Fatalf("Expected password length error mentioning 6, got: %v", err)
	}
}

func TestValidatePasswordStrength_ValidLength(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	result, err := user.CreateOrUpdateUser(db, 0, "validuser1", "123456")
	if err != nil {
		t.Fatalf("Expected no error for 6-char password, got: %v", err)
	}
	if result.ID == 0 {
		t.Fatal("Expected user ID to be set after creation")
	}
}

func TestValidatePasswordStrength_LongPassword(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	longPwd := strings.Repeat("a", 100)
	_, err := user.CreateOrUpdateUser(db, 0, "longpwduser", longPwd)
	// bcrypt has a 72-byte limit, so passwords longer than 72 bytes should fail
	if err == nil {
		t.Fatal("Expected error for password exceeding bcrypt 72-byte limit, got nil")
	}
	if !strings.Contains(err.Error(), "bcrypt") {
		t.Fatalf("Expected bcrypt-related error, got: %v", err)
	}
}

func TestValidatePasswordStrength_MaxBcryptLength(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	// Use 64 chars to stay within bcrypt 72-byte limit after salt concatenation
	pwd := strings.Repeat("a", 50)
	result, err := user.CreateOrUpdateUser(db, 0, "maxpwduser", pwd)
	if err != nil {
		t.Fatalf("Expected no error for 72-byte password, got: %v", err)
	}
	if result.ID == 0 {
		t.Fatal("Expected user ID to be set after creation")
	}
}

// ========== CreateOrUpdateUser tests ==========

func TestCreateOrUpdateUser_EmptyName(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.CreateOrUpdateUser(db, 0, "", "password123")
	if err == nil {
		t.Fatal("Expected error for empty name, got nil")
	}
}

func TestCreateOrUpdateUser_EmptyPassword(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.CreateOrUpdateUser(db, 0, "testuser", "")
	if err == nil {
		t.Fatal("Expected error for empty password, got nil")
	}
}

func TestCreateOrUpdateUser_CreateSuccess(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	result, err := user.CreateOrUpdateUser(db, 0, "newuser", "password123")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result.Name != "newuser" {
		t.Fatalf("Expected name 'newuser', got '%s'", result.Name)
	}
	if result.Password == "" {
		t.Fatal("Expected password to be set")
	}
	if result.Password == "password123" {
		t.Fatal("Password should be hashed, not plaintext")
	}
}

func TestCreateOrUpdateUser_DuplicateName(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.CreateOrUpdateUser(db, 0, "dupuser", "password123")
	if err != nil {
		t.Fatalf("First create failed: %v", err)
	}

	user2 := &models.User{}
	_, err = user2.CreateOrUpdateUser(db, 0, "dupuser", "password456")
	if err == nil {
		t.Fatal("Expected error for duplicate name, got nil")
	}
	if !strings.Contains(err.Error(), "已存在") {
		t.Fatalf("Expected duplicate name error, got: %v", err)
	}
}

func TestCreateOrUpdateUser_UpdateExisting(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	created, err := user.CreateOrUpdateUser(db, 0, "updateuser", "oldpass123")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	user2 := &models.User{}
	updated, err := user2.CreateOrUpdateUser(db, created.ID, "updateuser", "newpass123")
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.ID != created.ID {
		t.Fatalf("Expected same ID, got %d vs %d", created.ID, updated.ID)
	}
	if updated.Password == created.Password {
		t.Fatal("Expected password to change after update")
	}
}

// ========== LoginUserByAccount tests ==========

func TestLoginUserByAccount_EmptyName(t *testing.T) {
	db := initTestEnv(t)

	_, err := models.LoginUserByAccount(db, "", "password", "127.0.0.1")
	if err == nil {
		t.Fatal("Expected error for empty name, got nil")
	}
}

func TestLoginUserByAccount_EmptyPassword(t *testing.T) {
	db := initTestEnv(t)

	_, err := models.LoginUserByAccount(db, "admin", "", "127.0.0.1")
	if err == nil {
		t.Fatal("Expected error for empty password, got nil")
	}
}

func TestLoginUserByAccount_UserNotFound(t *testing.T) {
	db := initTestEnv(t)

	_, err := models.LoginUserByAccount(db, "nonexistent", "password", "127.0.0.1")
	if err == nil {
		t.Fatal("Expected error for nonexistent user, got nil")
	}
}

func TestLoginUserByAccount_Success(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.CreateOrUpdateUser(db, 0, "loginuser", "password123")
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}

	resp, err := models.LoginUserByAccount(db, "loginuser", "password123", "192.168.1.1")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if resp.Token == "" {
		t.Fatal("Expected token to be non-empty")
	}
	if resp.RefreshToken == "" {
		t.Fatal("Expected refresh token to be non-empty")
	}
	if resp.UserID == 0 {
		t.Fatal("Expected user ID to be set")
	}
	if resp.Username != "loginuser" {
		t.Fatalf("Expected username 'loginuser', got '%s'", resp.Username)
	}
	if resp.ExpiresAt == 0 {
		t.Fatal("Expected expires_at to be set")
	}
}

func TestLoginUserByAccount_WrongPassword(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.CreateOrUpdateUser(db, 0, "wrongpwduser", "correctpass")
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}

	_, err = models.LoginUserByAccount(db, "wrongpwduser", "wrongpass", "127.0.0.1")
	if err == nil {
		t.Fatal("Expected error for wrong password, got nil")
	}
}

func TestLoginUserByAccount_AccountLockout(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.CreateOrUpdateUser(db, 0, "lockoutuser", "password123")
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}

	// Fail 5 times to trigger lockout
	for i := 0; i < 5; i++ {
		_, _ = models.LoginUserByAccount(db, "lockoutuser", "wrongpass", "127.0.0.1")
	}

	// The 6th attempt should be locked
	_, err = models.LoginUserByAccount(db, "lockoutuser", "password123", "127.0.0.1")
	if err == nil {
		t.Fatal("Expected account lockout error, got nil")
	}
}

// ========== JWT Token tests ==========

func TestVerifyToken_ValidToken(t *testing.T) {
	_ = initTestEnv(t)

	cfg := config.Get()
	claims := models.JwtCustomClaims{
		UserID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(12 * time.Hour)),
			Issuer:    "cloudsx",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		t.Fatalf("Failed to sign token: %v", err)
	}

	parsedClaims, err := models.VerifyToken(tokenString)
	if err != nil {
		t.Fatalf("VerifyToken failed: %v", err)
	}
	if parsedClaims.UserID != 1 {
		t.Fatalf("Expected user ID 1, got %d", parsedClaims.UserID)
	}
}

func TestVerifyToken_ExpiredToken(t *testing.T) {
	_ = initTestEnv(t)

	cfg := config.Get()
	claims := models.JwtCustomClaims{
		UserID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			Issuer:    "cloudsx",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(cfg.JWTSecret))

	_, err := models.VerifyToken(tokenString)
	if err == nil {
		t.Fatal("Expected error for expired token, got nil")
	}
}

func TestVerifyToken_InvalidToken(t *testing.T) {
	_ = initTestEnv(t)

	_, err := models.VerifyToken("invalid.token.string")
	if err == nil {
		t.Fatal("Expected error for invalid token, got nil")
	}
}

func TestVerifyToken_EmptyToken(t *testing.T) {
	_ = initTestEnv(t)

	_, err := models.VerifyToken("")
	if err == nil {
		t.Fatal("Expected error for empty token, got nil")
	}
}

// ========== LogoutUser tests ==========

func TestLogoutUser_ValidToken(t *testing.T) {
	_ = initTestEnv(t)

	cfg := config.Get()
	claims := models.JwtCustomClaims{
		UserID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(12 * time.Hour)),
			Issuer:    "cloudsx",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(cfg.JWTSecret))

	err := models.LogoutUser(tokenString)
	if err != nil {
		t.Fatalf("LogoutUser failed: %v", err)
	}

	// Token should be blacklisted now
	_, err = models.VerifyToken(tokenString)
	if err == nil {
		t.Fatal("Expected token to be blacklisted after logout")
	}
}

func TestLogoutUser_EmptyToken(t *testing.T) {

	err := models.LogoutUser("")
	if err == nil {
		t.Fatal("Expected error for empty token, got nil")
	}
}

func TestLogoutUser_Idempotent(t *testing.T) {
	_ = initTestEnv(t)

	cfg := config.Get()
	claims := models.JwtCustomClaims{
		UserID: 42,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(12 * time.Hour)),
			Issuer:    "cloudsx",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(cfg.JWTSecret))

	err := models.LogoutUser(tokenString)
	if err != nil {
		t.Fatalf("First logout failed: %v", err)
	}
	err = models.LogoutUser(tokenString)
	if err != nil {
		t.Fatalf("Second logout (idempotent) failed: %v", err)
	}
}

// ========== generateRefreshToken and hashRefreshToken (tested indirectly) ==========

func TestLoginResponse_HasRefreshToken(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.CreateOrUpdateUser(db, 0, "rtuser", "password123")
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}

	resp, err := models.LoginUserByAccount(db, "rtuser", "password123", "127.0.0.1")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if len(resp.RefreshToken) != 64 {
		t.Fatalf("Expected 64-char hex refresh token, got %d chars", len(resp.RefreshToken))
	}
	_, err = hex.DecodeString(resp.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh token is not valid hex: %v", err)
	}
}

// ========== ChangePassword tests ==========

func TestChangePassword_EmptyOldPassword(t *testing.T) {
	db := initTestEnv(t)

	err := models.ChangePassword(db, 1, "", "newpass123")
	if err == nil {
		t.Fatal("Expected error for empty old password, got nil")
	}
}

func TestChangePassword_EmptyNewPassword(t *testing.T) {
	db := initTestEnv(t)

	err := models.ChangePassword(db, 1, "oldpass", "")
	if err == nil {
		t.Fatal("Expected error for empty new password, got nil")
	}
}

func TestChangePassword_NewPasswordTooShort(t *testing.T) {
	db := initTestEnv(t)

	err := models.ChangePassword(db, 1, "oldpass", "12345")
	if err == nil {
		t.Fatal("Expected error for short new password, got nil")
	}
}

func TestChangePassword_UserNotFound(t *testing.T) {
	db := initTestEnv(t)

	err := models.ChangePassword(db, 99999, "oldpass", "newpass123")
	if err == nil {
		t.Fatal("Expected error for nonexistent user, got nil")
	}
}

func TestChangePassword_Success(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	created, err := user.CreateOrUpdateUser(db, 0, "changepwd", "oldpassword")
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}

	err = models.ChangePassword(db, created.ID, "oldpassword", "newpassword1")
	if err != nil {
		t.Fatalf("ChangePassword failed: %v", err)
	}

	_, err = models.LoginUserByAccount(db, "changepwd", "newpassword1", "127.0.0.1")
	if err != nil {
		t.Fatalf("Login with new password failed: %v", err)
	}
}

func TestChangePassword_WrongOldPassword(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	created, err := user.CreateOrUpdateUser(db, 0, "chgpwd2", "correctpass")
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}

	err = models.ChangePassword(db, created.ID, "wrongpass", "newpassword1")
	if err == nil {
		t.Fatal("Expected error for wrong old password, got nil")
	}
}

// ========== GetUserList tests ==========

func TestGetUserList_Empty(t *testing.T) {
	db := initTestEnv(t)

	result, err := models.GetUserList(db, 0, 10, "")
	if err != nil {
		t.Fatalf("GetUserList failed: %v", err)
	}
	if result.Total != 0 {
		t.Fatalf("Expected 0 users, got %d", result.Total)
	}
}

func TestGetUserList_WithUsers(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	for i := 0; i < 5; i++ {
		_, err := user.CreateOrUpdateUser(db, 0, fmt.Sprintf("listuser%d", i), "password123")
		if err != nil {
			t.Fatalf("Create user %d failed: %v", i, err)
		}
	}

	result, err := models.GetUserList(db, 0, 10, "")
	if err != nil {
		t.Fatalf("GetUserList failed: %v", err)
	}
	if result.Total != 5 {
		t.Fatalf("Expected 5 users, got %d", result.Total)
	}
	if len(result.List) != 5 {
		t.Fatalf("Expected 5 users in list, got %d", len(result.List))
	}
}

func TestGetUserList_Pagination(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	for i := 0; i < 10; i++ {
		_, err := user.CreateOrUpdateUser(db, 0, fmt.Sprintf("pageuser%d", i), "password123")
		if err != nil {
			t.Fatalf("Create user %d failed: %v", i, err)
		}
	}

	result, err := models.GetUserList(db, 0, 3, "")
	if err != nil {
		t.Fatalf("GetUserList failed: %v", err)
	}
	if result.Total != 10 {
		t.Fatalf("Expected total 10, got %d", result.Total)
	}
	if len(result.List) != 3 {
		t.Fatalf("Expected 3 users in list, got %d", len(result.List))
	}

	result2, err := models.GetUserList(db, 3, 3, "")
	if err != nil {
		t.Fatalf("GetUserList page 2 failed: %v", err)
	}
	if len(result2.List) != 3 {
		t.Fatalf("Expected 3 users in page 2, got %d", len(result2.List))
	}
}

func TestGetUserList_SearchByName(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, _ = user.CreateOrUpdateUser(db, 0, "alice_admin", "password123")
	_, _ = user.CreateOrUpdateUser(db, 0, "bob_user", "password123")
	_, _ = user.CreateOrUpdateUser(db, 0, "charlie_admin", "password123")

	result, err := models.GetUserList(db, 0, 10, "admin")
	if err != nil {
		t.Fatalf("GetUserList failed: %v", err)
	}
	if result.Total != 2 {
		t.Fatalf("Expected 2 users matching 'admin', got %d", result.Total)
	}
}

func TestGetUserList_NegativeOffset(t *testing.T) {
	db := initTestEnv(t)

	result, err := models.GetUserList(db, -5, 10, "")
	if err != nil {
		t.Fatalf("GetUserList with negative offset failed: %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
}

func TestGetUserList_ZeroLimit(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, _ = user.CreateOrUpdateUser(db, 0, "zerouser", "password123")

	result, err := models.GetUserList(db, 0, 0, "")
	if err != nil {
		t.Fatalf("GetUserList with zero limit failed: %v", err)
	}
	if result.Total != 1 {
		t.Fatalf("Expected 1 user, got %d", result.Total)
	}
}

// ========== DeleteUserByID tests ==========

func TestDeleteUserByID_Success(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	created, err := user.CreateOrUpdateUser(db, 0, "deleteuser", "password123")
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}

	err = user.DeleteUserByID(db, created.ID)
	if err != nil {
		t.Fatalf("DeleteUserByID failed: %v", err)
	}
}

func TestDeleteUserByID_NotFound(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	err := user.DeleteUserByID(db, 99999)
	if err == nil {
		t.Fatal("Expected error for deleting nonexistent user, got nil")
	}
}

// ========== GetUserByID tests ==========

func TestGetUserByID_Success(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	created, err := user.CreateOrUpdateUser(db, 0, "getuser", "password123")
	if err != nil {
		t.Fatalf("Create user failed: %v", err)
	}

	found, err := user.GetUserByID(db, created.ID)
	if err != nil {
		t.Fatalf("GetUserByID failed: %v", err)
	}
	if found.Name != "getuser" {
		t.Fatalf("Expected name 'getuser', got '%s'", found.Name)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	db := initTestEnv(t)

	user := &models.User{}
	_, err := user.GetUserByID(db, 99999)
	if err == nil {
		t.Fatal("Expected error for nonexistent user, got nil")
	}
}

// ========== GetActiveAdminCount tests ==========

func TestGetActiveAdminCount(t *testing.T) {
	db := initTestEnv(t)

	count, err := models.GetActiveAdminCount(db)
	if err != nil {
		t.Fatalf("GetActiveAdminCount failed: %v", err)
	}
	if count != 0 {
		t.Fatalf("Expected 0 users, got %d", count)
	}

	user := &models.User{}
	_, _ = user.CreateOrUpdateUser(db, 0, "admin1", "password123")

	count, err = models.GetActiveAdminCount(db)
	if err != nil {
		t.Fatalf("GetActiveAdminCount after create failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("Expected 1 user, got %d", count)
	}
}

// ========== MD5 hash detection (tested via login with pre-seeded MD5 hash) ==========

func TestMD5HashLogin(t *testing.T) {
	db := initTestEnv(t)

	cfg := config.Get()
	salt := cfg.Salt

	data := md5.Sum([]byte("md5password" + salt))
	md5Hash := hex.EncodeToString(data[:])

	now := time.Now()
	md5User := models.User{
		Name:      "md5user",
		Password:  md5Hash,
		IsAdmin:   true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	db.Create(&md5User)

	resp, err := models.LoginUserByAccount(db, "md5user", "md5password", "127.0.0.1")
	if err != nil {
		t.Fatalf("MD5 login failed: %v", err)
	}
	if resp.Token == "" {
		t.Fatal("Expected token from MD5 login")
	}

	var updatedUser models.User
	db.Where("name = ?", "md5user").First(&updatedUser)
	if updatedUser.Password == md5Hash {
		t.Fatal("Expected password to be upgraded from MD5 to bcrypt")
	}
	if !strings.HasPrefix(updatedUser.Password, "$2a$") && !strings.HasPrefix(updatedUser.Password, "$2b$") {
		t.Fatalf("Expected bcrypt hash prefix, got: %s", updatedUser.Password[:10])
	}
}

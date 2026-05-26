package models

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
)

const (
	maxFailedAttempts = 5
	lockoutDuration   = 15 * time.Minute
)

// User 用户模型
type User struct {
	ID             uint           `gorm:"primaryKey;autoIncrement;type:integer" json:"id"`
	Name           string         `gorm:"type:varchar(255);default:''" json:"name"`
	Password       string         `gorm:"type:varchar(255);default:''" json:"password"`
	LastLoginAt    *time.Time     `json:"last_login_at"`
	LastLoginIP    string         `gorm:"type:varchar(45);default:''" json:"last_login_ip"`
	FailedAttempts int            `gorm:"default:0" json:"-"`
	LockedUntil    *time.Time     `json:"-"`
	RefreshToken   string         `gorm:"type:varchar(64);default:''" json:"-"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

// CreateOrUpdateUser 创建或更新用户
func (u *User) CreateOrUpdateUser(tx *gorm.DB, id uint, name, password string) (*User, error) {
	if name == "" || password == "" {
		return nil, errors.New("用户名和密码是必需的")
	}

	if err := validatePasswordStrength(password); err != nil {
		return nil, err
	}

	cfg := config.Get()
	if cfg == nil || cfg.Salt == "" {
		return nil, errors.New("配置未加载或salt字段为空")
	}

	encryptedPassword, err := hashPassword(password, cfg.Salt)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	if id > 0 {
		if err := tx.First(u, id).Error; err != nil {
			return nil, errors.New("用户不存在：" + err.Error())
		}

		if name != u.Name {
			var dupCount int64
			if err := tx.Model(User{}).Where("name = ? AND id != ?", name, id).Count(&dupCount).Error; err != nil {
				return nil, errors.New("检查用户名失败：" + err.Error())
			}
			if dupCount > 0 {
				return nil, errors.New("用户名已存在")
			}
		}

		u.Name = name
		u.Password = encryptedPassword
		u.UpdatedAt = time.Now()

		if err := tx.Save(u).Error; err != nil {
			return nil, errors.New("更新用户失败：" + err.Error())
		}
	} else {
		var count int64
		if err := tx.Model(User{}).Where("name = ?", name).Count(&count).Error; err != nil {
			return nil, errors.New("检查用户名失败：" + err.Error())
		}
		if count > 0 {
			return nil, errors.New("用户名已存在")
		}

		*u = User{
			Name:      name,
			Password:  encryptedPassword,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := tx.Create(u).Error; err != nil {
			return nil, errors.New("创建用户失败：" + err.Error())
		}
	}

	return u, nil
}

func hashPassword(rawPassword, salt string) (string, error) {
	salted := rawPassword + salt
	hash, err := bcrypt.GenerateFromPassword([]byte(salted), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func isMD5Hash(s string) bool {
	if len(s) != 32 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func verifyMD5Password(password, salt, storedHash string) bool {
	data := []byte(password + salt)
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:]) == storedHash
}

func verifyPassword(password, salt, storedHash string) (bool, string) {
	if isMD5Hash(storedHash) {
		if verifyMD5Password(password, salt, storedHash) {
			newHash, err := hashPassword(password, salt)
			if err != nil {
				return true, ""
			}
			return true, newHash
		}
		return false, ""
	}

	err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password+salt))
	return err == nil, ""
}

func validatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("密码长度不能少于8个字符")
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasDigit = true
		case strings.ContainsRune("!@#$%^&*()-_=+[]{}|;:,.<>?/~`", c):
			hasSpecial = true
		}
	}

	types := 0
	for _, b := range []bool{hasUpper, hasLower, hasDigit, hasSpecial} {
		if b {
			types++
		}
	}
	if types < 3 {
		return errors.New("密码需包含大写字母、小写字母、数字、特殊字符中至少三种")
	}

	return nil
}

func (u *User) DeleteUserByID(tx *gorm.DB, userID uint) error {
	user := User{ID: userID}
	result := tx.Delete(&user)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (u *User) GetUserByID(tx *gorm.DB, userID uint) (*User, error) {
	var user User
	if err := tx.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("获取用户失败: %w", err)
	}
	return &user, nil
}

func GetActiveAdminCount(tx *gorm.DB) (int64, error) {
	var count int64
	if err := tx.Model(&User{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

type JwtCustomClaims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

type LoginResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"`
	UserID       uint   `json:"user_id"`
	Username     string `json:"username"`
}

func LoginUserByAccount(tx *gorm.DB, name, password, ip string) (*LoginResponse, error) {
	if name == "" || password == "" {
		return nil, errors.New("用户名和密码不能为空")
	}

	var user User
	if err := tx.Where("name = ?", name).First(&user).Error; err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 检查账户锁定
	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		remaining := time.Until(*user.LockedUntil).Truncate(time.Second)
		return nil, fmt.Errorf("账户已被锁定，请在 %v 后重试", remaining)
	}

	cfg := config.Get()
	if cfg == nil || cfg.Salt == "" {
		return nil, errors.New("配置未加载或salt字段为空")
	}

	ok, newHash := verifyPassword(password, cfg.Salt, user.Password)
	if !ok {
		updates := map[string]interface{}{"failed_attempts": user.FailedAttempts + 1}
		if user.FailedAttempts+1 >= maxFailedAttempts {
			updates["locked_until"] = time.Now().Add(lockoutDuration)
		}
		tx.Model(&user).Updates(updates)
		return nil, errors.New("用户名或密码错误")
	}

	// 合并所有登录成功后的更新
	now := time.Now()
	refreshToken := generateRefreshToken()
	refreshHash := hashRefreshToken(refreshToken)

	combinedUpdates := map[string]interface{}{
		"locked_until":    nil,
		"failed_attempts": 0,
		"last_login_at":   now,
		"last_login_ip":   ip,
		"refresh_token":   refreshHash,
	}
	if newHash != "" {
		combinedUpdates["password"] = newHash
	}
	if err := tx.Model(&user).Updates(combinedUpdates).Error; err != nil {
		log.Printf("登录后更新用户状态失败 (uid=%d): %v", user.ID, err)
	}

	expiresAt := now.Add(time.Hour * 12)
	claims := JwtCustomClaims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			Issuer:    "cloudsx",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	if cfg.JWTSecret == "" {
		return nil, errors.New("配置未加载或jwtSecret字段为空")
	}

	tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return nil, fmt.Errorf("生成JWT失败: %w", err)
	}

	return &LoginResponse{
		Token:        tokenString,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt.Unix(),
		UserID:       user.ID,
		Username:     user.Name,
	}, nil
}

func ChangePassword(tx *gorm.DB, userID uint, oldPassword, newPassword string) error {
	if oldPassword == "" || newPassword == "" {
		return errors.New("新旧密码不能为空")
	}

	if err := validatePasswordStrength(newPassword); err != nil {
		return err
	}

	var user User
	if err := tx.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}

	cfg := config.Get()
	if cfg == nil || cfg.Salt == "" {
		return errors.New("配置未加载或salt字段为空")
	}

	ok, _ := verifyPassword(oldPassword, cfg.Salt, user.Password)
	if !ok {
		return errors.New("旧密码不正确")
	}

	newHash, err := hashPassword(newPassword, cfg.Salt)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 同时清除 refresh token（防止旧 token 在改密码后仍可用）
	return tx.Model(&user).Updates(map[string]interface{}{
		"password":      newHash,
		"refresh_token": "",
	}).Error
}

// ========== Refresh Token ==========

func generateRefreshToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Printf("生成 refresh token 失败: %v", err)
		// 用时间戳作为后备
		ts := time.Now().UnixNano()
		for i := 0; i < 32; i++ {
			b[i] = byte(ts >> (i % 8))
		}
	}
	return hex.EncodeToString(b)
}

func hashRefreshToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

func RefreshAccessToken(tx *gorm.DB, refreshToken string) (*LoginResponse, error) {
	if refreshToken == "" {
		return nil, errors.New("refresh token 不能为空")
	}

	hash := hashRefreshToken(refreshToken)

	var user User
	if err := tx.Where("refresh_token = ?", hash).First(&user).Error; err != nil {
		return nil, errors.New("无效的 refresh token")
	}

	// 检查账户锁定（与登录一致）
	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		return nil, errors.New("账户已被锁定")
	}

	newRefresh := generateRefreshToken()
	newHash := hashRefreshToken(newRefresh)

	cfg := config.Get()
	if cfg == nil || cfg.JWTSecret == "" {
		return nil, errors.New("配置未加载或jwtSecret字段为空")
	}

	now := time.Now()
	expiresAt := now.Add(time.Hour * 12)
	claims := JwtCustomClaims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			Issuer:    "cloudsx",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return nil, fmt.Errorf("生成JWT失败: %w", err)
	}

	result := tx.Model(&User{}).Where("id = ? AND refresh_token = ?", user.ID, hash).Update("refresh_token", newHash)
	if result.Error != nil {
		return nil, fmt.Errorf("刷新令牌失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, errors.New("refresh token 已被使用")
	}

	return &LoginResponse{
		Token:        tokenString,
		RefreshToken: newRefresh,
		ExpiresAt:    expiresAt.Unix(),
		UserID:       user.ID,
		Username:     user.Name,
	}, nil
}

// ========== JWT 黑名单（带 TTL 自动清理） ==========

type blacklistEntry struct {
	expiry time.Time
}

var tokenBlacklist sync.Map
var cleanupOnce sync.Once

// StartBlacklistCleanup 启动黑名单后台清理协程
func StartBlacklistCleanup() {
	cleanupOnce.Do(func() {
		go func() {
			for {
				time.Sleep(10 * time.Minute)
				now := time.Now()
				tokenBlacklist.Range(func(key, value interface{}) bool {
					entry, ok := value.(blacklistEntry)
					if ok && now.After(entry.expiry) {
						tokenBlacklist.Delete(key)
					}
					return true
				})
			}
		}()
	})
}

func LogoutUser(tokenString string) error {
	if tokenString == "" {
		return errors.New("无效的token")
	}

	// 已在黑名单中则不重复添加
	if _, exists := tokenBlacklist.Load(tokenString); exists {
		return nil
	}

	claims, err := VerifyToken(tokenString)
	expiry := time.Now().Add(12 * time.Hour)
	if err == nil && claims != nil {
		expiry = time.Unix(claims.ExpiresAt.Unix(), 0)
	}

	tokenBlacklist.Store(tokenString, blacklistEntry{expiry: expiry})
	return nil
}

func VerifyToken(tokenString string) (*JwtCustomClaims, error) {
	if _, blacklisted := tokenBlacklist.Load(tokenString); blacklisted {
		return nil, errors.New("已登出的token")
	}

	token, err := jwt.ParseWithClaims(tokenString, &JwtCustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		cfg := config.Get()
		if cfg == nil || cfg.JWTSecret == "" {
			return nil, errors.New("配置未加载或jwtSecret字段为空")
		}
		return []byte(cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("token验证失败: %w", err)
	}

	if claims, ok := token.Claims.(*JwtCustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("无效的token")
}

func (u *User) GetUserByToken(tx *gorm.DB, tokenString string) (*User, error) {
	claims, err := VerifyToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("token无效或已过期: %w", err)
	}

	user, err := u.GetUserByID(tx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("根据Token中的用户ID查询失败: %w", err)
	}

	return user, nil
}

type UserListResult struct {
	Total int    `json:"total"`
	List  []User `json:"list"`
}

func GetUserList(tx *gorm.DB, offset, limit int, name string) (*UserListResult, error) {
	if offset < 0 {
		offset = 0
	}

	if limit <= 0 {
		limit = 30
	}

	query := tx.Model(&User{})

	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var users []User
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, err
	}

	return &UserListResult{
		Total: int(total),
		List:  users,
	}, nil
}

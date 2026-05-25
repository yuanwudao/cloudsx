package models

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/nabin13862715183/cloudsx/config"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ErrCredentialNotFound 凭证不存在错误
var ErrCredentialNotFound = errors.New("凭证不存在")

// DatabaseType 数据库类型枚举
type DatabaseType string

const (
	MySQL      DatabaseType = "mysql"
	PostgreSQL DatabaseType = "postgres"
	SQLite     DatabaseType = "sqlite3"
)

// Validate 验证数据库类型是否合法
func (dt DatabaseType) Validate() error {
	switch dt {
	case MySQL, PostgreSQL, SQLite:
		return nil
	default:
		return errors.New("不支持的数据库类型")
	}
}

// DefaultPort 返回数据库类型的默认端口
func (dt DatabaseType) DefaultPort() int {
	switch dt {
	case MySQL:
		return 3306
	case PostgreSQL:
		return 5432
	default:
		return 0
	}
}

// DBConfig 数据库配置参数
type DBConfig struct {
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	DBName   string `json:"dbname,omitempty"`
	SSLMode  string `json:"sslmode,omitempty"`
	Charset  string `json:"charset,omitempty"`
}

const encryptionPrefix = "enc:"

// getEncryptionKey 从配置的 Salt 派生 AES-256 密钥
func getEncryptionKey() []byte {
	h := sha256.Sum256([]byte(config.Get().Salt))
	return h[:]
}

// encryptDBPassword 加密密码（AES-256-GCM）
func encryptDBPassword(plaintext string) (string, error) {
	key := getEncryptionKey()
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("创建加密器失败: %v", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建GCM失败: %v", err)
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("生成nonce失败: %v", err)
	}

	encrypted := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return encryptionPrefix + base64.StdEncoding.EncodeToString(encrypted), nil
}

// decryptDBPassword 解密密码
func decryptDBPassword(encrypted string) (string, error) {
	if !strings.HasPrefix(encrypted, encryptionPrefix) {
		return encrypted, nil
	}

	data, err := base64.StdEncoding.DecodeString(encrypted[len(encryptionPrefix):])
	if err != nil {
		return "", fmt.Errorf("base64解码失败: %v", err)
	}

	key := getEncryptionKey()
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("创建解密器失败: %v", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建GCM失败: %v", err)
	}

	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("加密数据长度不足")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("解密失败: %v", err)
	}

	return string(plaintext), nil
}

// DBCredential 数据库凭证模型
type DBCredential struct {
	ID         uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name       string         `gorm:"not null" json:"name"`
	Type       DatabaseType   `gorm:"not null" json:"type"`
	Config     DBConfig       `gorm:"-" json:"config"`
	ConfigJSON string         `gorm:"column:config;not null" json:"-"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeSave 在保存前加密密码并序列化配置
func (dc *DBCredential) BeforeSave(tx *gorm.DB) error {
	configCopy := dc.Config
	if configCopy.Password != "" {
		encrypted, err := encryptDBPassword(configCopy.Password)
		if err != nil {
			return fmt.Errorf("加密密码失败: %v", err)
		}
		configCopy.Password = encrypted
	}

	configJSON, err := json.Marshal(configCopy)
	if err != nil {
		return fmt.Errorf("序列化数据库配置失败: %v", err)
	}
	dc.ConfigJSON = string(configJSON)
	return nil
}

// AfterFind 在查询后反序列化配置并解密密码
func (dc *DBCredential) AfterFind(tx *gorm.DB) error {
	if dc.ConfigJSON == "" {
		return nil
	}

	var config DBConfig
	if err := json.Unmarshal([]byte(dc.ConfigJSON), &config); err != nil {
		return fmt.Errorf("反序列化数据库配置失败: %v", err)
	}

	if config.Password != "" {
		decrypted, err := decryptDBPassword(config.Password)
		if err != nil {
			log.Printf("警告: 解密数据库凭证密码失败 (id=%d): %v", dc.ID, err)
		} else {
			config.Password = decrypted
		}
	}

	dc.Config = config
	return nil
}

// DBCredentialView 数据库凭证视图模型
type DBCredentialView struct {
	ID        uint         `json:"id"`
	Name      string       `json:"name"`
	Type      DatabaseType `json:"type"`
	Config    DBConfig     `json:"config"`
	CreatedAt string       `json:"created_at"`
	UpdatedAt string       `json:"updated_at"`
}

// DBCredentialListResult 数据库凭证列表结果
type DBCredentialListResult struct {
	Total int64               `json:"total"`
	List  []*DBCredentialView `json:"list"`
}

// DBCredentialModel 数据库凭证模型操作
type DBCredentialModel struct {
	db *gorm.DB
}

// NewDBCredentialModel 创建数据库凭证模型实例
func NewDBCredentialModel(db *gorm.DB) *DBCredentialModel {
	return &DBCredentialModel{db: db}
}

// convertToView 将DBCredential转换为DBCredentialView
func convertToView(credential *DBCredential) *DBCredentialView {
	return &DBCredentialView{
		ID:        credential.ID,
		Name:      credential.Name,
		Type:      credential.Type,
		Config:    credential.Config,
		CreatedAt: credential.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: credential.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// Create 创建数据库凭证
func (m *DBCredentialModel) Create(credential *DBCredential) error {
	if err := credential.Type.Validate(); err != nil {
		return err
	}

	var count int64
	if err := m.db.Model(&DBCredential{}).Where("name = ?", credential.Name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("凭证名称已存在")
	}

	return m.db.Create(credential).Error
}

// GetByID 根据ID获取数据库凭证
func (m *DBCredentialModel) GetByID(id uint) (*DBCredential, error) {
	var credential DBCredential
	result := m.db.First(&credential, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrCredentialNotFound
		}
		return nil, result.Error
	}
	return &credential, nil
}

// List 获取所有数据库凭证，支持分页和筛选
func (m *DBCredentialModel) List(offset, limit int, nameFilter, typeFilter string) (*DBCredentialListResult, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 30
	}

	query := m.db.Model(&DBCredential{})
	if nameFilter != "" {
		query = query.Where("name LIKE ?", "%"+nameFilter+"%")
	}
	if typeFilter != "" {
		query = query.Where("type = ?", typeFilter)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var credentials []*DBCredential
	result := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&credentials)
	if result.Error != nil {
		return nil, result.Error
	}

	viewList := make([]*DBCredentialView, len(credentials))
	for i, cred := range credentials {
		viewList[i] = convertToView(cred)
	}

	return &DBCredentialListResult{
		Total: total,
		List:  viewList,
	}, nil
}

// Update 更新数据库凭证
func (m *DBCredentialModel) Update(credential *DBCredential) error {
	var count int64
	if err := m.db.Model(&DBCredential{}).Where("name = ? AND id != ?", credential.Name, credential.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("凭证名称已存在")
	}

	return m.db.Save(credential).Error
}

// Delete 删除数据库凭证
func (m *DBCredentialModel) Delete(id uint) error {
	return m.db.Delete(&DBCredential{}, id).Error
}

// TestConnection 测试数据库连接
func (dc *DBCredential) TestConnection() (bool, error) {
	var db *gorm.DB
	var err error

	switch dc.Type {
	case MySQL:
		charset := dc.Config.Charset
		if charset == "" {
			charset = "utf8mb4"
		}
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True",
			dc.Config.Username, dc.Config.Password, dc.Config.Host, dc.Config.Port,
			dc.Config.DBName, charset)
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	case PostgreSQL:
		sslMode := dc.Config.SSLMode
		if sslMode == "" {
			sslMode = "disable"
		}
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			dc.Config.Host, dc.Config.Port, dc.Config.Username, dc.Config.Password,
			dc.Config.DBName, sslMode)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	case SQLite:
		db, err = gorm.Open(sqlite.Open(dc.Config.DBName), &gorm.Config{})

	default:
		return false, fmt.Errorf("不支持的数据库类型: %s", dc.Type)
	}

	if err != nil {
		return false, fmt.Errorf("创建数据库连接失败: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return false, fmt.Errorf("获取SQL数据库对象失败: %v", err)
	}
	defer sqlDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return false, fmt.Errorf("连接测试失败: %v", err)
	}

	return true, nil
}

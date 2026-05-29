package models

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/nabin13862715183/cloudsx/config"

	mysqldrv "github.com/go-sql-driver/mysql"

	"github.com/glebarez/sqlite"
	"github.com/godoes/gorm-oracle"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/clickhouse"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrCredentialNotFound 凭证不存在错误
var ErrCredentialNotFound = errors.New("凭证不存在")

// ErrCredentialNameExists 凭证名称已存在错误
var ErrCredentialNameExists = errors.New("凭证名称已存在")

// DatabaseType 数据库类型枚举
type DatabaseType string

const (
	MySQL      DatabaseType = "mysql"
	PostgreSQL DatabaseType = "postgres"
	SQLite     DatabaseType = "sqlite3"
	SQLServer  DatabaseType = "sqlserver"
	ClickHouse DatabaseType = "clickhouse"
	Oracle     DatabaseType = "oracle"
	Redis      DatabaseType = "redis"
)

// Validate 验证数据库类型是否合法
func (dt DatabaseType) Validate() error {
	switch dt {
	case MySQL, PostgreSQL, SQLite, SQLServer, ClickHouse, Oracle, Redis:
		return nil
	default:
		return errors.New("不支持的数据库类型")
	}
}

// validMySQLCharsets MySQL支持的常用字符集
var validMySQLCharsets = map[string]bool{
	"utf8": true, "utf8mb4": true, "latin1": true, "gbk": true,
	"gb2312": true, "big5": true, "utf16": true, "utf32": true,
	"ascii": true, "tis620": true, "ujis": true, "sjis": true,
	"hebrew": true, "euckr": true, "koi8u": true, "greek": true,
	"cp1250": true, "keybcs2": true, "macce": true, "macroman": true,
}

// ValidateMySQLCharset 验证MySQL字符集是否合法
func ValidateMySQLCharset(charset string) error {
	if charset != "" && !validMySQLCharsets[charset] {
		return fmt.Errorf("不支持的MySQL字符集: %s", charset)
	}
	return nil
}

// validPostgresSSLModes PostgreSQL SSL模式白名单
var validPostgresSSLModes = map[string]bool{
	"disable": true, "allow": true, "prefer": true,
	"require": true, "verify-ca": true, "verify-full": true,
}

// ValidatePostgresSSLMode 验证PostgreSQL SSL模式是否合法
func ValidatePostgresSSLMode(mode string) error {
	if mode != "" && !validPostgresSSLModes[mode] {
		return fmt.Errorf("不支持的PostgreSQL SSL模式: %s", mode)
	}
	return nil
}

// DefaultPort 返回数据库类型的默认端口
func (dt DatabaseType) DefaultPort() int {
	switch dt {
	case MySQL:
		return 3306
	case PostgreSQL:
		return 5432
	case SQLServer:
		return 1433
	case ClickHouse:
		return 8123
	case Oracle:
		return 1521
	case Redis:
		return 6379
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

// isEncryptedPassword 判断字符串是否为有效的加密密码（前缀+合法base64+最小长度）
func IsEncryptedPassword(s string) bool {
	if !strings.HasPrefix(s, encryptionPrefix) {
		return false
	}
	data, err := base64.StdEncoding.DecodeString(s[len(encryptionPrefix):])
	if err != nil {
		return false
	}
	// AES-256-GCM: nonce(12) + ciphertext + tag(16) ≥ 28 字节
	return len(data) >= 28
}

// getEncryptionKey 返回 AES-256 加密密钥，优先使用独立的 EncryptionKey，兼容旧的 Salt 派生方式
func getEncryptionKey() ([]byte, error) {
	cfg := config.Get()
	if cfg == nil {
		return nil, errors.New("配置未初始化，加密密钥不可用")
	}
	if cfg.EncryptionKey != "" {
		key, err := hex.DecodeString(cfg.EncryptionKey)
		if err == nil && len(key) == 32 {
			return key, nil
		}
	}
	if cfg.Salt == "" {
		return nil, errors.New("Salt 未配置，无法派生加密密钥")
	}
	h := sha256.Sum256([]byte(cfg.Salt))
	return h[:], nil
}

// escapeDSNUser 对DSN中的用户名/密码进行转义，防止@和:等特殊字符破坏DSN结构
func EscapeDSNUser(s string) string {
	return url.PathEscape(s)
}

// encryptDBPassword 加密密码（AES-256-GCM）
func EncryptDBPassword(plaintext string) (string, error) {
	key, err := getEncryptionKey()
	if err != nil {
		return "", fmt.Errorf("获取加密密钥失败: %w", err)
	}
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
func DecryptDBPassword(encrypted string) (string, error) {
	if !IsEncryptedPassword(encrypted) {
		return encrypted, nil
	}

	data, err := base64.StdEncoding.DecodeString(encrypted[len(encryptionPrefix):])
	if err != nil {
		return "", fmt.Errorf("base64解码失败: %v", err)
	}

	key, err := getEncryptionKey()
	if err != nil {
		return "", fmt.Errorf("获取加密密钥失败: %w", err)
	}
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
	ID             uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name           string         `gorm:"not null" json:"name"`
	Type           DatabaseType   `gorm:"not null" json:"type"`
	Config         DBConfig       `gorm:"-" json:"config"`
	ConfigJSON     string         `gorm:"column:config;not null" json:"-"`
	Remark         string         `gorm:"type:varchar(500);default:''" json:"remark"`
	LastTestAt     *time.Time     `json:"last_test_at"`
	LastTestStatus string         `gorm:"type:varchar(20);default:''" json:"last_test_status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeSave 在保存前加密密码并序列化配置
func (dc *DBCredential) BeforeSave(tx *gorm.DB) error {
	configCopy := dc.Config
	if configCopy.Password != "" && !IsEncryptedPassword(configCopy.Password) {
		encrypted, err := EncryptDBPassword(configCopy.Password)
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
		decrypted, err := DecryptDBPassword(config.Password)
		if err != nil {
			log.Printf("警告: 解密数据库凭证密码失败 (id=%d), 可能需要重新输入密码: %v", dc.ID, err)
			config.Password = "" // 清空无法解密的密文，防止后续误用
		} else {
			config.Password = decrypted
		}
	}

	dc.Config = config
	return nil
}

// DBCredentialView 数据库凭证视图模型
type DBCredentialView struct {
	ID             uint         `json:"id"`
	Name           string       `json:"name"`
	Type           DatabaseType `json:"type"`
	Config         DBConfig     `json:"config"`
	Remark         string       `json:"remark"`
	LastTestAt     string       `json:"last_test_at"`
	LastTestStatus string       `json:"last_test_status"`
	CreatedAt      string       `json:"created_at"`
	UpdatedAt      string       `json:"updated_at"`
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

// isSQLiteFile 验证文件是否为有效SQLite数据库，防止通过备份接口读取任意文件
func isSQLiteFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	magic := make([]byte, 16)
	n, err := f.Read(magic)
	return err == nil && n == 16 && string(magic) == "SQLite format 3\x00"
}

// isValidTableName 校验表名只含安全字符，防止动态SQL注入
func IsValidTableName(name string) bool {
	if name == "" {
		return false
	}
	for _, ch := range name {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '-' || ch == '$' || ch == '#') {
			return false
		}
	}
	return true
}

// escapeLike 转义LIKE查询中的通配符
func EscapeLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}

// ConvertToView 将DBCredential转换为DBCredentialView
func ConvertToView(credential *DBCredential) *DBCredentialView {
	config := credential.Config
	if config.Password != "" {
		config.Password = "***"
	}
	view := &DBCredentialView{
		ID:             credential.ID,
		Name:           credential.Name,
		Type:           credential.Type,
		Config:         config,
		Remark:         credential.Remark,
		LastTestStatus: credential.LastTestStatus,
		CreatedAt:      credential.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:      credential.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
	if credential.LastTestAt != nil {
		view.LastTestAt = credential.LastTestAt.Format("2006-01-02 15:04:05")
	}
	return view
}

// Create 创建数据库凭证
func (m *DBCredentialModel) Create(credential *DBCredential) error {
	if err := credential.Type.Validate(); err != nil {
		return err
	}

	return m.db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&DBCredential{}).Where("name = ?", credential.Name).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrCredentialNameExists
		}
		return tx.Create(credential).Error
	})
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
		limit = 15
	}

	query := m.db.Model(&DBCredential{})
	if nameFilter != "" {
		query = query.Where("name LIKE ? ESCAPE '\\'", "%"+EscapeLike(nameFilter)+"%")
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
		viewList[i] = ConvertToView(cred)
	}

	return &DBCredentialListResult{
		Total: total,
		List:  viewList,
	}, nil
}

// Update 更新数据库凭证
func (m *DBCredentialModel) Update(credential *DBCredential) error {
	return m.db.Transaction(func(tx *gorm.DB) error {
		var existing DBCredential
		if err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).First(&existing, credential.ID).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&DBCredential{}).Where("name = ? AND id != ?", credential.Name, credential.ID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrCredentialNameExists
		}
		return tx.Save(credential).Error
	})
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
		if err := ValidateMySQLCharset(charset); err != nil {
			return false, err
		}
		cfg := &mysqldrv.Config{
			User:   dc.Config.Username,
			Passwd: dc.Config.Password,
			Net:    "tcp",
			Addr:   fmt.Sprintf("%s:%d", dc.Config.Host, dc.Config.Port),
			DBName: dc.Config.DBName,
			Params: map[string]string{"charset": charset, "parseTime": "True"},
		}
		db, err = gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{})

	case PostgreSQL:
		sslMode := dc.Config.SSLMode
		if sslMode == "" {
			sslMode = "disable"
		}
		if err := ValidatePostgresSSLMode(sslMode); err != nil {
			return false, err
		}
		dsn := fmt.Sprintf("postgresql://%s:%s@%s:%d/%s?sslmode=%s",
			EscapeDSNUser(dc.Config.Username), EscapeDSNUser(dc.Config.Password), dc.Config.Host, dc.Config.Port,
			EscapeDSNUser(dc.Config.DBName), sslMode)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	case SQLite:
		if !isSQLiteFile(dc.Config.DBName) {
			return false, fmt.Errorf("不是有效的SQLite数据库文件: %s", dc.Config.DBName)
		}
		db, err = gorm.Open(sqlite.Open(dc.Config.DBName), &gorm.Config{})

	case SQLServer:
		dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s",
			EscapeDSNUser(dc.Config.Username), EscapeDSNUser(dc.Config.Password), dc.Config.Host, dc.Config.Port,
			EscapeDSNUser(dc.Config.DBName))
		db, err = gorm.Open(sqlserver.Open(dsn), &gorm.Config{})

	case ClickHouse:
		dsn := fmt.Sprintf("clickhouse://%s:%s@%s:%d/%s",
			EscapeDSNUser(dc.Config.Username), EscapeDSNUser(dc.Config.Password), dc.Config.Host, dc.Config.Port,
			EscapeDSNUser(dc.Config.DBName))
		db, err = gorm.Open(clickhouse.Open(dsn), &gorm.Config{})

	case Oracle:
		dsn := fmt.Sprintf("oracle://%s:%s@%s:%d/%s",
			EscapeDSNUser(dc.Config.Username), EscapeDSNUser(dc.Config.Password), dc.Config.Host, dc.Config.Port,
			EscapeDSNUser(dc.Config.DBName))
		db, err = gorm.Open(oracle.Open(dsn), &gorm.Config{})

	case Redis:
		redisDB := 0
		if dc.Config.DBName != "" {
			if n, err := strconv.Atoi(dc.Config.DBName); err == nil && n >= 0 {
				redisDB = n
			}
		}
		client := redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%s:%d", dc.Config.Host, dc.Config.Port),
			Password: dc.Config.Password,
			DB:       redisDB,
		})
		defer client.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Ping(ctx).Err(); err != nil {
			return false, fmt.Errorf("连接测试失败: %v", err)
		}
		return true, nil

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

// sanitizeOutput 清理备份工具输出中的密码，防止泄露到日志
func SanitizeOutput(output, password string) string {
	if password == "" {
		return output
	}
	return strings.ReplaceAll(output, password, "***")
}

// formatSQLValue formats a Go value for SQL INSERT statements.
// hexStyle: "mysql" → X'...', "sqlserver" → 0x..., "oracle" → HEXTORAW('...')
func FormatSQLValue(v any, hexStyle string) string {
	if v == nil {
		return "NULL"
	}
	switch val := v.(type) {
	case time.Time:
		return "'" + val.Format("2006-01-02 15:04:05") + "'"
	case []byte:
		hex := fmt.Sprintf("%x", val)
		switch hexStyle {
		case "sqlserver":
			return "0x" + hex
		case "oracle":
			return "HEXTORAW('" + hex + "')"
		default:
			return "X'" + hex + "'"
		}
	case string:
		// Note: MySQL with NO_BACKSLASH_ESCAPES=off treats \ as escape char;
		// backslash-containing values may need escaping for MySQL backup accuracy.
		return "'" + strings.ReplaceAll(val, "'", "''") + "'"
	case bool:
		if val {
			return "1"
		}
		return "0"
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%v", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%v", val)
	case float32, float64:
		return fmt.Sprintf("%v", val)
	default:
		return "NULL"
	}
}

// dumpTableData 读取表数据并写入INSERT语句（SQL Server/Oracle共享）
func (dc *DBCredential) dumpTableData(ctx context.Context, db *gorm.DB, w io.Writer, table, quoteLeft, quoteRight, hexStyle string) error {
	dataRows, err := db.WithContext(ctx).Raw(fmt.Sprintf("SELECT * FROM %s%s%s", quoteLeft, table, quoteRight)).Rows()
	if err != nil {
		fmt.Fprintf(w, "-- 读取数据失败: %v\n\n", err)
		return nil
	}
	defer dataRows.Close()

	colNames, err := dataRows.Columns()
	if err != nil {
		return fmt.Errorf("获取列名失败 (表=%s): %w", table, err)
	}

	vals := make([]any, len(colNames))
	ptrs := make([]any, len(colNames))
	for i := range vals {
		ptrs[i] = &vals[i]
	}

	quotedCols := make([]string, len(colNames))
	for i, c := range colNames {
		quotedCols[i] = quoteLeft + c + quoteRight
	}

	rowCount := 0
	for dataRows.Next() {
		rowCount++
		if rowCount%10000 == 0 {
			select {
			case <-ctx.Done():
				return fmt.Errorf("备份超时")
			default:
			}
		}
		if err := dataRows.Scan(ptrs...); err != nil {
			log.Printf("警告: 扫描行数据失败 (表=%s, 行=%d): %v", table, rowCount, err)
			continue
		}
		colValues := make([]string, len(colNames))
		for i, v := range vals {
			colValues[i] = FormatSQLValue(v, hexStyle)
		}
		fmt.Fprintf(w, "INSERT INTO %s%s%s (%s) VALUES (%s);\n",
			quoteLeft, table, quoteRight,
			strings.Join(quotedCols, ", "),
			strings.Join(colValues, ", "),
		)
	}
	if err := dataRows.Err(); err != nil {
		return fmt.Errorf("读取表数据失败 (表=%s): %w", table, err)
	}

	fmt.Fprintln(w)
	return nil
}

// Backup 备份数据库，返回临时文件路径和文件名
func (dc *DBCredential) Backup(tmpDir string) (filePath string, fileName string, err error) {
	timestamp := time.Now().Format("20060102_150405")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	switch dc.Type {
	case MySQL:
		return dc.backupMySQL(ctx, tmpDir, timestamp)
	case PostgreSQL:
		return dc.backupPostgres(ctx, tmpDir, timestamp)
	case SQLite:
		return dc.backupSQLite(ctx, tmpDir, timestamp)
	case SQLServer:
		return dc.backupSQLServer(ctx, tmpDir, timestamp)
	case ClickHouse:
		return dc.backupClickHouse(ctx, tmpDir, timestamp)
	case Oracle:
		return dc.backupOracle(ctx, tmpDir, timestamp)
	case Redis:
		return dc.backupRedis(ctx, tmpDir, timestamp)
	default:
		return "", "", fmt.Errorf("不支持的数据库类型: %s", dc.Type)
	}
}

func (dc *DBCredential) backupMySQL(ctx context.Context, tmpDir, timestamp string) (string, string, error) {
	safeName := filepath.Base(dc.Config.DBName)
	fileName := fmt.Sprintf("%s_%s.sql", safeName, timestamp)
	filePath := filepath.Join(tmpDir, fileName)

	args := []string{
		"-h", dc.Config.Host,
		"-P", fmt.Sprintf("%d", dc.Config.Port),
		"-u", dc.Config.Username,
		"--single-transaction",
		"--routines",
		"--triggers",
		"--result-file=" + filePath,
		"--",
		dc.Config.DBName,
	}

	cmd := exec.CommandContext(ctx, "mysqldump", args...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	if dc.Config.Password != "" {
		cmd.Env = append(cmd.Env, "MYSQL_PWD="+dc.Config.Password)
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		if rmErr := os.Remove(filePath); rmErr != nil {
			log.Printf("警告: 清理mysqldump残留文件失败: %v", rmErr)
		}
		log.Printf("mysqldump备份失败 (db=%s, host=%s): %s", dc.Config.DBName, dc.Config.Host, SanitizeOutput(string(output), dc.Config.Password))
		return "", "", fmt.Errorf("mysqldump备份失败: %w", err)
	}

	return filePath, fileName, nil
}

func (dc *DBCredential) backupPostgres(ctx context.Context, tmpDir, timestamp string) (string, string, error) {
	safeName := filepath.Base(dc.Config.DBName)
	fileName := fmt.Sprintf("%s_%s.sql", safeName, timestamp)
	filePath := filepath.Join(tmpDir, fileName)

	args := []string{
		"-h", dc.Config.Host,
		"-p", fmt.Sprintf("%d", dc.Config.Port),
		"-U", dc.Config.Username,
		"-d", dc.Config.DBName,
		"-f", filePath,
		"--no-password",
	}

	cmd := exec.CommandContext(ctx, "pg_dump", args...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	if dc.Config.SSLMode != "" {
		cmd.Env = append(cmd.Env, "PGSSLMODE="+dc.Config.SSLMode)
	}
	if dc.Config.Password != "" {
		cmd.Env = append(cmd.Env, "PGPASSWORD="+dc.Config.Password)
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		if rmErr := os.Remove(filePath); rmErr != nil {
			log.Printf("警告: 清理pg_dump残留文件失败: %v", rmErr)
		}
		log.Printf("pg_dump备份失败 (db=%s, host=%s): %s", dc.Config.DBName, dc.Config.Host, SanitizeOutput(string(output), dc.Config.Password))
		return "", "", fmt.Errorf("pg_dump备份失败: %w", err)
	}

	return filePath, fileName, nil
}

func (dc *DBCredential) backupSQLite(ctx context.Context, tmpDir, timestamp string) (string, string, error) {
	srcPath := dc.Config.DBName
	if _, err := os.Stat(srcPath); err != nil {
		return "", "", fmt.Errorf("SQLite文件不存在: %s", srcPath)
	}
	if !isSQLiteFile(srcPath) {
		return "", "", fmt.Errorf("不是有效的SQLite数据库文件")
	}

	db, err := gorm.Open(sqlite.Open(srcPath), &gorm.Config{})
	if err != nil {
		return "", "", fmt.Errorf("打开SQLite失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return "", "", fmt.Errorf("获取底层连接失败: %v", err)
	}
	defer sqlDB.Close()

	if err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE)").Error; err != nil {
		log.Printf("警告: SQLite WAL checkpoint失败: %v", err)
	}

	select {
	case <-ctx.Done():
		return "", "", fmt.Errorf("备份超时")
	default:
	}

	fileName := fmt.Sprintf("sqlite_%s.db", timestamp)
	filePath := filepath.Join(tmpDir, fileName)

	src, err := os.Open(srcPath)
	if err != nil {
		return "", "", fmt.Errorf("打开SQLite文件失败: %v", err)
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return "", "", fmt.Errorf("创建备份文件失败: %v", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		os.Remove(filePath)
		return "", "", fmt.Errorf("复制SQLite文件失败: %v", err)
	}

	return filePath, fileName, nil
}

func (dc *DBCredential) backupSQLServer(ctx context.Context, tmpDir, timestamp string) (string, string, error) {
	safeName := filepath.Base(dc.Config.DBName)
	fileName := fmt.Sprintf("%s_%s.sql", safeName, timestamp)
	filePath := filepath.Join(tmpDir, fileName)

	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s",
		EscapeDSNUser(dc.Config.Username), EscapeDSNUser(dc.Config.Password), dc.Config.Host, dc.Config.Port, EscapeDSNUser(dc.Config.DBName))

	select {
	case <-ctx.Done():
		return "", "", fmt.Errorf("备份超时")
	default:
	}

	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		return "", "", fmt.Errorf("连接SQL Server失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return "", "", fmt.Errorf("获取底层连接失败: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.PingContext(ctx); err != nil {
		return "", "", fmt.Errorf("连接SQL Server超时或失败: %v", err)
	}

	f, err := os.Create(filePath)
	if err != nil {
		return "", "", fmt.Errorf("创建备份文件失败: %v", err)
	}
	defer f.Close()

	fmt.Fprintf(f, "-- SQL Server Backup: %s\n-- Date: %s\n\n", dc.Config.DBName, time.Now().Format("2006-01-02 15:04:05"))

	var tables []struct {
		TableName string
	}
	if err := db.WithContext(ctx).Raw("SELECT TABLE_NAME as TableName FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE='BASE TABLE' AND TABLE_CATALOG=?", dc.Config.DBName).Scan(&tables).Error; err != nil {
		f.Close()
		os.Remove(filePath)
		return "", "", fmt.Errorf("查询表列表失败: %v", err)
	}

	for _, t := range tables {
		select {
		case <-ctx.Done():
			f.Close()
			os.Remove(filePath)
			return "", "", fmt.Errorf("备份超时")
		default:
		}

		table := t.TableName
		if !IsValidTableName(table) {
			fmt.Fprintf(f, "-- 跳过非法表名: %s\n\n", table)
			continue
		}
		fmt.Fprintf(f, "-- Table: %s\n", table)

		var cols []struct {
			ColumnName       string
			DataType         string
			MaxLength        *int
			NumericPrecision *int
			NumericScale     *int
			IsNullable       string
		}
		if err := db.WithContext(ctx).Raw("SELECT COLUMN_NAME as ColumnName, DATA_TYPE as DataType, CHARACTER_MAXIMUM_LENGTH as MaxLength, NUMERIC_PRECISION as NumericPrecision, NUMERIC_SCALE as NumericScale, IS_NULLABLE as IsNullable FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME=? AND TABLE_CATALOG=? ORDER BY ORDINAL_POSITION", table, dc.Config.DBName).Scan(&cols).Error; err != nil {
			f.Close()
			os.Remove(filePath)
			return "", "", fmt.Errorf("查询列信息失败 (表=%s): %w", table, err)
		}

		fmt.Fprintf(f, "IF OBJECT_ID('[%s]', 'U') IS NOT NULL DROP TABLE [%s];\n", table, table)
		colDefs := make([]string, len(cols))
		for i, col := range cols {
			typeStr := col.DataType
			switch col.DataType {
			case "decimal", "numeric":
				if col.NumericPrecision != nil {
					if col.NumericScale != nil && *col.NumericScale > 0 {
						typeStr = fmt.Sprintf("%s(%d,%d)", col.DataType, *col.NumericPrecision, *col.NumericScale)
					} else {
						typeStr = fmt.Sprintf("%s(%d)", col.DataType, *col.NumericPrecision)
					}
				}
			case "varchar", "nvarchar", "char", "nchar", "varbinary", "binary":
				if col.MaxLength != nil {
					if *col.MaxLength == -1 {
						typeStr += "(MAX)"
					} else {
						typeStr += fmt.Sprintf("(%d)", *col.MaxLength)
					}
				}
			case "float", "real":
				if col.NumericPrecision != nil {
					typeStr = fmt.Sprintf("%s(%d)", col.DataType, *col.NumericPrecision)
				}
			}
			colDefs[i] = fmt.Sprintf("[%s] %s", strings.ReplaceAll(col.ColumnName, "]", "]]"), typeStr)
			if col.IsNullable == "NO" {
				colDefs[i] += " NOT NULL"
			}
		}
		fmt.Fprintf(f, "CREATE TABLE [%s] (\n  %s\n);\n\n", table, strings.Join(colDefs, ",\n  "))

		if err := dc.dumpTableData(ctx, db, f, table, "[", "]", "sqlserver"); err != nil {
			f.Close()
			os.Remove(filePath)
			return "", "", err
		}
	}

	return filePath, fileName, nil
}

func (dc *DBCredential) backupClickHouse(ctx context.Context, tmpDir, timestamp string) (string, string, error) {
	safeName := filepath.Base(dc.Config.DBName)
	fileName := fmt.Sprintf("%s_%s.sql", safeName, timestamp)
	filePath := filepath.Join(tmpDir, fileName)

	f, err := os.Create(filePath)
	if err != nil {
		return "", "", fmt.Errorf("创建备份文件失败: %v", err)
	}
	defer f.Close()

	args := []string{
		"--host", dc.Config.Host,
		"--port", fmt.Sprintf("%d", dc.Config.Port),
		"--user", dc.Config.Username,
		"--database", dc.Config.DBName,
		"--dump",
	}

	cmd := exec.CommandContext(ctx, "clickhouse-client", args...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	if dc.Config.Password != "" {
		cmd.Env = append(cmd.Env, "CLICKHOUSE_PASSWORD="+dc.Config.Password)
	}
	cmd.Stdout = f
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		f.Close()
		os.Remove(filePath)
		log.Printf("clickhouse-client备份失败 (db=%s, host=%s): %s", dc.Config.DBName, dc.Config.Host, SanitizeOutput(stderr.String(), dc.Config.Password))
		return "", "", fmt.Errorf("clickhouse-client备份失败: %w", err)
	}

	return filePath, fileName, nil
}

func (dc *DBCredential) backupOracle(ctx context.Context, tmpDir, timestamp string) (string, string, error) {
	safeName := filepath.Base(dc.Config.DBName)
	fileName := fmt.Sprintf("%s_%s.sql", safeName, timestamp)
	filePath := filepath.Join(tmpDir, fileName)

	dsn := fmt.Sprintf("oracle://%s:%s@%s:%d/%s",
		EscapeDSNUser(dc.Config.Username), EscapeDSNUser(dc.Config.Password), dc.Config.Host, dc.Config.Port, EscapeDSNUser(dc.Config.DBName))

	db, err := gorm.Open(oracle.Open(dsn), &gorm.Config{})
	if err != nil {
		return "", "", fmt.Errorf("连接Oracle失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return "", "", fmt.Errorf("获取底层连接失败: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.PingContext(ctx); err != nil {
		return "", "", fmt.Errorf("连接Oracle超时或失败: %v", err)
	}

	f, err := os.Create(filePath)
	if err != nil {
		return "", "", fmt.Errorf("创建备份文件失败: %v", err)
	}
	defer f.Close()

	fmt.Fprintf(f, "-- Oracle Backup: %s\n-- Date: %s\n\n", dc.Config.DBName, time.Now().Format("2006-01-02 15:04:05"))

	var tables []string
	rows, err := db.WithContext(ctx).Raw("SELECT table_name FROM user_tables ORDER BY table_name").Rows()
	if err != nil {
		f.Close()
		os.Remove(filePath)
		return "", "", fmt.Errorf("查询表列表失败: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			rows.Close()
			f.Close()
			os.Remove(filePath)
			return "", "", fmt.Errorf("扫描表名失败: %v", err)
		}
		tables = append(tables, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		f.Close()
		os.Remove(filePath)
		return "", "", fmt.Errorf("读取表名列表失败: %w", err)
	}

	for _, table := range tables {
		select {
		case <-ctx.Done():
			f.Close()
			os.Remove(filePath)
			return "", "", fmt.Errorf("备份超时")
		default:
		}

		if !IsValidTableName(table) {
			fmt.Fprintf(f, "-- 跳过非法表名: %s\n\n", table)
			continue
		}
		fmt.Fprintf(f, "-- Table: %s\n", table)

		var cols []struct {
			ColumnName    string
			DataType      string
			DataPrecision *int
			DataScale     *int
			DataLength    *int
			Nullable      string
		}
		if err := db.WithContext(ctx).Raw("SELECT column_name as ColumnName, data_type as DataType, data_precision as DataPrecision, data_scale as DataScale, data_length as DataLength, nullable as Nullable FROM user_tab_columns WHERE table_name = ? ORDER BY column_id", table).Scan(&cols).Error; err != nil {
			f.Close()
			os.Remove(filePath)
			return "", "", fmt.Errorf("查询列信息失败 (表=%s): %w", table, err)
		}

		colDefs := make([]string, len(cols))
		for i, col := range cols {
			typeStr := col.DataType
			switch col.DataType {
			case "VARCHAR2", "VARCHAR", "NVARCHAR2", "CHAR", "NCHAR", "RAW":
				if col.DataLength != nil {
					typeStr = fmt.Sprintf("%s(%d)", col.DataType, *col.DataLength)
				}
			case "NUMBER":
				if col.DataPrecision != nil {
					if col.DataScale != nil && *col.DataScale > 0 {
						typeStr = fmt.Sprintf("NUMBER(%d,%d)", *col.DataPrecision, *col.DataScale)
					} else {
						typeStr = fmt.Sprintf("NUMBER(%d)", *col.DataPrecision)
					}
				}
			case "FLOAT":
				if col.DataPrecision != nil {
					typeStr = fmt.Sprintf("FLOAT(%d)", *col.DataPrecision)
				}
			}
			colDefs[i] = fmt.Sprintf("\"%s\" %s", strings.ReplaceAll(col.ColumnName, "\"", "\"\""), typeStr)
			if col.Nullable == "N" {
				colDefs[i] += " NOT NULL"
			}
		}
		if len(colDefs) > 0 {
			fmt.Fprintf(f, "DROP TABLE \"%s\";\n", table)
			fmt.Fprintf(f, "CREATE TABLE \"%s\" (\n  %s\n);\n\n", table, strings.Join(colDefs, ",\n  "))
		}

		if err := dc.dumpTableData(ctx, db, f, table, "\"", "\"", "oracle"); err != nil {
			f.Close()
			os.Remove(filePath)
			return "", "", err
		}
	}

	return filePath, fileName, nil
}

func (dc *DBCredential) backupRedis(ctx context.Context, tmpDir, timestamp string) (string, string, error) {
	fileName := fmt.Sprintf("redis_%s.rdb", timestamp)
	filePath := filepath.Join(tmpDir, fileName)

	args := []string{
		"-h", dc.Config.Host,
		"-p", fmt.Sprintf("%d", dc.Config.Port),
		"--rdb", filePath,
	}

	cmd := exec.CommandContext(ctx, "redis-cli", args...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	if dc.Config.Password != "" {
		cmd.Env = append(cmd.Env, "REDISCLI_AUTH="+dc.Config.Password)
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		if rmErr := os.Remove(filePath); rmErr != nil {
			log.Printf("警告: 清理redis-cli残留文件失败: %v", rmErr)
		}
		log.Printf("redis-cli备份失败 (host=%s): %s", dc.Config.Host, SanitizeOutput(string(output), dc.Config.Password))
		return "", "", fmt.Errorf("redis-cli备份失败: %w", err)
	}

	if _, err := os.Stat(filePath); err != nil {
		return "", "", fmt.Errorf("RDB文件未生成")
	}

	return filePath, fileName, nil
}

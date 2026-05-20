package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"context"

	"gorm.io/gorm"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"github.com/glebarez/sqlite"
)

// DatabaseType 数据库类型枚举
type DatabaseType string

const (
	MySQL      DatabaseType = "mysql"
	PostgreSQL DatabaseType = "postgres"
	SQLite     DatabaseType = "sqlite3"
	Oracle     DatabaseType = "oracle"
)

// Validate 验证数据库类型是否合法
func (dt DatabaseType) Validate() error {
	switch dt {
	case MySQL, PostgreSQL, SQLite, Oracle:
		return nil
	default:
		return errors.New("不支持的数据库类型")
	}
}

// DBConfig 数据库配置参数
type DBConfig struct {
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	DBName   string `json:"dbname,omitempty"`
	SSLMode  string `json:"sslmode,omitempty"` // PostgreSQL专用
	Charset  string `json:"charset,omitempty"` // MySQL专用
}

// DBCredential 数据库凭证模型
type DBCredential struct {
	ID         uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name       string         `gorm:"not null" json:"name"`         // 凭证名称
	Type       DatabaseType   `gorm:"not null" json:"type"`                  // 数据库类型
	Config     DBConfig       `gorm:"-" json:"config"`                    // 配置（JSON格式存储）
	ConfigJSON string         `gorm:"column:config;not null" json:"-"`  // 配置JSON字符串
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeSave 在保存前将Config转换为JSON
func (dc *DBCredential) BeforeSave(tx *gorm.DB) error {
	configJSON, err := json.Marshal(dc.Config)
	if err != nil {
		return fmt.Errorf("序列化数据库配置失败: %v", err)
	}
	dc.ConfigJSON = string(configJSON)
	return nil
}

// AfterFind 在查询后将JSON转换为Config
func (dc *DBCredential) AfterFind(tx *gorm.DB) error {
	if dc.ConfigJSON == "" {
		return nil
	}
	
	var config DBConfig
	if err := json.Unmarshal([]byte(dc.ConfigJSON), &config); err != nil {
		return fmt.Errorf("反序列化数据库配置失败: %v", err)
	}
	dc.Config = config
	return nil
}

// DBCredentialView 数据库凭证视图模型
type DBCredentialView struct {
	ID         uint         `json:"id"`
	Name       string       `json:"name"`
	Type       DatabaseType `json:"type"`
	Config     DBConfig     `json:"config"`
	CreatedAt  string       `json:"created_at"`
	UpdatedAt  string       `json:"updated_at"`
}

// DBCredentialListResult 数据库凭证列表结果
type DBCredentialListResult struct {
	Total int64             	`json:"total"`
	List  []*DBCredentialView   `json:"list"`
}

// DBCredentialModel 数据库凭证模型操作
type DBCredentialModel struct {
	db *gorm.DB
}

// NewDBCredentialModel 创建数据库凭证模型实例
func NewDBCredentialModel(db *gorm.DB) *DBCredentialModel {
	return &DBCredentialModel{db: db}
}

// Create 创建数据库凭证
func (m *DBCredentialModel) Create(credential *DBCredential) error {
	// 验证数据库类型
	if err := credential.Type.Validate(); err != nil {
		return err
	}
	
	return m.db.Create(credential).Error
}

// GetByID 根据ID获取数据库凭证
func (m *DBCredentialModel) GetByID(id uint) (*DBCredential, error) {
	var credential DBCredential
	result := m.db.First(&credential, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("凭证不存在")
		}
		return nil, result.Error
	}
	return &credential, nil
}

// GetByName 根据名称获取数据库凭证
func (m *DBCredentialModel) GetByName(name string) (*DBCredential, error) {
	var credential DBCredential
	result := m.db.Where("name = ?", name).First(&credential)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("凭证不存在")
		}
		return nil, result.Error
	}
	return &credential, nil
}

// convertToView 将DBCredential转换为DBCredentialView
func convertToView(credential *DBCredential) *DBCredentialView {
	return &DBCredentialView{
		ID:        credential.ID,
		Name:      credential.Name,
		Type:      credential.Type,
		Config:    credential.Config,
		CreatedAt: credential.CreatedAt.Format("2006-01-02 15:04:00"),
		UpdatedAt: credential.UpdatedAt.Format("2006-01-02 15:04:00"),
	}
}

// List 获取所有数据库凭证，支持分页
func (m *DBCredentialModel) List(offset, limit int) (*DBCredentialListResult, error) {
	if offset < 0 {
        offset = 0
    }
    
    if limit <= 0 {
        limit = 30
    }
	
	var credentials []*DBCredential
	var total int64
	
	if err := m.db.Model(&DBCredential{}).Count(&total).Error; err != nil {
		return nil, err
	}
	
	result := m.db.Offset(offset).Limit(limit).Find(&credentials)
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
	// 验证数据库类型
	if err := credential.Type.Validate(); err != nil {
		return err
	}
	
	// 检查凭证是否存在
	existing, err := m.GetByID(credential.ID)
	if err != nil {
		return err
	}
	
	// 更新字段
	existing.Name = credential.Name
	existing.Type = credential.Type
	existing.Config = credential.Config
	
	return m.db.Save(existing).Error
}

// Delete 删除数据库凭证
func (m *DBCredentialModel) Delete(id uint) error {
	return m.db.Delete(&DBCredential{}, id).Error
}

// TestConnection 测试数据库连接
func (dc *DBCredential) TestConnection() (bool, error) {
	var db *gorm.DB  // 使用 GORM 的数据库对象
    var err error
    
    switch dc.Type {
    case MySQL:
        // 保持原有 MySQL 逻辑不变
        dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True",
            dc.Config.Username, dc.Config.Password, dc.Config.Host, dc.Config.Port, 
            dc.Config.DBName, dc.Config.Charset)
            
        db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})  // 使用 GORM 的 MySQL 驱动
        
    case PostgreSQL:
        // 保持原有 PostgreSQL 逻辑不变
        dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
            dc.Config.Host, dc.Config.Port, dc.Config.Username, dc.Config.Password, 
            dc.Config.DBName, dc.Config.SSLMode)
            
        db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})  // 使用 GORM 的 PostgreSQL 驱动
        
    case SQLite:
        // 修改 SQLite 部分，使用 glebarez/sqlite 驱动
        db, err = gorm.Open(sqlite.Open(dc.Config.DBName), &gorm.Config{})
        
    default:
        return false, fmt.Errorf("不支持的数据库类型: %s", dc.Type)
    }
    
    if err != nil {
        return false, fmt.Errorf("创建数据库连接失败: %v", err)
    }
    
    // 获取底层的 sql.DB 对象以进行 Ping 测试
    sqlDB, err := db.DB()
    if err != nil {
        return false, fmt.Errorf("获取 SQL 数据库对象失败: %v", err)
    }
    defer sqlDB.Close()
    
    // 设置连接超时
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    
    // 测试连接
    if err := sqlDB.PingContext(ctx); err != nil {
        return false, fmt.Errorf("连接测试失败: %v", err)
    }
    
    return true, nil
}

// TestConnectionByID 根据ID测试数据库连接
func (m *DBCredentialModel) TestConnectionByID(id uint) (bool, error) {
	credential, err := m.GetByID(id)
	if err != nil {
		return false, err
	}
	
	return credential.TestConnection()
}
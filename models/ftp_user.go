package models

import (
    "time"
	"strings"
	"net"
	"bufio"
	"fmt"
	"os"
	"errors"
	"path/filepath"
	"log"
	"encoding/json"

    "gorm.io/gorm"
    "golang.org/x/crypto/bcrypt"
	// "github.com/dgrijalva/jwt-go"

	"github.com/nabin13862715183/cloudsx/config"
)

type FTPUser struct {
	ID            uint      	 `gorm:"primaryKey" json:"id"`
	Username      string    	 `gorm:"unique;not null" json:"username"`
	PasswordHash  string    	 `gorm:"not null" json:"-"` // 不导出密码
	RootDir       string    	 `gorm:"not null" json:"root_dir"`
	UploadPerm    bool      	 `gorm:"default:true" json:"upload_perm"`
	DownloadPerm  bool      	 `gorm:"default:true" json:"download_perm"`
	DeletePerm    bool      	 `gorm:"default:false" json:"delete_perm"`
	CreateTime    time.Time 	 `json:"create_time"`
	UpdateTime    time.Time 	 `json:"update_time"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate GORM钩子，在创建用户前自动设置时间戳
func (u *FTPUser) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	u.CreateTime = now
	u.UpdateTime = now
	return nil
}

// BeforeUpdate GORM钩子，在更新用户前自动更新时间戳
func (u *FTPUser) BeforeUpdate(tx *gorm.DB) error {
	u.UpdateTime = time.Now()
	return nil
}

// MarshalJSON 自定义JSON序列化方法
func (u FTPUser) MarshalJSON() ([]byte, error) {
    type Alias FTPUser  // 创建匿名结构体作为别名，避免递归调用
    return json.Marshal(&struct {
        Alias
        CreateTime string `json:"create_time"`
        UpdateTime string `json:"update_time"`
    }{
        Alias:      (Alias)(u),
        CreateTime: u.CreateTime.Format("2006-01-02 15:04:05"),
        UpdateTime: u.UpdateTime.Format("2006-01-02 15:04:05"),
    })
}

func escapeFtpLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// CreateUser 创建新的FTP用户
func (u *FTPUser) CreateUser(db *gorm.DB, username, password, rootDir string) (*FTPUser, error) {
	var existingUser FTPUser
    result := db.Where("username = ?", username).First(&existingUser)
    if result.Error == nil {
        return nil, gorm.ErrDuplicatedKey
    }
	
	hashedPassword, err := HashPassword(password)
    if err != nil {
        return nil, err
    }

    newUser := &FTPUser{
        Username:     username,
        PasswordHash: string(hashedPassword),
        RootDir:      rootDir,
    }

    result = db.Create(newUser)
    if result.Error != nil {
        return nil, result.Error
    }

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但用户创建成功: %v", err)
    }

    return newUser, nil
}

// DeleteUser 删除FTP用户
func (u *FTPUser) DeleteUser(db *gorm.DB, username string) error {
	result := db.Where("username = ?", username).Delete(u)

	if err := SyncFtpUsers(db); err != nil {
        log.Printf("警告: 同步FTP用户失败，但用户删除成功: %v", err)
    }

    return result.Error
}

// UpdateUser 更新用户信息
func (u *FTPUser) UpdateUser(db *gorm.DB, user *FTPUser) error {
	if user == nil || user.Username == "" {
        return errors.New("无效的用户对象或用户名为空")
    }
	
	result := db.Model(u).Where("username = ?", user.Username).Select("Username", "RootDir", "UploadPerm", "DownloadPerm", "DeletePerm").Updates(user)

    if result.RowsAffected == 0 {
        return errors.New("未找到该用户或没有更新内容")
    }

	if err := SyncFtpUsers(db); err != nil {
        log.Printf("警告: 同步FTP用户失败，但用户更新成功: %v", err)
    }

    return result.Error
}

// UpdatePassword 更新用户密码
func (u *FTPUser) UpdatePassword(db *gorm.DB, username, newPassword string) error {
	hashedPassword, err := HashPassword(newPassword)
    if err != nil {
        return err
    }

    result := db.Model(u).Where("username = ?", username).Update("password_hash", string(hashedPassword))

	if err := SyncFtpUsers(db); err != nil {
        log.Printf("警告: 同步FTP用户失败，但用户更新成功: %v", err)
    }

    return result.Error
}

// GetUser 获取用户信息
func (u *FTPUser) GetUser(db *gorm.DB, username string) (*FTPUser, error) {
	var user FTPUser
    result := db.Where("username = ?", username).First(&user)
    if result.Error != nil {
        return nil, result.Error
    }
    return &user, nil
}

type FTPUserListResponse struct {
	Total int64      `json:"total"` // 总记录数
	List  []*FTPUser `json:"list"`  // 用户列表
}

// ListUsers 获取所有用户列表
func (u *FTPUser) ListUsers(db *gorm.DB, offset int, limit int, username string) (*FTPUserListResponse, error) {
	query := db.Model(&FTPUser{})
	
	if offset <= 0 {
		offset = 0
	}

	if limit <= 0 {
		limit = 30
	}

	if username != "" {
        query = query.Where("username LIKE ? ESCAPE '\\'", "%"+escapeFtpLike(username)+"%")
    }

	var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, err
    }
	
	var users []*FTPUser
    result := query.Offset(offset).Limit(limit).Find(&users)
    if result.Error != nil {
        return nil, result.Error
    }

    return &FTPUserListResponse{
        Total: total,
        List:  users,
    }, nil
}

// Authenticate 验证用户密码
func (u *FTPUser) Authenticate(db *gorm.DB, username, password string) (bool, error) {
	user, err := u.GetUser(db, username)
    if err != nil {
        return false, err
    }
    return CheckPasswordHash(password, user.PasswordHash), nil
}

// HashPassword 加密密码
func HashPassword(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

// CheckPasswordHash 验证密码
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// DetectFTPServer 检测本机是否开启FTP服务
func DetectFTPServer() (string, error) {
    address := "127.0.0.1:21"
    conn, err := net.Dial("tcp", address)
    if err != nil {
        return "", err
    }
    defer conn.Close()

    scanner := bufio.NewScanner(conn)
    if scanner.Scan() {
        welcomeMsg := scanner.Text()
        if strings.Contains(strings.ToLower(welcomeMsg), "vsftpd") {
            return "vsftpd", nil
        } else if strings.Contains(strings.ToLower(welcomeMsg), "proftpd") {
            return "ProFTPD", nil
        } else if strings.Contains(strings.ToLower(welcomeMsg), "pure-ftpd") {
            return "Pure-FTPd", nil
        }
    }
    return "Unknown", nil
}

// SyncFtpUsers 同步FTP用户
func SyncFtpUsers(db *gorm.DB) error {
    serverType, err := DetectFTPServer()
    if err != nil {
        return err
    }

    switch serverType {
    case "vsftpd":
        return syncVSFTPDUsers(db)
    case "ProFTPD":
        return syncProFTPDUsers(db)
    case "Pure-FTPd":
        return syncPureFTPDUsers(db)
    default:
        return fmt.Errorf("unsupported FTP server type: %s", serverType)
    }
}

// syncVSFTPDUsers 同步 vsftpd 用户
func syncVSFTPDUsers(db *gorm.DB) error {
    cfg := config.Get()

	if cfg == nil || cfg.Data == "" {
		return errors.New("配置未加载或数据目录字段为空")
	}

	configDir := filepath.Join(cfg.Data, "config")

	if _, err := os.Stat(configDir); os.IsNotExist(err) {
        if err := os.MkdirAll(configDir, 0755); err != nil {
            return err
        }
    }

	vsftpdDir := filepath.Join(configDir, "vsftpd")

	if _, err := os.Stat(vsftpdDir); os.IsNotExist(err) {
        if err := os.MkdirAll(vsftpdDir, 0755); err != nil {
            return err
        }
    }

	configPath := filepath.Join(vsftpdDir, "virtual_users.txt")
    file, err := os.Open(configPath)
    if err != nil {
        return err
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := scanner.Text()
        parts := strings.SplitN(line, ":", 2)
        if len(parts) == 2 {
            username := parts[0]
            password := parts[1]

            // 检查用户是否存在
            user, err := (&FTPUser{}).GetUser(db, username)
            if err != nil && err != gorm.ErrRecordNotFound {
                return err
            }

            hashedPassword, err := HashPassword(password)
            if err != nil {
                return err
            }

            if user == nil {
                // 创建新用户
                _, err := (&FTPUser{}).CreateUser(db, username, string(hashedPassword), "/home/ftpusers/"+username)
                if err != nil {
                    return err
                }
            } else {
                // 更新用户密码
                err := (&FTPUser{}).UpdatePassword(db, username, string(hashedPassword))
                if err != nil {
                    return err
                }
            }
        }
    }

    if err := scanner.Err(); err != nil {
        return err
    }

    return nil
}

// syncProFTPDUsers 同步 ProFTPD 用户
func syncProFTPDUsers(db *gorm.DB) error {
    // 假设 ProFTPD 使用 SQL 后端存储用户信息，这里简单模拟从文件读取
    file, err := os.Open("/etc/proftpd/sql.conf")
    if err != nil {
        return err
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    var inUserSection bool
    var username, password string
    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        if strings.HasPrefix(line, "<User ") {
            inUserSection = true
            username = strings.Trim(line[6:len(line)-1], "\" ")
        } else if strings.HasPrefix(line, "</User>") {
            inUserSection = false
            if username != "" && password != "" {
                // 检查用户是否存在
                user, err := (&FTPUser{}).GetUser(db, username)
                if err != nil && err != gorm.ErrRecordNotFound {
                    return err
                }

                hashedPassword, err := HashPassword(password)
                if err != nil {
                    return err
                }

                if user == nil {
                    // 创建新用户
                    _, err := (&FTPUser{}).CreateUser(db, username, string(hashedPassword), "/home/ftpusers/"+username)
                    if err != nil {
                        return err
                    }
                } else {
                    // 更新用户密码
                    err := (&FTPUser{}).UpdatePassword(db, username, string(hashedPassword))
                    if err != nil {
                        return err
                    }
                }
                username = ""
                password = ""
            }
        } else if inUserSection {
            if strings.HasPrefix(line, "Password") {
                parts := strings.SplitN(line, " ", 2)
                if len(parts) == 2 {
                    password = parts[1]
                }
            }
        }
    }

    if err := scanner.Err(); err != nil {
        return err
    }

    return nil
}

// syncPureFTPDUsers 同步 Pure-FTPd 用户
func syncPureFTPDUsers(db *gorm.DB) error {
    // 假设 Pure-FTPd 使用纯文本文件存储用户信息
    file, err := os.Open("/etc/pure-ftpd/passwd/pureftpd.passwd")
    if err != nil {
        return err
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := scanner.Text()
        parts := strings.SplitN(line, ":", 4)
        if len(parts) >= 2 {
            username := parts[0]
            password := parts[1]

            // 检查用户是否存在
            user, err := (&FTPUser{}).GetUser(db, username)
            if err != nil && err != gorm.ErrRecordNotFound {
                return err
            }

            hashedPassword, err := HashPassword(password)
            if err != nil {
                return err
            }

            if user == nil {
                // 创建新用户
                _, err := (&FTPUser{}).CreateUser(db, username, string(hashedPassword), "/home/ftpusers/"+username)
                if err != nil {
                    return err
                }
            } else {
                // 更新用户密码
                err := (&FTPUser{}).UpdatePassword(db, username, string(hashedPassword))
                if err != nil {
                    return err
                }
            }
        }
    }

    if err := scanner.Err(); err != nil {
        return err
    }

    return nil
}
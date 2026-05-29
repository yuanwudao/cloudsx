package models

import (
	"bufio"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
)

const ftpEncryptionPrefix = "ftp:"

var (
	shellMetaChars = regexp.MustCompile(`[;&|$\x60\\<>]`)
	ftpSyncMu      sync.Mutex
	ftpSyncing     bool

	ftpUsernameRegex = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

	// 文件路径类型的 vsftpd 指令，需要额外校验路径安全性
	filePathDirectives = map[string]bool{
		"rsa_cert_file":        true,
		"rsa_private_key_file": true,
		"dsa_cert_file":        true,
		"dsa_private_key_file": true,
		"chroot_list_file":     true,
		"userlist_file":        true,
		"user_config_dir":      true,
		"banner_file":          true,
		"vsftpd_log_file":      true,
		"xferlog_file":         true,
		"local_root":           true,
		"anon_root":            true,
	}

	allowedVsftpdDirectives = map[string]bool{
		"listen":                    true,
		"listen_ipv6":               true,
		"anonymous_enable":          true,
		"local_enable":              true,
		"write_enable":              true,
		"chroot_local_user":         true,
		"chroot_list_enable":        true,
		"chroot_list_file":          true,
		"pam_service_name":          true,
		"guest_enable":              true,
		"guest_username":            true,
		"virtual_use_local_privs":   true,
		"local_root":                true,
		"user_sub_token":            true,
		"pasv_min_port":             true,
		"pasv_max_port":             true,
		"pasv_address":              true,
		"pasv_addr_resolve":         true,
		"xferlog_enable":            true,
		"xferlog_std_format":        true,
		"xferlog_file":              true,
		"dual_log_enable":           true,
		"log_ftp_protocol":          true,
		"vsftpd_log_file":           true,
		"connect_from_port_20":      true,
		"listen_port":               true,
		"max_clients":               true,
		"max_per_ip":                true,
		"local_max_rate":            true,
		"idle_session_timeout":      true,
		"data_connection_timeout":   true,
		"accept_timeout":            true,
		"connect_timeout":           true,
		"ssl_enable":                true,
		"ssl_tlsv1":                 true,
		"ssl_sslv2":                 true,
		"ssl_sslv3":                 true,
		"rsa_cert_file":             true,
		"rsa_private_key_file":      true,
		"dsa_cert_file":             true,
		"dsa_private_key_file":      true,
		"seccomp_sandbox":           true,
		"allow_writeable_chroot":    true,
		"userlist_enable":           true,
		"userlist_deny":             true,
		"userlist_file":             true,
		"tcp_wrappers":              true,
		"hide_ids":                  true,
		"local_umask":               true,
		"dirmessage_enable":         true,
		"use_localtime":             true,
		"ftpd_banner":               true,
		"banner_file":               true,
		"cmds_allowed":              true,
		"download_enable":           true,
		"dirlist_enable":            true,
		"ls_recurse_enable":         true,
		"mdtm_write":                true,
		"no_anon_password":          true,
		"no_log_lock":               true,
		"one_process_model":         true,
		"passwd_chroot_enable":      true,
		"port_enable":               true,
		"port_promiscuous":          true,
		"run_as_launching_user":     true,
		"secure_email_list_enable":  true,
		"session_support":           true,
		"setproctitle_enable":       true,
		"syslog_enable":             true,
		"text_userdb_names":         true,
		"tilde_user_enable":         true,
		"use_sendfile":              true,
		"user_config_dir":           true,
		"userlist_log":              true,
		"validate_cert":             true,
		"virtual_uid_maps":          true,
		"virtual_gid_maps":          true,
		"anon_max_rate":             true,
		"anon_mkdir_write_enable":   true,
		"anon_other_write_enable":   true,
		"anon_root":                 true,
		"anon_umask":                true,
		"anon_upload_enable":        true,
		"anon_world_readable_only":  true,
		"ascii_download_enable":     true,
		"ascii_upload_enable":       true,
		"background":                true,
		"check_shell":               true,
		"chmod_enable":              true,
		"chown_uploads":             true,
		"chown_username":            true,
	}
)

type FTPUser struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Username        string         `gorm:"unique;not null" json:"username"`
	PasswordHash    string         `gorm:"not null" json:"-"`
	EncryptedFTPPwd string         `gorm:"column:encrypted_ftp_pwd" json:"-"`
	RootDir         string         `gorm:"not null" json:"root_dir"`
	Enabled         bool           `gorm:"default:true" json:"enabled"`
	MaxRate         int64          `gorm:"default:0" json:"max_rate"` // 0表示不限速，单位KB/s
	UploadPerm      bool           `gorm:"default:true" json:"upload_perm"`
	DownloadPerm    bool           `gorm:"default:true" json:"download_perm"`
	DeletePerm      bool           `gorm:"default:false" json:"delete_perm"`
	CreateTime      time.Time      `json:"create_time"`
	UpdateTime      time.Time      `json:"update_time"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (u *FTPUser) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	u.CreateTime = now
	u.UpdateTime = now
	return nil
}

func (u *FTPUser) BeforeUpdate(tx *gorm.DB) error {
	u.UpdateTime = time.Now()
	return nil
}

func (u FTPUser) MarshalJSON() ([]byte, error) {
	type Alias FTPUser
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

func EscapeFtpLike(s string) string {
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

	encryptedPwd, err := EncryptFTPPassword(password)
	if err != nil {
		return nil, fmt.Errorf("加密FTP密码失败: %w", err)
	}

	newUser := &FTPUser{
		Username:        username,
		PasswordHash:    string(hashedPassword),
		EncryptedFTPPwd: encryptedPwd,
		RootDir:         rootDir,
		Enabled:         true,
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
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户 %s 不存在", username)
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但用户删除成功: %v", err)
	}

	return nil
}

// DeleteUsers 批量删除FTP用户
func (u *FTPUser) DeleteUsers(db *gorm.DB, usernames []string) (int64, error) {
	result := db.Where("username IN ?", usernames).Delete(u)
	if result.Error != nil {
		return 0, result.Error
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但批量删除成功: %v", err)
	}

	return result.RowsAffected, nil
}

// UpdateUser 更新用户信息
func (u *FTPUser) UpdateUser(db *gorm.DB, user *FTPUser) error {
	if user == nil || user.Username == "" {
		return errors.New("无效的用户对象或用户名为空")
	}

	result := db.Model(u).Where("username = ?", user.Username).Select("RootDir", "UploadPerm", "DownloadPerm", "DeletePerm").Updates(user)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("未找到该用户或没有更新内容")
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但用户更新成功: %v", err)
	}

	return nil
}

// UpdatePassword 更新用户密码
func (u *FTPUser) UpdatePassword(db *gorm.DB, username, newPassword string) error {
	hashedPassword, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	encryptedPwd, err := EncryptFTPPassword(newPassword)
	if err != nil {
		return fmt.Errorf("加密FTP密码失败: %w", err)
	}

	result := db.Model(u).Where("username = ?", username).Updates(map[string]interface{}{
		"password_hash":     string(hashedPassword),
		"encrypted_ftp_pwd": encryptedPwd,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户 %s 不存在", username)
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但用户更新成功: %v", err)
	}

	return nil
}

// SetEnabled 启用/禁用FTP用户
func (u *FTPUser) SetEnabled(db *gorm.DB, username string, enabled bool) error {
	result := db.Model(u).Where("username = ?", username).Update("enabled", enabled)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户 %s 不存在", username)
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但状态更新成功: %v", err)
	}

	return nil
}

// SetMaxRate 设置用户带宽限制
func (u *FTPUser) SetMaxRate(db *gorm.DB, username string, maxRate int64) error {
	result := db.Model(u).Where("username = ?", username).Update("max_rate", maxRate)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户 %s 不存在", username)
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但带宽限制更新成功: %v", err)
	}

	return nil
}

// BatchSetEnabled 批量设置启用/禁用
func (u *FTPUser) BatchSetEnabled(db *gorm.DB, usernames []string, enabled bool) (int64, error) {
	result := db.Model(u).Where("username IN ?", usernames).Update("enabled", enabled)
	if result.Error != nil {
		return 0, result.Error
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但批量状态更新成功: %v", err)
	}

	return result.RowsAffected, nil
}

// BatchSetPermissions 批量设置权限
func (u *FTPUser) BatchSetPermissions(db *gorm.DB, usernames []string, upload, download, delete bool) (int64, error) {
	result := db.Model(u).Where("username IN ?", usernames).Updates(map[string]interface{}{
		"upload_perm":   upload,
		"download_perm": download,
		"delete_perm":   delete,
	})
	if result.Error != nil {
		return 0, result.Error
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但批量权限更新成功: %v", err)
	}

	return result.RowsAffected, nil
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
	Total int64      `json:"total"`
	List  []*FTPUser `json:"list"`
}

// ListUsers 获取所有用户列表
func (u *FTPUser) ListUsers(db *gorm.DB, offset int, limit int, username string) (*FTPUserListResponse, error) {
	query := db.Model(&FTPUser{})

	if offset <= 0 {
		offset = 0
	}

	if limit <= 0 {
		limit = 100
	}

	if username != "" {
		query = query.Where("username LIKE ? ESCAPE '\\'", "%"+EscapeFtpLike(username)+"%")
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
	if !user.Enabled {
		return false, nil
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

// encryptFTPPassword 使用AES-256-GCM加密FTP明文密码
func EncryptFTPPassword(plaintext string) (string, error) {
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
	return ftpEncryptionPrefix + base64.StdEncoding.EncodeToString(encrypted), nil
}

// decryptFTPPassword 解密FTP密码
func DecryptFTPPassword(encrypted string) (string, error) {
	if !strings.HasPrefix(encrypted, ftpEncryptionPrefix) {
		return "", fmt.Errorf("无效的FTP加密密码格式")
	}

	data, err := base64.StdEncoding.DecodeString(encrypted[len(ftpEncryptionPrefix):])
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

// validateVsftpdConfig 校验vsftpd配置内容安全性
func ValidateVsftpdConfig(content string) error {
	lines := strings.Split(content, "\n")
	if len(lines) > 200 {
		return fmt.Errorf("配置文件超过200行限制")
	}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		parts := strings.SplitN(trimmed, "=", 2)
		directive := strings.TrimSpace(parts[0])

		if !allowedVsftpdDirectives[directive] {
			return fmt.Errorf("第%d行: 不允许的配置指令 '%s'", i+1, directive)
		}

		if len(parts) == 2 {
			value := strings.TrimSpace(parts[1])
			if shellMetaChars.MatchString(value) {
				return fmt.Errorf("第%d行: 配置值包含不安全字符 '%s'", i+1, directive)
			}
			// 文件路径指令额外校验：禁止指向系统敏感目录
			if filePathDirectives[directive] {
				cleanPath := filepath.Clean(value)
				sensitivePaths := []string{"/etc/passwd", "/etc/shadow", "/etc/gshadow", "/etc/ssh", "/root/.ssh", "/proc", "/sys"}
				for _, sp := range sensitivePaths {
					if cleanPath == sp || strings.HasPrefix(cleanPath, sp+"/") {
						return fmt.Errorf("第%d行: 路径指向系统敏感位置", i+1)
					}
				}
			}
		}
	}

	return nil
}

// DetectFTPServer 检测本机是否开启FTP服务
func DetectFTPServer() (string, error) {
	address := "127.0.0.1:21"
	conn, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	scanner := bufio.NewScanner(conn)
	if scanner.Scan() {
		welcomeMsg := scanner.Text()
		lower := strings.ToLower(welcomeMsg)
		if strings.Contains(lower, "vsftpd") {
			return "vsftpd", nil
		} else if strings.Contains(lower, "proftpd") {
			return "ProFTPD", nil
		} else if strings.Contains(lower, "pure-ftpd") {
			return "Pure-FTPd", nil
		}
	}
	return "Unknown", nil
}

// SyncFtpUsers 同步FTP用户（带重入保护，防止syncProFTPD/syncPureFTPD递归调用）
func SyncFtpUsers(db *gorm.DB) error {
	ftpSyncMu.Lock()
	if ftpSyncing {
		ftpSyncMu.Unlock()
		return nil
	}
	ftpSyncing = true
	ftpSyncMu.Unlock()
	defer func() {
		ftpSyncMu.Lock()
		ftpSyncing = false
		ftpSyncMu.Unlock()
	}()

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

// getVsftpdConfigDir 获取vsftpd配置目录
func getVsftpdConfigDir() (string, error) {
	cfg := config.Get()
	if cfg == nil || cfg.Data == "" {
		return "", errors.New("配置未加载或数据目录字段为空")
	}
	configDir := filepath.Join(cfg.Data, "config", "vsftpd")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}
	return configDir, nil
}

// syncVSFTPDUsers 同步 vsftpd 用户
func syncVSFTPDUsers(db *gorm.DB) error {
	vsftpdDir, err := getVsftpdConfigDir()
	if err != nil {
		return err
	}

	// 获取所有已启用的用户
	var users []FTPUser
	if err := db.Where("enabled = ?", true).Find(&users).Error; err != nil {
		return err
	}

	// 写入 virtual_users.txt（仅启用的用户）
	configPath := filepath.Join(vsftpdDir, "virtual_users.txt")
	var finalLines []string
	for _, user := range users {
		plainPwd, err := DecryptFTPPassword(user.EncryptedFTPPwd)
		if err != nil || plainPwd == "" {
			log.Printf("警告: 用户 %s 的FTP密码无法解密，跳过同步", user.Username)
			continue
		}
		finalLines = append(finalLines, user.Username+":"+plainPwd)
	}

	if err := os.WriteFile(configPath, []byte(strings.Join(finalLines, "\n")+"\n"), 0600); err != nil {
		return err
	}

	// 写入每用户配置（带宽限制 + 权限控制）
	userConfigDir := filepath.Join(vsftpdDir, "user_config")
	if err := os.MkdirAll(userConfigDir, 0755); err != nil {
		return err
	}

	// 清理旧的用户配置
	entries, _ := os.ReadDir(userConfigDir)
	for _, entry := range entries {
		os.Remove(filepath.Join(userConfigDir, entry.Name()))
	}

	// 写入每用户配置
	for _, user := range users {
		var cfgLines []string
		if user.MaxRate > 0 {
			maxBytes := user.MaxRate * 1024
			if maxBytes/1024 != user.MaxRate { // 溢出检查
				maxBytes = 0
			}
			if maxBytes > 0 {
				cfgLines = append(cfgLines, fmt.Sprintf("local_max_rate=%d", maxBytes))
			}
		}

		if user.RootDir != "" {
			cfgLines = append(cfgLines, fmt.Sprintf("local_root=%s", user.RootDir))
		}

		// 权限控制：write_enable 控制上传/删除，download_enable 控制下载
		if user.UploadPerm || user.DeletePerm {
			cfgLines = append(cfgLines, "write_enable=YES")
		} else {
			cfgLines = append(cfgLines, "write_enable=NO")
		}
		if user.DownloadPerm {
			cfgLines = append(cfgLines, "download_enable=YES")
		} else {
			cfgLines = append(cfgLines, "download_enable=NO")
		}

		userCfgPath := filepath.Join(userConfigDir, user.Username)
		if err := os.WriteFile(userCfgPath, []byte(strings.Join(cfgLines, "\n")+"\n"), 0600); err != nil {
			log.Printf("警告: 写入用户 %s 配置失败: %v", user.Username, err)
		}
	}

	return nil
}

// syncProFTPDUsers 同步 ProFTPD 用户
// 注意: ProFTPD 通常使用 SQL 后端存储用户，此函数为简单文件解析实现
func syncProFTPDUsers(db *gorm.DB) error {
	proftpdPaths := []string{"/etc/proftpd/sql.conf", "/etc/proftpd/proftpd.conf", "/usr/local/etc/proftpd/sql.conf"}
	var file *os.File
	for _, path := range proftpdPaths {
		f, err := os.Open(path)
		if err == nil {
			file = f
			break
		}
	}
	if file == nil {
		return fmt.Errorf("未找到ProFTPD配置文件")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var inUserSection bool
	var username, password string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "<User ") {
			inUserSection = true
			username = strings.Trim(line[6:len(line)-1], "\" ")
		} else if strings.HasPrefix(line, "</User>") {
			inUserSection = false
			if username != "" && password != "" && ftpUsernameRegex.MatchString(username) {
				// 跳过已哈希的密码，无法还原明文
				if IsHashedPassword(password) {
					log.Printf("警告: ProFTPD用户 %s 的密码已是哈希格式，跳过同步", username)
					username = ""
					password = ""
					continue
				}

				user, err := (&FTPUser{}).GetUser(db, username)
				if err != nil && err != gorm.ErrRecordNotFound {
					return err
				}

				if user == nil {
					_, err := (&FTPUser{}).CreateUser(db, username, password, "/home/ftpusers/"+username)
					if err != nil {
						return err
					}
				} else {
					err := (&FTPUser{}).UpdatePassword(db, username, password)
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
	possiblePaths := []string{
		"/etc/pure-ftpd/passwd/pureftpd.passwd",
		"/etc/pure-ftpd/pureftpd.passwd",
		"/etc/pureftpd.passwd",
	}

	var file *os.File
	for _, path := range possiblePaths {
		f, err := os.Open(path)
		if err == nil {
			file = f
			break
		}
	}
	if file == nil {
		return fmt.Errorf("未找到Pure-FTPd密码文件")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 4)
		if len(parts) >= 2 {
			username := parts[0]
			password := parts[1]

			if !ftpUsernameRegex.MatchString(username) {
				continue
			}

			// 跳过已哈希的密码，无法还原明文
			if IsHashedPassword(password) {
				log.Printf("警告: Pure-FTPd用户 %s 的密码已是哈希格式，跳过同步", username)
				continue
			}

			user, err := (&FTPUser{}).GetUser(db, username)
			if err != nil && err != gorm.ErrRecordNotFound {
				return err
			}

			if user == nil {
				_, err := (&FTPUser{}).CreateUser(db, username, password, "/home/ftpusers/"+username)
				if err != nil {
					return err
				}
			} else {
				err := (&FTPUser{}).UpdatePassword(db, username, password)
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

// isHashedPassword 检测字符串是否为常见的密码哈希格式
func IsHashedPassword(s string) bool {
	// bcrypt: $2a$, $2b$, $2y$
	if strings.HasPrefix(s, "$2a$") || strings.HasPrefix(s, "$2b$") || strings.HasPrefix(s, "$2y$") {
		return true
	}
	// MD5-crypt: $1$
	if strings.HasPrefix(s, "$1$") {
		return true
	}
	// SHA-256-crypt: $5$
	if strings.HasPrefix(s, "$5$") {
		return true
	}
	// SHA-512-crypt: $6$
	if strings.HasPrefix(s, "$6$") {
		return true
	}
	// APR1: $apr1$
	if strings.HasPrefix(s, "$apr1$") {
		return true
	}
	// {SHA} or {SSHA} LDAP format
	if strings.HasPrefix(s, "{SHA}") || strings.HasPrefix(s, "{SSHA}") {
		return true
	}
	return false
}

// ========== FTP 活跃连接 ==========

// FTPConnection 表示一个FTP活跃连接
type FTPConnection struct {
	PID       string `json:"pid"`
	User      string `json:"user"`
	ClientIP  string `json:"client_ip"`
	ClientPort string `json:"client_port"`
	State     string `json:"state"`
}

// GetActiveConnections 获取FTP活跃连接列表
func GetActiveConnections() ([]FTPConnection, error) {
	var connections []FTPConnection

	// 使用 netstat/ss 获取FTP相关连接（端口21和被动端口范围）
	ctx, cancel := timeoutCtx(5 * time.Second)
	defer cancel()

	// 优先使用 ss，记录所用工具以区分输出格式
	useSS := true
	cmd := exec.CommandContext(ctx, "ss", "-tnp")
	output, err := cmd.Output()
	if err != nil {
		useSS = false
		cmd = exec.CommandContext(ctx, "netstat", "-tnp")
		output, err = cmd.Output()
		if err != nil {
			return connections, nil
		}
	}

	lines := strings.Split(string(output), "\n")
	re := regexp.MustCompile(`\s+(\S+)\s+(\S+)\s+\S+\s+\S+\s+users:\(\("([^"]+)",pid=(\d+)`)

	// ss: State Recv-Q Send-Q Local Peer Process → state=0, remote=4
	// netstat: Proto Recv-Q Send-Q Local Foreign State PID → state=5, remote=4
	stateIdx := 0
	remoteIdx := 4
	if !useSS {
		stateIdx = 5
	}

	for _, line := range lines {
		if !strings.Contains(line, ":21 ") && !strings.Contains(line, ":20 ") {
			if !strings.Contains(line, "vsftpd") && !strings.Contains(line, "proftpd") && !strings.Contains(line, "pure-ftpd") {
				continue
			}
		}

		parts := strings.Fields(line)
		if len(parts) < remoteIdx+1 || len(parts) < stateIdx+1 {
			continue
		}

		conn := FTPConnection{
			State: parts[stateIdx],
		}

		remoteAddr := parts[remoteIdx]
		if idx := strings.LastIndex(remoteAddr, ":"); idx > 0 {
			conn.ClientIP = remoteAddr[:idx]
			conn.ClientPort = remoteAddr[idx+1:]
		}

		if matches := re.FindStringSubmatch(line); len(matches) > 4 {
			conn.PID = matches[4]
			conn.User = matches[3]
		}

		if conn.State == "ESTAB" || conn.State == "ESTABLISHED" {
			connections = append(connections, conn)
		}
	}

	return connections, nil
}

// ========== FTP 传输日志 ==========

// FTPTransferLog 表示一条FTP传输日志
type FTPTransferLog struct {
	Time       string `json:"time"`
	Direction  string `json:"direction"` // upload/download
	Filename   string `json:"filename"`
	FileSize   int64  `json:"file_size"`
	User       string `json:"user"`
	Host       string `json:"host"`
	Status     string `json:"status"`
}

// GetTransferLogs 获取FTP传输日志
func GetTransferLogs(limit, offset int, username string) ([]FTPTransferLog, error) {
	if limit <= 0 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	var logs []FTPTransferLog

	// 尝试读取 xferlog 格式
	logPaths := []string{
		"/var/log/xferlog",
		"/var/log/vsftpd.log",
		"/var/log/vsftpd/vsftpd.log",
	}

	for _, logPath := range logPaths {
		result, err := parseTransferLog(logPath, limit+offset, username)
		if err == nil && len(result) > 0 {
			logs = result
			break
		}
	}

	// 应用分页
	if offset >= len(logs) {
		return []FTPTransferLog{}, nil
	}
	logs = logs[offset:]
	if len(logs) > limit {
		logs = logs[:limit]
	}

	return logs, nil
}

// xferlogTimeLayout xferlog 时间格式: Mon DD HH:MM:SS YYYY
const xferlogTimeLayout = "Mon Jan 2 15:04:05 2006"

// parseXferlogTime 将 xferlog 时间字符串解析为 time.Time
func parseXferlogTime(s string) time.Time {
	t, err := time.Parse(xferlogTimeLayout, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// parseTransferLog 解析传输日志文件（顺序读取，按时间倒序返回最新 limit 条）
func parseTransferLog(logPath string, limit int, username string) ([]FTPTransferLog, error) {
	file, err := os.Open(logPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var logs []FTPTransferLog
	scanner := bufio.NewScanner(file)

	// 增加缓冲区大小以处理长行
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		entry := ParseXferlogLine(line)
		if entry == nil {
			continue
		}

		if username != "" && entry.User != username {
			continue
		}

		logs = append(logs, *entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// 按时间倒序，取最新的 limit 条
	sort.Slice(logs, func(i, j int) bool {
		return parseXferlogTime(logs[i].Time).After(parseXferlogTime(logs[j].Time))
	})

	if len(logs) > limit {
		logs = logs[:limit]
	}

	return logs, nil
}

// parseXferlogLine 解析 xferlog 格式的单行
// 格式: Wed Jun 30 21:49:08 1999 1 192.168.1.1 42 /home/user/file.txt b _ o r user ftp 0 * c
func ParseXferlogLine(line string) *FTPTransferLog {
	parts := strings.Fields(line)
	if len(parts) < 14 {
		return nil
	}

	// 标准 xferlog 格式
	entry := &FTPTransferLog{
		Time: strings.Join(parts[:5], " "),
	}

	// 各字段位置（0-indexed）:
	// 5: transfer time (seconds)
	// 6: remote host
	// 7: file size
	// 8: filename
	// 9: transfer type (a=ascii, b=binary)
	// 10: special action flag
	// 11: direction (o=outbound/send, i=inbound/receive)
	// 12: access mode (r=real, a=anonymous, g=guest)
	// 13: username
	// 14: service name
	// 15: authentication method
	// 16: authenticated user id
	// 17: completion status

	if len(parts) > 6 {
		entry.Host = parts[6]
	}
	if len(parts) > 7 {
		entry.FileSize, _ = strconv.ParseInt(parts[7], 10, 64)
	}
	if len(parts) > 8 {
		entry.Filename = parts[8]
	}
	if len(parts) > 11 {
		// o=outbound (server→client = download), i=inbound (client→server = upload)
		if parts[11] == "o" {
			entry.Direction = "download"
		} else {
			entry.Direction = "upload"
		}
	}
	if len(parts) > 13 {
		entry.User = parts[13]
	}
	if len(parts) > 17 {
		entry.Status = parts[17]
	}

	return entry
}

// GetTransferLogStats 获取传输日志统计（流式读取，不加载全部日志到内存）
func GetTransferLogStats() (map[string]interface{}, error) {
	logPaths := []string{
		"/var/log/xferlog",
		"/var/log/vsftpd.log",
		"/var/log/vsftpd/vsftpd.log",
	}

	for _, logPath := range logPaths {
		stats, err := countTransferLogStats(logPath)
		if err == nil {
			return stats, nil
		}
	}

	return map[string]interface{}{
		"total_transfers": 0,
		"total_upload":    0,
		"total_download":  0,
		"total_bytes":     int64(0),
	}, nil
}

// countTransferLogStats 流式统计传输日志，避免全量加载
func countTransferLogStats(logPath string) (map[string]interface{}, error) {
	file, err := os.Open(logPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var totalTransfers, uploadCount, downloadCount int
	var totalBytes int64

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		entry := ParseXferlogLine(line)
		if entry == nil {
			continue
		}
		totalTransfers++
		totalBytes += entry.FileSize
		if entry.Direction == "upload" {
			uploadCount++
		} else {
			downloadCount++
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_transfers": totalTransfers,
		"total_upload":    uploadCount,
		"total_download":  downloadCount,
		"total_bytes":     totalBytes,
	}, nil
}

// ========== FTP 配置编辑 ==========

// ReadVsftpdConfig 读取 vsftpd 配置文件
func ReadVsftpdConfig() (string, error) {
	paths := []string{
		"/etc/vsftpd.conf",
		"/etc/vsftpd/vsftpd.conf",
	}

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err == nil {
			return string(data), nil
		}
	}

	return "", errors.New("未找到 vsftpd 配置文件")
}

// WriteVsftpdConfig 写入 vsftpd 配置文件
func WriteVsftpdConfig(content string) error {
	// 校验配置安全性
	if err := ValidateVsftpdConfig(content); err != nil {
		return fmt.Errorf("配置校验失败: %w", err)
	}

	paths := []string{
		"/etc/vsftpd.conf",
		"/etc/vsftpd/vsftpd.conf",
	}

	var targetPath string
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			targetPath = path
			break
		}
	}

	if targetPath == "" {
		return errors.New("未找到 vsftpd 配置文件")
	}

	// 备份原配置
	backupPath := targetPath + ".bak." + time.Now().Format("20060102150405")
	if data, err := os.ReadFile(targetPath); err == nil {
		_ = os.WriteFile(backupPath, data, 0600)
	}

	// 清理旧备份，只保留最新5个
	cleanOldBackups(targetPath)

	return os.WriteFile(targetPath, []byte(content), 0600)
}

// cleanOldBackups 清理旧的配置备份文件，只保留最新的 maxBackups 个
func cleanOldBackups(configPath string) {
	const maxBackups = 5
	dir := filepath.Dir(configPath)
	base := filepath.Base(configPath)
	prefix := base + ".bak."

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	var backups []os.DirEntry
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, prefix) && !entry.IsDir() && len(name) == len(prefix)+14 {
			suffix := name[len(prefix):]
			if _, err := strconv.ParseInt(suffix, 10, 64); err == nil {
				backups = append(backups, entry)
			}
		}
	}

	if len(backups) <= maxBackups {
		return
	}

	// 按文件名排序（时间戳格式保证时间顺序），删除最旧的
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].Name() < backups[j].Name()
	})

	for _, old := range backups[:len(backups)-maxBackups] {
		os.Remove(filepath.Join(dir, old.Name()))
	}
}

// RestartVsftpd 重启 vsftpd 服务
func RestartVsftpd() error {
	ctx, cancel := timeoutCtx(10 * time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "systemctl", "restart", "vsftpd")
	return cmd.Run()
}

// ========== FTP 磁盘配额 ==========

// FTPDiskUsage 表示FTP用户的磁盘使用情况
type FTPDiskUsage struct {
	Username   string `json:"username"`
	UsedBytes  int64  `json:"used_bytes"`
	UsedHuman  string `json:"used_human"`
	FileCount  int    `json:"file_count"`
}

// GetUserDiskUsage 获取FTP用户的磁盘使用情况（并发查询）
func GetUserDiskUsage(db *gorm.DB) ([]FTPDiskUsage, error) {
	var users []FTPUser
	if err := db.Find(&users).Error; err != nil {
		return nil, err
	}

	usages := make([]FTPDiskUsage, len(users))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 5) // 最大并发数

	for i, user := range users {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, u FTPUser) {
			defer wg.Done()
			defer func() { <-sem }()

			usage := FTPDiskUsage{
				Username: u.Username,
			}

			if u.RootDir != "" && u.RootDir != "/" {
				ctx, cancel := timeoutCtx(5 * time.Second)
				cmd := exec.CommandContext(ctx, "du", "-sb", u.RootDir)
				output, err := cmd.Output()
				cancel()
				if err == nil {
					parts := strings.Fields(string(output))
					if len(parts) >= 2 {
						usage.UsedBytes, _ = strconv.ParseInt(parts[0], 10, 64)
						usage.UsedHuman = HumanizeBytes(usage.UsedBytes)
					}
				}

				ctx2, cancel2 := timeoutCtx(5 * time.Second)
				cmd2 := exec.CommandContext(ctx2, "find", u.RootDir, "-type", "f", "-printf", ".")
				output2, err := cmd2.Output()
				cancel2()
				if err == nil {
					usage.FileCount = len(output2)
				}
			}

			usages[idx] = usage
		}(i, user)
	}

	wg.Wait()
	return usages, nil
}

// humanizeBytes 将字节数转换为人类可读格式
func HumanizeBytes(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/float64(TB))
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// timeoutCtx 创建带超时的context
func timeoutCtx(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

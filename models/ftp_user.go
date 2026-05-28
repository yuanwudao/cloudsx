package models

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
)

type FTPUser struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"unique;not null" json:"username"`
	PasswordHash string         `gorm:"not null" json:"-"`
	RootDir      string         `gorm:"not null" json:"root_dir"`
	Enabled      bool           `gorm:"default:true" json:"enabled"`
	MaxRate      int64          `gorm:"default:0" json:"max_rate"` // 0表示不限速，单位KB/s
	UploadPerm   bool           `gorm:"default:true" json:"upload_perm"`
	DownloadPerm bool           `gorm:"default:true" json:"download_perm"`
	DeletePerm   bool           `gorm:"default:false" json:"delete_perm"`
	CreateTime   time.Time      `json:"create_time"`
	UpdateTime   time.Time      `json:"update_time"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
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
		Enabled:      true,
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
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户 %s 不存在", username)
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但用户删除成功: %v", err)
	}

	return result.Error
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

	result := db.Model(u).Where("username = ?", user.Username).Select("Username", "RootDir", "UploadPerm", "DownloadPerm", "DeletePerm", "Enabled", "MaxRate").Updates(user)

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

// SetEnabled 启用/禁用FTP用户
func (u *FTPUser) SetEnabled(db *gorm.DB, username string, enabled bool) error {
	result := db.Model(u).Where("username = ?", username).Update("enabled", enabled)
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户 %s 不存在", username)
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但状态更新成功: %v", err)
	}

	return result.Error
}

// SetMaxRate 设置用户带宽限制
func (u *FTPUser) SetMaxRate(db *gorm.DB, username string, maxRate int64) error {
	result := db.Model(u).Where("username = ?", username).Update("max_rate", maxRate)
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户 %s 不存在", username)
	}

	if err := SyncFtpUsers(db); err != nil {
		log.Printf("警告: 同步FTP用户失败，但带宽限制更新成功: %v", err)
	}

	return result.Error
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
	var lines []string
	for _, user := range users {
		// 从密码哈希无法还原明文，所以保留已有密码
		// 新用户的密码在 CreateUser 时已写入
		lines = append(lines, user.Username+":placeholder")
	}

	// 读取现有密码映射
	existingPasswords := make(map[string]string)
	if file, err := os.Open(configPath); err == nil {
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			parts := strings.SplitN(scanner.Text(), ":", 2)
			if len(parts) == 2 {
				existingPasswords[parts[0]] = parts[1]
			}
		}
		file.Close()
	}

	// 重新构建，保留已有密码
	var finalLines []string
	for _, user := range users {
		pw := existingPasswords[user.Username]
		if pw == "" {
			pw = "placeholder"
		}
		finalLines = append(finalLines, user.Username+":"+pw)
	}

	if err := os.WriteFile(configPath, []byte(strings.Join(finalLines, "\n")+"\n"), 0644); err != nil {
		return err
	}

	// 写入每用户配置（带宽限制）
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
			cfgLines = append(cfgLines, fmt.Sprintf("local_max_rate=%d", user.MaxRate*1024))
		}
		if len(cfgLines) > 0 {
			userCfgPath := filepath.Join(userConfigDir, user.Username)
			if err := os.WriteFile(userCfgPath, []byte(strings.Join(cfgLines, "\n")+"\n"), 0644); err != nil {
				log.Printf("警告: 写入用户 %s 配置失败: %v", user.Username, err)
			}
		}
	}

	return nil
}

// syncProFTPDUsers 同步 ProFTPD 用户
// 注意: ProFTPD 通常使用 SQL 后端存储用户，此函数为简单文件解析实现
func syncProFTPDUsers(db *gorm.DB) error {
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

	// 优先使用 ss
	cmd := exec.CommandContext(ctx, "ss", "-tnp")
	output, err := cmd.Output()
	if err != nil {
		// 回退到 netstat
		cmd = exec.CommandContext(ctx, "netstat", "-tnp")
		output, err = cmd.Output()
		if err != nil {
			return connections, nil
		}
	}

	lines := strings.Split(string(output), "\n")
	re := regexp.MustCompile(`\s+(\S+)\s+(\S+)\s+\S+\s+\S+\s+users:\(\("([^"]+)",pid=(\d+)`)

	for _, line := range lines {
		if !strings.Contains(line, ":21 ") && !strings.Contains(line, ":20 ") {
			// 检查被动端口范围 30000-31000
			matched := false
			for port := 30000; port <= 31000; port += 1000 {
				if strings.Contains(line, fmt.Sprintf(":%d ", port)) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		// 解析连接
		parts := strings.Fields(line)
		if len(parts) >= 5 {
			conn := FTPConnection{
				State: parts[1],
			}

			// 解析远程地址
			remoteAddr := parts[4]

			if idx := strings.LastIndex(remoteAddr, ":"); idx > 0 {
				conn.ClientIP = remoteAddr[:idx]
				conn.ClientPort = remoteAddr[idx+1:]
			}

			// 尝试从 ss 输出中提取进程信息
			if matches := re.FindStringSubmatch(line); len(matches) > 4 {
				conn.PID = matches[4]
				conn.User = matches[3]
			}

			// 过滤掉非ESTABLISHED和非LISTEN状态
			if conn.State == "ESTAB" || conn.State == "ESTABLISHED" {
				connections = append(connections, conn)
			}
		}
	}

	return connections, nil
}

// GetConnectionCount 获取FTP活跃连接数
func GetConnectionCount() (int, error) {
	conns, err := GetActiveConnections()
	if err != nil {
		return 0, err
	}
	return len(conns), nil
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
func GetTransferLogs(limit int, username string) ([]FTPTransferLog, error) {
	if limit <= 0 {
		limit = 100
	}

	var logs []FTPTransferLog

	// 尝试读取 xferlog 格式
	logPaths := []string{
		"/var/log/xferlog",
		"/var/log/vsftpd.log",
		"/var/log/vsftpd/vsftpd.log",
	}

	for _, logPath := range logPaths {
		result, err := parseTransferLog(logPath, limit, username)
		if err == nil && len(result) > 0 {
			logs = result
			break
		}
	}

	return logs, nil
}

// parseTransferLog 解析传输日志文件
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

		entry := parseXferlogLine(line)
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
		return logs[i].Time > logs[j].Time
	})

	if len(logs) > limit {
		logs = logs[:limit]
	}

	return logs, nil
}

// parseXferlogLine 解析 xferlog 格式的单行
// 格式: Wed Jun 30 21:49:08 1999 1 192.168.1.1 42 /home/user/file.txt b _ o r user ftp 0 * c
func parseXferlogLine(line string) *FTPTransferLog {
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
		if parts[11] == "o" {
			entry.Direction = "upload"
		} else {
			entry.Direction = "download"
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

// GetTransferLogStats 获取传输日志统计
func GetTransferLogStats() (map[string]interface{}, error) {
	logs, err := GetTransferLogs(10000, "")
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total_transfers": len(logs),
		"total_upload":    0,
		"total_download":  0,
		"total_bytes":     int64(0),
	}

	var uploadCount, downloadCount int
	var totalBytes int64
	for _, l := range logs {
		totalBytes += l.FileSize
		if l.Direction == "upload" {
			uploadCount++
		} else {
			downloadCount++
		}
	}
	stats["total_upload"] = uploadCount
	stats["total_download"] = downloadCount
	stats["total_bytes"] = totalBytes

	return stats, nil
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
		_ = os.WriteFile(backupPath, data, 0644)
	}

	return os.WriteFile(targetPath, []byte(content), 0644)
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

// GetUserDiskUsage 获取FTP用户的磁盘使用情况
func GetUserDiskUsage(db *gorm.DB) ([]FTPDiskUsage, error) {
	var users []FTPUser
	if err := db.Find(&users).Error; err != nil {
		return nil, err
	}

	var usages []FTPDiskUsage
	for _, user := range users {
		usage := FTPDiskUsage{
			Username: user.Username,
		}

		// 使用 du 命令获取目录大小
		if user.RootDir != "" && user.RootDir != "/" {
			ctx, cancel := timeoutCtx(5 * time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "du", "-sb", user.RootDir)
			output, err := cmd.Output()
			if err == nil {
				parts := strings.Fields(string(output))
				if len(parts) >= 2 {
					usage.UsedBytes, _ = strconv.ParseInt(parts[0], 10, 64)
					usage.UsedHuman = humanizeBytes(usage.UsedBytes)
				}
			}

			// 获取文件数量
			ctx2, cancel2 := timeoutCtx(5 * time.Second)
			defer cancel2()
			cmd2 := exec.CommandContext(ctx2, "find", user.RootDir, "-type", "f")
			output2, err := cmd2.Output()
			if err == nil {
				usage.FileCount = len(strings.Split(strings.TrimSpace(string(output2)), "\n"))
				if strings.TrimSpace(string(output2)) == "" {
					usage.FileCount = 0
				}
			}
		}

		usages = append(usages, usage)
	}

	return usages, nil
}

// humanizeBytes 将字节数转换为人类可读格式
func humanizeBytes(bytes int64) string {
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

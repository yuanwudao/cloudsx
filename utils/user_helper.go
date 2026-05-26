package utils

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"fmt"
	"math/big"
	mrand "math/rand"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

var (
	// lookupUsername 用于查询已有用户（宽松，允许点号、大写等真实系统用户名）
	lookupUsername = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.-]{0,31}$`)
	// createUsername 用于创建新用户（严格，仅小写字母数字下划线连字符）
	createUsername = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)
)

// UserInfo 表示系统用户的信息
type UserInfo struct {
	Username string   `json:"username"`
	UID      string   `json:"uid"`
	GID      string   `json:"gid"`
	FullName string   `json:"full_name"`
	HomeDir  string   `json:"home_dir"`
	Shell    string   `json:"shell"`
	Groups   []string `json:"groups"`
	Locked   bool     `json:"locked"`
}

// UserListResult 用户列表查询结果（分页）
type UserListResult struct {
	Total int        `json:"total"`
	List  []UserInfo `json:"list"`
}

// validateLookup 校验用户名用于查询（宽松）
func validateLookup(username string) error {
	if username == "" {
		return fmt.Errorf("用户名不能为空")
	}
	if !lookupUsername.MatchString(username) {
		return fmt.Errorf("用户名格式不合法: %s", username)
	}
	return nil
}

// ValidateCreate 校验用户名用于创建（严格）
func ValidateCreate(username string) error {
	if username == "" {
		return fmt.Errorf("用户名不能为空")
	}
	if !createUsername.MatchString(username) {
		return fmt.Errorf("用户名格式不合法，需以小写字母开头，仅允许小写字母、数字、下划线和连字符")
	}
	return nil
}

// escapePS 单引号转义，用于 PowerShell 命令
func escapePS(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// GetProcessUsername 获取当前进程运行的用户名
func GetProcessUsername() string {
	username := os.Getenv("USER")
	if username == "" {
		username = os.Getenv("USERNAME")
	}
	return username
}

// GetAllUsers 获取系统用户列表（支持分页和搜索）
func GetAllUsers(offset, limit int, search string) (*UserListResult, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 30
	}

	var allUsers []UserInfo
	var err error

	if runtime.GOOS == "windows" {
		allUsers, err = getAllUsersWindows()
	} else {
		allUsers, err = getAllUsersUnix()
	}
	if err != nil {
		return nil, err
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		var filtered []UserInfo
		for _, u := range allUsers {
			if strings.Contains(strings.ToLower(u.Username), searchLower) ||
				strings.Contains(strings.ToLower(u.FullName), searchLower) {
				filtered = append(filtered, u)
			}
		}
		allUsers = filtered
	}

	total := len(allUsers)
	if offset >= total {
		offset = 0
	}
	end := offset + limit
	if end > total {
		end = total
	}

	return &UserListResult{
		Total: total,
		List:  allUsers[offset:end],
	}, nil
}

// GetCurrentSystemUser 获取当前运行进程的系统用户信息
func GetCurrentSystemUser() (*UserInfo, error) {
	username := GetProcessUsername()
	if username == "" {
		return nil, fmt.Errorf("无法获取当前用户名")
	}
	return GetUserByUsername(username)
}

// GetUserByUsername 通过用户名获取用户详细信息（包含组和锁定状态）
func GetUserByUsername(username string) (*UserInfo, error) {
	if err := validateLookup(username); err != nil {
		return nil, err
	}
	if runtime.GOOS == "windows" {
		return getUserByUsernameWindows(username)
	}
	return getUserByUsernameUnix(username)
}

// UserExists 检查用户是否存在
func UserExists(username string) (bool, error) {
	_, err := GetUserByUsername(username)
	if err != nil {
		if strings.Contains(err.Error(), "不存在") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// CreateUser 创建新用户，返回生成的密码（Windows 未指定密码时为随机密码，Unix 为空）
func CreateUser(username, fullName, password string) (string, error) {
	if err := ValidateCreate(username); err != nil {
		return "", err
	}
	if fullName == "" {
		fullName = username
	}
	if runtime.GOOS == "windows" {
		return createUserWindows(username, fullName, password)
	}
	return "", createUserUnix(username, fullName, password)
}

// UpdateUserFullName 修改用户全名/注释
func UpdateUserFullName(username, fullName string) error {
	if err := validateLookup(username); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		return updateFullNameWindows(username, fullName)
	}
	return updateFullNameUnix(username, fullName)
}

// SetUserPassword 设置用户密码
func SetUserPassword(username, password string) error {
	if err := validateLookup(username); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		return setPasswordWindows(username, password)
	}
	return setPasswordUnix(username, password)
}

// LockUser 锁定用户账户
func LockUser(username string) error {
	if err := validateLookup(username); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("net", "user", username, "/active:no")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("锁定用户失败: %v，输出: %s", err, string(output))
		}
		return nil
	}
	cmd := exec.Command("usermod", "-L", username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("锁定用户失败: %v，输出: %s", err, string(output))
	}
	return nil
}

// UnlockUser 解锁用户账户
func UnlockUser(username string) error {
	if err := validateLookup(username); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("net", "user", username, "/active:yes")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("解锁用户失败: %v，输出: %s", err, string(output))
		}
		return nil
	}
	cmd := exec.Command("usermod", "-U", username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("解锁用户失败: %v，输出: %s", err, string(output))
	}
	return nil
}

// DeleteUser 删除用户
func DeleteUser(username string) error {
	if err := validateLookup(username); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		return deleteUserWindows(username)
	}
	return deleteUserUnix(username)
}

var groupName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.-]{0,31}$`)

func validateGroup(name string) error {
	if name == "" {
		return fmt.Errorf("组名不能为空")
	}
	if !groupName.MatchString(name) {
		return fmt.Errorf("组名格式不合法: %s", name)
	}
	return nil
}

// AddUserToGroup 将用户添加到系统组
func AddUserToGroup(username, group string) error {
	if err := validateLookup(username); err != nil {
		return err
	}
	if err := validateGroup(group); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("net", "localgroup", group, username, "/add")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("添加用户到组失败: %v，输出: %s", err, string(output))
		}
		return nil
	}
	cmd := exec.Command("usermod", "-aG", group, username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("添加用户到组失败: %v，输出: %s", err, string(output))
	}
	return nil
}

// RemoveUserFromGroup 将用户从系统组中移除
func RemoveUserFromGroup(username, group string) error {
	if err := validateLookup(username); err != nil {
		return err
	}
	if err := validateGroup(group); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("net", "localgroup", group, username, "/delete")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("从组移除用户失败: %v，输出: %s", err, string(output))
		}
		return nil
	}
	cmd := exec.Command("gpasswd", "-d", username, group)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("从组移除用户失败: %v，输出: %s", err, string(output))
	}
	return nil
}

// --- 内部函数 ---

func executeCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	if err != nil {
		stderr := strings.TrimSpace(errOut.String())
		if stderr != "" {
			return "", fmt.Errorf("执行命令 %s %v 失败: %v, stderr: %s", name, args, err, stderr)
		}
		return "", fmt.Errorf("执行命令 %s %v 失败: %v", name, args, err)
	}
	return strings.TrimSpace(out.String()), nil
}

// /etc/passwd 格式: name:passwd:UID:GID:GECOS:home:shell
func getUserByUsernameUnix(username string) (*UserInfo, error) {
	passwdInfo, err := executeCommand("getent", "passwd", username)
	if err != nil {
		return nil, fmt.Errorf("用户 %s 不存在", username)
	}

	fields := strings.Split(passwdInfo, ":")
	if len(fields) < 7 {
		return nil, fmt.Errorf("无法解析用户信息")
	}

	info := &UserInfo{
		Username: fields[0],
		UID:      fields[2], // UID
		GID:      fields[3], // GID
		FullName: fields[4], // GECOS/注释
		HomeDir:  fields[5], // 家目录
		Shell:    fields[6], // 登录 Shell
		Groups:   []string{},
	}

	// 获取用户组列表
	groupsStr, err := executeCommand("id", "-Gn", username)
	if err == nil && groupsStr != "" {
		for _, g := range strings.Fields(groupsStr) {
			info.Groups = append(info.Groups, g)
		}
	}

	// 检查账户锁定状态 (passwd -S 输出: "username PS/LK ...")
	statusStr, err := executeCommand("passwd", "-S", username)
	if err == nil {
		parts := strings.Fields(statusStr)
		if len(parts) >= 2 && parts[1] == "LK" {
			info.Locked = true
		}
	}

	return info, nil
}

func getUserByUsernameWindows(username string) (*UserInfo, error) {
	cmd := exec.Command("net", "user", username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if strings.Contains(string(output), "找不到用户名") {
			return nil, fmt.Errorf("用户 %s 不存在", username)
		}
		return nil, fmt.Errorf("获取用户信息失败: %v，输出: %s", err, string(output))
	}

	info := &UserInfo{
		Username: username,
		Groups:   []string{},
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// FullName: 中文 / 英文
		if strings.HasPrefix(line, "全名") || strings.HasPrefix(line, "Full Name") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				info.FullName = strings.TrimSpace(parts[1])
			}
		} else if strings.HasPrefix(line, "用户的注释") || strings.HasPrefix(line, "User's comment") || strings.HasPrefix(line, "Comment") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				info.FullName = strings.TrimSpace(parts[1])
			}
		} else if strings.HasPrefix(line, "主目录") || strings.HasPrefix(line, "Home directory") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				info.HomeDir = strings.TrimSpace(parts[1])
			}
		} else if strings.Contains(line, "帐户启用") || strings.Contains(line, "Account active") ||
			strings.Contains(line, "帐户活动") || strings.Contains(line, "Account enabled") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				val := strings.TrimSpace(parts[1])
				info.Locked = strings.Contains(val, "No") || strings.Contains(val, "否")
			}
		}
	}

	// PowerShell 获取 SID
	safeName := escapePS(username)
	cmd = exec.Command("powershell", "-NoProfile", "-Command",
		fmt.Sprintf("(Get-CimInstance Win32_UserAccount -Filter \"Name='%s'\").SID", safeName))
	output, err = cmd.Output()
	if err == nil {
		sid := strings.TrimSpace(string(output))
		if strings.HasPrefix(sid, "S-1-5-21") {
			info.UID = sid
			info.GID = sid
		}
	}

	return info, nil
}

func createUserUnix(username, fullName, password string) error {
	// 无密码时锁定账户，防止无密码登录
	args := []string{"-m", "-c", fullName}
	if password == "" {
		args = append(args, "-L")
	}
	args = append(args, username)

	cmd := exec.Command("useradd", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("创建用户失败: %v，输出: %s", err, string(output))
	}

	if password != "" {
		if err := setPasswordUnix(username, password); err != nil {
			return fmt.Errorf("用户已创建但设置密码失败: %v", err)
		}
	}

	return nil
}

func createUserWindows(username, fullName, password string) (string, error) {
	if password == "" {
		password = generateRandomPassword()
	}

	safeFullName := strings.ReplaceAll(fullName, `"`, "")
	cmd := exec.Command("net", "user", username, password, "/add", fmt.Sprintf("/fullname:\"%s\"", safeFullName))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("创建用户失败: %v，输出: %s", err, string(output))
	}

	safeName := escapePS(username)
	cmd = exec.Command("powershell", "-NoProfile", "-Command",
		fmt.Sprintf("Set-LocalUser -Name '%s' -PasswordNeverExpires $true", safeName))
	_, err = cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("设置用户密码永不过期失败: %v", err)
	}

	return password, nil
}

func setPasswordUnix(username, password string) error {
	cmd := exec.Command("chpasswd")
	cmd.Stdin = strings.NewReader(username + ":" + password)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("设置密码失败: %v，输出: %s", err, string(output))
	}
	return nil
}

func setPasswordWindows(username, password string) error {
	cmd := exec.Command("net", "user", username, password)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("设置密码失败: %v，输出: %s", err, string(output))
	}
	return nil
}

func updateFullNameUnix(username, fullName string) error {
	cmd := exec.Command("usermod", "-c", fullName, username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("修改用户全名失败: %v，输出: %s", err, string(output))
	}
	return nil
}

func updateFullNameWindows(username, fullName string) error {
	safeName := escapePS(username)
	safeFullName := escapePS(fullName)
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		fmt.Sprintf("Set-LocalUser -Name '%s' -FullName '%s'", safeName, safeFullName))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("修改用户全名失败: %v，输出: %s", err, string(output))
	}
	return nil
}

func generateRandomPassword() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()"
	result := make([]byte, 16)
	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			result[i] = chars[mrand.Intn(len(chars))]
			continue
		}
		result[i] = chars[n.Int64()]
	}
	return string(result)
}

func deleteUserUnix(username string) error {
	cmd := exec.Command("userdel", "-r", username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("删除用户失败: %v，输出: %s", err, string(output))
	}
	return nil
}

func deleteUserWindows(username string) error {
	cmd := exec.Command("net", "user", username, "/delete")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("删除用户失败: %v，输出: %s", err, string(output))
	}
	return nil
}

// Windows 特殊账户过滤列表
var windowsSpecialAccounts = map[string]bool{
	"Administrator":      true,
	"DefaultAccount":     true,
	"DefaultUser":        true,
	"defaultuser0":       true,
	"defaultuser1":       true,
	"Guest":              true,
	"WDAGUtilityAccount": true,
	"HelpAssistant":      true,
}

func getAllUsersWindows() ([]UserInfo, error) {
	cmd := exec.Command("net", "user")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("获取用户列表失败: %v，输出: %s", err, string(output))
	}

	var users []UserInfo
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	inUserList := false
	detailCount := 0
	const maxDetail = 50

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.Contains(line, "-------------------------------------------------------------------------------") {
			if !inUserList {
				inUserList = true
				continue
			} else {
				break
			}
		}

		if inUserList && line != "" {
			usernames := strings.Fields(line)
			for _, username := range usernames {
				if strings.HasPrefix(username, "$") || windowsSpecialAccounts[username] {
					continue
				}

				if detailCount < maxDetail {
					user, err := getUserByUsernameWindows(username)
					if err == nil {
						users = append(users, *user)
					} else {
						users = append(users, UserInfo{Username: username, Groups: []string{}})
					}
					detailCount++
				} else {
					users = append(users, UserInfo{Username: username, Groups: []string{}})
				}
			}
		}
	}

	return users, nil
}

// /etc/passwd 格式: name:passwd:UID:GID:GECOS:home:shell
func getAllUsersUnix() ([]UserInfo, error) {
	// 读取 /etc/shadow 获取锁定状态
	lockedMap := make(map[string]bool)
	if shadowFile, err := os.Open("/etc/shadow"); err == nil {
		defer shadowFile.Close()
		shadowScanner := bufio.NewScanner(shadowFile)
		for shadowScanner.Scan() {
			line := shadowScanner.Text()
			fields := strings.Split(line, ":")
			if len(fields) >= 2 {
				pw := fields[1]
				// 密码字段以 ! 或 !! 或 * 开头表示锁定
				lockedMap[fields[0]] = strings.HasPrefix(pw, "!") || strings.HasPrefix(pw, "*")
			}
		}
	}

	file, err := os.Open("/etc/passwd")
	if err != nil {
		return nil, fmt.Errorf("无法读取用户列表: %v", err)
	}
	defer file.Close()

	const minUID = 1000

	var users []UserInfo
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, ":")
		if len(fields) < 7 {
			continue
		}

		uid, err := strconv.Atoi(fields[2])
		if err != nil {
			continue
		}

		if uid >= minUID {
			users = append(users, UserInfo{
				Username: fields[0],
				UID:      fields[2], // UID
				GID:      fields[3], // GID
				FullName: fields[4], // GECOS/注释
				HomeDir:  fields[5], // 家目录
				Shell:    fields[6], // 登录 Shell
				Groups:   []string{},
				Locked:   lockedMap[fields[0]],
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取用户列表时发生错误: %v", err)
	}

	return users, nil
}

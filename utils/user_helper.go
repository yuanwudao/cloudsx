package utils

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"bytes"
)

// UserInfo 表示系统用户的信息
type UserInfo struct {
	Username string // 用户名
	UID      string // 用户ID (Unix) 或安全标识符 (Windows)
	GID      string // 组ID (Unix) 或安全标识符 (Windows)
	FullName string // 全名或注释
	HomeDir  string // 主目录
}

// GetAllUsers 获取系统中所有用户的列表
func GetAllUsers() ([]UserInfo, error) {
	if runtime.GOOS == "windows" {
		return getAllUsersWindows()
	}
	return getAllUsersUnix()
}

// GetCurrentSystemUser 获取当前系统用户信息
func GetCurrentSystemUser() (*UserInfo, error) {
	username := os.Getenv("USER")
	if username == "" {
		username = os.Getenv("USERNAME") // Windows环境
	}
	if username == "" {
		return nil, fmt.Errorf("无法获取当前用户名")
	}
	
	return GetUserByUsername(username)
}

// GetUserByUsername 通过用户名获取用户信息
func GetUserByUsername(username string) (*UserInfo, error) {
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

// CreateUser 创建新用户
func CreateUser(username, fullName string) error {
	if runtime.GOOS == "windows" {
		return createUserWindows(username, fullName)
	}
	return createUserUnix(username, fullName)
}

// DeleteUser 删除用户
func DeleteUser(username string) error {
	if runtime.GOOS == "windows" {
		return deleteUserWindows(username)
	}
	return deleteUserUnix(username)
}

// executeCommand 封装执行命令的逻辑
func executeCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("执行命令 %s %v 失败: %v", name, args, err)
	}
	return strings.TrimSpace(out.String()), nil
}

// 内部函数：Unix系统获取用户信息
func getUserByUsernameUnix(username string) (*UserInfo, error) {
	cmd := exec.Command("id", "-u", username)
	uidBytes, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if exitErr.ExitCode() == 1 {
				return nil, fmt.Errorf("用户 %s 不存在", username)
			}
		}
		return nil, fmt.Errorf("获取用户UID失败: %v", err)
	}
	uid := strings.TrimSpace(string(uidBytes))

	cmd = exec.Command("id", "-g", username)
	gidBytes, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("获取用户GID失败: %v", err)
	}
	gid := strings.TrimSpace(string(gidBytes))
	// 获取用户注释
	passwdInfo, err := executeCommand("getent", "passwd", username)
	if err != nil {
		return nil, err
	}
	fields := strings.Split(passwdInfo, ":")
	if len(fields) < 5 {
		return nil, fmt.Errorf("无法解析用户注释信息")
	}
	comment := fields[4]

	cmd = exec.Command("sh", "-c", fmt.Sprintf("getent passwd %s | cut -d: -f6", username))
	homeBytes, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("获取用户主目录失败: %v", err)
	}
	homeDir := strings.TrimSpace(string(homeBytes))

	return &UserInfo{
		Username: username,
		UID:      uid,
		GID:      gid,
		FullName: comment,
		HomeDir:  homeDir,
	}, nil
}

// 内部函数：Windows系统获取用户信息
func getUserByUsernameWindows(username string) (*UserInfo, error) {
	cmd := exec.Command("net", "user", username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if strings.Contains(string(output), "找不到用户名") {
			return nil, fmt.Errorf("用户 %s 不存在", username)
		}
		return nil, fmt.Errorf("获取用户信息失败: %v，输出: %s", err, string(output))
	}

	userInfo := &UserInfo{Username: username}
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "全名") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				userInfo.FullName = strings.TrimSpace(parts[1])
			}
		} else if strings.HasPrefix(line, "用户的注释") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				userInfo.FullName = strings.TrimSpace(parts[1])
			}
		} else if strings.HasPrefix(line, "主目录") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				userInfo.HomeDir = strings.TrimSpace(parts[1])
			}
		}
	}

	cmd = exec.Command("wmic", "useraccount", "where", fmt.Sprintf("Name='%s'", username), "get", "SID")
	output, err = cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "S-1-5-21") {
				userInfo.UID = line
				userInfo.GID = line // 在Windows中没有直接对应的GID
				break
			}
		}
	}

	return userInfo, nil
}

// 内部函数：Unix系统创建用户
func createUserUnix(username, fullName string) error {
	cmd := exec.Command("useradd", "-m", "-c", fullName, username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("创建用户失败: %v，输出: %s", err, string(output))
	}
	return nil
}

// 内部函数：Windows系统创建用户
func createUserWindows(username, fullName string) error {
	// 生成随机密码（Windows要求用户有密码）
	password := generateRandomPassword()
	
	// 使用net user命令创建用户
	cmd := exec.Command("net", "user", username, password, "/add", fmt.Sprintf("/fullname:\"%s\"", fullName))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("创建用户失败: %v，输出: %s", err, string(output))
	}
	
	// 设置用户下次登录时不需要更改密码
	cmd = exec.Command("wmic", "useraccount", "where", fmt.Sprintf("Name='%s'", username), "set", "PasswordExpires=FALSE")
	_, err = cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("设置用户密码永不过期失败: %v", err)
	}
	
	return nil
}

// 内部函数：生成随机密码
func generateRandomPassword() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()"
	result := make([]byte, 16)
	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			result[i] = chars[i%len(chars)]
			continue
		}
		result[i] = chars[n.Int64()]
	}
	return string(result)
}

// 内部函数：Unix系统删除用户
func deleteUserUnix(username string) error {
	cmd := exec.Command("userdel", "-r", username)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("删除用户失败: %v，输出: %s", err, string(output))
	}
	return nil
}

// 内部函数：Windows系统删除用户
func deleteUserWindows(username string) error {
	cmd := exec.Command("net", "user", username, "/delete")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("删除用户失败: %v，输出: %s", err, string(output))
	}
	return nil
}

// 内部函数：Windows系统获取所有用户
func getAllUsersWindows() ([]UserInfo, error) {
	cmd := exec.Command("net", "user")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("获取用户列表失败: %v，输出: %s", err, string(output))
	}

	var users []UserInfo
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	inUserList := false
	userCount := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 检测用户列表的开始
		if strings.Contains(line, "-------------------------------------------------------------------------------") {
			if !inUserList {
				inUserList = true
				continue
			} else {
				break // 列表结束
			}
		}

		if inUserList && line != "" {
			// 分割行中的用户名（每行可能包含多个用户名）
			usernames := strings.Fields(line)
			for _, username := range usernames {
				// 跳过内置账户和特殊账户
				if strings.HasPrefix(username, "$") || 
					strings.Contains(username, "Guest") || 
					strings.Contains(username, "HelpAssistant") ||
					strings.Contains(username, "DefaultAccount") {
					continue
				}
				
				userCount++
				// 为了避免性能问题，限制获取详细信息的用户数量
				if userCount <= 20 { 
					user, err := getUserByUsernameWindows(username)
					if err == nil {
						users = append(users, *user)
					}
				} else {
					// 对于超过限制的用户，只添加基本信息
					users = append(users, UserInfo{
						Username: username,
					})
				}
			}
		}
	}

	return users, nil
}

// 内部函数：Unix系统获取所有用户
func getAllUsersUnix() ([]UserInfo, error) {
	file, err := os.Open("/etc/passwd")
	if err != nil {
		return nil, fmt.Errorf("无法读取用户列表: %v", err)
	}
	defer file.Close()

	var users []UserInfo
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, ":")
		if len(fields) >= 7 {
			users = append(users, UserInfo{
				Username: fields[0],
				UID:      fields[2],
				GID:      fields[3],
				FullName: fields[4],
				HomeDir:  fields[5],
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取用户列表时发生错误: %v", err)
	}

	return users, nil
}
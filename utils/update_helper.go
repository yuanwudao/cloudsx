package utils

import (
	"strings"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/nabin13862715183/cloudsx/config"
)

// UpdateInfo 表示服务器返回的更新信息
type UpdateInfo struct {
	Version string `json:"version"`
	URL     string `json:"url"`
}

// Updater 负责处理应用程序的更新
type Updater struct {
	CurrentVersion string
	UpdateURL      string
	TempDir        string
}

// NewUpdater 创建一个新的更新器实例
func NewUpdater(currentVersion, updateURL string) *Updater {
	return &Updater{
		CurrentVersion: currentVersion,
		UpdateURL:      updateURL,
		TempDir:        os.TempDir(),
	}
}

// CheckForUpdate 检查是否有可用更新
func (u *Updater) CheckForUpdate() (bool, *UpdateInfo, error) {
	resp, err := http.Get(u.UpdateURL)
	if err != nil {
		return false, nil, fmt.Errorf("获取更新信息失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, nil, fmt.Errorf("获取更新信息失败，状态码: %d", resp.StatusCode)
	}

	var updateInfo UpdateInfo
	if err := json.NewDecoder(resp.Body).Decode(&updateInfo); err != nil {
		return false, nil, fmt.Errorf("解析更新信息失败: %v", err)
	}

	if u.compareVersions(updateInfo.Version, u.CurrentVersion) > 0 {
		return true, &updateInfo, nil
	}

	return false, nil, nil
}

// compareVersions 比较两个版本号
// 返回值: 1(version1 > version2), 0(相等), -1(version1 < version2)
func (u *Updater) compareVersions(version1, version2 string) int {
	v1Parts := strings.Split(version1, ".")
	v2Parts := strings.Split(version2, ".")

	maxParts := len(v1Parts)
	if len(v2Parts) > maxParts {
		maxParts = len(v2Parts)
	}

	for i := 0; i < maxParts; i++ {
		var v1, v2 int
		var err error

		if i < len(v1Parts) {
			v1, err = strconv.Atoi(v1Parts[i])
			if err != nil {
				return -1
			}
		}

		if i < len(v2Parts) {
			v2, err = strconv.Atoi(v2Parts[i])
			if err != nil {
				return 1
			}
		}

		if v1 > v2 {
			return 1
		} else if v1 < v2 {
			return -1
		}
	}

	return 0
}

// DownloadUpdate 下载更新文件到临时目录
func (u *Updater) ApplyUpdate(updateInfo *UpdateInfo) error {
	cfg := config.Get()

	if cfg == nil || cfg.Data == "" {
		return fmt.Errorf("配置未加载或数据目录字段为空")
	}

	versionDir := filepath.Join(cfg.Data, "version")
	if _, err := os.Stat(versionDir); os.IsNotExist(err) {
        if err := os.MkdirAll(versionDir, 0755); err != nil {
            return fmt.Errorf("创建更新目录失败：%v", err)
        }
    }
	fmt.Printf("更新目录: %s\n", versionDir)
	fileName := filepath.Base(updateInfo.URL)
	filePath := filepath.Join(versionDir, fileName)
	resp, err := http.Get(updateInfo.URL)
	if err != nil {
		return fmt.Errorf("下载安装包请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载安装包请求失败，状态码: %d", resp.StatusCode)
	}
	fmt.Printf("下载文件: %s\n", filePath)
	outFile, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, resp.Body)
	if err != nil {
		os.Remove(filePath)
		return fmt.Errorf("写入文件失败: %w", err)
	}

	currentDir, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取当前可执行文件路径失败: %v", err)
	}
	
	currentDir = filepath.Dir(currentDir)
	fmt.Printf("执行文件目录: %s\n", currentDir)
	err = ExtractTarGz(filePath, versionDir)
	if err != nil {
		return fmt.Errorf("解压失败: %v", err)
	}

	tarPath := RemoveExtension(RemoveExtension(filePath))
	fmt.Printf("解压目录: %s\n", tarPath)
	if err := MoveFiles(tarPath, currentDir, true, false); err != nil {
		return fmt.Errorf("移动文件失败: %v", err)
	}

	exeName := "cloudsx"
	if runtime.GOOS == "windows" {
		exeName = "cloudsx.exe"
	}
	exePath := filepath.Join(currentDir, exeName)
	if runtime.GOOS != "windows" {
		if err := os.Chmod(exePath, 0755); err != nil {
			return fmt.Errorf("设置更新文件权限失败: %v", err)
		}
	}
	fmt.Printf("新版本号： %s\n", updateInfo.Version)
	if err := config.SetConfigValue("version", updateInfo.Version, true); err != nil {
		return fmt.Errorf("设置新版本号失败: %v", err)
	}

	fmt.Println("更新成功，重启应用程序...")
	cmd := exec.Command(exePath, os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = os.Environ()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("重启应用程序失败: %v", err)
	}
	os.Exit(0)
	return nil
}

// ApplyUpdate 应用更新，替换当前二进制文件
// func (u *Updater) ApplyUpdate(updatePath string) error {
// 	// 获取当前可执行文件路径
// 	exePath, err := os.Executable()
// 	if err != nil {
// 		return fmt.Errorf("获取当前可执行文件路径失败: %v", err)
// 	}

// 	// 在Windows上，无法直接替换正在运行的可执行文件
// 	// 我们需要使用一个临时批处理/脚本文件来完成替换
// 	if runtime.GOOS == "windows" {
// 		return u.applyUpdateWindows(updatePath, exePath)
// 	}

// 	// 在Linux/macOS上，我们可以使用os.Rename替换正在运行的可执行文件
// 	return u.applyUpdateUnix(updatePath, exePath)
// }

// applyUpdateUnix 在Unix系统上应用更新
func (u *Updater) applyUpdateUnix(updatePath, exePath string) error {
	// 确保更新文件可执行
	if err := os.Chmod(updatePath, 0755); err != nil {
		return fmt.Errorf("设置更新文件权限失败: %v", err)
	}

	// 备份当前可执行文件
	backupPath := exePath + ".bak"
	if err := os.Rename(exePath, backupPath); err != nil {
		return fmt.Errorf("备份当前可执行文件失败: %v", err)
	}

	// 将更新文件移动到当前可执行文件位置
	if err := os.Rename(updatePath, exePath); err != nil {
		// 恢复备份
		os.Rename(backupPath, exePath)
		return fmt.Errorf("替换可执行文件失败: %v", err)
	}

	// 启动新进程
	fmt.Println("更新成功，重启应用程序...")
	cmd := exec.Command(exePath, os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = os.Environ()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("重启应用程序失败: %v", err)
	}
	os.Exit(0)
	return nil
}

// applyUpdateWindows 在Windows上应用更新
func (u *Updater) applyUpdateWindows(updatePath, exePath string) error {
	// 创建一个批处理文件来执行更新和重启
	batPath := filepath.Join(u.TempDir, "update.bat")
	batContent := fmt.Sprintf(`
@echo off
timeout /t 2 /nobreak > nul
move /Y "%s" "%s" > nul
start "" "%s" %s
del /F /Q "%s" > nul
`,
		updatePath, exePath, exePath, strings.Join(os.Args[1:], " "), batPath)

	// 写入批处理文件
	if err := os.WriteFile(batPath, []byte(batContent), 0755); err != nil {
		return fmt.Errorf("创建更新脚本失败: %v", err)
	}

	// 启动批处理文件并退出当前进程
	cmd := exec.Command("cmd", "/C", batPath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动更新脚本失败: %v", err)
	}

	// 给批处理文件一些时间启动，然后退出
	time.Sleep(500 * time.Millisecond)
	os.Exit(0)

	return nil // 不会执行到这里
}

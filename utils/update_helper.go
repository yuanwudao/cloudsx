package utils

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nabin13862715183/cloudsx/config"
)

// PlatformFile 单个平台的下载信息
type PlatformFile struct {
	URL  string `json:"url"`
	Hash string `json:"hash"`
}

// UpdateInfo 表示服务器返回的更新信息
type UpdateInfo struct {
	Version   string                 `json:"version"`
	URL       string                 `json:"url"`
	Hash      string                 `json:"hash"`
	Changelog string                 `json:"changelog"`
	Platforms map[string]PlatformFile `json:"platforms"`
}

// Updater 负责处理应用程序的更新
type Updater struct {
	CurrentVersion string
	UpdateURL      string
}

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

var updateMu sync.Mutex

// 缓存上次检查结果
var (
	cachedUpdate     *UpdateInfo
	cachedUpdateTime time.Time
	cachedMu         sync.RWMutex
)

const cacheTTL = 10 * time.Minute

// NewUpdater 创建一个新的更新器实例
func NewUpdater(currentVersion, updateURL string) *Updater {
	return &Updater{
		CurrentVersion: currentVersion,
		UpdateURL:      updateURL,
	}
}

// GetCachedUpdate 获取缓存的更新信息，超过 10 分钟返回 nil
func GetCachedUpdate() *UpdateInfo {
	cachedMu.RLock()
	defer cachedMu.RUnlock()
	if cachedUpdate != nil && time.Since(cachedUpdateTime) < cacheTTL {
		return cachedUpdate
	}
	return nil
}

// CheckForUpdate 检查是否有可用更新
func (u *Updater) CheckForUpdate() (bool, *UpdateInfo, error) {
	resp, err := httpClient.Get(u.UpdateURL)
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

	// 填充当前平台的下载信息
	u.resolvePlatform(&updateInfo)

	if compareVersions(updateInfo.Version, u.CurrentVersion) > 0 {
		info := &UpdateInfo{
			Version:   updateInfo.Version,
			URL:       updateInfo.URL,
			Hash:      updateInfo.Hash,
			Changelog: updateInfo.Changelog,
		}
		// 缓存结果
		cachedMu.Lock()
		cachedUpdate = info
		cachedUpdateTime = time.Now()
		cachedMu.Unlock()
		return true, info, nil
	}

	return false, nil, nil
}

// resolvePlatform 从 platforms 中解析当前平台的下载地址
func (u *Updater) resolvePlatform(info *UpdateInfo) {
	if len(info.Platforms) == 0 {
		return
	}
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x86_64"
	}
	key := runtime.GOOS + "-" + arch
	if pf, ok := info.Platforms[key]; ok {
		info.URL = pf.URL
		info.Hash = pf.Hash
	}
}

// compareVersions 比较两个版本号
func compareVersions(version1, version2 string) int {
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

// DownloadAndPrepare 下载更新包、校验哈希、解压并替换文件
func (u *Updater) DownloadAndPrepare(updateInfo *UpdateInfo) (string, error) {
	if !updateMu.TryLock() {
		return "", fmt.Errorf("更新正在进行中，请稍后再试")
	}
	defer updateMu.Unlock()

	cfg := config.Get()
	if cfg == nil || cfg.Data == "" {
		return "", fmt.Errorf("配置未加载或数据目录字段为空")
	}

	versionDir := filepath.Join(cfg.Data, "version")
	if err := os.MkdirAll(versionDir, 0755); err != nil {
		return "", fmt.Errorf("创建更新目录失败: %v", err)
	}

	fileName := filepath.Base(updateInfo.URL)
	filePath := filepath.Join(versionDir, fileName)

	downloadClient := &http.Client{
		Timeout: 5 * time.Minute,
	}
	req, err := http.NewRequest("GET", updateInfo.URL, nil)
	if err != nil {
		return "", fmt.Errorf("创建下载请求失败: %v", err)
	}
	req.Header.Set("User-Agent", "CloudSX/"+u.CurrentVersion)
	resp, err := downloadClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载安装包失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载安装包失败，状态码: %d", resp.StatusCode)
	}

	outFile, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %v", err)
	}
	if _, err := io.Copy(outFile, resp.Body); err != nil {
		outFile.Close()
		os.Remove(filePath)
		return "", fmt.Errorf("写入文件失败: %v", err)
	}
	outFile.Close()

	if updateInfo.Hash != "" {
		if err := verifyFileHash(filePath, updateInfo.Hash); err != nil {
			os.Remove(filePath)
			return "", fmt.Errorf("文件校验失败: %v", err)
		}
	}

	topDir, err := getTarTopLevelDir(filePath)
	if err != nil {
		os.Remove(filePath)
		return "", fmt.Errorf("读取压缩包失败: %v", err)
	}

	if err := ExtractTarGz(filePath, versionDir); err != nil {
		os.Remove(filePath)
		return "", fmt.Errorf("解压失败: %v", err)
	}

	extractedDir := filepath.Join(versionDir, topDir)
	defer func() {
		os.RemoveAll(extractedDir)
		os.Remove(filePath)
	}()

	currentExe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("获取当前可执行文件路径失败: %v", err)
	}
	currentDir := filepath.Dir(currentExe)

	if err := MoveFiles(extractedDir, currentDir, true, false); err != nil {
		return "", fmt.Errorf("移动文件失败: %v", err)
	}

	exeName := "cloudsx"
	if runtime.GOOS == "windows" {
		exeName = "cloudsx.exe"
	}
	exePath := filepath.Join(currentDir, exeName)
	if runtime.GOOS != "windows" {
		if err := os.Chmod(exePath, 0755); err != nil {
			return "", fmt.Errorf("设置更新文件权限失败: %v", err)
		}
	}

	return exePath, nil
}

// verifyFileHash 校验文件的 sha256 哈希值
func verifyFileHash(filePath, expectedHash string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}

	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expectedHash {
		return fmt.Errorf("期望 %s, 实际 %s", expectedHash, actual)
	}
	return nil
}

// getTarTopLevelDir 读取 tar.gz 的第一个条目获取顶层目录名
func getTarTopLevelDir(tarGzPath string) (string, error) {
	f, err := os.Open(tarGzPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return "", err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	header, err := tr.Next()
	if err != nil {
		return "", fmt.Errorf("无法读取压缩包内容: %v", err)
	}

	name := strings.TrimSuffix(header.Name, "/")
	parts := strings.SplitN(name, "/", 2)
	return parts[0], nil
}

package utils

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nabin13862715183/cloudsx/config"
)

const maxExtractFileSize int64 = 500 * 1024 * 1024 // 500MB per file

var safeKeyRegex = regexp.MustCompile(`^[A-Z0-9_]+$`)

var pluginIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var pluginMutexes sync.Map

func pluginMutex(id string) *sync.Mutex {
	v, _ := pluginMutexes.LoadOrStore(id, &sync.Mutex{})
	return v.(*sync.Mutex)
}

type PluginManifest struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	Version      string              `json:"version"`
	Description  string              `json:"description"`
	Author       string              `json:"author"`
	Category     string              `json:"category"`
	Scripts      map[string]string   `json:"scripts"`
	Config       []PluginConfigField `json:"config"`
	Requirements *PluginRequirements `json:"requirements"`
}

type PluginConfigField struct {
	Key     string      `json:"key"`
	Label   string      `json:"label"`
	Type    string      `json:"type"`
	Default any      `json:"default"`
	Options []string    `json:"options"`
}

type PluginRequirements struct {
	OS       []string `json:"os"`
	Commands []string `json:"commands"`
}

type PluginStatus struct {
	Status    string `json:"status"`
	PID       int    `json:"pid"`
	StartedAt string `json:"started_at"`
	LastError string `json:"last_error"`
}

type PluginInfo struct {
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Version     string              `json:"version"`
	Description string              `json:"description"`
	Author      string              `json:"author"`
	Category    string              `json:"category"`
	Status      string              `json:"status"`
	PID         int                 `json:"pid"`
	Installed   bool                `json:"installed"`
	Config      []PluginConfigField `json:"config"`
	Scripts     map[string]string   `json:"scripts"`
}

func pluginBaseDir() string {
	cfg := config.Get()
	if cfg == nil || cfg.Data == "" {
		return "data/plugins"
	}
	return filepath.Join(cfg.Data, "plugins")
}

func pluginDir(id string) string {
	return filepath.Join(pluginBaseDir(), id)
}

func validatePluginID(id string) error {
	if !pluginIDRegex.MatchString(id) {
		return fmt.Errorf("无效的插件ID: %s (仅允许字母、数字、下划线、连字符)", id)
	}
	return nil
}

func readManifest(id string) (*PluginManifest, error) {
	path := filepath.Join(pluginDir(id), "manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 manifest.json 失败: %w", err)
	}
	var m PluginManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("解析 manifest.json 失败: %w", err)
	}
	return &m, nil
}

func readStatus(id string) (*PluginStatus, error) {
	path := filepath.Join(pluginDir(id), "status.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return &PluginStatus{Status: "stopped"}, nil
	}
	var s PluginStatus
	if err := json.Unmarshal(data, &s); err != nil {
		return &PluginStatus{Status: "stopped"}, nil
	}
	return &s, nil
}

func writeStatus(id string, status *PluginStatus) error {
	dir := pluginDir(id)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "status.json"), data, 0644)
}

func isPIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		out, _ := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH").CombinedOutput()
		return strings.Contains(string(out), strconv.Itoa(pid))
	}
	return proc.Signal(nil) == nil
}

func checkAliveStatus(id string) string {
	switch id {
	case "docker-installer":
		CheckDockerStatus()
	case "nginx-installer":
		CheckNginxStatus()
	case "ftp-installer":
		CheckFtpStatus()
	default:
		if containerName, ok := dockerPluginRegistry[id]; ok {
			checkAndWriteDockerStatus(id, containerName)
		} else {
			s, _ := readStatus(id)
			if s.Status == "running" && s.PID > 0 && !isPIDAlive(s.PID) {
				s.Status = "stopped"
				s.PID = 0
				_ = writeStatus(id, s)
			}
			return s.Status
		}
	}
	s, _ := readStatus(id)
	return s.Status
}

func ListPlugins() ([]PluginInfo, error) {
	base := pluginBaseDir()
	if err := os.MkdirAll(base, 0755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, err
	}
	var list []PluginInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		if id == "iptables-installer" {
			continue
		}
		m, err := readManifest(id)
		if err != nil {
			continue
		}
		installed := true
		if id == "docker-installer" {
			_, err := exec.LookPath("docker")
			installed = err == nil
		} else if id == "nginx-installer" {
			_, err := exec.LookPath("nginx")
			installed = err == nil
		} else if id == "ftp-installer" {
			_, err := exec.LookPath("vsftpd")
			installed = err == nil
		} else if IsDockerPlugin(id) {
			_, err := exec.LookPath("docker")
			installed = err == nil
		}
		list = append(list, PluginInfo{
				ID:          m.ID,
				Name:        m.Name,
				Version:     m.Version,
				Description: m.Description,
				Author:      m.Author,
				Category:    m.Category,
				Status:      checkAliveStatus(id),
				Installed:   installed,
				Config:      m.Config,
				Scripts:     m.Scripts,
			})
	}
	return list, nil
}

func PluginCount() (int, error) {
	base := pluginBaseDir()
	if err := os.MkdirAll(base, 0755); err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == "iptables-installer" {
			continue
		}
		if _, err := os.Stat(filepath.Join(base, name, "manifest.json")); err == nil {
			count++
		}
	}
	return count, nil
}

func isPrivateIP(ip net.IP) bool {
	privateRanges := []struct {
		network *net.IPNet
	}{
		{mustParseCIDR("10.0.0.0/8")},
		{mustParseCIDR("172.16.0.0/12")},
		{mustParseCIDR("192.168.0.0/16")},
		{mustParseCIDR("127.0.0.0/8")},
		{mustParseCIDR("169.254.0.0/16")},
		{mustParseCIDR("::1/128")},
		{mustParseCIDR("fc00::/7")},
	}
	for _, r := range privateRanges {
		if r.network.Contains(ip) {
			return true
		}
	}
	return false
}

func mustParseCIDR(s string) *net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return n
}

func InstallFromURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("无效的URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("仅支持 http/https 协议")
	}
	host := parsed.Hostname()
	ips, err := net.LookupIP(host)
	if err != nil {
		return fmt.Errorf("DNS解析失败: %w", err)
	}
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return fmt.Errorf("不允许访问内网地址: %s", ip)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}
	filename := filepath.Base(parsed.Path)
	if filename == "" || filename == "." || filename == "/" {
		filename = "plugin.tar.gz"
	}
	return InstallFromArchive(resp.Body, filename)
}

func InstallFromArchive(src io.Reader, filename string) error {
	base := pluginBaseDir()
	if err := os.MkdirAll(base, 0755); err != nil {
		return err
	}
	tmpDir, err := os.MkdirTemp(base, ".tmp-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".gz":
		err = extractTarGz(src, tmpDir)
	case ".zip":
		err = extractZip(src, tmpDir)
	case ".tar":
		err = extractTar(src, tmpDir)
	default:
		return fmt.Errorf("不支持的压缩格式: %s (支持 .tar.gz, .zip, .tar)", ext)
	}
	if err != nil {
		return fmt.Errorf("解压失败: %w", err)
	}

	manifestPath := findManifest(tmpDir)
	if manifestPath == "" {
		return fmt.Errorf("未找到 manifest.json")
	}
	manifestData, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	var manifest PluginManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return fmt.Errorf("manifest.json 格式错误: %w", err)
	}
	if err := validatePluginID(manifest.ID); err != nil {
		return err
	}

	srcDir := filepath.Dir(manifestPath)
	destDir := pluginDir(manifest.ID)
	mu := pluginMutex(manifest.ID)
	mu.Lock()
	if _, err := os.Stat(destDir); err == nil {
		os.RemoveAll(destDir)
	}
	err = os.Rename(srcDir, destDir)
	mu.Unlock()
	if err != nil {
		return fmt.Errorf("移动插件目录失败: %w", err)
	}

	initPluginConfig(manifest.ID, manifest.Config)
	writeStatus(manifest.ID, &PluginStatus{Status: "stopped"})

	if script, ok := manifest.Scripts["install"]; ok {
		if err := runScript(manifest.ID, script); err != nil {
			return fmt.Errorf("安装脚本执行失败: %w", err)
		}
	}
	return nil
}

func initPluginConfig(id string, fields []PluginConfigField) {
	cfg := make(map[string]any)
	for _, f := range fields {
		cfg[f.Key] = f.Default
	}
	if len(cfg) == 0 {
		return
	}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	_ = os.WriteFile(filepath.Join(pluginDir(id), "config.json"), data, 0644)
}

func StartPlugin(id string) error {
	if err := validatePluginID(id); err != nil {
		return err
	}
	mu := pluginMutex(id)
	mu.Lock()
	defer mu.Unlock()
	m, err := readManifest(id)
	if err != nil {
		return err
	}
	script, ok := m.Scripts["start"]
	if !ok {
		return fmt.Errorf("插件没有 start 脚本")
	}
	if err := runScript(id, script); err != nil {
		writeStatus(id, &PluginStatus{Status: "error", LastError: err.Error()})
		return err
	}
	pid := findPluginPID(id)
	return writeStatus(id, &PluginStatus{
		Status:    "running",
		PID:       pid,
		StartedAt: time.Now().Format(time.RFC3339),
	})
}

func StopPlugin(id string) error {
	if err := validatePluginID(id); err != nil {
		return err
	}
	mu := pluginMutex(id)
	mu.Lock()
	defer mu.Unlock()
	m, err := readManifest(id)
	if err != nil {
		return err
	}
	script, ok := m.Scripts["stop"]
	if !ok {
		return fmt.Errorf("插件没有 stop 脚本")
	}
	if err := runScript(id, script); err != nil {
		writeStatus(id, &PluginStatus{Status: "error", LastError: err.Error()})
		return err
	}
	return writeStatus(id, &PluginStatus{Status: "stopped"})
}

func RestartPlugin(id string) error {
	if err := validatePluginID(id); err != nil {
		return err
	}
	mu := pluginMutex(id)
	mu.Lock()
	defer mu.Unlock()
	m, err := readManifest(id)
	if err != nil {
		return err
	}
	if script, ok := m.Scripts["restart"]; ok {
		return runScript(id, script)
	}
	// inline stop logic (cannot call StopPlugin - would deadlock)
	if stopScript, ok := m.Scripts["stop"]; ok {
		if err := runScript(id, stopScript); err != nil {
			writeStatus(id, &PluginStatus{Status: "error", LastError: err.Error()})
			return fmt.Errorf("停止失败: %w", err)
		}
		writeStatus(id, &PluginStatus{Status: "stopped"})
	}
	time.Sleep(500 * time.Millisecond)
	// inline start logic
	startScript, ok := m.Scripts["start"]
	if !ok {
		return fmt.Errorf("插件没有 start 脚本")
	}
	if err := runScript(id, startScript); err != nil {
		writeStatus(id, &PluginStatus{Status: "error", LastError: err.Error()})
		return err
	}
	pid := findPluginPID(id)
	return writeStatus(id, &PluginStatus{
		Status:    "running",
		PID:       pid,
		StartedAt: time.Now().Format(time.RFC3339),
	})
}

func UninstallPlugin(id string) error {
	if err := validatePluginID(id); err != nil {
		return err
	}
	mu := pluginMutex(id)
	mu.Lock()
	defer mu.Unlock()
	m, err := readManifest(id)
	if err != nil {
		return err
	}
	if script, ok := m.Scripts["uninstall"]; ok {
		if err := runScript(id, script); err != nil {
			return fmt.Errorf("卸载脚本执行失败: %w", err)
		}
	}
	_ = writeStatus(id, &PluginStatus{Status: "stopped"})
	if IsBuiltinPlugin(id) {
		return nil
	}
	return os.RemoveAll(pluginDir(id))
}

func GetPluginConfig(id string) (map[string]any, error) {
	if err := validatePluginID(id); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(pluginDir(id), "config.json"))
	if err != nil {
		return make(map[string]any), nil
	}
	var cfg map[string]any
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func SavePluginConfig(id string, cfg map[string]any) error {
	if err := validatePluginID(id); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(pluginDir(id), "config.json"), data, 0644); err != nil {
		return err
	}
	m, err := readManifest(id)
	if err != nil {
		return nil
	}
	if script, ok := m.Scripts["config"]; ok {
		if err := runScript(id, script); err != nil {
			return fmt.Errorf("配置脚本执行失败: %w", err)
		}
	}
	return nil
}

func GetPluginLogs(id, logFile string) (string, error) {
	if err := validatePluginID(id); err != nil {
		return "", err
	}
	if logFile == "" {
		logFile = "start.log"
	}
	if strings.Contains(logFile, "..") || strings.Contains(logFile, "/") || strings.Contains(logFile, "\\") {
		return "", fmt.Errorf("无效的日志文件名")
	}
	data, err := os.ReadFile(filepath.Join(pluginDir(id), "logs", logFile))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	const maxLogSize = 10 << 20 // 10MB
	if len(data) > maxLogSize {
		data = data[len(data)-maxLogSize:]
	}
	return string(data), nil
}

func ListLogFiles(id string) ([]string, error) {
	if err := validatePluginID(id); err != nil {
		return nil, err
	}
	logsDir := filepath.Join(pluginDir(id), "logs")
	entries, err := os.ReadDir(logsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".log") {
			files = append(files, e.Name())
		}
	}
	return files, nil
}

func runScript(id, script string) error {
	dir := pluginDir(id)
	scriptPath := filepath.Join(dir, script)
	if _, err := os.Stat(scriptPath); err != nil {
		return fmt.Errorf("脚本不存在: %s", script)
	}
	if !isSafePath(dir, scriptPath) {
		return fmt.Errorf("脚本路径不安全: %s", script)
	}
	_ = os.Chmod(scriptPath, 0755)

	logsDir := filepath.Join(dir, "logs")
	_ = os.MkdirAll(logsDir, 0755)
	logName := strings.TrimSuffix(script, filepath.Ext(script)) + ".log"
	logFile, err := os.Create(filepath.Join(logsDir, logName))
	if err != nil {
		return err
	}
	defer logFile.Close()

	envVars := buildEnvVars(id)

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", scriptPath)
	} else {
		cmd = exec.Command("bash", scriptPath)
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), envVars...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	err = cmd.Run()
	if err != nil {
		logFile.Sync()
		logContent, _ := os.ReadFile(filepath.Join(logsDir, logName))
		output := strings.TrimSpace(string(logContent))
		if output != "" {
			return fmt.Errorf("%s\n日志:\n%s", err.Error(), output)
		}
		return err
	}
	return nil
}

func buildEnvVars(id string) []string {
	dir := pluginDir(id)
	env := []string{
		"PLUGIN_ID=" + id,
		"PLUGIN_DIR=" + dir,
		"PLUGIN_PID_FILE=" + filepath.Join(dir, "plugin.pid"),
	}
	cfg, err := GetPluginConfig(id)
	if err == nil {
		for k, v := range cfg {
			envKey := "PLUGIN_" + strings.ToUpper(k)
			if !safeKeyRegex.MatchString(envKey) {
				continue
			}
			val := fmt.Sprintf("%v", v)
			if strings.ContainsAny(val, "\n\r\x00") {
				continue
			}
			env = append(env, envKey+"="+val)
		}
	}
	return env
}

func findPluginPID(id string) int {
	data, err := os.ReadFile(filepath.Join(pluginDir(id), "plugin.pid"))
	if err != nil {
		return 0
	}
	var pid int
	fmt.Sscanf(strings.TrimSpace(string(data)), "%d", &pid)
	return pid
}

func extractTarGz(src io.Reader, dest string) error {
	gzr, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer gzr.Close()
	return extractTarReader(tar.NewReader(gzr), dest)
}

func extractTar(src io.Reader, dest string) error {
	return extractTarReader(tar.NewReader(src), dest)
}

func extractTarReader(tr *tar.Reader, dest string) error {
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		target := filepath.Join(dest, hdr.Name)
		if !isSafePath(dest, target) {
			return fmt.Errorf("不安全的路径: %s", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if hdr.Size > maxExtractFileSize {
				return fmt.Errorf("文件过大: %s (%d bytes)", hdr.Name, hdr.Size)
			}
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			f, err := os.Create(target)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, io.LimitReader(tr, maxExtractFileSize+1)); err != nil {
				f.Close()
				return err
			}
			f.Close()
		}
	}
	return nil
}

func extractZip(src io.Reader, dest string) error {
	tmpFile, err := os.CreateTemp("", "plugin-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()
	if _, err := io.Copy(tmpFile, io.LimitReader(src, maxExtractFileSize)); err != nil {
		return err
	}
	r, err := zip.OpenReader(tmpFile.Name())
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		target := filepath.Join(dest, f.Name)
		if !isSafePath(dest, target) {
			return fmt.Errorf("不安全的路径: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(target, 0755)
			continue
		}
		if f.UncompressedSize64 > uint64(maxExtractFileSize) {
			return fmt.Errorf("文件过大: %s (%d bytes)", f.Name, f.UncompressedSize64)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			out.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(rc, maxExtractFileSize+1))
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func isSafePath(base, target string) bool {
	absBase, err := filepath.Abs(base)
	if err != nil {
		return false
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}
	return !strings.HasPrefix(rel, "..") && rel != ".."
}

func findManifest(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err == nil {
		return filepath.Join(dir, "manifest.json")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		p := filepath.Join(dir, entry.Name(), "manifest.json")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

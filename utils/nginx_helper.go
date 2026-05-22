package utils

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	nginxCacheMu        sync.RWMutex
	nginxCacheTime      time.Time
	nginxAvailable      bool
	nginxConfigDir      string
	nginxIsDocker       bool
	dockerContainerName string
)

const nginxCacheTTL = 5 * time.Minute

// IsNginxAvailable 检测 nginx 是否可用（结果缓存 5 分钟）
func IsNginxAvailable() (bool, string, bool) {
	nginxCacheMu.RLock()
	if time.Since(nginxCacheTime) < nginxCacheTTL {
		available := nginxAvailable
		dir := nginxConfigDir
		isDocker := nginxIsDocker
		nginxCacheMu.RUnlock()
		return available, dir, isDocker
	}
	nginxCacheMu.RUnlock()

	nginxCacheMu.Lock()
	defer nginxCacheMu.Unlock()

	// Double-check after acquiring write lock
	if time.Since(nginxCacheTime) < nginxCacheTTL {
		return nginxAvailable, nginxConfigDir, nginxIsDocker
	}

	dir, isDocker, err := CheckNginxInstallation()
	if err != nil {
		nginxAvailable = false
		nginxConfigDir = ""
		nginxIsDocker = false
		dockerContainerName = ""
		nginxCacheTime = time.Now()
		return false, "", false
	}
	nginxAvailable = true
	nginxConfigDir = dir
	nginxIsDocker = isDocker
	nginxCacheTime = time.Now()
	return nginxAvailable, nginxConfigDir, nginxIsDocker
}

// ReloadNginx 重载 Nginx 配置，本机用 systemctl/nginx -s reload，Docker 用 docker exec
func ReloadNginx() error {
	available, _, _ := IsNginxAvailable()
	if !available {
		return nil
	}

	nginxCacheMu.RLock()
	isDocker := nginxIsDocker
	containerName := dockerContainerName
	nginxCacheMu.RUnlock()

	if isDocker {
		if containerName == "" {
			return fmt.Errorf("未找到 Nginx Docker 容器名称")
		}
		out, err := exec.Command("docker", "exec", containerName, "nginx", "-s", "reload").CombinedOutput()
		if err != nil {
			return fmt.Errorf("Docker Nginx 重载失败: %s", strings.TrimSpace(string(out)))
		}
		return nil
	}
	if err := exec.Command("systemctl", "reload", "nginx").Run(); err != nil {
		if err2 := exec.Command("nginx", "-s", "reload").Run(); err2 != nil {
			return fmt.Errorf("Nginx 重载失败")
		}
	}
	return nil
}

// ConfigItem 表示 Nginx 配置项
type ConfigItem struct {
	Directive string
	Args      []string
	Block     []ConfigItem
}

// NginxConfigManager 管理 Nginx 配置文件
type NginxConfigManager struct {
	FilePath string
	Config   []ConfigItem
}

// NewNginxConfigManager 创建一个新的 Nginx 配置管理器
func NewNginxConfigManager(filePath string) (*NginxConfigManager, error) {
	manager := &NginxConfigManager{
		FilePath: filePath,
	}
	err := manager.loadConfig()
	if err != nil {
		return nil, err
	}
	return manager, nil
}

// parseConfigArgs 解析配置行，支持双引号和单引号字符串
func parseConfigArgs(line string) []string {
	var tokens []string
	var current strings.Builder
	inQuote := false
	quoteChar := byte(0)

	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inQuote {
			if ch == quoteChar {
				inQuote = false
				quoteChar = 0
			} else {
				current.WriteByte(ch)
			}
		} else {
			switch ch {
			case '"', '\'':
				if current.Len() > 0 {
					tokens = append(tokens, current.String())
					current.Reset()
				}
				inQuote = true
				quoteChar = ch
			case ' ', '\t':
				if current.Len() > 0 {
					tokens = append(tokens, current.String())
					current.Reset()
				}
			default:
				current.WriteByte(ch)
			}
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

// loadConfig 从文件中加载配置
func (m *NginxConfigManager) loadConfig() error {
	file, err := os.Open(m.FilePath)
    if err != nil {
        return err
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    var stack []*[]ConfigItem
    stack = append(stack, &m.Config)

    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }

        if strings.HasSuffix(line, "{") {
            parts := parseConfigArgs(strings.TrimRight(line, "{"))
            if len(parts) == 0 {
                continue // 跳过空行或无效行
            }
            directive := parts[0]
            args := make([]string, 0, len(parts)-1)
            for _, arg := range parts[1:] {
                // 去掉分号
                arg = strings.TrimSuffix(arg, ";")
                // 过滤掉空值
                if arg != "" {
                    args = append(args, arg)
                }
            }
            item := ConfigItem{
                Directive: directive,
                Args:      args,
                Block:     []ConfigItem{},
            }
            if len(stack) > 0 {
                *stack[len(stack)-1] = append(*stack[len(stack)-1], item)
                stack = append(stack, &item.Block)
            }
        } else if strings.HasSuffix(line, "}") {
            if len(stack) > 1 {
                stack = stack[:len(stack)-1]
            } else {
                // 忽略多余的 '}'，直接跳过
                continue
            }
        } else {
            parts := parseConfigArgs(line)
            if len(parts) == 0 {
                continue // 跳过空行或无效行
            }
            directive := parts[0]
            args := make([]string, 0, len(parts)-1)
            for _, arg := range parts[1:] {
                // 去掉分号
                arg = strings.TrimSuffix(arg, ";")
                // 过滤掉空值
                if arg != "" {
                    args = append(args, arg)
                }
            }
            item := ConfigItem{
                Directive: directive,
                Args:      args,
				Block:     []ConfigItem{},
            }
            if len(stack) > 0 {
                *stack[len(stack)-1] = append(*stack[len(stack)-1], item)
            }
        }
    }

    if err := scanner.Err(); err != nil {
        return err
    }
    return nil
}

// AddConfigItem 添加一个新的配置项
func (m *NginxConfigManager) AddConfigItem(item ConfigItem) {
	m.Config = append(m.Config, item)
}

// FindConfigItem 查找配置项
func findConfigItem(items []ConfigItem, directive string, args []string) (*ConfigItem, bool) {
	for i := range items {
		if items[i].Directive == directive && equalArgs(items[i].Args, args) {
			return &items[i], true
		}
		if len(items[i].Block) > 0 {
			if found, ok := findConfigItem(items[i].Block, directive, args); ok {
				return found, true
			}
		}
	}
	return nil, false
}

// ModifyConfigItem 修改配置项
func (m *NginxConfigManager) ModifyConfigItem(oldDirective string, oldArgs []string, newItem ConfigItem) bool {
	if item, ok := findConfigItem(m.Config, oldDirective, oldArgs); ok {
		*item = newItem
		return true
	}
	return false
}

// RemoveConfigItem 删除配置项
func removeConfigItem(items []ConfigItem, directive string, args []string) []ConfigItem {
	var newItems []ConfigItem
	for _, item := range items {
		if item.Directive == directive && equalArgs(item.Args, args) {
			continue
		}
		if len(item.Block) > 0 {
			item.Block = removeConfigItem(item.Block, directive, args)
		}
		newItems = append(newItems, item)
	}
	return newItems
}

// RemoveConfigItem 删除配置项
func (m *NginxConfigManager) RemoveConfigItem(directive string, args []string) bool {
	oldLen := len(m.Config)
	m.Config = removeConfigItem(m.Config, directive, args)
	return len(m.Config) < oldLen
}

// SaveConfig 将配置保存到文件
func (m *NginxConfigManager) SaveConfig() error {
	dir := filepath.Dir(m.FilePath)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return fmt.Errorf("创建目录失败: %w", err)
    }
	
	file, err := os.OpenFile(m.FilePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	writeConfigItems(writer, m.Config, 0)

	if err := writer.Flush(); err != nil {
		return fmt.Errorf("刷新缓冲区失败: %w", err)
	}

	return nil
}

// quoteArg wraps an argument in double quotes if it contains spaces
func quoteArg(arg string) string {
	if strings.Contains(arg, " ") {
		return "\"" + arg + "\""
	}
	return arg
}

// joinArgs joins config item arguments, quoting any that contain spaces
func joinArgs(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = quoteArg(a)
	}
	return strings.Join(quoted, " ")
}

// writeConfigItems 递归写入配置项
func writeConfigItems(writer *bufio.Writer, items []ConfigItem, indent int) {
	for _, item := range items {
		indentStr := strings.Repeat("  ", indent)
		argsStr := joinArgs(item.Args)
		if len(item.Block) > 0 {
			fmt.Fprintf(writer, "%s%s %s {\n", indentStr, item.Directive, argsStr)
			writeConfigItems(writer, item.Block, indent+1)
			fmt.Fprintf(writer, "%s}\n", indentStr)
		} else {
			fmt.Fprintf(writer, "%s%s %s;\n", indentStr, item.Directive, argsStr)
		}
	}
}

// equalArgs 比较两个参数列表是否相等
func equalArgs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// 检查本机安装的Nginx
func checkLocalNginx() (string, error) {
	// 常见的Nginx可执行文件路径
	nginxPaths := []string{
		"/usr/sbin/nginx",
		"/usr/local/sbin/nginx",
		"/usr/bin/nginx",
		"/usr/local/bin/nginx",
		"/usr/local/nginx/sbin/nginx",
	}

	// 检查Nginx是否安装
	installed := false
	for _, path := range nginxPaths {
		if _, err := os.Stat(path); err == nil {
			installed = true
			break
		}
	}

	if !installed {
		return "", fmt.Errorf("local nginx not installed")
	}

	// 常见的子域名配置目录路径
	configDirs := []string{
		"/etc/nginx/sites-available",
		"/etc/nginx/sites-enabled",
		"/usr/local/nginx/conf/sites-available",
		"/usr/local/nginx/conf/sites-enabled",
		"/etc/nginx/conf.d",
		"/usr/local/nginx/conf/conf.d",
		"/usr/local/nginx/conf/vhost",
	}

	// 查找存在的配置目录
	for _, dir := range configDirs {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
	}

	return "/etc/nginx/conf.d", nil // 默认目录
}

// 检查Docker中的Nginx
func checkDockerNginx() (hostDir, containerDir string, err error) {
	// 检查docker命令是否可用
	if _, err := exec.LookPath("docker"); err != nil {
		return "", "", fmt.Errorf("docker not available")
	}

	// 检查运行中的Nginx容器
	cmd := exec.Command("docker", "ps", "--filter", "ancestor=nginx", "--format", "{{.Names}}")
	output, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("failed to check running containers: %v", err)
	}

	containerNames := strings.Fields(string(output))

	if len(containerNames) > 0 {
		dockerContainerName = containerNames[0]
	}

	// 检查所有容器（包括停止的）
	if len(containerNames) == 0 {
		cmd = exec.Command("docker", "ps", "-a", "--filter", "ancestor=nginx", "--format", "{{.Names}}")
		output, err := cmd.Output()
		if err != nil || len(strings.TrimSpace(string(output))) == 0 {
			return "", "", fmt.Errorf("no nginx containers found")
		}
		containerNames = strings.Fields(string(output))
		if len(containerNames) > 0 {
			dockerContainerName = containerNames[0]
		}
	}

	if len(containerNames) == 0 {
		return "", "", fmt.Errorf("no nginx containers found")
	}

	// 容器内默认配置目录
	containerDirs := []string{
		"/etc/nginx/sites-available",
		"/etc/nginx/sites-enabled",
		"/etc/nginx/conf.d",
	}

	// 检查配置目录挂载情况，使用第一个找到的容器名称
	cmd = exec.Command("docker", "inspect", "--format", 
		fmt.Sprintf("{{range .Mounts}}{{if eq .Destination \"%s\"}}{{.Source}}{{end}}{{end}}", containerDirs[0]), containerNames[0])
	output, err = cmd.Output()
	hostPath := strings.TrimSpace(string(output))

	if err == nil && hostPath != "" {
		return hostPath, containerDirs[0], nil
	}

	// 未找到挂载目录，返回容器内第一个有效目录
	return "", containerDirs[0], nil
}

// CheckNginxInstallation 检查是否安装了Nginx（本机或Docker）并返回子域名配置目录路径
// 返回值：配置目录路径（本机路径或Docker宿主机挂载路径）、是否为Docker安装、错误信息
func CheckNginxInstallation() (string, bool, error) {
	// 1. 先检查本机安装的Nginx
	localDir, err := checkLocalNginx()
	if err == nil && localDir != "" {
		return localDir, false, nil
	}

	// 2. 本机未安装则检查Docker中的Nginx
	dockerHostDir, dockerContainerDir, err := checkDockerNginx()
	if err != nil {
		return "", false, fmt.Errorf("neither local nor docker nginx found: %v", err)
	}

	// 优先返回宿主机挂载目录，若无则返回容器内目录（提示用户可能需要进入容器操作）
	if dockerHostDir != "" {
		return dockerHostDir, true, nil
	}
	return dockerContainerDir, true, nil
}
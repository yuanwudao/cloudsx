package utils

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	nginxCacheMu   sync.RWMutex
	nginxCacheTime time.Time
	nginxAvailable bool
	nginxConfigDir string
	nginxIsDocker  bool
	nginxContainer string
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

	dir, isDocker, container, err := CheckNginxInstallation()
	if err != nil {
		nginxAvailable = false
		nginxConfigDir = ""
		nginxIsDocker = false
		nginxContainer = ""
		nginxCacheTime = time.Now()
		return false, "", false
	}
	nginxAvailable = true
	nginxConfigDir = dir
	nginxIsDocker = isDocker
	nginxContainer = container
	nginxCacheTime = time.Now()
	return nginxAvailable, nginxConfigDir, nginxIsDocker
}

// ReloadNginx 重载 Nginx 配置，先 nginx -t 校验，再 reload
func ReloadNginx() error {
	available, _, _ := IsNginxAvailable()
	if !available {
		return fmt.Errorf("Nginx 不可用")
	}

	nginxCacheMu.RLock()
	isDocker := nginxIsDocker
	containerName := nginxContainer
	nginxCacheMu.RUnlock()

	testCtx, testCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer testCancel()

	// nginx -t 校验配置合法性
	if isDocker {
		if containerName == "" {
			return fmt.Errorf("未找到 Nginx Docker 容器名称")
		}
		out, err := exec.CommandContext(testCtx, "docker", "exec", containerName, "nginx", "-t").CombinedOutput()
		if err != nil {
			return fmt.Errorf("Nginx 配置校验失败: %s", strings.TrimSpace(string(out)))
		}
		out, err = exec.CommandContext(testCtx, "docker", "exec", containerName, "nginx", "-s", "reload").CombinedOutput()
		if err != nil {
			return fmt.Errorf("Docker Nginx 重载失败: %s", strings.TrimSpace(string(out)))
		}
		return nil
	}

	out, err := exec.CommandContext(testCtx, "nginx", "-t").CombinedOutput()
	if err != nil {
		return fmt.Errorf("Nginx 配置校验失败: %s", strings.TrimSpace(string(out)))
	}
	if err := exec.CommandContext(testCtx, "systemctl", "reload", "nginx").Run(); err != nil {
		if err2 := exec.CommandContext(testCtx, "nginx", "-s", "reload").Run(); err2 != nil {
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

// stripInlineComment 去除行内注释，保留引号内的 #
func stripInlineComment(line string) string {
	inQuote := false
	quoteChar := byte(0)
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inQuote {
			if ch == quoteChar {
				inQuote = false
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			inQuote = true
			quoteChar = ch
			continue
		}
		if ch == '#' {
			return strings.TrimRight(line[:i], " \t")
		}
	}
	return line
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

// findBraceOutsideQuotes finds the index of ch in s, skipping quoted regions
func findBraceOutsideQuotes(s string, ch byte) int {
	inQuote := false
	quoteChar := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inQuote {
			if c == quoteChar {
				inQuote = false
			}
			continue
		}
		if c == '"' || c == '\'' {
			inQuote = true
			quoteChar = c
			continue
		}
		if c == ch {
			return i
		}
	}
	return -1
}

func findLastBraceOutsideQuotes(s string, ch byte) int {
	inQuote := false
	quoteChar := byte(0)
	last := -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inQuote {
			if c == quoteChar {
				inQuote = false
			}
			continue
		}
		if c == '"' || c == '\'' {
			inQuote = true
			quoteChar = c
			continue
		}
		if c == ch {
			last = i
		}
	}
	return last
}

// loadConfig 从文件中加载配置
func (m *NginxConfigManager) loadConfig() error {
	file, err := os.Open(m.FilePath)
    if err != nil {
        return fmt.Errorf("打开配置文件失败: %w", err)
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

        line = stripInlineComment(line)
        if line == "" {
            continue
        }


        // handle lines with both { and } on same line (e.g. if ($host) { return 301; })
        for strings.Contains(line, "{") && strings.Contains(line, "}") {
            openIdx := findBraceOutsideQuotes(line, '{')
            closeIdx := findLastBraceOutsideQuotes(line, '}')
            if openIdx >= closeIdx {
                break
            }
            prefix := strings.TrimSpace(line[:openIdx])
            inner := strings.TrimSpace(line[openIdx+1 : closeIdx])
            suffix := strings.TrimSpace(line[closeIdx+1:])

            if prefix != "" {
                parts := parseConfigArgs(prefix)
                if len(parts) > 0 {
                    directive := parts[0]
                    args := make([]string, 0, len(parts)-1)
                    for _, arg := range parts[1:] {
                        arg = strings.TrimSuffix(arg, ";")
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
                }
            }

            if inner != "" {
                for _, seg := range strings.Split(inner, ";") {
                    seg = strings.TrimSpace(seg)
                    if seg == "" {
                        continue
                    }
                    parts := parseConfigArgs(seg)
                    if len(parts) == 0 {
                        continue
                    }
                    d := parts[0]
                    a := make([]string, 0, len(parts)-1)
                    for _, arg := range parts[1:] {
                        if arg != "" {
                            a = append(a, arg)
                        }
                    }
                    if len(stack) > 0 {
                        *stack[len(stack)-1] = append(*stack[len(stack)-1], ConfigItem{
                            Directive: d,
                            Args:      a,
                            Block:     []ConfigItem{},
                        })
                    }
                }
            }

            if len(stack) > 1 {
                stack = stack[:len(stack)-1]
            }

            line = suffix
            if line == "" {
                break
            }
        }

        if line == "" {
            continue
        }
        if strings.Contains(line, "{") && !strings.Contains(line, "}") {
            braceIdx := strings.Index(line, "{")
            prefix := strings.TrimSpace(line[:braceIdx])
            parts := parseConfigArgs(prefix)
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
        return fmt.Errorf("读取配置文件失败: %w", err)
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
	before := countConfigItems(m.Config)
	m.Config = removeConfigItem(m.Config, directive, args)
	after := countConfigItems(m.Config)
	return after < before
}

// SaveConfig 将配置保存到文件
func (m *NginxConfigManager) SaveConfig() error {
	dir := filepath.Dir(m.FilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	tmpFile, err := os.CreateTemp(dir, ".nginx-cfg-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	tmpPath := tmpFile.Name()

	cleanup := true
	defer func() {
		if cleanup {
			tmpFile.Close()
			os.Remove(tmpPath)
		}
	}()

	if err := os.Chmod(tmpFile.Name(), 0644); err != nil {
		return fmt.Errorf("设置临时文件权限失败: %w", err)
	}

	writer := bufio.NewWriter(tmpFile)
	if err := writeConfigItems(writer, m.Config, 0); err != nil {
		return fmt.Errorf("写入配置失败: %w", err)
	}

	if err := writer.Flush(); err != nil {
		return fmt.Errorf("刷新缓冲区失败: %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("关闭临时文件失败: %w", err)
	}

	if err := os.Rename(tmpPath, m.FilePath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("重命名配置文件失败: %w", err)
	}

	return nil
}

// quoteArg wraps an argument in double quotes if it contains spaces, escaping internal quotes
func quoteArg(arg string) string {
	if strings.ContainsAny(arg, " \"'") {
		escaped := strings.ReplaceAll(arg, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
		return "\"" + escaped + "\""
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
func writeConfigItems(writer *bufio.Writer, items []ConfigItem, indent int) error {
	for _, item := range items {
		if item.Directive == "" {
			continue
		}
		indentStr := strings.Repeat("  ", indent)
		if len(item.Block) > 0 {
			argsStr := joinArgs(item.Args)
			if argsStr != "" {
				if _, err := fmt.Fprintf(writer, "%s%s %s {\n", indentStr, item.Directive, argsStr); err != nil {
					return err
				}
			} else {
				if _, err := fmt.Fprintf(writer, "%s%s {\n", indentStr, item.Directive); err != nil {
					return err
				}
			}
			if err := writeConfigItems(writer, item.Block, indent+1); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(writer, "%s}\n", indentStr); err != nil {
				return err
			}
		} else {
			argsStr := joinArgs(item.Args)
			if _, err := fmt.Fprintf(writer, "%s%s %s;\n", indentStr, item.Directive, argsStr); err != nil {
				return err
			}
		}
	}
	return nil
}


// countConfigItems 递归计算配置项总数
func countConfigItems(items []ConfigItem) int {
	count := len(items)
	for _, item := range items {
		if len(item.Block) > 0 {
			count += countConfigItems(item.Block)
		}
	}
	return count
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

// 检查Docker中的Nginx，返回宿主机目录、容器内目录、容器名称
func checkDockerNginx() (hostDir, containerDir, containerName string, err error) {
	// 检查docker命令是否可用
	if _, err := exec.LookPath("docker"); err != nil {
		return "", "", "", fmt.Errorf("docker not available")
	}

	// 检查运行中的Nginx容器
	cmd := exec.Command("docker", "ps", "--filter", "ancestor=nginx", "--format", "{{.Names}}")
	output, err := cmd.Output()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to check running containers: %w", err)
	}

	containerNames := strings.Fields(string(output))

	if len(containerNames) == 0 {
		cmd = exec.Command("docker", "ps", "-a", "--filter", "ancestor=nginx", "--format", "{{.Names}}")
		output, err = cmd.Output()
		if err != nil || len(strings.TrimSpace(string(output))) == 0 {
			return "", "", "", fmt.Errorf("no nginx containers found")
		}
		containerNames = strings.Fields(string(output))
	}

	if len(containerNames) == 0 {
		return "", "", "", fmt.Errorf("no nginx containers found")
	}

	containerName = containerNames[0]

	containerDirs := []string{
		"/etc/nginx/sites-available",
		"/etc/nginx/sites-enabled",
		"/etc/nginx/conf.d",
	}

	for _, cdir := range containerDirs {
		cmd = exec.Command("docker", "inspect", "--format",
			fmt.Sprintf("{{range .Mounts}}{{if eq .Destination \"%s\"}}{{.Source}}{{end}}{{end}}", cdir), containerName)
		output, err = cmd.Output()
		hostPath := strings.TrimSpace(string(output))

		if err == nil && hostPath != "" {
			return hostPath, cdir, containerName, nil
		}
	}

	return "", "", "", fmt.Errorf("Nginx Docker 容器未挂载任何配置目录")
}

// CheckNginxInstallation 检查是否安装了Nginx并返回配置目录和容器名称
func CheckNginxInstallation() (string, bool, string, error) {
	localDir, err := checkLocalNginx()
	if err == nil && localDir != "" {
		return localDir, false, "", nil
	}

	dockerHostDir, dockerContainerDir, containerName, err := checkDockerNginx()
	if err != nil {
		return "", false, "", fmt.Errorf("neither local nor docker nginx found: %w", err)
	}

	if dockerHostDir != "" {
		return dockerHostDir, true, containerName, nil
	}
	return dockerContainerDir, true, containerName, nil
}
package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ServerType 表示 Web 服务器类型
type ServerType string

const (
	Nginx    ServerType = "nginx"
	Apache   ServerType = "apache"
	OpenResty ServerType = "openresty"
)

// ConfigManager 定义配置管理接口
type ConfigManager interface {
	CreateSiteConfig(site SiteConfig) error
	EnableSite(siteName string) error
	DisableSite(siteName string) error
	TestConfig() error
	ReloadServer() error
}

// SiteConfig 表示网站配置
type SiteConfig struct {
	Name          string            // 网站名称
	Domain        string            // 域名
	RootDir       string            // 网站根目录
	Port          int               // 端口号
	SSL           bool              // 是否启用 SSL
	SSLCertPath   string            // SSL 证书路径
	SSLKeyPath    string            // SSL 私钥路径
	ErrorPages    map[int]string    // 错误页面映射
	AdditionalDir []string          // 额外配置目录
	ExtraConf     map[string]string // 额外配置项
}

// DockerContainer 表示 Docker 容器信息
type DockerContainer struct {
	ID    string `json:"Id"`
	Name  string `json:"Names"`
	Image string `json:"Image"`
	State string `json:"State"`
}

// NewConfigManager 创建一个新的配置管理器
func NewConfigManager(serverType ServerType, configDir, sitesAvailableDir, sitesEnabledDir string) (ConfigManager, error) {
	switch serverType {
	case Nginx:
		return &NginxConfigManager{
			ConfigDir:         configDir,
			SitesAvailableDir: sitesAvailableDir,
			SitesEnabledDir:   sitesEnabledDir,
		}, nil
	case Apache:
		return &ApacheConfigManager{
			ConfigDir:         configDir,
			SitesAvailableDir: sitesAvailableDir,
			SitesEnabledDir:   sitesEnabledDir,
		}, nil
	case OpenResty:
		return &OpenRestyConfigManager{
			ConfigDir:         configDir,
			SitesAvailableDir: sitesAvailableDir,
			SitesEnabledDir:   sitesEnabledDir,
			LuaCacheDir:       filepath.Join(configDir, "lua_cache"),
		}, nil
	default:
		return nil, fmt.Errorf("不支持的服务器类型: %s", serverType)
	}
}

// 确保目录存在
func ensureDirExists(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return os.MkdirAll(dir, 0755)
	}
	return nil
}

// 创建符号链接
func createSymlink(source, target string) error {
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		if err := os.Remove(target); err != nil {
			return fmt.Errorf("无法删除现有符号链接: %v", err)
		}
	}
	return os.Symlink(source, target)
}

// 删除符号链接
func removeSymlink(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil // 文件不存在，无需删除
	}
	return os.Remove(path)
}

// 执行命令并返回输出
func executeCommand(command string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, command, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("命令执行失败: %v, 输出: %s", err, out.String())
	}
	return out.String(), nil
}

// 检查Docker是否安装
func IsDockerInstalled() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

// 检查特定容器是否运行
func IsContainerRunning(containerName string) (bool, error) {
	if !IsDockerInstalled() {
		return false, fmt.Errorf("Docker未安装")
	}

	output, err := executeCommand("docker", "ps", "--format", "{{.Names}}")
	if err != nil {
		return false, err
	}

	containers := strings.Split(strings.TrimSpace(output), "\n")
	for _, name := range containers {
		if name == containerName {
			return true, nil
		}
	}

	return false, nil
}

// 获取所有运行中的容器
func GetRunningContainers() ([]DockerContainer, error) {
	if !IsDockerInstalled() {
		return nil, fmt.Errorf("Docker未安装")
	}

	output, err := executeCommand("docker", "ps", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	containers := make([]DockerContainer, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}

		var container DockerContainer
		if err := json.Unmarshal([]byte(line), &container); err != nil {
			return nil, fmt.Errorf("解析容器信息失败: %v", err)
		}

		// 处理容器名称，去除开头的斜杠
		if len(container.Name) > 0 && container.Name[0] == '/' {
			container.Name = container.Name[1:]
		}

		containers = append(containers, container)
	}

	return containers, nil
}

// OpenRestyLuaCache 管理OpenResty的Lua缓存
type OpenRestyLuaCache struct {
	cacheDir string
}

// NewOpenRestyLuaCache 创建一个新的OpenResty Lua缓存管理器
func NewOpenRestyLuaCache(cacheDir string) (*OpenRestyLuaCache, error) {
	// 检查缓存目录是否存在
	if _, err := os.Stat(cacheDir); os.IsNotExist(err) {
		if err := os.MkdirAll(cacheDir, 0755); err != nil {
			return nil, fmt.Errorf("无法创建缓存目录: %v", err)
		}
	}

	return &OpenRestyLuaCache{
		cacheDir: cacheDir,
	}, nil
}

// GetFromCache 从缓存中获取数据
func (c *OpenRestyLuaCache) GetFromCache(key string) (string, bool) {
	cachePath := filepath.Join(c.cacheDir, key)
	data, err := os.ReadFile(cachePath) // 使用os.ReadFile替代ioutil.ReadFile
	if err != nil {
		return "", false
	}
	return string(data), true
}

// SetInCache 将数据存入缓存
func (c *OpenRestyLuaCache) SetInCache(key, data string, expiration int) error {
	cachePath := filepath.Join(c.cacheDir, key)
	return os.WriteFile(cachePath, []byte(data), 0644) // 使用os.WriteFile替代ioutil.WriteFile
}

// PurgeCache 清除缓存
func (c *OpenRestyLuaCache) PurgeCache() error {
	// 删除缓存目录中的所有文件
	entries, err := os.ReadDir(c.cacheDir) // 使用os.ReadDir替代ioutil.ReadDir
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue // 只删除文件，不处理子目录
		}
		if err := os.Remove(filepath.Join(c.cacheDir, entry.Name())); err != nil {
			return err
		}
	}

	return nil
}

// SendLuaRequest 向OpenResty服务器发送Lua脚本请求
func SendLuaRequest(url, luaScript string) (string, error) {
	resp, err := http.Post(url, "text/plain", strings.NewReader(luaScript))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body) // 使用io.ReadAll替代ioutil.ReadAll
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// NginxConfigManager 实现 Nginx 配置管理
type NginxConfigManager struct {
	ConfigDir         string
	SitesAvailableDir string
	SitesEnabledDir   string
}

// CreateSiteConfig 创建 Nginx 网站配置
func (n *NginxConfigManager) CreateSiteConfig(site SiteConfig) error {
	if err := ensureDirExists(n.SitesAvailableDir); err != nil {
		return err
	}

	configPath := filepath.Join(n.SitesAvailableDir, site.Name)
	
	// 使用os.Create和io.WriteString替代ioutil.WriteFile
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("无法创建配置文件: %v", err)
	}
	defer file.Close()

	// 定义 Nginx 配置模板
	tmpl := `server {
	listen {{.Port}}{{if .SSL}} ssl{{end}};
	server_name {{.Domain}};
	root {{.RootDir}};
	index index.html index.htm index.php;

	{{if .SSL}}
	ssl_certificate {{.SSLCertPath}};
	ssl_certificate_key {{.SSLKeyPath}};
	{{end}}

	location / {
		try_files $uri $uri/ =404;
	}

	{{range $code, $page := .ErrorPages}}
	error_page {{$code}} {{$page}};
	{{end}}

	{{range $dir := .AdditionalDir}}
	include {{$dir}};
	{{end}}
}`

	// 执行模板
	if err := template.Must(template.New("nginx").Parse(tmpl)).Execute(file, site); err != nil {
		return fmt.Errorf("无法渲染配置模板: %v", err)
	}

	return nil
}

// EnableSite 启用 Nginx 网站
func (n *NginxConfigManager) EnableSite(siteName string) error {
	if err := ensureDirExists(n.SitesEnabledDir); err != nil {
		return err
	}

	source := filepath.Join(n.SitesAvailableDir, siteName)
	target := filepath.Join(n.SitesEnabledDir, siteName)

	return createSymlink(source, target)
}

// DisableSite 禁用 Nginx 网站
func (n *NginxConfigManager) DisableSite(siteName string) error {
	symlinkPath := filepath.Join(n.SitesEnabledDir, siteName)
	return removeSymlink(symlinkPath)
}

// TestConfig 测试 Nginx 配置
func (n *NginxConfigManager) TestConfig() error {
	output, err := executeCommand("nginx", "-t")
	if err != nil {
		return fmt.Errorf("配置测试失败: %s, 错误: %v", output, err)
	}
	return nil
}

// ReloadServer 重新加载 Nginx 服务
func (n *NginxConfigManager) ReloadServer() error {
	_, err := executeCommand("systemctl", "reload", "nginx")
	return err
}

// ApacheConfigManager 实现 Apache 配置管理
type ApacheConfigManager struct {
	ConfigDir         string
	SitesAvailableDir string
	SitesEnabledDir   string
}

// CreateSiteConfig 创建 Apache 网站配置
func (a *ApacheConfigManager) CreateSiteConfig(site SiteConfig) error {
	if err := ensureDirExists(a.SitesAvailableDir); err != nil {
		return err
	}

	configPath := filepath.Join(a.SitesAvailableDir, site.Name+".conf")
	
	// 使用os.Create和io.WriteString替代ioutil.WriteFile
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("无法创建配置文件: %v", err)
	}
	defer file.Close()

	// 定义 Apache 配置模板
	tmpl := `<VirtualHost *:{{.Port}}>
	ServerName {{.Domain}}
	DocumentRoot {{.RootDir}}

	<Directory {{.RootDir}}>
		Options Indexes FollowSymLinks
		AllowOverride All
		Require all granted
	</Directory>

	{{if .SSL}}
	SSLEngine on
	SSLCertificateFile {{.SSLCertPath}}
	SSLCertificateKeyFile {{.SSLKeyPath}}
	{{end}}

	{{range $code, $page := .ErrorPages}}
	ErrorDocument {{$code}} {{$page}}
	{{end}}

	{{range $dir := .AdditionalDir}}
	IncludeOptional {{$dir}}
	{{end}}
</VirtualHost>`

	// 执行模板
	if err := template.Must(template.New("apache").Parse(tmpl)).Execute(file, site); err != nil {
		return fmt.Errorf("无法渲染配置模板: %v", err)
	}

	return nil
}

// EnableSite 启用 Apache 网站
func (a *ApacheConfigManager) EnableSite(siteName string) error {
	if err := ensureDirExists(a.SitesEnabledDir); err != nil {
		return err
	}

	source := filepath.Join(a.SitesAvailableDir, siteName+".conf")
	target := filepath.Join(a.SitesEnabledDir, siteName+".conf")

	return createSymlink(source, target)
}

// DisableSite 禁用 Apache 网站
func (a *ApacheConfigManager) DisableSite(siteName string) error {
	symlinkPath := filepath.Join(a.SitesEnabledDir, siteName+".conf")
	return removeSymlink(symlinkPath)
}

// TestConfig 测试 Apache 配置
func (a *ApacheConfigManager) TestConfig() error {
	output, err := executeCommand("apache2ctl", "configtest")
	if err != nil {
		return fmt.Errorf("配置测试失败: %s, 错误: %v", output, err)
	}
	return nil
}

// ReloadServer 重新加载 Apache 服务
func (a *ApacheConfigManager) ReloadServer() error {
	_, err := executeCommand("systemctl", "reload", "apache2")
	return err
}

// OpenRestyConfigManager 实现 OpenResty 配置管理
type OpenRestyConfigManager struct {
	ConfigDir         string
	SitesAvailableDir string
	SitesEnabledDir   string
	LuaCacheDir       string
}

// CreateSiteConfig 创建 OpenResty 网站配置
func (o *OpenRestyConfigManager) CreateSiteConfig(site SiteConfig) error {
	if err := ensureDirExists(o.SitesAvailableDir); err != nil {
		return err
	}

	configPath := filepath.Join(o.SitesAvailableDir, site.Name)
	
	// 使用os.Create和io.WriteString替代ioutil.WriteFile
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("无法创建配置文件: %v", err)
	}
	defer file.Close()

	// 定义 OpenResty 配置模板
	tmpl := `server {
	listen {{.Port}}{{if .SSL}} ssl{{end}};
	server_name {{.Domain}};
	root {{.RootDir}};
	index index.html index.htm index.lua;

	{{if .SSL}}
	ssl_certificate {{.SSLCertPath}};
	ssl_certificate_key {{.SSLKeyPath}};
	{{end}}

	location / {
		try_files $uri $uri/ =404;
	}

	{{range $code, $page := .ErrorPages}}
	error_page {{$code}} {{$page}};
	{{end}}

	{{range $dir := .AdditionalDir}}
	include {{$dir}};
	{{end}}

	{{if .ExtraConf.lua_content_by_file}}
	location /lua {
		content_by_lua_file {{.ExtraConf.lua_content_by_file}};
	}
	{{end}}
}`

	// 执行模板
	if err := template.Must(template.New("openresty").Parse(tmpl)).Execute(file, site); err != nil {
		return fmt.Errorf("无法渲染配置模板: %v", err)
	}

	return nil
}

// EnableSite 启用 OpenResty 网站
func (o *OpenRestyConfigManager) EnableSite(siteName string) error {
	if err := ensureDirExists(o.SitesEnabledDir); err != nil {
		return err
	}

	source := filepath.Join(o.SitesAvailableDir, siteName)
	target := filepath.Join(o.SitesEnabledDir, siteName)

	return createSymlink(source, target)
}

// DisableSite 禁用 OpenResty 网站
func (o *OpenRestyConfigManager) DisableSite(siteName string) error {
	symlinkPath := filepath.Join(o.SitesEnabledDir, siteName)
	return removeSymlink(symlinkPath)
}

// TestConfig 测试 OpenResty 配置
func (o *OpenRestyConfigManager) TestConfig() error {
	output, err := executeCommand("openresty", "-t")
	if err != nil {
		return fmt.Errorf("配置测试失败: %s, 错误: %v", output, err)
	}
	return nil
}

// ReloadServer 重新加载 OpenResty 服务
func (o *OpenRestyConfigManager) ReloadServer() error {
	_, err := executeCommand("systemctl", "reload", "openresty")
	return err
}
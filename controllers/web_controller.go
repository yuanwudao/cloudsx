package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/utils"
)

type ProxyItem struct {
	Url   string `json:"url"`   // 转发路径
	Proxy string `json:"proxy"` // 转发到的路径
}

// WebConfig 网站配置结构体，用于接收请求参数
type WebConfig struct {
	Type           string     `json:"type" default:"nginx"`
	Domain         []string   `json:"domain" binding:"required"`
	Port           string     `json:"port" default:"80"`
	RootDir        string     `json:"root" binding:"required"`
	AccessLog      string     `json:"access_log" default:"off"`
	Ipv6           bool       `json:"ipv6" default:"false"`
	HTTPS          bool       `json:"https" default:"false"`
	SSLPort        string     `json:"ssl_port" default:"443"`
	ImageCacheTime string     `json:"image_cache_time" default:"30"`
	JsCssTime      string     `json:"js_css_time" default:"12"`
	HomePage       []string   `json:"home" binding:"required"`
	WellKnownRule  string     `json:"well_known" default:"all"`
	WellKnownRoot  string     `json:"well_known_root" default:""`
	WellKnownCache string     `json:"well_known_cache" default:"10"`
	WellKnownProxy string     `json:"well_known_proxy" default:""`
	WellKnownAllow []string   `json:"well_known_allow_ips"`
	IsViewEnv      bool       `json:"env" default:"false"`
	AutoIndex      bool       `json:"autoindex" default:"false"`
	ProxyStatus    bool       `json:"proxy" default:"false"`
	ProxyUrl       string     `json:"proxy_url" default:"/index.html"`
	SSLCiphers     string     `json:"ssl_ciphers" default:"HIGH:!aNULL:!MD5"`
	SSLProtocols   []string   `json:"ssl_protocols" default:"TLSv1,TLSv1.1,TLSv1.2"`
	PublicCertPath string     `json:"public_cert" default:""`
	PrivateCertPath string    `json:"private_cert" default:""`
	ForceHTTPS     bool       `json:"ssl_force" default:"false"`
	UrlProxy       []ProxyItem `json:"url_proxy"`
}

// WebController 网站控制器
type WebController struct {}

// NewWebController 创建网站控制器实例
func NewWebController() *WebController {
	return &WebController{}
}

// isAllowedConfigPath validates that the given path is within allowed directories.
func isAllowedConfigPath(path string) bool {
	cleaned := filepath.Clean(path)

	// Check nginx config dir
	_, nginxConfigDir, _ := utils.IsNginxAvailable()
	if nginxConfigDir != "" {
		prefix := filepath.Clean(nginxConfigDir) + string(os.PathSeparator)
		if strings.HasPrefix(cleaned, prefix) || cleaned == filepath.Clean(nginxConfigDir) {
			return true
		}
	}

	// Check data/web directory
	cfg := config.Get()
	if cfg != nil && cfg.Data != "" {
		dataWebDir := filepath.Join(cfg.Data, "web")
		prefix := filepath.Clean(dataWebDir) + string(os.PathSeparator)
		if strings.HasPrefix(cleaned, prefix) || cleaned == filepath.Clean(dataWebDir) {
			return true
		}
	}

	return false
}

// sanitizeFilename returns a safe filename, removing path traversal attempts.
func sanitizeFilename(name string) string {
	base := filepath.Base(name)
	base = strings.ReplaceAll(base, "..", "")
	if base == "" || base == "." {
		return "unnamed"
	}
	return base
}

// searchConfigDirs 在所有允许的配置目录及其子目录中搜索 name.conf
func searchConfigDirs(name string) (string, error) {
	cfg := config.Get()
	if cfg == nil || cfg.Data == "" {
		return "", fmt.Errorf("配置未加载")
	}

	searchDirs := []string{}
	_, nginxConfigDir, _ := utils.IsNginxAvailable()
	if nginxConfigDir != "" {
		searchDirs = append(searchDirs, nginxConfigDir)
		if files, err := utils.ListFiles(nginxConfigDir); err == nil {
			for _, f := range files {
				fullPath := filepath.Join(nginxConfigDir, f.Name)
				if info, err := os.Stat(fullPath); err == nil && info.IsDir() {
					searchDirs = append(searchDirs, fullPath)
				}
			}
		}
	}
	dataDir := filepath.Join(cfg.Data, "web")
	if _, err := os.Stat(dataDir); err == nil {
		searchDirs = append(searchDirs, dataDir)
		if files, err := utils.ListFiles(dataDir); err == nil {
			for _, f := range files {
				fullPath := filepath.Join(dataDir, f.Name)
				if info, err := os.Stat(fullPath); err == nil && info.IsDir() {
					searchDirs = append(searchDirs, fullPath)
				}
			}
		}
	}

	for _, dir := range searchDirs {
		candidate := filepath.Join(dir, name+".conf")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("未找到对应的配置文件")
}

// proxySetHeaders 返回标准的 proxy_set_header 配置项
func proxySetHeaders() []utils.ConfigItem {
	return []utils.ConfigItem{
		{Directive: "proxy_set_header", Args: []string{"Host", "$host"}},
		{Directive: "proxy_set_header", Args: []string{"X-Real-IP", "$remote_addr"}},
		{Directive: "proxy_set_header", Args: []string{"X-Forwarded-For", "$proxy_add_x_forwarded_for"}},
		{Directive: "proxy_set_header", Args: []string{"X-Forwarded-Proto", "$scheme"}},
	}
}

// buildUrlProxyLocations 构建路径转发的 location 块
func buildUrlProxyLocations(proxies []ProxyItem) []utils.ConfigItem {
	items := make([]utils.ConfigItem, 0, len(proxies))
	for _, p := range proxies {
		block := append([]utils.ConfigItem{
			{Directive: "proxy_pass", Args: []string{p.Proxy}},
		}, proxySetHeaders()...)
		items = append(items, utils.ConfigItem{
			Directive: "location",
			Args:      []string{p.Url},
			Block:     block,
		})
	}
	return items
}

// buildWellKnownBlock 根据规则构建 SSL 证书验证目录的 location 块
func buildWellKnownBlock(cfg WebConfig) *utils.ConfigItem {
	switch cfg.WellKnownRule {
	case "all":
		return &utils.ConfigItem{
			Directive: "location", Args: []string{"~", "/.well-known"},
			Block: []utils.ConfigItem{{Directive: "allow", Args: []string{"all"}}},
		}
	case "root":
		return &utils.ConfigItem{
			Directive: "location", Args: []string{"~", "/.well-known"},
			Block: []utils.ConfigItem{
				{Directive: "allow", Args: []string{"all"}},
				{Directive: "root", Args: []string{cfg.WellKnownRoot}},
			},
		}
	case "source":
		block := []utils.ConfigItem{}
		for _, ip := range cfg.WellKnownAllow {
			block = append(block, utils.ConfigItem{Directive: "allow", Args: []string{ip}})
		}
		block = append(block, utils.ConfigItem{Directive: "deny", Args: []string{"all"}})
		return &utils.ConfigItem{Directive: "location", Args: []string{"~", "/.well-known"}, Block: block}
	case "script":
		return &utils.ConfigItem{
			Directive: "location", Args: []string{"~", "/.well-known"},
			Block: []utils.ConfigItem{
				{Directive: "allow", Args: []string{"all"}},
				{Directive: "location", Args: []string{"~*", "\\.(php|php5|py|pl|sh|cgi|asp|aspx)$"},
					Block: []utils.ConfigItem{
						{Directive: "deny", Args: []string{"all"}},
						{Directive: "return", Args: []string{"403"}},
					}},
			},
		}
	case "cache":
		block := append([]utils.ConfigItem{
			{Directive: "allow", Args: []string{"all"}},
			{Directive: "proxy_pass", Args: []string{cfg.WellKnownProxy}},
		}, proxySetHeaders()...)
		return &utils.ConfigItem{Directive: "location", Args: []string{"~", "/.well-known"}, Block: block}
	case "drop":
		return &utils.ConfigItem{
			Directive: "location", Args: []string{"~", "/.well-known"},
			Block: []utils.ConfigItem{{Directive: "deny", Args: []string{"all"}}},
		}
	default:
		return nil
	}
}

// appendCommonBlocks 向 server block 追加公共配置（url_proxy、缓存、well-known、隐藏文件、autoindex、日志）
func appendCommonBlocks(block *[]utils.ConfigItem, cfg WebConfig) {
	*block = append(*block, buildUrlProxyLocations(cfg.UrlProxy)...)
	*block = append(*block, utils.ConfigItem{
		Directive: "location", Args: []string{"~", ".*\\.(gif|jpg|jpeg|png|bmp|swf)$"},
		Block:     []utils.ConfigItem{{Directive: "expires", Args: []string{cfg.ImageCacheTime + "d"}}},
	})
	*block = append(*block, utils.ConfigItem{
		Directive: "location", Args: []string{"~", ".*\\.(js|css)?$"},
		Block:     []utils.ConfigItem{{Directive: "expires", Args: []string{cfg.JsCssTime + "h"}}},
	})
	if wk := buildWellKnownBlock(cfg); wk != nil {
		*block = append(*block, *wk)
	}
	envBlock := []utils.ConfigItem{{Directive: "deny", Args: []string{"all"}}}
	if cfg.IsViewEnv {
		envBlock = []utils.ConfigItem{{Directive: "allow", Args: []string{"all"}}}
	}
	*block = append(*block, utils.ConfigItem{Directive: "location", Args: []string{"~", "/\\."}, Block: envBlock})
	autoIndex := "off"
	if cfg.AutoIndex {
		autoIndex = "on"
	}
	*block = append(*block, utils.ConfigItem{Directive: "autoindex", Args: []string{autoIndex}})
	*block = append(*block, utils.ConfigItem{Directive: "access_log", Args: []string{cfg.AccessLog}})
}

// formatNginxConfigItem 构建 HTTP 和 SSL server 块
func formatNginxConfigItem(webConfig WebConfig) (server, ssl utils.ConfigItem) {
	domainBlock := utils.ConfigItem{Directive: "server_name", Args: webConfig.Domain}
	homeBlock := utils.ConfigItem{Directive: "index", Args: webConfig.HomePage}
	rootBlock := utils.ConfigItem{Directive: "root", Args: []string{webConfig.RootDir}}

	// HTTP server block
	serverBlock := utils.ConfigItem{
		Directive: "server",
		Block:     []utils.ConfigItem{{Directive: "listen", Args: []string{webConfig.Port}}},
	}
	if webConfig.Ipv6 {
		serverBlock.Block = append(serverBlock.Block, utils.ConfigItem{Directive: "listen", Args: []string{"[::]:" + webConfig.Port}})
	}
	serverBlock.Block = append(serverBlock.Block, domainBlock, homeBlock, rootBlock)
	if webConfig.HTTPS && webConfig.ForceHTTPS {
		serverBlock.Block = append(serverBlock.Block, utils.ConfigItem{Directive: "return", Args: []string{"301", "https://$server_name$request_uri"}})
	}
	if webConfig.ProxyStatus {
		serverBlock.Block = append(serverBlock.Block, utils.ConfigItem{Directive: "try_files", Args: []string{"$uri", "$uri/", webConfig.ProxyUrl}})
	}
	appendCommonBlocks(&serverBlock.Block, webConfig)

	// SSL server block
	sslBlock := utils.ConfigItem{
		Directive: "server",
		Block:     []utils.ConfigItem{{Directive: "listen", Args: []string{webConfig.SSLPort}}},
	}
	if webConfig.Ipv6 {
		sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{Directive: "listen", Args: []string{"[::]:" + webConfig.SSLPort}})
	}
	sslBlock.Block = append(sslBlock.Block, domainBlock, homeBlock, rootBlock)
	if webConfig.ProxyStatus {
		sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{Directive: "try_files", Args: []string{"$uri", "$uri/", webConfig.ProxyUrl}})
	}
	sslBlock.Block = append(sslBlock.Block,
		utils.ConfigItem{Directive: "ssl_certificate", Args: []string{webConfig.PublicCertPath}},
		utils.ConfigItem{Directive: "ssl_certificate_key", Args: []string{webConfig.PrivateCertPath}},
		utils.ConfigItem{Directive: "ssl_protocols", Args: webConfig.SSLProtocols},
		utils.ConfigItem{Directive: "ssl_ciphers", Args: []string{webConfig.SSLCiphers}},
	)
	appendCommonBlocks(&sslBlock.Block, webConfig)

	return serverBlock, sslBlock
}

// ListWebs 列出所有网站
func (fc *WebController) ListWebs(c *gin.Context) {
	pageStr := c.Query("page")

	if pageStr == "" {
		pageStr = "1"
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的页码（必须为数字）"})
		return
	}

	sizeStr := c.Query("size")

	if sizeStr == "" {
		sizeStr = "30"
	}

	size, err := strconv.Atoi(sizeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的长度（必须为数字）"})
		return
	}

	webType := "nginx"
	available, configDir, _ := utils.IsNginxAvailable()
	if !available {
		c.JSON(http.StatusOK, gin.H{"total": 0, "list": []interface{}{}})
		return
	}

	if configDir == "" {
		cfg := config.Get()

		if cfg == nil || cfg.Data == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或数据目录字段为空"})
			return
		}

		configDir = filepath.Join(cfg.Data, "web")
		webType = "custom"

		if _, err := os.Stat(configDir); os.IsNotExist(err) {
			if err := os.MkdirAll(configDir, 0755); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "读取配置目录失败：" + err.Error()})
				return
			}
		}
	}

	result, err := utils.ListFiles(configDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var items []map[string]string
	for _, value := range result {
		if info, err := os.Stat(filepath.Join(configDir, value.Name)); err == nil && info.IsDir() {
			configList, err := utils.ListFiles(filepath.Join(configDir, value.Name))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			for _, web := range configList {
				items = append(items, map[string]string{
					"type": value.Name,
					"name": strings.TrimSuffix(web.Name, ".conf"),
					"path": filepath.Join(configDir, value.Name, web.Name),
				})
			}
		}else{
			items = append(items, map[string]string{
				"type": webType,
				"name": strings.TrimSuffix(value.Name, ".conf"),
				"path": filepath.Join(configDir, value.Name),
			})
		}
	}

		sort.Slice(items, func(i, j int) bool {
			return items[i]["name"] < items[j]["name"]
		})

	var itemWeb []map[string]string
	start := (page - 1) * size
	end := start + size
	if start > len(items) {
		itemWeb = []map[string]string{}
	} else if end > len(items) {
		itemWeb = items[start:]
	} else {
		itemWeb = items[start:end]
	}

	c.JSON(http.StatusOK, gin.H{
		"total": len(items),
		"list": itemWeb,
	})
}

// AddWeb 新增一个网站
func (fc *WebController) AddWeb(c *gin.Context) {
	var webConfig WebConfig
	if err := c.ShouldBindJSON(&webConfig); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "参数验证失败: " + err.Error(),
		})

		return
	}

	if webConfig.Type != "nginx" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的服务类型"})
		return
	}

	configDir := ""
		var available bool

	if webConfig.Type == "nginx" {
		available, configDir, _ = utils.IsNginxAvailable()
		if !available {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Nginx 未安装"})
			return
		}
		}

	if configDir == "" {
		cfg := config.Get()

		if cfg == nil || cfg.Data == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或数据目录字段为空"})
			return
		}

		configDir = filepath.Join(cfg.Data, "web", webConfig.Type)

		if _, err := os.Stat(configDir); os.IsNotExist(err) {
			if err := os.MkdirAll(configDir, 0755); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "读取配置目录失败：" + err.Error()})
				return
			}
		}
	}

	configFile := filepath.Join(configDir, sanitizeFilename(webConfig.Domain[0]) + ".conf")
	if _, err := os.Stat(configFile); err == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "此域名网站已存在"})
		return
	}

	manager, err := utils.NewNginxConfigManager(configFile)
	if err != nil {
		manager = &utils.NginxConfigManager{
			FilePath: configFile,
			Config:   []utils.ConfigItem{},
		}
	}

	serverConfig, sslConfig := formatNginxConfigItem(webConfig)
	manager.AddConfigItem(serverConfig)

	if webConfig.HTTPS {
		manager.AddConfigItem(sslConfig)
	}

	if err := manager.SaveConfig(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error":  "保存配置失败: " + err.Error()})
		return
	}

	if err := utils.ReloadNginx(); err != nil {
		c.JSON(http.StatusOK, gin.H{"warning": "配置已保存，但重载Nginx失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// DeleteWeb 删除一个网站
func (fc *WebController) DeleteWeb(c *gin.Context) {
	name := c.Param("name")
	configPath := c.Query("path")

	if configPath == "" {
		path, err := searchConfigDirs(name)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		configPath = path}

	if err := os.Remove(configPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除配置文件失败: " + err.Error()})
		return
	}

	if err := utils.ReloadNginx(); err != nil {
		c.JSON(http.StatusOK, gin.H{"warning": "配置已删除，但重载Nginx失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// UpdateWeb 更新一个网站
func (fc *WebController) UpdateWeb(c *gin.Context) {
	name := c.Param("name")
	configPath := c.Query("path")

	var webConfig WebConfig
	if err := c.ShouldBindJSON(&webConfig); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数验证失败: " + err.Error()})
		return
	}

	if configPath == "" {
		path, err := searchConfigDirs(name)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		configPath = path
	} else {
		if !isAllowedConfigPath(configPath) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "非法的配置文件路径"})
			return
		}
	}

	// Rebuild the config file
	manager := &utils.NginxConfigManager{
		FilePath: configPath,
		Config:   []utils.ConfigItem{},
	}

	serverConfig, sslConfig := formatNginxConfigItem(webConfig)
	manager.AddConfigItem(serverConfig)
	if webConfig.HTTPS {
		manager.AddConfigItem(sslConfig)
	}

	if err := manager.SaveConfig(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存配置失败: " + err.Error()})
		return
	}

	if err := utils.ReloadNginx(); err != nil {
		c.JSON(http.StatusOK, gin.H{"warning": "配置已保存，但重载Nginx失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// WebInfo 获取网站信息
func (fc *WebController) WebInfo(c *gin.Context) {
	name := c.Param("name")
	configPath := c.Query("path")

	// If path is provided directly, use it
	if configPath != "" {
		if !isAllowedConfigPath(configPath) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "非法的配置文件路径"})
			return
		}
		if _, err := os.Stat(configPath); err != nil {
			if os.IsNotExist(err) {
				c.JSON(http.StatusNotFound, gin.H{"error": "未找到对应的配置文件"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "读取配置文件失败: " + err.Error()})
			}
			return
		}
		manager, err := utils.NewNginxConfigManager(configPath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "解析配置文件失败: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, manager)
		return
	}

	path, err := searchConfigDirs(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	manager, err := utils.NewNginxConfigManager(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "解析配置文件失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, manager)
}

// 获取nginx的安装状态
func (fc *WebController) NginxStatus(c *gin.Context) {
	available, configDir, isDocker := utils.IsNginxAvailable()
	c.JSON(http.StatusOK, gin.H{
		"available": available,
		"config":    configDir,
		"isDocker":  isDocker,
	})
}

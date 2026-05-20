package controllers

import (
    "net/http"
    "strconv"
	"path/filepath"
	"os"
	"strings"

    "github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
	"github.com/nabin13862715183/cloudsx/config"
)

type ProxyItem struct {
    Url   string `json:"url"`   // 转发路径
    Proxy string `json:"proxy"` // 转发到的路径
}

// WebConfig 网站配置结构体，用于接收请求参数
type WebConfig struct {
	Type 			string   	`json:"type" default:"nginx"` // 监听端口
	Domain     		[]string   	`json:"domain" binding:"required"` // 网站域名
	Port 			string   	`json:"port" default:"80"` // 监听端口
	RootDir    		string   	`json:"root" binding:"required"` // 网站根目录
	AccessLog   	string   	`json:"access_log" default:"off"` // 日志配置
	Ipv6   			bool   		`json:"ipv6" default:"false"` // ipv6
	HTTPS   		bool   		`json:"https" default:"false"` // 是否开启https
	SSLPort 		string   	`json:"ssl_port" default:"443"` // 监听端口
	ImageCacheTime 	string   	`json:"image_cache_time" default:"30"` // 图片缓存时间，单位天
	JsCssTime 		string   	`json:"js_css_time" default:"12"` // js/css文件缓存时间，单位小时
	HomePage 		[]string 	`json:"home" binding:"required"` // 首页文件
	WellKnownRule 	string 		`json:"well_known" default:"all"` // SSL证书验证目录访问权限
	WellKnownRoot 	string 		`json:"well_known_root" default:""` // SSL证书验证根目录路径
	WellKnownCache 	string 		`json:"well_known_cache" default:"10"` // SSL证书目录缓存时间，单位分钟
	WellKnownProxy 	string 		`json:"well_known_proxy" default:""` // SSL证书目录转发路径
	WellKnownAllow 	[]string 	`json:"well_known_allow_ips"` // 允许SSL证书访问IP
	IsViewEnv 		bool   		`json:"env" default:"false"` // 是否允许访问隐藏文件
	AutoIndex 		bool   		`json:"autoindex" default:"false"` // 是否允许目录浏览
	ProxyStatus 	bool   		`json:"proxy" default:"false"` // 是否全局转发
	ProxyUrl 		string   	`json:"proxy_url" default:"/index.html"` // 全局转发路径
	SSLCiphers 		string   	`json:"ssl_ciphers" default:"HIGH:!aNULL:!MD5"` // ssl/tls加密套件
	SSLProtocols 	[]string 	`json:"ssl_protocols" default:"TLSv1,TLSv1.1,TLSv1.2"` // 首页文件
	PublicCertPath 	string   	`json:"public_cert" default:""` // 公钥路径
	PrivateCertPath string   	`json:"private_cert" default:""` // 私钥路径
	ForceHTTPS   	bool   		`json:"ssl_force" default:"false"` // 是否强制https
	UrlProxy 		[]ProxyItem `json:"url_proxy"` // 路径转发
}

// WebController 网站控制器
type WebController struct {}

// NewCrontabController 创建网站控制器实例
func NewWebController() *WebController {
    return &WebController{}
}

// 格式化配置项
func formatNginxConfigItem(webConfig WebConfig) (server, ssl utils.ConfigItem) {
	serverBlock := utils.ConfigItem{
		Directive: 	"server",
		Args:      	[]string{},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "listen", 
				Args: []string{webConfig.Port},
			},
		},
	}

	if webConfig.Ipv6 {
		serverBlock.Block = append(serverBlock.Block, utils.ConfigItem{
			Directive: "listen",
			Args:      []string{"[::]:" + webConfig.Port},
		})
	}

	domainBlock := utils.ConfigItem{
		Directive: "server_name",
		Args:      webConfig.Domain,
	}

	homeBlock := utils.ConfigItem{
		Directive: "index",
		Args:      webConfig.HomePage,
	}

	rootBlock := utils.ConfigItem{
		Directive: "root",
		Args:      []string{webConfig.RootDir},
	}

	proxyBlock := utils.ConfigItem{
		Directive: "try_files",
		Args:      []string{"$uri","$uri/",webConfig.ProxyUrl},
	}

	imageCacheBlock := utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~",".*\\.(gif|jpg|jpeg|png|bmp|swf)$"},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "expires",
				Args:      []string{webConfig.ImageCacheTime + "d"},
			},
		},
	}
	
	jsCssBlock := utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~",".*\\.(js|css)?$"},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "expires",
				Args:      []string{webConfig.JsCssTime + "h"},
			},
		},
	}

	serverBlock.Block = append(serverBlock.Block, domainBlock)
	serverBlock.Block = append(serverBlock.Block, homeBlock)
	serverBlock.Block = append(serverBlock.Block, rootBlock)

	if webConfig.HTTPS && webConfig.ForceHTTPS {
		serverBlock.Block = append(serverBlock.Block, utils.ConfigItem{
			Directive: "return",
			Args:      []string{"301", "https://$server_name$request_uri"},
		})
	}

	if webConfig.ProxyStatus {
		serverBlock.Block = append(serverBlock.Block, proxyBlock)
	}

	for _, item := range webConfig.UrlProxy {
		serverBlock.Block = append(serverBlock.Block, utils.ConfigItem{
			Directive: 	"location",
			Args:      	[]string{item.Url},
			Block: 		[]utils.ConfigItem{
				{
					Directive: "proxy_pass",
					Args:      []string{item.Proxy},
				},
				{
					Directive: "proxy_set_header",
					Args:      []string{"Host","$host"},
				},
				{
					Directive: "proxy_set_header",
					Args:      []string{"X-Real-IP","$remote_addr"},
				},
				{
					Directive: "proxy_set_header",
					Args:      []string{"X-Forwarded-For","$proxy_add_x_forwarded_for"},
				},
				{
					Directive: "proxy_set_header",
					Args:      []string{"X-Forwarded-Proto","$scheme"},
				},
			},
		})
	}

	serverBlock.Block = append(serverBlock.Block, imageCacheBlock)
	serverBlock.Block = append(serverBlock.Block, jsCssBlock)

	wellKnownRuleAllBlock := utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~","/.well-known"},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "allow",
				Args:      []string{"all"},
			},
		},
	}

	wellKnownRuleRootBlock := utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~","/.well-known"},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "allow",
				Args:      []string{"all"},
			},
			{
				Directive: "root",
				Args:      []string{webConfig.WellKnownRoot},
			},
		},
	}

	wellKnown := utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~","/.well-known"},
		Block: 		[]utils.ConfigItem{},
	}

	for _, allow := range webConfig.WellKnownAllow {
		wellKnown.Block = append(wellKnown.Block, utils.ConfigItem{
			Directive: "allow",
			Args:      []string{allow},
		})
	}

	wellKnown.Block = append(wellKnown.Block, utils.ConfigItem{
		Directive: "deny",
		Args:      []string{"all"},
	})

	wellKnownRuleScriptBlock := utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~","/.well-known"},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "allow",
				Args:      []string{"all"},
			},
			{
				Directive: 	"location",
				Args:      	[]string{"~*","\\.(php|php5|py|pl|sh|cgi|asp|aspx)$"},
				Block:    	[]utils.ConfigItem{
					{
						Directive: "deny",
						Args:      []string{"all"},
					},
					{
						Directive: "return",
						Args:      []string{"403"},
					},
				},
			},
		},
	}

	wellKnownRuleProxyBlock := utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~","/.well-known"},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "allow",
				Args:      []string{"all"},
			},
			{
				Directive: "proxy_pass",
				Args:      []string{webConfig.WellKnownProxy},
			},
			{
				Directive: "proxy_set_header",
				Args:      []string{"Host","$host"},
			},
			{
				Directive: "proxy_set_header",
				Args:      []string{"X-Real-IP","$remote_addr"},
			},
			{
				Directive: "proxy_set_header",
				Args:      []string{"X-Forwarded-For","$proxy_add_x_forwarded_for"},
			},
			{
				Directive: "proxy_set_header",
				Args:      []string{"X-Forwarded-Proto","$scheme"},
			},
		},
	}

	wellKnownRuleDropBlock := utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~","/.well-known"},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "deny",
				Args:      []string{"all"},
			},
		},
	}

	switch webConfig.WellKnownRule {
		case "all":
			serverBlock.Block = append(serverBlock.Block, wellKnownRuleAllBlock)
		case "root":
			serverBlock.Block = append(serverBlock.Block, wellKnownRuleRootBlock)
		case "source":
			serverBlock.Block = append(serverBlock.Block, wellKnown)
		case "script":
			serverBlock.Block = append(serverBlock.Block, wellKnownRuleScriptBlock)
		case "proxy":
			// proxy well-known rule: 透传，不额外添加规则块
		case "cache":
			serverBlock.Block = append(serverBlock.Block, wellKnownRuleProxyBlock)
		case "drop":
			serverBlock.Block = append(serverBlock.Block, wellKnownRuleDropBlock)
	}

	envView := []utils.ConfigItem{
		{
			Directive: "deny",
			Args:      []string{"all"},
		},
	}

	if webConfig.IsViewEnv {
		envView = []utils.ConfigItem{
			{
				Directive: "allow",
				Args:      []string{"all"},
			},
		}
	}

	serverBlock.Block = append(serverBlock.Block, utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~","/\\."},
		Block: 		envView,
	})

	autoIndex := "off"

	if webConfig.AutoIndex {
		autoIndex = "on"
	}

	serverBlock.Block = append(serverBlock.Block, utils.ConfigItem{
		Directive: "autoindex",
		Args:      []string{autoIndex},
	})

	logBlock := utils.ConfigItem{
		Directive: "access_log",
		Args:      []string{webConfig.AccessLog},
	}

	serverBlock.Block = append(serverBlock.Block, logBlock)

	sslBlock := utils.ConfigItem{
		Directive: 	"server",
		Args:      	[]string{},
		Block: 		[]utils.ConfigItem{
			{
				Directive: "listen",
				Args: []string{webConfig.SSLPort},
			},
		},
	}

	if webConfig.Ipv6 {
		sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{
			Directive: "listen",
			Args:      []string{"[::]:" + webConfig.SSLPort},
		})
	}

	sslBlock.Block = append(sslBlock.Block, domainBlock)
	sslBlock.Block = append(sslBlock.Block, homeBlock)
	sslBlock.Block = append(sslBlock.Block, rootBlock)

	if webConfig.ProxyStatus {
		sslBlock.Block = append(sslBlock.Block, proxyBlock)
	}

	sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{
		Directive: "ssl_certificate",
		Args:      []string{webConfig.PublicCertPath},
	})

	sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{
		Directive: "ssl_certificate_key",
		Args:      []string{webConfig.PrivateCertPath},
	})

	sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{
		Directive: "ssl_protocols",
		Args:      webConfig.SSLProtocols,
	})

	sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{
		Directive: "ssl_ciphers",
		Args:      []string{webConfig.SSLCiphers},
	})
	
	for _, item := range webConfig.UrlProxy {
		sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{
			Directive: 	"location",
			Args:      	[]string{item.Url},
			Block: 		[]utils.ConfigItem{
				{
					Directive: "proxy_pass",
					Args:      []string{item.Proxy},
				},
				{
					Directive: "proxy_set_header",
					Args:      []string{"Host","$host"},
				},
				{
					Directive: "proxy_set_header",
					Args:      []string{"X-Real-IP","$remote_addr"},
				},
				{
					Directive: "proxy_set_header",
					Args:      []string{"X-Forwarded-For","$proxy_add_x_forwarded_for"},
				},
				{
					Directive: "proxy_set_header",
					Args:      []string{"X-Forwarded-Proto","$scheme"},
				},
			},
		})
	}

	sslBlock.Block = append(sslBlock.Block, imageCacheBlock)
	sslBlock.Block = append(sslBlock.Block, jsCssBlock)

	switch webConfig.WellKnownRule {
		case "all":
			sslBlock.Block = append(sslBlock.Block, wellKnownRuleAllBlock)
		case "root":
			sslBlock.Block = append(sslBlock.Block, wellKnownRuleRootBlock)
		case "source":
			sslBlock.Block = append(sslBlock.Block, wellKnown)
		case "script":
			sslBlock.Block = append(sslBlock.Block, wellKnownRuleScriptBlock)
		case "proxy":
			// proxy well-known rule: 透传，不额外添加规则块
		case "cache":
			sslBlock.Block = append(sslBlock.Block, wellKnownRuleProxyBlock)
		case "drop":
			sslBlock.Block = append(sslBlock.Block, wellKnownRuleDropBlock)
	}

	sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{
		Directive: 	"location",
		Args:      	[]string{"~","/\\."},
		Block: 		envView,
	})

	sslBlock.Block = append(sslBlock.Block, utils.ConfigItem{
		Directive: "autoindex",
		Args:      []string{autoIndex},
	})
	
	sslBlock.Block = append(sslBlock.Block, logBlock)

	return serverBlock,sslBlock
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
        c.JSON(http.StatusInternalServerError, gin.H{"error": "无效的长度（必须为数字）"})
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
					"name": strings.Replace(web.Name, ".conf", "", 1),
					"path": filepath.Join(configDir, value.Name, web.Name),
				})
			}
		}else{
			items = append(items, map[string]string{
				"type": webType,
				"name": strings.Replace(value.Name, ".conf", "", 1),
				"path": filepath.Join(configDir, value.Name),
			})
		}
    }

	var itemWeb []map[string]string
	start := (page - 1) * size
	end := start + size
	if start > len(result) {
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

	configFile := filepath.Join(configDir, webConfig.Domain[0] + ".conf")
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

	c.JSON(http.StatusOK, gin.H{})
}

// DeleteWeb 删除一个网站
func (fc *WebController) DeleteWeb(c *gin.Context) {
	available, _, _ := utils.IsNginxAvailable()
	if !available {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Nginx 未安装"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "功能开发中"})
}

// UpdateWeb 更新一个网站
func (fc *WebController) UpdateWeb(c *gin.Context) {
	available, _, _ := utils.IsNginxAvailable()
	if !available {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Nginx 未安装"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "功能开发中"})
}

// WebInfo 获取网站信息
func (fc *WebController) WebInfo(c *gin.Context) {
	name := c.Param("name")
	cfg := config.Get()

	if cfg == nil || cfg.Data == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "配置未加载或数据目录字段为空"})
		return
	}

	configDir := filepath.Join(cfg.Data, "web")

	if _, err := os.Stat(configDir); os.IsNotExist(err) {
        if err := os.MkdirAll(configDir, 0755); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "读取配置目录失败：" + err.Error()})
            return
        }
    }
	
	result, err := utils.ListFiles(configDir)
	if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

	var item map[string]string
	for _, value := range result {
        configList, err := utils.ListFiles(filepath.Join(configDir, value.Name))
		if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
            return
        }

		for _, web := range configList {
            if name == strings.Replace(web.Name, ".conf", "", 1) {
				item = map[string]string{
					"type": value.Name,
					"name": strings.Replace(web.Name, ".conf", "", 1),
					"path": filepath.Join(configDir, value.Name, web.Name),
				}

				break
			}
        }
    }

	if item == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到对应的配置文件"})
        return
	}

	var nginxManager *utils.NginxConfigManager

	if item["type"] == "nginx" {
		nginxManager, err = utils.NewNginxConfigManager(item["path"])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
	}
	
	c.JSON(http.StatusOK, nginxManager)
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
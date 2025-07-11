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

// WebController 网站控制器
type WebController struct {}

// NewCrontabController 创建网站控制器实例
func NewWebController() *WebController {
    return &WebController{}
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

	var items []map[string]string
	for _, value := range result {
        configList, err := utils.ListFiles(filepath.Join(configDir, value.Name))
		if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
            return
        }

		for _, web := range configList {
            items = append(items, map[string]string{
                "type": value.Name,
                "name": strings.Replace(web.Name, ".conf", "", 1),
				"path": filepath.Join(configDir, value.Name, web.Name),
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
	// c.JSON(http.StatusOK, gin.H{})
}

// DeleteWeb 删除一个网站
func (fc *WebController) DeleteWeb(c *gin.Context) {
	// c.JSON(http.StatusOK, gin.H{})
}

// UpdateWeb 更新一个网站
func (fc *WebController) UpdateWeb(c *gin.Context) {
	// c.JSON(http.StatusOK, gin.H{})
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
package controllers

import (
	"net/http"
	"fmt"
	// "regexp"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
	"github.com/nabin13862715183/cloudsx/config"
)

// ConfigController 配置控制器
type ConfigController struct{}

// NewConfigController 创建配置控制器实例
func NewConfigController() *ConfigController {
	return &ConfigController{}
}

// GetConfig 获取配置信息
func (uc *ConfigController) GetConfig(c *gin.Context) {
	cfg := config.Get()

	if cfg == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载"})
		return
	}

	c.JSON(http.StatusOK, cfg)
}

// SetConfig 更新配置信息
func (uc *ConfigController) SetConfig(c *gin.Context) {
	var updates map[string]string
    if err := c.ShouldBindJSON(&updates); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效请求格式，需要JSON对象"})
        return
    }

	cfg := config.Get()
    if cfg == nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "无法获取配置"})
        return
    }

	updated := make(map[string]string)
    notFound := make([]string, 0)

	for key, value := range updates {
        if !config.IsValidConfigKey(key) {
            notFound = append(notFound, key)
            continue
        }

        if err := config.SetConfigValue(key, value, false); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("更新配置项 '%s' 失败", key)})
            return
        }
        
        updated[key] = value
    }

	if len(updated) == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "所有指定的配置键均不存在", "notFound": notFound})
        return
    }

	if err := config.SetConfigValue("", nil, true); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "保存配置失败"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "updated": updated,
		"notFound": notFound,
    })
}

// CheckUpdate 检查是否有可用更新
func (uc *ConfigController) CheckUpdate(c *gin.Context) {
	cfg := config.Get()

	if cfg == nil || cfg.Version == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或版本号无法获取"})
		return
	}
	
	updater := utils.NewUpdater(cfg.Version, "https://img.wqitong.com/public/cloudsx/version.json")
	hasUpdate, updateInfo, err := updater.CheckForUpdate()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("检查更新失败: %v\n", err)})
        return
	}

	if hasUpdate {
		c.JSON(http.StatusOK, gin.H{
			"version": updateInfo.Version,
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"version": "",
	})
}

// AppUpdate 更新程序版本
func (uc *ConfigController) AppUpdate(c *gin.Context) {
	cfg := config.Get()

	if cfg == nil || cfg.Version == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或版本号无法获取"})
		return
	}
	
	updater := utils.NewUpdater(cfg.Version, "https://img.wqitong.com/public/cloudsx/version.json")
	hasUpdate, updateInfo, err := updater.CheckForUpdate()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("检查更新失败: %v\n", err)})
        return
	}

	if !hasUpdate {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "已是最新版本"})
        return
	}

	if hasUpdate {
		fmt.Printf("发现新版本: %s\n", updateInfo.Version)
		// 下载更新
		updatePath, err := updater.DownloadUpdate(updateInfo)
		if err != nil {
			fmt.Printf("下载更新失败: %v\n", err)
			return
		}
		
		// 应用更新
		if err := updater.ApplyUpdate(updatePath); err != nil {
			fmt.Printf("应用更新失败: %v\n", err)
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{})
}
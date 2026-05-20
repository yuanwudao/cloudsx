package controllers

import (
	"net/http"
	"fmt"
	"os"
	"os/exec"
	"runtime"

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
	fmt.Printf("Received updates: %v", updates)
	cfg := config.Get()
    if cfg == nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "无法获取配置"})
        return
    }

	updated := make(map[string]string)
    notFound := make([]string, 0)

	for key, value := range updates {
		fmt.Printf("Updating %s to %s\n", key, value)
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
        c.JSON(http.StatusInternalServerError, gin.H{"error": "所有指定的配置键均不存在", "notFound": notFound})
        return
    }

	if err := config.SetConfigValue("", nil, true); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "保存配置失败"})
        return
    }

	go restartApp()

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
		err := updater.ApplyUpdate(updateInfo)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{})
}

// getIpAddress 获取IP地址
func (uc *ConfigController) GetIpAddress(c *gin.Context) {
	internal, err := utils.GetInternalIP()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}


	internet, err := utils.GetExternalIP()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"internal": internal,
		"internet": internet,
	})
}

// GetSystemInfo 获取系统信息
func (uc *ConfigController) GetSystemInfo(c *gin.Context) {
	result, err := utils.GetSystemInfo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func restartApp() {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Printf("获取当前可执行文件路径失败：%v\n", err)
		return
	}

	cmd := exec.Command(exePath, os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = os.Environ()

	if err := cmd.Start(); err != nil {
		fmt.Printf("重启应用程序失败：%v\n", err)
		return
	}

	if runtime.GOOS == "windows" {
		os.Exit(0)
	}
	// Unix: 父进程退出后子进程继续运行
	os.Exit(0)
}

// GetCapabilities 获取系统可用功能
func (uc *ConfigController) GetCapabilities(c *gin.Context) {
	nginxAvailable, _, _ := utils.IsNginxAvailable()
	c.JSON(http.StatusOK, gin.H{
		"nginx": nginxAvailable,
	})
}
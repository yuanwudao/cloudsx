package controllers

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

const defaultUpdateURL = "https://www.yuanwudao.cn/files/public/cloudsx/version.json"

// ConfigController 配置控制器
type ConfigController struct {
	db *gorm.DB
}

// NewConfigController 创建配置控制器实例
func NewConfigController(db *gorm.DB) *ConfigController {
	return &ConfigController{db: db}
}

func (uc *ConfigController) writeAuditLog(c *gin.Context, content string) {
	userID, err := utils.GetCurrentUID(c)
	if err != nil {
		return
	}
	_ = models.CreateLogAdmin(uc.db, userID, content)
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "所有指定的配置键均不存在", "notFound": notFound})
		return
	}

	if err := config.SetConfigValue("", nil, true); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存配置失败"})
		return
	}

	uc.writeAuditLog(c, "更新了系统配置")

	c.JSON(http.StatusOK, gin.H{
		"updated":  updated,
		"notFound": notFound,
	})

	go func() {
		time.Sleep(500 * time.Millisecond)
		restartApp()
	}()
}

// CheckUpdate 检查是否有可用更新
func (uc *ConfigController) CheckUpdate(c *gin.Context) {
	cfg := config.Get()
	if cfg == nil || cfg.Version == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或版本号无法获取"})
		return
	}

	updateURL := cfg.UpdateURL
	if updateURL == "" {
		updateURL = defaultUpdateURL
	}

	updater := utils.NewUpdater(cfg.Version, updateURL)
	hasUpdate, updateInfo, err := updater.CheckForUpdate()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("检查更新失败: %v", err)})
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

	updateURL := cfg.UpdateURL
	if updateURL == "" {
		updateURL = defaultUpdateURL
	}

	// 优先使用缓存的更新信息，避免重复请求
	updateInfo := utils.GetCachedUpdate()
	if updateInfo == nil {
		updater := utils.NewUpdater(cfg.Version, updateURL)
		hasUpdate, info, err := updater.CheckForUpdate()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("检查更新失败: %v", err)})
			return
		}
		if !hasUpdate {
			c.JSON(http.StatusOK, gin.H{"error": "已是最新版本"})
			return
		}
		updateInfo = info
	}

	updater := utils.NewUpdater(cfg.Version, updateURL)
	if _, err := updater.DownloadAndPrepare(updateInfo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	uc.writeAuditLog(c, "更新了系统版本")

	c.JSON(http.StatusOK, gin.H{})

	go func() {
		time.Sleep(500 * time.Millisecond)
		restartApp()
	}()
}

// GetIpAddress 获取IP地址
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

	os.Exit(0)
}

// GetCapabilities 获取系统可用功能
func (uc *ConfigController) GetCapabilities(c *gin.Context) {
	nginxAvailable, _, _ := utils.IsNginxAvailable()
	c.JSON(http.StatusOK, gin.H{
		"nginx": nginxAvailable,
	})
}

package controllers

import (
	"net/http"
	"fmt"
	"net"
	"strconv"
	"syscall"
	"os"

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

// getIpAddress 获取IP地址
func (uc *ConfigController) GetIpAddress(c *gin.Context) {
	var internalIPs []string

	internal := ""
	// internet := ""
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			
			for _, addr := range addrs {
				var ip net.IP
				switch v := addr.(type) {
				case *net.IPNet:
					ip = v.IP
				case *net.IPAddr:
					ip = v.IP
				}
				
				if ip == nil || ip.IsLoopback() || ip.To4() == nil {
					continue
				}
				
				internalIPs = append(internalIPs, ip.String())
			}
		}
		
		if len(internalIPs) > 0 {
			internal = internalIPs[0]
		}
	}

	client := utils.NewApiClient().SetDebug(false)
	params := map[string]interface{}{}
	resp, err := client.PostJSON("/ip", params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "请求失败: " + err.Error()})
		return
	}

	if resp.Code != 10000 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "业务处理失败，错误码: " + strconv.Itoa(resp.Code) + "，错误信息: " + resp.Msg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"internal": internal,
		"internet": resp.Data,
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

    if err := syscall.Exec(exePath, os.Args, os.Environ()); err != nil {
        fmt.Printf("重启应用程序失败：%v\n", err)
    }
}
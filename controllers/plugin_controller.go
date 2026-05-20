package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
)

type PluginController struct{}

func NewPluginController() *PluginController {
	return &PluginController{}
}

func (pc *PluginController) List(c *gin.Context) {
	plugins, err := utils.ListPlugins()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if plugins == nil {
		plugins = []utils.PluginInfo{}
	}
	c.JSON(http.StatusOK, plugins)
}

func (pc *PluginController) Count(c *gin.Context) {
	count, err := utils.PluginCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"num": count})
}

func (pc *PluginController) InstallURL(c *gin.Context) {
	var req struct {
		URL string `json:"url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供下载地址"})
		return
	}
	if err := utils.InstallFromURL(req.URL); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (pc *PluginController) InstallLocal(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请上传插件文件"})
		return
	}
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer src.Close()

	if err := utils.InstallFromArchive(src, file.Filename); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (pc *PluginController) Start(c *gin.Context) {
	id := c.Param("id")
	if err := utils.StartPlugin(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (pc *PluginController) Stop(c *gin.Context) {
	id := c.Param("id")
	if err := utils.StopPlugin(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (pc *PluginController) Restart(c *gin.Context) {
	id := c.Param("id")
	if err := utils.RestartPlugin(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (pc *PluginController) Uninstall(c *gin.Context) {
	id := c.Param("id")
	if err := utils.UninstallPlugin(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (pc *PluginController) GetConfig(c *gin.Context) {
	id := c.Param("id")
	cfg, err := utils.GetPluginConfig(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cfg)
}

func (pc *PluginController) SaveConfig(c *gin.Context) {
	id := c.Param("id")
	var cfg map[string]any
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "配置格式错误"})
		return
	}
	if err := utils.SavePluginConfig(id, cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (pc *PluginController) GetLogs(c *gin.Context) {
	id := c.Param("id")
	logFile := c.Query("file")
	logs, err := utils.GetPluginLogs(id, logFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	logFiles, _ := utils.ListLogFiles(id)
	if logFiles == nil {
		logFiles = []string{}
	}
	c.JSON(http.StatusOK, gin.H{
		"content":   logs,
		"log_files": logFiles,
	})
}

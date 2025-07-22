package controllers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    "github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

// LogController 日志控制器
type LogController struct {
    db *gorm.DB
}

// NewLogController 创建日志控制器实例
func NewLogController(db *gorm.DB) *LogController {
    return &LogController{db: db}
}

// GetAdminLogs 获取管理员日志列表
func (uc *LogController) GetAdminLogs(c *gin.Context) {
	offsetStr := c.Query("offset")

	if offsetStr == "" {
		offsetStr = "0"
	}

	offset, err := strconv.Atoi(offsetStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的查询位置（必须为数字）"})
        return
    }

	limitStr := c.Query("limit")

	if limitStr == "" {
		limitStr = "30"
	}

	limit, err := strconv.Atoi(limitStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的查询数量（必须为数字）"})
        return
    }

	uidStr := c.Query("uid")

	if uidStr == "" {
		uidStr = "0"
	}

	uid, err := strconv.Atoi(uidStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID（必须为数字）"})
        return
    }

	content := c.Query("content")
    result, err := models.GetLogAdminList(uc.db, offset, limit, uid, content)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取日志列表失败：" + err.Error()})
        return
    }

    c.JSON(http.StatusOK, result)
}

// GetSystemLogs 获取系统日志列表
func (uc *LogController) GetSystemLogs(c *gin.Context) {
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
		sizeStr = "10"
	}

	size, err := strconv.Atoi(sizeStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的查询数量（必须为数字）"})
        return
    }

	content := c.Query("content")
	filename := c.Query("filename")

	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要查询的日志文件"})
        return
	}

    result, err := utils.ReadSystemLogs("/var/log/" + filename, page, size, content)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取日志列表失败"})
        return
    }

    c.JSON(http.StatusOK, result)
}

// GetSystemFiles 获取系统日志文件
func (uc *LogController) GetSystemFiles(c *gin.Context) {
	result, err := utils.ListFiles("/var/log/")
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取系统日志文件列表失败"})
        return
    }

    c.JSON(http.StatusOK, result)
}
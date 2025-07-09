package controllers

import (
    "net/http"
    // "strconv"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    "github.com/nabin13862715183/cloudsx/models"
	// "github.com/nabin13862715183/cloudsx/utils"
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
	type CreateLogAdminiRequest struct {
		Offset  int    `json:"offset"`
		Limit   int    `json:"limit"`
		UserID  int    `json:"uid"`
		Content string `json:"content"`
	}

	var req CreateLogAdminiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if err.Error() != "EOF" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

    result, err := models.GetLogAdminList(uc.db, req.Offset, req.Limit, req.UserID, req.Content)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取日志列表失败"})
        return
    }

    c.JSON(http.StatusOK, result)
}
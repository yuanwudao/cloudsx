package utils

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
)

// WriteAuditLog 记录操作审计日志（从 gin.Context 提取用户信息后委托给 models）
func WriteAuditLog(db *gorm.DB, c *gin.Context, content string) {
	if db == nil || c == nil {
		return
	}

	userID, err := GetCurrentUID(c)
	if err != nil {
		return
	}

	ip := c.ClientIP()
	models.WriteAuditLogEntry(db, userID, content, ip)
}

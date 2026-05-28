package routers

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupFtpRouter(r *gin.RouterGroup, db *gorm.DB, controller *controllers.FtpController) {
	ftpGroup := r.Group("/ftp")
	ftpGroup.Use(AuthMiddleware())
	{
		// 用户管理
		ftpGroup.POST("/user", controller.CreateUser)
		ftpGroup.PUT("/update", controller.UpdateUser)
		ftpGroup.DELETE("/:name", controller.DeleteUser)
		ftpGroup.PUT("/password", controller.UpdatePassword)
		ftpGroup.GET("/info/:name", controller.GetUser)
		ftpGroup.GET("/list", controller.ListUsers)
		ftpGroup.POST("/password", RateLimiter(10, time.Minute), controller.Authenticate)
		ftpGroup.GET("/server", controller.DetectFTPServer)
		ftpGroup.PUT("/sync", AdminMiddleware(db), controller.SyncFtpUsers)

		// 启用/禁用
		ftpGroup.PUT("/enabled", controller.SetEnabled)
		ftpGroup.PUT("/max-rate", controller.SetMaxRate)

		// 批量操作
		ftpGroup.POST("/batch/delete", controller.BatchDeleteUsers)
		ftpGroup.POST("/batch/enabled", controller.BatchSetEnabled)
		ftpGroup.POST("/batch/permissions", controller.BatchSetPermissions)

		// 活跃连接
		ftpGroup.GET("/connections", controller.GetActiveConnections)

		// 传输日志
		ftpGroup.GET("/logs", controller.GetTransferLogs)
		ftpGroup.GET("/logs/stats", controller.GetTransferLogStats)

		// 配置编辑（仅管理员）
		ftpGroup.GET("/config", AdminMiddleware(db), controller.ReadVsftpdConfig)
		ftpGroup.PUT("/config", AdminMiddleware(db), RateLimiter(10, time.Minute), controller.WriteVsftpdConfig)
		ftpGroup.POST("/config/restart", AdminMiddleware(db), RateLimiter(5, time.Minute), controller.RestartVsftpd)

		// 磁盘使用
		ftpGroup.GET("/disk-usage", controller.GetUserDiskUsage)
	}
}

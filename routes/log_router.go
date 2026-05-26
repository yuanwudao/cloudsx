package routers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupLogRouter(r *gin.RouterGroup, controller *controllers.LogController) {
	logGroup := r.Group("/log")
	logGroup.Use(AuthMiddleware())
	{
		logGroup.GET("/admin", controller.GetAdminLogs)             //取管理员日志列表
		logGroup.GET("/admin/export", RateLimiter(3, time.Minute), controller.ExportAdminLogs) //导出管理员日志CSV，限速3次/分钟
		logGroup.GET("/admin/stats", controller.GetAdminLogStats)   //获取管理员日志统计
		logGroup.GET("/system", controller.GetSystemLogs)   //获取系统日志列表
		logGroup.GET("/files", controller.GetSystemFiles)   //获取系统日志文件
	}
}
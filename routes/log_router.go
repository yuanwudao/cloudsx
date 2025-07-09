package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupLogRouter(r *gin.RouterGroup, controller *controllers.LogController) {
	logGroup := r.Group("/log")
	logGroup.Use(AuthMiddleware())
	{
		logGroup.GET("/admin", controller.GetAdminLogs)   //取管理员日志列表
	}
}
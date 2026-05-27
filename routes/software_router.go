package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupSoftwareRouter(r *gin.RouterGroup, controller *controllers.SoftwareController) {
	softGroup := r.Group("/software")
	softGroup.Use(AuthMiddleware())
	{
		softGroup.GET("/list", controller.ListSoftware) // 获取已安装软件列表
	}
}

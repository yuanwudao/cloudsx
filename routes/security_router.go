package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupSecurityRouter(r *gin.RouterGroup, controller *controllers.SecurityController) {
	ftpGroup := r.Group("/security")
	ftpGroup.Use(AuthMiddleware())
	{
		ftpGroup.GET("/status", controller.Status)
		ftpGroup.POST("/start", controller.StartFirewall)
		ftpGroup.POST("/stop", controller.StopFirewall) //检测安全组是否可用
		ftpGroup.POST("", controller.AddRule) //添加规则
		ftpGroup.DELETE("", controller.DeleteRule) //删除规则
		ftpGroup.DELETE("/clear", controller.ClearRules) //清空规则
		ftpGroup.GET("/:direction", controller.ListRules) //列出规则
		ftpGroup.PUT("", controller.SetDefaultPolicy) //设置链的默认策略
	}
}

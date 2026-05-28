package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupSecurityRouter(r *gin.RouterGroup, controller *controllers.SecurityController) {
	securityGroup := r.Group("/security")
	securityGroup.Use(AuthMiddleware())
	{
		securityGroup.GET("/status", controller.Status)
		securityGroup.POST("/start", controller.StartFirewall)
		securityGroup.POST("/stop", controller.StopFirewall) //检测安全组是否可用
		securityGroup.POST("", controller.AddRule) //添加规则
		securityGroup.DELETE("", controller.DeleteRule) //删除规则
		securityGroup.DELETE("/clear", controller.ClearRules) //清空规则
		securityGroup.GET("/:direction", controller.ListRules) //列出规则
		securityGroup.PUT("", controller.SetDefaultPolicy) //设置链的默认策略
	}
}

package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupConfigRouter(r *gin.RouterGroup, controller *controllers.ConfigController) {
	configGroup := r.Group("/config")
	configGroup.Use(AuthMiddleware())
	{
		configGroup.GET("", controller.GetConfig) //获取配置信息
		configGroup.GET("/version", controller.CheckUpdate) //检查是否有可用更新
		configGroup.GET("/ip", controller.GetIpAddress) //获取IP地址
		configGroup.GET("/system", controller.GetSystemInfo) //获取系统信息
		configGroup.GET("/capabilities", controller.GetCapabilities) //获取系统可用功能
		configGroup.POST("", controller.SetConfig) //更新配置信息
		configGroup.PUT("/update", controller.AppUpdate) //更新程序版本
	}
}
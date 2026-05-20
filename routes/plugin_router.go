package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupPluginRouter(r *gin.RouterGroup, controller *controllers.PluginController) {
	pluginGroup := r.Group("/plugin")
	pluginGroup.Use(AuthMiddleware())
	{
		pluginGroup.GET("/list", controller.List)
		pluginGroup.GET("/count", controller.Count)
		pluginGroup.POST("/install", controller.InstallURL)
		pluginGroup.POST("/install-local", controller.InstallLocal)
		pluginGroup.POST("/start/:id", controller.Start)
		pluginGroup.POST("/stop/:id", controller.Stop)
		pluginGroup.POST("/restart/:id", controller.Restart)
		pluginGroup.POST("/uninstall/:id", controller.Uninstall)
		pluginGroup.GET("/config/:id", controller.GetConfig)
		pluginGroup.POST("/config/:id", controller.SaveConfig)
		pluginGroup.GET("/logs/:id", controller.GetLogs)
	}
}

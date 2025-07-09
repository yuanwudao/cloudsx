package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupMonitorRouter(r *gin.RouterGroup, controller *controllers.MonitorController) {
	monitorGroup := r.Group("/monitor")
	monitorGroup.Use(AuthMiddleware())
	{
		monitorGroup.GET("/current", controller.GetCurrentMonitor)   //获取当前时间段内的监控数据
		monitorGroup.GET("/list", controller.GetTimeMonitor)   //获取指定时间段内的监控数据
	}
}
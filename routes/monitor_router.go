package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupMonitorRouter(r *gin.RouterGroup, controller *controllers.MonitorController) {
	monitorGroup := r.Group("/monitor")
	monitorGroup.Use(AuthMiddleware())
	{
		monitorGroup.GET("/current", controller.GetCurrentMonitor)      // 获取最新监控数据
		monitorGroup.GET("/list", controller.GetTimeMonitor)            // 获取时间段监控数据
		monitorGroup.GET("/system", controller.GetSystemInfo)           // 获取系统信息
		monitorGroup.GET("/processes", controller.GetTopProcesses)     // 获取Top进程
		monitorGroup.GET("/export", controller.ExportMonitorCSV)        // 导出CSV
		monitorGroup.GET("/alerts", controller.GetAlerts)              // 获取告警历史
		monitorGroup.GET("/alert_config", controller.GetAlertConfig)   // 获取告警阈值
		monitorGroup.POST("/alert_config", controller.SetAlertConfig)  // 设置告警阈值
	}
}

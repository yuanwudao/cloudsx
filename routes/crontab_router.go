package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupCrontabRouter(r *gin.RouterGroup, controller *controllers.CrontabController) {
	crontabGroup := r.Group("/crontab")
	crontabGroup.Use(AuthMiddleware())
	{
		crontabGroup.POST("", controller.AddTask)                    //添加一个新的定时任务
		crontabGroup.PUT("/:name", controller.UpdateTask)           //更新定时任务
		crontabGroup.DELETE("/:name", controller.RemoveTask)        //移除一个定时任务
		crontabGroup.GET("", controller.ListTasks)                  //列出所有的定时任务（支持搜索）
		crontabGroup.POST("/:name/toggle", controller.ToggleTask)   //启用/禁用定时任务
		crontabGroup.POST("/:name/run", controller.RunTask)         //立即执行定时任务
	}
}
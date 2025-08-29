package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupWebRouter(r *gin.RouterGroup, controller *controllers.WebController) {
	webGroup := r.Group("/web")
	webGroup.Use(AuthMiddleware())
	{
		webGroup.POST("", controller.AddWeb) //新增一个网站
		webGroup.DELETE("/:name", controller.DeleteWeb) //删除一个网站
		webGroup.PUT("/:name", controller.UpdateWeb) //更新一个网站
		webGroup.GET("/list", controller.ListWebs) //列出所有网站
		webGroup.GET("/info/:name", controller.WebInfo) //获取网站信息
		webGroup.GET("/nginx", controller.NginxStatus) //获取nginx的安装状态
	}
}
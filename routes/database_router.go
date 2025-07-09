package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupDatabaseRouter(r *gin.RouterGroup, controller *controllers.DatabaseController) {
	databaseGroup := r.Group("/db")
	databaseGroup.Use(AuthMiddleware())
	{
		databaseGroup.GET("", controller.GetDatabaseList)   //获取数据库凭证列表
		databaseGroup.GET("/:id", controller.GetDatabaseByID)   //根据ID获取数据库凭证
		databaseGroup.POST("", controller.Create)   //创建数据库凭证
		databaseGroup.PUT("/:id", controller.Update)   //更新数据库凭证
		databaseGroup.DELETE("/:id", controller.Delete)   //删除数据库凭证
		databaseGroup.POST("/test/:id", controller.TestConnection)   //测试数据库连接
	}
}
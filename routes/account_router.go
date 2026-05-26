package routers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupAccountRouter(r *gin.RouterGroup, controller *controllers.AccountController) {
	accountGroup := r.Group("/account")
	accountGroup.Use(AuthMiddleware())
	{
		accountGroup.GET("/list", controller.GetAccountList)                // 获取系统用户列表（分页+搜索）
		accountGroup.GET("/current", controller.GetCurrentAccount)          // 获取进程系统用户信息
		accountGroup.GET("/info/:name", controller.GetAccountByUsername)    // 获取用户详细信息
		accountGroup.POST("", RateLimiter(30, time.Minute), controller.Create)              // 创建系统用户（Body传参）
		accountGroup.PUT("/:name", RateLimiter(30, time.Minute), controller.Update)         // 修改用户属性
		accountGroup.DELETE("/:name", RateLimiter(30, time.Minute), controller.Delete)      // 删除系统用户
		accountGroup.POST("/:name/groups", controller.AddGroup)             // 将用户添加到组
		accountGroup.DELETE("/:name/groups/:group", controller.RemoveGroup) // 将用户从组移除
		accountGroup.POST("/batch", RateLimiter(10, time.Minute), controller.BatchOperation) // 批量操作系统用户
	}
}

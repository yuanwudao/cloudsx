package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupAccountRouter(r *gin.RouterGroup, controller *controllers.AccountController) {
	accountGroup := r.Group("/account")
	accountGroup.Use(AuthMiddleware())
	{
		accountGroup.GET("/list", controller.GetAccountList)   //获取账户列表
		accountGroup.GET("/current", controller.GetCurrentAccount)   //获取当前系统用户信息
		accountGroup.GET("/info/:name", controller.GetAccountByUsername) //通过用户名获取用户信息
		accountGroup.POST("/:name", controller.Create) //创建新用户
		accountGroup.DELETE("/:name", controller.Delete) //删除用户
	}
}
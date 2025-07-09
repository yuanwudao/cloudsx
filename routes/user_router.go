package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupUserRouter(r *gin.RouterGroup, controller *controllers.UserController) {
	userGroup := r.Group("/user")
	{
		userGroup.POST("/account", controller.LoginUserByAccount) //用户名密码方式登录
	}

	protectedUserGroup := r.Group("/user")
	protectedUserGroup.Use(AuthMiddleware())
	{
		protectedUserGroup.POST("", controller.CreateUser)   //创建用户
		protectedUserGroup.PUT("/:id", controller.UpdateUser) //更新指定id用户
		protectedUserGroup.DELETE("/:id", controller.DeleteUser) //删除指定id用户
		protectedUserGroup.GET("", controller.GetCurrent)      //获取当前用户信息
		protectedUserGroup.GET("/list", controller.ListUsers)   //取指定条件的用户列表
		protectedUserGroup.POST("/logout", controller.LogoutUser) //退出登录
	}
}
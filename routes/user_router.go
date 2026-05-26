package routers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupUserRouter(r *gin.RouterGroup, controller *controllers.UserController) {
	userGroup := r.Group("/user")
	{
		// 登录接口限速：每分钟最多 5 次请求
		userGroup.POST("/account", RateLimiter(5, time.Minute), controller.LoginUserByAccount)
		// 令牌刷新（无需认证，refresh token 即凭据，限速同登录）
		userGroup.POST("/refresh", RateLimiter(10, time.Minute), controller.RefreshToken)
	}

	protectedUserGroup := r.Group("/user")
	protectedUserGroup.Use(AuthMiddleware())
	{
		protectedUserGroup.POST("", controller.CreateUser)          //创建用户
		protectedUserGroup.PUT("/:id", controller.UpdateUser)       //更新指定id用户
		protectedUserGroup.DELETE("/:id", controller.DeleteUser)    //删除指定id用户
		protectedUserGroup.GET("", controller.GetCurrent)           //获取当前用户信息
		protectedUserGroup.GET("/list", controller.ListUsers)       //取指定条件的用户列表
		protectedUserGroup.PUT("/password", controller.ChangePassword)   //当前用户修改密码
		protectedUserGroup.POST("/logout", controller.LogoutUser)         //退出登录
	}
}
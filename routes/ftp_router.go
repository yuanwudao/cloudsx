package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupFtpRouter(r *gin.RouterGroup, controller *controllers.FtpController) {
	ftpGroup := r.Group("/ftp")
	ftpGroup.Use(AuthMiddleware())
	{
		ftpGroup.POST("/user", controller.CreateUser) //创建FTP用户
		ftpGroup.PUT("/update", controller.UpdateUser) //更新用户信息
		ftpGroup.DELETE("/:name", controller.DeleteUser) //删除FTP用户
		ftpGroup.PUT("/password", controller.UpdatePassword) //更新用户密码
		ftpGroup.GET("/info/:name", controller.GetUser) //获取用户信息
		ftpGroup.GET("/list", controller.ListUsers) //获取所有用户列表
		ftpGroup.POST("/password", controller.Authenticate) //验证用户密码
		ftpGroup.GET("/server", controller.DetectFTPServer) //检测本机是否开启FTP服务
		ftpGroup.PUT("/sync", controller.SyncFtpUsers) //同步FTP用户
	}
}
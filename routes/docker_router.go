package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupDockerRouter(r *gin.RouterGroup, controller *controllers.DockerController) {
	dcokerGroup := r.Group("/docker")
	dcokerGroup.Use(AuthMiddleware())
	//镜像
	imageGroup := dcokerGroup.Group("/image")
	{
		imageGroup.POST("/pull", controller.PullImage)   //拉取镜像
		imageGroup.GET("", controller.ListImages)   //列出镜像
		imageGroup.DELETE("/:id", controller.RemoveImage)   //删除镜像
		imageGroup.POST("", controller.BuildImage)   //构建镜像
	}
	//容器
	containerGroup := dcokerGroup.Group("/container")
	{
		containerGroup.POST("", controller.CreateContainer)   //创建并启动容器
		containerGroup.GET("", controller.ListContainers)   //列出容器
		containerGroup.POST("/stop/:id", controller.StopContainer)   //停止容器
		containerGroup.DELETE("/:id", controller.RemoveContainer)   //删除容器
		containerGroup.POST("/restart/:id", controller.RestartContainer)   //重启容器
	}
	//网络
	networkGroup := dcokerGroup.Group("/network")
	{
		networkGroup.POST("", controller.CreateNetwork)   //创建网络
		networkGroup.GET("/list", controller.ListNetworks)   //列出网络
		networkGroup.DELETE("/:id", controller.RemoveNetwork)   //删除网络
		networkGroup.POST("/container", controller.ConnectContainerToNetwork)   //将容器连接到网络
		networkGroup.DELETE("/container", controller.DisconnectContainerFromNetwork)   //将容器从网络断开
		networkGroup.GET("/:id", controller.InspectNetwork) //获取网络详细信息
	}
	//辅助
	toolGroup := dcokerGroup.Group("/tool")
	{
		toolGroup.POST("/tar", controller.TarDirectory) //将目录打包为tar流（用于镜像构建）
		toolGroup.POST("/import", controller.ImportImage) //从tar文件导入镜像
		toolGroup.POST("/load", controller.LoadImage) //从docker save的tar文件加载镜像
		toolGroup.GET("/export", controller.ExportImage) //将镜像导出为tar文件
		toolGroup.POST("/container-export", controller.ExportContainer) //将容器文件系统导出为tar文件
		toolGroup.GET("/config", controller.GetConfig) //获取Docker的配置信息
	}
	//挂载
	volumeGroup := dcokerGroup.Group("/volume")
	{
		volumeGroup.GET("/container/:id", controller.GetVolumes) //获取容器的挂载信息
		volumeGroup.PUT("/bind/:id", controller.AddBindVolume) //向容器添加绑定挂载
		volumeGroup.DELETE("/bind/:id", controller.DeleteBindVolume) //从容器移除挂载绑定卷

		volumeGroup.GET("/list", controller.ListVolumes) //获取所有卷
		volumeGroup.GET("/info/:name", controller.InspectVolume) //获取卷详情
		volumeGroup.POST("", controller.CreateVolume) //创建卷
		volumeGroup.DELETE("/del/:name", controller.RemoveVolume) //删除卷
		volumeGroup.DELETE("/prune", controller.PruneVolumes) //清理未使用的卷
	}
}
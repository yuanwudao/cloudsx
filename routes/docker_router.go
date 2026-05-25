package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupDockerRouter(r *gin.RouterGroup, controller *controllers.DockerController) {
	dockerGroup := r.Group("/docker")
	dockerGroup.Use(AuthMiddleware())

	//镜像
	imageGroup := dockerGroup.Group("/image")
	{
		imageGroup.POST("/pull", controller.PullImage)
		imageGroup.POST("/pull-auth", controller.PullImageWithAuth)
		imageGroup.POST("/build", controller.BuildImage)
		imageGroup.GET("", controller.ListImages)
		imageGroup.DELETE("/:id", controller.RemoveImage)
		imageGroup.POST("/tag", controller.TagImage)
		imageGroup.GET("/search", controller.SearchImages)
		imageGroup.POST("/prune", controller.PruneImages)
		imageGroup.GET("/history/:id", controller.ImageHistory)
	}

	//容器
	containerGroup := dockerGroup.Group("/container")
	{
		containerGroup.POST("", controller.CreateContainer)
		containerGroup.GET("", controller.ListContainers)
		containerGroup.GET("/logs/:id", controller.ContainerLogs)
		containerGroup.POST("/start/:id", controller.StartContainer)
		containerGroup.POST("/stop/:id", controller.StopContainer)
		containerGroup.POST("/restart/:id", controller.RestartContainer)
		containerGroup.POST("/rename/:id", controller.RenameContainer)
		containerGroup.POST("/pause/:id", controller.PauseContainer)
		containerGroup.POST("/unpause/:id", controller.UnpauseContainer)
		containerGroup.POST("/prune", controller.PruneContainers)
		containerGroup.GET("/stats/:id", controller.ContainerStats)
		containerGroup.GET("/top/:id", controller.TopContainer)
		containerGroup.POST("/commit/:id", controller.CommitContainer)
		containerGroup.POST("/update/:id", controller.UpdateContainerResources)
		containerGroup.POST("/wait/:id", controller.WaitContainer)
		containerGroup.POST("/exec/:id", controller.ExecCreate)
		containerGroup.POST("/exec-start/:execId", controller.ExecStart)
		containerGroup.GET("/exec-inspect/:execId", controller.ExecInspect)
		containerGroup.POST("/copy-from/:id", controller.CopyFromContainer)
		containerGroup.POST("/copy-to/:id", controller.CopyToContainer)
		containerGroup.GET("/:id", controller.InspectContainer)
		containerGroup.DELETE("/:id", controller.RemoveContainer)
	}

	//网络
	networkGroup := dockerGroup.Group("/network")
	{
		networkGroup.POST("", controller.CreateNetwork)
		networkGroup.GET("/list", controller.ListNetworks)
		networkGroup.POST("/connect", controller.ConnectContainerToNetwork)
		networkGroup.POST("/disconnect", controller.DisconnectContainerFromNetwork)
		networkGroup.GET("/:id", controller.InspectNetwork)
		networkGroup.DELETE("/:id", controller.RemoveNetwork)
	}

	//辅助
	toolGroup := dockerGroup.Group("/tool")
	{
		toolGroup.POST("/tar", controller.TarDirectory)
		toolGroup.POST("/import", controller.ImportImage)
		toolGroup.POST("/load", controller.LoadImage)
		toolGroup.POST("/export", controller.ExportImage)
		toolGroup.POST("/container-export", controller.ExportContainer)
		toolGroup.GET("/config", controller.GetConfig)
		toolGroup.GET("/events", controller.DockerEvents)
		toolGroup.GET("/disk-usage", controller.DiskUsage)
	}

	//挂载
	volumeGroup := dockerGroup.Group("/volume")
	{
		volumeGroup.GET("/container/:id", controller.GetVolumes)
		volumeGroup.PUT("/bind/:id", controller.AddBindVolume)
		volumeGroup.DELETE("/bind/:id", controller.DeleteBindVolume)

		volumeGroup.POST("", controller.CreateVolume)
		volumeGroup.GET("/list", controller.ListVolumes)
		volumeGroup.DELETE("/prune", controller.PruneVolumes)
		volumeGroup.GET("/:name", controller.InspectVolume)
		volumeGroup.DELETE("/:name", controller.RemoveVolume)
	}
}

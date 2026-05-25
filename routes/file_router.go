package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupFileRouter(r *gin.RouterGroup, controller *controllers.FileController) {
	fileGroup := r.Group("/file")
	fileGroup.Use(AuthMiddleware())
	{
		fileGroup.GET("", controller.GetDirFiles)           // 列出目录中所有文件
		fileGroup.POST("", controller.Upload)               // 文件上传
		fileGroup.GET("/download", controller.Download)     // 文件下载
		fileGroup.DELETE("", controller.Delete)             // 文件删除
		fileGroup.DELETE("/batch", controller.BatchDelete)  // 批量删除
		fileGroup.PUT("", controller.Rename)                // 重命名文件或目录
		fileGroup.PUT("/chmod", controller.ChangeMode)      // 修改文件权限
		fileGroup.GET("/size", controller.GetSize)          // 获取文件或目录大小
		fileGroup.POST("/dir", controller.Create)           // 创建目录
		fileGroup.POST("/copy", controller.Copy)            // 复制文件或目录
		fileGroup.GET("/root", controller.GetRootDirectory) // 获取当前系统的根目录
		fileGroup.PUT("/move", controller.Move)             // 移动文件或目录
		fileGroup.POST("/zip", controller.Zip)              // 将目录压缩成ZIP文件
		fileGroup.POST("/unzip", controller.UnZip)          // 将ZIP文件解压到指定目录
		fileGroup.GET("/content", controller.GetFileContent)  // 读取文件内容
		fileGroup.PUT("/content", controller.SaveFileContent) // 保存文件内容
		fileGroup.GET("/search", controller.SearchFiles)    // 搜索文件
		fileGroup.GET("/disk", controller.GetDiskInfo)      // 获取磁盘使用信息
		fileGroup.GET("/drives", controller.GetDrives)      // 获取可用磁盘列表
	}
}

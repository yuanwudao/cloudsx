package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/nabin13862715183/cloudsx/controllers"
)

func SetupShopRouter(r *gin.RouterGroup, controller *controllers.ShopController) {
	shopGroup := r.Group("/shop")
	shopGroup.Use(AuthMiddleware())
	{
		shopGroup.GET("/list", controller.GetSpuList)   //获取分类列表
		shopGroup.GET("/goods", controller.GetSkuList)   //获取商品列表
		shopGroup.GET("/info/:id", controller.GetSkuInfo) //获取指定商品信息
		shopGroup.GET("/install", controller.GetInstallNum) //获取已安装的应用数量
		shopGroup.POST("/:id", controller.InstallApp) //安装应用
		shopGroup.DELETE("/:id", controller.RemoveApp) //卸载应用
	}
}
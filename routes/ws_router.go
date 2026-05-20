package routers

import (
    "github.com/gin-gonic/gin"
    "github.com/nabin13862715183/cloudsx/controllers"
)

func SetupWSRouter(r *gin.RouterGroup, controller *controllers.WSController) {
    wsGroup := r.Group("/ws")
    {
        wsGroup.GET("/status", AuthMiddleware(), controller.Status) //检测终端是否可用
        wsGroup.GET("/terminal", AuthMiddleware(), controller.HandleTerminalWS) //终端
    }
}
package routers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/controllers"
	"github.com/nabin13862715183/cloudsx/models"
)

// InitRoutes 统一初始化所有路由
func InitRoutes(engine *gin.Engine, db *gorm.DB) {
	engine.Use(corsMiddleware())
	userCtrl := controllers.NewUserController(db)
	logCtrl := controllers.NewLogController(db)
	monitorCtrl := controllers.NewMonitorController(db)
	dbCtrl := controllers.NewDatabaseController(db)
	fileCtrl := controllers.NewFileController()
	dockerCtrl := controllers.NewDockerController()
	shopCtrl := controllers.NewShopController()
	accountCtrl := controllers.NewAccountController()
	configCtrl := controllers.NewConfigController()
	ftpCtrl := controllers.NewFtpController(db)
	crontabCtrl := controllers.NewCrontabController()
	webCtrl := controllers.NewWebController()
	wsCtrl := controllers.NewWSController()
	securityCtrl := controllers.NewSecurityController()
	
	apiGroup := engine.Group("/api")
	{
		SetupUserRouter(apiGroup, userCtrl)
		SetupLogRouter(apiGroup, logCtrl)
		SetupMonitorRouter(apiGroup, monitorCtrl)
		SetupDatabaseRouter(apiGroup, dbCtrl)
		SetupFileRouter(apiGroup, fileCtrl)
		SetupDockerRouter(apiGroup, dockerCtrl)
		SetupShopRouter(apiGroup, shopCtrl)
		SetupAccountRouter(apiGroup, accountCtrl)
		SetupConfigRouter(apiGroup, configCtrl)
		SetupFtpRouter(apiGroup, ftpCtrl)
		SetupCrontabRouter(apiGroup, crontabCtrl)
		SetupWebRouter(apiGroup, webCtrl)
		SetupWSRouter(apiGroup, wsCtrl)
		SetupSecurityRouter(apiGroup, securityCtrl)
	}
}

// CORS中间件
func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", c.Request.Header.Get("Origin"))
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }

        c.Next()
    }
}   

// JWT 认证中间件：验证请求中的 Token 是否有效
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供认证 Token"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token 格式错误（应为 Bearer <token>）"})
			c.Abort()
			return
		}
		tokenString := parts[1]

		claims, err := models.VerifyToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 Token 或已过期：" + err.Error()})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Next()
	}
}

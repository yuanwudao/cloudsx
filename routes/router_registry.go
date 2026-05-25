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
func InitRoutes(engine *gin.Engine, db *gorm.DB, monitorModel *models.MonitorModel) {
	engine.Use(corsMiddleware())
	userCtrl := controllers.NewUserController(db)
	logCtrl := controllers.NewLogController(db)
	monitorCtrl := controllers.NewMonitorController(monitorModel)
	dbCtrl := controllers.NewDatabaseController(db)
	fileCtrl := controllers.NewFileController()
	dockerCtrl := controllers.NewDockerController()
	pluginCtrl := controllers.NewPluginController()
	accountCtrl := controllers.NewAccountController(db)
	configCtrl := controllers.NewConfigController(db)
	ftpCtrl := controllers.NewFtpController(db)
	crontabCtrl := controllers.NewCrontabController(db)
	webCtrl := controllers.NewWebController(db)
	wsCtrl := controllers.NewWSController(db)
	securityCtrl := controllers.NewSecurityController(db)
	
	apiGroup := engine.Group("/api")
	{
		SetupUserRouter(apiGroup, userCtrl)
		SetupLogRouter(apiGroup, logCtrl)
		SetupMonitorRouter(apiGroup, monitorCtrl)
		SetupDatabaseRouter(apiGroup, dbCtrl)
		SetupFileRouter(apiGroup, fileCtrl)
		SetupDockerRouter(apiGroup, dockerCtrl)
		SetupPluginRouter(apiGroup, pluginCtrl)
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
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			host := c.Request.Host
			scheme := "http"
			if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
				scheme = "https"
			}
			allowedOrigin := scheme + "://" + host
			if origin == allowedOrigin {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
				c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
			}
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}   

// JWT 认证中间件：验证请求中的 Token 是否有效
// 支持 Header Authorization: Bearer <token> 和 Query ?token=<token>
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenString string

		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if !(len(parts) == 2 && parts[0] == "Bearer") {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Token 格式错误（应为 Bearer <token>）"})
				c.Abort()
				return
			}
			tokenString = parts[1]
		} else {
			tokenString = c.Query("token")
			tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供认证 Token"})
			c.Abort()
			return
		}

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

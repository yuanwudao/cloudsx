package routers

import (
	"net/http"
	"strings"
	"sync"
	"time"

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
		softCtrl := controllers.NewSoftwareController()
	fileCtrl := controllers.NewFileController(db)
	dockerCtrl := controllers.NewDockerController(db)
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
			SetupSoftwareRouter(apiGroup, softCtrl)
		SetupFileRouter(apiGroup, fileCtrl)
		SetupDockerRouter(apiGroup, dockerCtrl)
		SetupPluginRouter(apiGroup, pluginCtrl)
		SetupAccountRouter(apiGroup, accountCtrl)
		SetupConfigRouter(apiGroup, configCtrl)
		SetupFtpRouter(apiGroup, db, ftpCtrl)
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

// AdminMiddleware 管理员权限中间件，仅允许 IsAdmin=true 的用户访问
func AdminMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未认证"})
			c.Abort()
			return
		}

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			c.Abort()
			return
		}

		if !user.IsAdmin {
			c.JSON(http.StatusForbidden, gin.H{"error": "需要管理员权限"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// visitor 访问者计数
type visitor struct {
	count  int
	expiry time.Time
}

type rateLimiterState struct {
	mu       sync.Mutex
	visitors map[string]*visitor
}

var (
	allLimitersMu sync.Mutex
	allLimiters   []*rateLimiterState
	cleanupOnce   sync.Once
)

const maxVisitors = 10000

// startCleanup 启动单例清理协程，所有 RateLimiter 共享
func startCleanup() {
	cleanupOnce.Do(func() {
		go func() {
			for {
				time.Sleep(time.Minute)
				allLimitersMu.Lock()
				now := time.Now()
				for _, lim := range allLimiters {
					lim.mu.Lock()
					for ip, v := range lim.visitors {
						if now.After(v.expiry) {
							delete(lim.visitors, ip)
						}
					}
					lim.mu.Unlock()
				}
				allLimitersMu.Unlock()
			}
		}()
	})
}

// RateLimiter 简单的 IP 速率限制中间件
func RateLimiter(maxRequests int, window time.Duration) gin.HandlerFunc {
	state := &rateLimiterState{visitors: make(map[string]*visitor)}

	allLimitersMu.Lock()
	allLimiters = append(allLimiters, state)
	allLimitersMu.Unlock()

	startCleanup()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		state.mu.Lock()
		v, exists := state.visitors[ip]
		now := time.Now()
		if !exists || now.After(v.expiry) {
			if len(state.visitors) >= maxVisitors {
				state.mu.Unlock()
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "服务繁忙，请稍后再试"})
				c.Abort()
				return
			}
			state.visitors[ip] = &visitor{count: 1, expiry: now.Add(window)}
			state.mu.Unlock()
			c.Next()
			return
		}
		v.count++
		if v.count > maxRequests {
			state.mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "请求过于频繁，请稍后再试"})
			c.Abort()
			return
		}
		state.mu.Unlock()
		c.Next()
	}
}

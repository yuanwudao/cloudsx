package main

import (
    "os"
    "strings"
	"time"
	"runtime"

    "github.com/gin-gonic/gin"
    "github.com/glebarez/sqlite"
    "gorm.io/gorm"

    "github.com/nabin13862715183/cloudsx/config"
    "github.com/nabin13862715183/cloudsx/commands"
    "github.com/nabin13862715183/cloudsx/models"
    "github.com/nabin13862715183/cloudsx/routes"
    "github.com/nabin13862715183/cloudsx/utils"
)

func main() {
    if err := config.LoadConfig(); err != nil {
        utils.PrintRed("加载配置失败: %v", err)
    }
	
    db, err := connectDB()
    if err != nil {
        utils.PrintRed("连接数据库失败: %v", err)
    }
	
    if err := models.Migrate(db); err != nil {
        utils.PrintRed("模型迁移失败: %v", err)
    }
	
	if len(os.Args) > 1 {
        cmd := strings.ToLower(os.Args[1])
		
		if cmd == "-d" {
			if runtime.GOOS == "windows" {
				utils.PrintRed("windows系统不支持后台运行")
			}else{
				if err := commands.SetupLogger(true); err != nil {
					utils.PrintRed("日志配置失败: %v", err)
					return
				}
				
				if err := commands.RunInBackground(); err != nil {
					utils.PrintRed("无法进入后台运行: %v", err)
				}
			}
		}

		err := commands.HandleCommand(cmd, db)
		if err != nil {
			utils.PrintRed(err.Error())
		}
		
		return
    }
	
    if config.Get().LogLevel == "release" {
        gin.SetMode(gin.ReleaseMode)
    }

	monitorModel := models.NewMonitorModel(db)
	startMonitorTicker(monitorModel)

	engine := gin.Default()
	webPrefix := config.Get().Web
	if webPrefix != "" {
		webPrefix = strings.Trim(webPrefix, "/")
		routePath := "/" + webPrefix
		engine.GET(routePath + "/*any", func(c *gin.Context) {
            file := c.Param("any")
			if file == "" || file == "/" {
				file = "index.html"
			}else{
				file = strings.TrimPrefix(file, "/")
			}

			fullPath := "web/" + file
			if _, err := os.Stat(fullPath); err == nil {
				c.File(fullPath)
			} else {
				c.File("web/index.html")
			}
        })
	}

	routers.InitRoutes(engine,db)

    port := config.Get().Port
    utils.PrintWhite("服务器启动在端口 %s", port)
    
    if err := engine.Run(":" + port); err != nil {
        utils.PrintRed("启动服务器失败: %v", err)
    }
}

func connectDB() (*gorm.DB, error) {
    dbPath := config.Get().Database
    _, err := os.Stat(dbPath)
    if os.IsNotExist(err) {
        file, err := os.Create(dbPath)
        if err != nil {
            return nil, err
        }
        file.Close()
    } else if err != nil {
        return nil, err
    }

    db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
    if err != nil {
        return nil, err
    }

    return db, nil
}

func startMonitorTicker(monitor *models.MonitorModel) {
    go func() {
        if _, err := monitor.Save(); err != nil {
            utils.PrintRed("首次采集监控数据失败: %v", err)
        } else {
            utils.PrintWhite("首次监控数据采集成功")
        }
    }()

    ticker := time.NewTicker(5 * time.Second)
    
    go func() {
        for range ticker.C {
            _, err := monitor.Save()
            if err != nil {
                utils.PrintRed("监控数据采集失败: %v", err)
            } else {
                // utils.PrintYellow("监控数据采集成功")
            }
        }
    }()
}
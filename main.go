package main

import (
    "os"
    "strings"
	"time"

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

	if config.Get().Web == "" {
		err := commands.Init(db)
		if err != nil {
			utils.PrintRed(err.Error())
		}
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
    utils.PrintWhite("服务器启动在端口 %s \n", port)

	internal, err := utils.GetInternalIP()
	if err != nil {
		utils.PrintRed("获取内网ip失败: %v", err)
	}


	internet, err := utils.GetExternalIP()
	if err != nil {
		utils.PrintRed("获取外网ip失败: %v", err)
	}

    utils.PrintYellow("面板地址(外网)：http://%s:%s/%s \n", internet, port, config.Get().Web)
    utils.PrintYellow("面板地址(内网)：http://%s:%s/%s \n", internal, port, config.Get().Web)
    utils.PrintYellow("面板地址(本机)：http://127.0.0.1:%s/%s \n", port, config.Get().Web)
    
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
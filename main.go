package main

import (
    "log"
    "os"
    "fmt"
    "strings"
	"time"

    "github.com/gin-gonic/gin"
    "github.com/glebarez/sqlite"
    "gorm.io/gorm"

    "github.com/nabin13862715183/cloudsx/config"
    "github.com/nabin13862715183/cloudsx/commands"
    "github.com/nabin13862715183/cloudsx/models"
    "github.com/nabin13862715183/cloudsx/routes"
)

func main() {
    if err := config.LoadConfig(); err != nil {
        log.Fatalf("加载配置失败: %v", err)
    }
	
    db, err := connectDB()
    if err != nil {
        log.Fatalf("连接数据库失败: %v", err)
    }
	
    if err := models.Migrate(db); err != nil {
        log.Fatalf("模型迁移失败: %v", err)
    }
	
	if len(os.Args) > 1 {
        cmd := strings.ToLower(os.Args[1])

		switch cmd {
			case "init":
				err := commands.Init(db)
				if err != nil {
					fmt.Printf("> 初始化失败: %v", err)
				}else{
					fmt.Println("初始化完成，请启动服务器")
				}
			case "--help":
				err := commands.Help()
				if err != nil {
					fmt.Printf("加载帮助信息失败: %v", err)
				}
			case "--version":
				err := commands.Version()
				if err != nil {
					fmt.Printf("读取版本信息失败: %v", err)
				}
			default:
				fmt.Printf("未知命令: %s\n", cmd)
				fmt.Println("请输入参数 --help 查看帮助")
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
    log.Printf("服务器启动在端口 %s", port)
    
    if err := engine.Run(":" + port); err != nil {
        log.Fatalf("启动服务器失败: %v", err)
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
            log.Printf("首次采集监控数据失败: %v", err)
        } else {
            log.Println("首次监控数据采集成功")
        }
    }()

    ticker := time.NewTicker(5 * time.Second)
    
    go func() {
        for range ticker.C {
            _, err := monitor.Save()
            if err != nil {
                log.Printf("监控数据采集失败: %v", err)
            } else {
                // log.Println("监控数据采集成功")
            }
        }
    }()
}
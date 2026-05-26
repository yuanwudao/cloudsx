package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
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

//go:embed web
var webFS embed.FS

// BuildVersion 编译时通过 -ldflags 注入
var BuildVersion = "dev"

func main() {
	firstRun := false
	if _, err := os.Stat("config.json"); os.IsNotExist(err) {
		firstRun = true
	}

	if err := config.LoadConfig(); err != nil {
		utils.PrintRed("加载配置失败: %v", err)
	}

	config.SetConfigValue("version", BuildVersion, false)

	db, err := connectDB()
	if err != nil {
		utils.PrintRed("连接数据库失败: %v", err)
	}

	if err := models.Migrate(db); err != nil {
		utils.PrintRed("模型迁移失败: %v", err)
	}

	models.StartBlacklistCleanup()

	if err := utils.EnsureBuiltinDockerPlugin(); err != nil {
		utils.PrintRed("注册内置插件失败: %v", err)
	}
	utils.CleanupOldIptablesPlugin()

	if err := utils.EnsureBuiltinNginxPlugin(); err != nil {
		utils.PrintRed("注册内置插件失败: %v", err)
	}

	if firstRun {
		utils.PrintWhite("欢迎使用 CloudSX 服务器管理面板")
		utils.PrintWhite("首次运行，正在进行初始化配置...")
		if err := commands.Init(db); err != nil {
			utils.PrintRed("初始化失败: %v", err)
			os.Exit(1)
		}
		utils.PrintWhite("初始化完成！")

		if err := config.LoadConfig(); err != nil {
			utils.PrintRed("重新加载配置失败: %v", err)
		}
	}

	if config.Get().LogLevel == "release" {
		gin.SetMode(gin.ReleaseMode)
	}


	engine := gin.Default()
	engine.MaxMultipartMemory = 32 << 20 // 32MB 内存缓冲，超过则写临时文件
	webPrefix := config.Get().Web
	if webPrefix != "" {
		webSub, _ := fs.Sub(webFS, "web")
		staticServer := http.FileServer(http.FS(webSub))
		webPrefix = strings.Trim(webPrefix, "/")
		routePath := "/" + webPrefix
		engine.GET(routePath+"/*any", func(c *gin.Context) {
			path := c.Param("any")
			if path == "" {
				path = "/"
			}
			f, err := webSub.Open(strings.TrimPrefix(path, "/"))
			if err != nil {
				c.Request.URL.Path = "/"
			} else {
				f.Close()
				c.Request.URL.Path = path
			}
			staticServer.ServeHTTP(c.Writer, c.Request)
		})
	}

	port := config.Get().Port
	killPortProcess(port)
		monitorModel := models.NewMonitorModel()

		routers.InitRoutes(engine, db, monitorModel)

		ctx, cancel := context.WithCancel(context.Background())

		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			startMonitorTicker(ctx, monitorModel, port)
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			startLogCleanup(ctx, db)
		}()

	if err := engine.Run(":" + port); err != nil {
		utils.PrintRed("启动服务器失败: %v", err)
	}
	cancel()  // 通知goroutine停止
	wg.Wait() // 等待数据刷盘完成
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

func killPortProcess(port string) {
	if runtime.GOOS != "linux" {
		return
	}
	out, err := exec.Command("ss", "-tlnp").Output()
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, ":"+port+" ") {
			pidStart := strings.Index(line, "pid=")
			if pidStart == -1 {
				continue
			}
			pidStr := line[pidStart+4:]
			var pid string
			for _, c := range pidStr {
				if c >= '0' && c <= '9' {
					pid += string(c)
				} else {
					break
				}
			}
			if pid != "" {
				exec.Command("kill", pid).Run()
				utils.PrintYellow("已终止占用端口 %s 的进程 (PID: %s)", port, pid)
			}
		}
	}
}

func startMonitorTicker(ctx context.Context, monitor *models.MonitorModel, port string) {
	monitor.Warmup()

	monitorPath := filepath.Join(filepath.Dir(config.Get().Database), "monitor.dat")
	if err := monitor.LoadFromFile(monitorPath); err == nil {
		utils.PrintGreen("已加载历史监控数据")
	}

	if _, err := monitor.Save(); err != nil {
		utils.PrintRed("首次采集监控数据失败: %v", err)
	} else {
		internal, _ := utils.GetInternalIP()
		internet, _ := utils.GetExternalIP()
		web := config.Get().Web
		utils.PrintYellow("面板地址(外网)：http://%s:%s/%s \n", internet, port, web)
		utils.PrintYellow("面板地址(内网)：http://%s:%s/%s \n", internal, port, web)
		utils.PrintYellow("面板地址(本机)：http://127.0.0.1:%s/%s \n", port, web)
		utils.PrintGreen("首次监控数据采集成功")
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	saveCounter := 0

	// inflight标记：确保同一时刻只有一个Save()在运行，
	// 防止gopsutil内部全局状态的数据竞争
	var inflight chan struct{}

	for {
		select {
		case <-ctx.Done():
			// 等待正在执行的采集完成后再刷盘
			if inflight != nil {
				<-inflight
			}
			if err := monitor.SaveToFile(monitorPath); err != nil {
				log.Printf("关闭时保存监控数据失败: %v", err)
			}
			return
		case <-ticker.C:
			// 上次采集未完成则跳过本轮，防止并发cpu.Percent调用
			if inflight != nil {
				select {
				case <-inflight:
					inflight = nil
				default:
					continue
				}
			}
			inflight = make(chan struct{})
			go func(done chan struct{}) {
				defer close(done)
				_, err := monitor.Save()
				if err != nil {
					utils.PrintRed("监控数据采集失败: %v", err)
				}
			}(inflight)
			select {
			case <-inflight:
			case <-time.After(4 * time.Second):
				utils.PrintRed("监控数据采集超时")
				continue
			}
			saveCounter++
			// 每30秒刷新一次进程列表（每6个采集周期）
			if saveCounter%6 == 0 {
				// TODO: re-enable when RefreshTopProcesses is available
			}
			if saveCounter%60 == 0 {
				if err := monitor.SaveToFile(monitorPath); err != nil {
					log.Printf("保存监控数据失败: %v", err)
				}
			}
		}
	}
}

func getLogRetention() int {
	cfg := config.Get()
	if cfg != nil && cfg.LogRetention > 0 {
		return cfg.LogRetention
	}
	return 90
}

func startLogCleanup(ctx context.Context, db *gorm.DB) {
			archiveDir := filepath.Join(filepath.Dir(config.Get().Database), "archives")
			if err := models.ArchiveAndCleanOldLogs(db, getLogRetention(), archiveDir); err != nil {
				utils.PrintRed("归档/清理历史日志失败: %v", err)
	}

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			archiveDir := filepath.Join(filepath.Dir(config.Get().Database), "archives")
			if err := models.ArchiveAndCleanOldLogs(db, getLogRetention(), archiveDir); err != nil {
				utils.PrintRed("归档/清理历史日志失败: %v", err)
			}
		}
	}
}

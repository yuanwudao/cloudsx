package commands

import (
    "fmt"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/utils"
)

func HandleCommand(cmd string, db *gorm.DB) error {
	switch cmd {
		case "init", "install":
			err := Init(db)
			if err != nil {
				return fmt.Errorf(err.Error())
			}else{
				utils.PrintGreen("初始化完成，请启动服务器")
			}
		case "--help", "-h":
			err := Help()
			if err != nil {
				return fmt.Errorf("加载帮助信息失败: %w", err)
			}
		case "--version", "-v":
			err := Version()
			if err != nil {
				return fmt.Errorf("读取版本信息失败: %w", err)
			}
		default:
			utils.PrintBlue("请输入参数 --help 查看帮助")
			return fmt.Errorf("未知命令: %s", cmd)
	}

	return nil
}
package commands

import (
    "fmt"
)

func Help() error {
	fmt.Println("------ 支持命令 ------")
	fmt.Println("init：初始化配置")
	fmt.Println("--help：查看帮助信息")
	fmt.Println("--version：查看版本信息")

	return nil
}
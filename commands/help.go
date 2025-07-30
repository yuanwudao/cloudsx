package commands

import (
    "fmt"
)

func Help() error {
	fmt.Println("------ 支持命令 ------")
	fmt.Println("init或install：初始化配置")
	fmt.Println("--help或-h：查看帮助信息")
	fmt.Println("--version或-v：查看版本信息")
	fmt.Println("-d：后台运行程序")

	return nil
}
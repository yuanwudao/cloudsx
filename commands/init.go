package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"strconv"
	"path/filepath"

	"golang.org/x/term"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/utils"
	"github.com/nabin13862715183/cloudsx/models"
)

func Init(db *gorm.DB) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("")
	utils.PrintWhite("========================================")
	utils.PrintWhite("  CloudSX 服务器管理面板 - 初始化配置")
	utils.PrintWhite("========================================")
	fmt.Println("")

	if err := initPort(reader); err != nil {
		return err
	}

	if err := initSalt(); err != nil {
		return err
	}

	if err := initJWTSecret(); err != nil {
		return err
	}

	if err := initDataDir(reader); err != nil {
		return err
	}

	if err := initUser(reader, db); err != nil {
		return err
	}

	if err := initWebDir(reader); err != nil {
		return err
	}

	printSummary()

	return nil
}

func printSummary() {
	cfg := config.Get()
	fmt.Println("")
	utils.PrintWhite("========================================")
	utils.PrintWhite("  初始化配置完成")
	utils.PrintWhite("========================================")
	fmt.Printf("  端口号:     %s\n", cfg.Port)
	fmt.Printf("  数据目录:   %s\n", cfg.Data)
	fmt.Printf("  安全目录:   %s\n", cfg.Web)
	fmt.Println("")
}

// 初始化界面安全目录
func initWebDir(reader *bufio.Reader) error {
	dir, err := utils.GenerateSecureRandomString(8)
	if err != nil {
		return fmt.Errorf("生成默认访问安全目录失败: %v", err)
	}

	lowerDir := strings.ToLower(dir)
	fmt.Print("请指定访问安全目录（默认 " + lowerDir + "）: ")
	dataInput, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("读取输入失败: %v", err)
	}

	data := strings.TrimSpace(dataInput)
	if data == "" {
		data = lowerDir
	}

	err = config.SetConfigValue("web", data, true)
	if err != nil {
		return fmt.Errorf("保存访问安全目录失败: %v", err)
	}

	fmt.Println("> 访问安全目录为：" + data)

	return nil
}

// 初始化数据目录
func initDataDir(reader *bufio.Reader) error {
	defaultDir, _ := os.Getwd()

	fmt.Print("请指定数据目录（默认 " + defaultDir + "）: ")
	dataInput, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("读取输入失败: %v", err)
	}

	data := strings.TrimSpace(dataInput)
	if data == "" {
		data = defaultDir
	}

	data = filepath.Join(data, "data")

	if _, err := os.Stat(data); os.IsNotExist(err) {
		if err := os.MkdirAll(data, 0755); err != nil {
			return fmt.Errorf("创建数据目录失败: %v", err)
		}
	}

	err = config.SetConfigValue("data", data, true)
	if err != nil {
		return fmt.Errorf("保存数据目录失败: %v", err)
	}

	fmt.Println("> 数据目录为：" + data)

	return nil
}

// 初始化用户
func initUser(reader *bufio.Reader, db *gorm.DB) error {
	var username string
	for {
		fmt.Print("请输入登录用户名: ")
		nameInput, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("读取输入失败: %v", err)
		}
		username = strings.TrimSpace(nameInput)
		if username != "" {
			break
		}
		fmt.Println("用户名不能为空，请重新输入")
	}

	password := readPassword()

	if err := db.Where("name = ?", username).Unscoped().Delete(&models.User{}).Error; err != nil {
		return fmt.Errorf("删除同名用户失败: %v", err)
	}

	var user models.User
	_, err := user.CreateOrUpdateUser(db, 0, username, password)
	if err != nil {
		return fmt.Errorf("初始化用户失败：%v", err)
	}

	fmt.Println("> 用户初始化成功！")

	return nil
}

// 读取密码（隐藏输入）
func readPassword() string {
	for {
		fmt.Print("请输入登录密码: ")

		pwdBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			continue
		}

		password := strings.TrimSpace(string(pwdBytes))
		if password != "" {
			return password
		}
		fmt.Println("密码不能为空，请重新输入")
	}
}

// 初始化JWT SECRET
func initJWTSecret() error {
	fmt.Println("正在创建JWT SECRET...")

	secret, err := utils.GenerateSecureRandomString(256)
	if err != nil {
		return fmt.Errorf("创建JWT SECRET失败: %v", err)
	}

	err = config.SetConfigValue("jwt_secret", secret, true)
	if err != nil {
		return fmt.Errorf("保存JWT SECRET失败: %v", err)
	}

	fmt.Println("> JWT SECRET创建成功！")

	return nil
}

// 初始化加密盐
func initSalt() error {
	fmt.Println("> 正在创建加密盐...")
	salt, err := utils.GenerateSecureRandomString(16)
	if err != nil {
		return fmt.Errorf("创建加密盐失败: %v", err)
	}

	err = config.SetConfigValue("salt", salt, true)
	if err != nil {
		return fmt.Errorf("保存加密盐失败: %v", err)
	}

	fmt.Println("> 加密盐创建成功！")

	return nil
}

// 初始化端口号
func initPort(reader *bufio.Reader) error {
	for {
		fmt.Print("请输入端口号（默认5106）: ")
		portInput, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("读取输入失败: %v", err)
		}

		port := strings.TrimSpace(portInput)
		if port == "" {
			port = "5106"
		}

		portNum, err := strconv.Atoi(port)
		if err != nil || portNum < 1 || portNum > 65535 {
			fmt.Printf("无效的端口号: %s（范围应为 1-65535），请重新输入\n", port)
			continue
		}

		err = config.SetConfigValue("port", port, true)
		if err != nil {
			return fmt.Errorf("保存端口号失败: %v", err)
		}

		fmt.Println("> 端口号为：" + port)

		return nil
	}
}

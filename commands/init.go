package commands

import (
    "bufio"
    "fmt"
    "os"
    "strings"
    "strconv"
	"path/filepath"

	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/utils"
	"github.com/nabin13862715183/cloudsx/models"
)

func Init(db *gorm.DB) error {
	reader := bufio.NewReader(os.Stdin)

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
	
	if err := initUser(reader,db); err != nil {
		return err
	}

	if err := initWebDir(reader); err != nil {
		return err
	}
	
	return nil
}

// 初始化界面安全目录
func initWebDir(reader *bufio.Reader) error {
	dir, err := utils.GenerateSecureRandomString(8)
	if err != nil {
        return fmt.Errorf("生成默认访问安全目录失败: %v", err)
    }
	
	lowerDir := strings.ToLower(dir)
	fmt.Print("请指定访问安全目录（默认" + lowerDir + "）: ")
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

	fmt.Print("> 访问安全目录为：" + data + "\n")

	return nil
}

// 初始化数据目录
func initDataDir(reader *bufio.Reader) error {
	fmt.Print("请指定数据目录（默认当前目录）: ")
	dataInput, err := reader.ReadString('\n')
    if err != nil {
        return fmt.Errorf("读取输入失败: %v", err)
    }

	data := strings.TrimSpace(dataInput)
	if data == "" {
		currentDir, err := os.Executable()
        if err != nil {
            return fmt.Errorf("获取当前目录失败: %v", err)
        }
		
		data = filepath.Dir(currentDir)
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

	fmt.Print("> 数据目录为：" + data + "\n")

	return nil
}

// 初始化用户
func initUser(reader *bufio.Reader,db *gorm.DB) error {
	fmt.Print("请输入登录用户名: ")
	nameInput, err := reader.ReadString('\n')
    if err != nil {
        return fmt.Errorf("读取输入失败: %v", err)
    }

	username := strings.TrimSpace(nameInput)

	if username == "" {
		return fmt.Errorf("用户名不能为空")
	}

	fmt.Print("请输入登录密码: ")
	passwordInput, err := reader.ReadString('\n')
    if err != nil {
        return fmt.Errorf("读取输入失败: %v", err)
    }

	password := strings.TrimSpace(passwordInput)

	if username == "" {
		return fmt.Errorf("登录密码不能为空")
	}

	if err := db.Where("name = ?", username).Unscoped().Delete(&models.User{}).Error; err != nil {
		return fmt.Errorf("删除同名用户失败: %v", err)
	}

	var user models.User
	_, err = user.CreateOrUpdateUser(db, 0, username, password)
	if err != nil {
		return fmt.Errorf("初始化用户失败：%v", err)
	}

	fmt.Print("> 用户初始化成功！\n")

	return nil
}

// 初始化JWT SECRET
func initJWTSecret() error {
	fmt.Print("正在创建JWT SECRET...\n")

	secret, err := utils.GenerateSecureRandomString(256)
	if err != nil {
        return fmt.Errorf("创建JWT SECRET失败: %v", err)
    }

	err = config.SetConfigValue("jwt_secret", secret, true)
	if err != nil {
		return fmt.Errorf("保存JWT SECRET失败: %v", err)
	}

	fmt.Print("> JWT SECRET创建成功！\n")

	return nil
}

// 初始化加密盐
func initSalt() error {
	fmt.Print("> 正在创建加密盐...\n")
	salt, err := utils.GenerateSecureRandomString(16)
	if err != nil {
        return fmt.Errorf("创建加密盐失败: %v", err)
    }

	err = config.SetConfigValue("salt", salt, true)
	if err != nil {
		return fmt.Errorf("保存加密盐失败: %v", err)
	}

	fmt.Print("> 加密盐创建成功！\n")

	return nil
}

// 初始化端口号
func initPort(reader *bufio.Reader) error { 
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
		return fmt.Errorf("无效的端口号: %s (范围应为 1-65535)", port)
	}

	err = config.SetConfigValue("port", port, true)
	if err != nil {
		return fmt.Errorf("保存端口号失败: %v", err)
	}

	return nil
}
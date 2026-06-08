package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Port           string `mapstructure:"port"`
	Database       string `mapstructure:"database"`
	JWTSecret      string `mapstructure:"jwt_secret"`
	LogLevel       string `mapstructure:"log_level"`
	Version        string `mapstructure:"version"`
	Salt           string `mapstructure:"salt"`
	EncryptionKey  string `mapstructure:"encryption_key"`
	Data           string `mapstructure:"data"`
	Web            string `mapstructure:"web"`
	UpdateURL      string `mapstructure:"update_url"`
	LogRetention   int    `mapstructure:"log_retention"`
}

var configInstance *Config

// LoadConfig 加载配置
func LoadConfig() error {
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			defaultConfig := map[string]interface{}{
				"port":       "5106",
				"database":   "cloudsx.db",
				"jwt_secret": "",
				"log_level":  "debug",
				"salt":       "",
				"data":       "",
				"web":        "",
				"update_url":    "https://raw.githubusercontent.com/yuanwudao/cloudsx/main/version.json",
					"log_retention": 90,
			}

			for key, value := range defaultConfig {
				viper.Set(key, value)
			}

			if err := viper.WriteConfigAs("config.json"); err != nil {
				return err
			}
		} else {
			return err
		}
	}

	if err := viper.Unmarshal(&configInstance); err != nil {
		return err
	}

	if configInstance.EncryptionKey == "" {
		key, err := generateEncryptionKey()
		if err != nil {
			return err
		}
		configInstance.EncryptionKey = key
		viper.Set("encryption_key", configInstance.EncryptionKey)
		if err := viper.WriteConfig(); err != nil {
			return fmt.Errorf("保存encryption_key失败: %v", err)
		}
	}

	return nil
}

// Get 获取配置实例
func Get() *Config {
	return configInstance
}

// SetConfigValue 设置指定配置项的值
// key: 配置项名称，例如 "port", "jwt_secret"
// value: 配置项的值，支持字符串、整数等类型
// save: 是否将更改保存到配置文件
// 返回错误信息，如果操作成功则返回 nil
func SetConfigValue(key string, value interface{}, save bool) error {
	if configInstance == nil {
		return fmt.Errorf("配置实例未初始化，请先调用 LoadConfig")
	}

	viper.Set(strings.ToLower(key), value)

	if err := viper.Unmarshal(&configInstance); err != nil {
		return fmt.Errorf("更新配置实例失败: %v", err)
	}

	if save {
		if err := viper.WriteConfig(); err != nil {
			return fmt.Errorf("保存配置文件失败: %v", err)
		}
	}

	return nil
}

// generateEncryptionKey 生成随机的32字节hex加密密钥
func generateEncryptionKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("生成加密密钥失败: %v", err)
	}
	return hex.EncodeToString(b), nil
}

// IsValidConfigKey 检查键是否为有效配置键
func IsValidConfigKey(key string) bool {
	validKeys := map[string]bool{
		"port":          true,
		"database":      true,
		"jwt_secret":    true,
		"log_level":     true,
		"version":       true,
		"salt":          true,
		"data":          true,
		"web":           true,
		"update_url":    true,
		"log_retention": true,
	}
	return validKeys[strings.ToLower(key)]
}

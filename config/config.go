package config

import (
    "strings"
    "fmt"

    "github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
    Port       string `mapstructure:"port"`
    Database   string `mapstructure:"database"`
    JWTSecret  string `mapstructure:"jwt_secret"`
    LogLevel   string `mapstructure:"log_level"`
	Version    string `mapstructure:"version"`
	Salt       string `mapstructure:"salt"`
	Data       string `mapstructure:"data"`
	Web        string `mapstructure:"web"`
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
                "version":    "0.14.0",
                "salt":    	  "",
                "data":    	  "",
                "web":    	  "",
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
    // 检查配置实例是否已加载
    if configInstance == nil {
        return fmt.Errorf("配置实例未初始化，请先调用 LoadConfig")
    }

    // 设置 viper 中的值
    viper.Set(strings.ToLower(key), value)

    // 更新内存中的配置实例
    if err := viper.Unmarshal(&configInstance); err != nil {
        return fmt.Errorf("更新配置实例失败: %v", err)
    }

    // 如果需要保存到文件
    if save {
        if err := viper.WriteConfig(); err != nil {
            return fmt.Errorf("保存配置文件失败: %v", err)
        }
    }

    return nil
}

// IsValidConfigKey 检查键是否为有效配置键
func IsValidConfigKey(key string) bool {
    validKeys := map[string]bool{
        "port":       true,
        "database":   true,
        "jwt_secret": true,
        "log_level":  true,
        "version":    true,
        "salt":       true,
        "data":       true,
        "web":        true,
    }
    return validKeys[strings.ToLower(key)]
}
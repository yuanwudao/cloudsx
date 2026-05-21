package commands

import (
    "fmt"
    
	"github.com/nabin13862715183/cloudsx/config"
)

func Version() error {
	cfg := config.Get()

	if cfg == nil || cfg.Version == "" {
		return fmt.Errorf("配置未加载或version字段为空")
	}

	fmt.Println("当前版本：" + cfg.Version)

	return nil
}
package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ConfigItem 表示 Nginx 配置项
type ConfigItem struct {
	Directive string
	Args      []string
	Block     []ConfigItem
}

// NginxConfigManager 管理 Nginx 配置文件
type NginxConfigManager struct {
	FilePath string
	Config   []ConfigItem
}

// NewNginxConfigManager 创建一个新的 Nginx 配置管理器
func NewNginxConfigManager(filePath string) (*NginxConfigManager, error) {
	manager := &NginxConfigManager{
		FilePath: filePath,
	}
	err := manager.loadConfig()
	if err != nil {
		return nil, err
	}
	return manager, nil
}

// loadConfig 从文件中加载配置
func (m *NginxConfigManager) loadConfig() error {
	file, err := os.Open(m.FilePath)
    if err != nil {
        return err
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    var stack []*[]ConfigItem
    stack = append(stack, &m.Config)

    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }

        if strings.HasSuffix(line, "{") {
            parts := strings.Fields(strings.TrimRight(line, "{"))
            if len(parts) == 0 {
                continue // 跳过空行或无效行
            }
            directive := parts[0]
            args := make([]string, 0, len(parts)-1)
            for _, arg := range parts[1:] {
                // 去掉分号
                arg = strings.TrimSuffix(arg, ";")
                // 过滤掉空值
                if arg != "" {
                    args = append(args, arg)
                }
            }
            item := ConfigItem{
                Directive: directive,
                Args:      args,
                Block:     []ConfigItem{},
            }
            if len(stack) > 0 {
                *stack[len(stack)-1] = append(*stack[len(stack)-1], item)
                stack = append(stack, &item.Block)
            }
        } else if strings.HasSuffix(line, "}") {
            if len(stack) > 1 {
                stack = stack[:len(stack)-1]
            } else {
                // 忽略多余的 '}'，直接跳过
                continue
            }
        } else {
            parts := strings.Fields(line)
            if len(parts) == 0 {
                continue // 跳过空行或无效行
            }
            directive := parts[0]
            args := make([]string, 0, len(parts)-1)
            for _, arg := range parts[1:] {
                // 去掉分号
                arg = strings.TrimSuffix(arg, ";")
                // 过滤掉空值
                if arg != "" {
                    args = append(args, arg)
                }
            }
            item := ConfigItem{
                Directive: directive,
                Args:      args,
				Block:     []ConfigItem{},
            }
            if len(stack) > 0 {
                *stack[len(stack)-1] = append(*stack[len(stack)-1], item)
            }
        }
    }

    if err := scanner.Err(); err != nil {
        return err
    }
    return nil
}

// AddConfigItem 添加一个新的配置项
func (m *NginxConfigManager) AddConfigItem(item ConfigItem) {
	m.Config = append(m.Config, item)
}

// FindConfigItem 查找配置项
func findConfigItem(items []ConfigItem, directive string, args []string) (*ConfigItem, bool) {
	for i := range items {
		if items[i].Directive == directive && equalArgs(items[i].Args, args) {
			return &items[i], true
		}
		if len(items[i].Block) > 0 {
			if found, ok := findConfigItem(items[i].Block, directive, args); ok {
				return found, true
			}
		}
	}
	return nil, false
}

// ModifyConfigItem 修改配置项
func (m *NginxConfigManager) ModifyConfigItem(oldDirective string, oldArgs []string, newItem ConfigItem) bool {
	if item, ok := findConfigItem(m.Config, oldDirective, oldArgs); ok {
		*item = newItem
		return true
	}
	return false
}

// RemoveConfigItem 删除配置项
func removeConfigItem(items []ConfigItem, directive string, args []string) []ConfigItem {
	var newItems []ConfigItem
	for _, item := range items {
		if item.Directive == directive && equalArgs(item.Args, args) {
			continue
		}
		if len(item.Block) > 0 {
			item.Block = removeConfigItem(item.Block, directive, args)
		}
		newItems = append(newItems, item)
	}
	return newItems
}

// RemoveConfigItem 删除配置项
func (m *NginxConfigManager) RemoveConfigItem(directive string, args []string) bool {
	oldLen := len(m.Config)
	m.Config = removeConfigItem(m.Config, directive, args)
	return len(m.Config) < oldLen
}

// SaveConfig 将配置保存到文件
func (m *NginxConfigManager) SaveConfig() error {
	file, err := os.Create(m.FilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	writeConfigItems(writer, m.Config, 0)
	return writer.Flush()
}

// writeConfigItems 递归写入配置项
func writeConfigItems(writer *bufio.Writer, items []ConfigItem, indent int) {
	for _, item := range items {
		indentStr := strings.Repeat("  ", indent)
		line := fmt.Sprintf("%s%s %s;", indentStr, item.Directive, strings.Join(item.Args, " "))
		if len(item.Block) > 0 {
			line = fmt.Sprintf("%s%s %s {", indentStr, item.Directive, strings.Join(item.Args, " "))
			fmt.Fprintln(writer, line)
			writeConfigItems(writer, item.Block, indent+1)
			fmt.Fprintf(writer, "%s}\n", indentStr)
		} else {
			fmt.Fprintln(writer, line)
		}
	}
}

// equalArgs 比较两个参数列表是否相等
func equalArgs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
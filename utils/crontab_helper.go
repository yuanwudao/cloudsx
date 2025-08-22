package utils

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"encoding/json"
)

// Task 表示一个定时任务
type Task struct {
	Name        string // 任务名称
	Description string // 任务描述
	Command     string // 要执行的命令
	Schedule    string // 执行计划 (cron格式)
}

type TaskListResult struct {
	Total int    `json:"total"`
	List  []Task `json:"list"`
}

// CronManager 管理定时任务
type CronManager struct {
	osType string
}

// NewCronManager 创建一个新的定时任务管理器
func NewCronManager() *CronManager {
	return &CronManager{
		osType: runtime.GOOS,
	}
}

// AddTask 添加一个新的定时任务
func (cm *CronManager) AddTask(task Task) error {
	switch cm.osType {
	case "linux", "darwin":
		return cm.addTaskUnix(task)
	case "windows":
		return cm.addTaskWindows(task)
	default:
		return fmt.Errorf("不支持的操作系统: %s", cm.osType)
	}
}

// RemoveTask 移除一个定时任务
func (cm *CronManager) RemoveTask(taskName string) error {
	switch cm.osType {
	case "linux", "darwin":
		return cm.removeTaskUnix(taskName)
	case "windows":
		return cm.removeTaskWindows(taskName)
	default:
		return fmt.Errorf("不支持的操作系统: %s", cm.osType)
	}
}

// ListTasks 列出所有定时任务
func (cm *CronManager) ListTasks(page, pageSize int) (TaskListResult, error) {
	switch cm.osType {
		case "linux", "darwin":
			return cm.listTasksUnix(page, pageSize)
		case "windows":
			return cm.listTasksWindows(page, pageSize)
		default:
			return TaskListResult{}, fmt.Errorf("不支持的操作系统: %s", cm.osType)
	}
}

// addTaskUnix 在Unix系统上添加任务
func (cm *CronManager) addTaskUnix(task Task) error {
	// 读取当前crontab
	crontabContent, err := cm.readCrontab()
	if err != nil {
		return err
	}

	// 检查任务是否已存在
	taskLine := fmt.Sprintf("# %s: %s\n%s %s # %s\n", 
		task.Name, task.Description, task.Schedule, task.Command, task.Name)
	if strings.Contains(crontabContent, fmt.Sprintf("# %s", task.Name)) {
		// 替换现有任务
		crontabContent = cm.replaceTaskInCrontab(crontabContent, task)
	} else {
		// 添加新任务
		crontabContent += taskLine
	}

	// 写入新的crontab
	return cm.writeCrontab(crontabContent)
}

// removeTaskUnix 在Unix系统上移除任务
func (cm *CronManager) removeTaskUnix(taskName string) error {
	crontabContent, err := cm.readCrontab()
	if err != nil {
		return err
	}

	// 查找并移除任务
	marker := fmt.Sprintf("# %s", taskName)
	if !strings.Contains(crontabContent, marker) {
		return nil // 任务不存在
	}

	// 分割内容为行
	lines := strings.Split(crontabContent, "\n")
	newLines := make([]string, 0, len(lines))
	
	skipNext := false
	for _, line := range lines {
		if strings.Contains(line, marker) {
			skipNext = !skipNext
			continue
		}
		if skipNext {
			skipNext = false
			continue
		}
		newLines = append(newLines, line)
	}

	// 写入更新后的crontab
	return cm.writeCrontab(strings.Join(newLines, "\n"))
}

// listTasksUnix 在Unix系统上列出任务
func (cm *CronManager) listTasksUnix(page, pageSize int) (TaskListResult, error) {
	crontabContent, err := cm.readCrontab()
	if err != nil {
		return TaskListResult{}, err
	}

	var tasks []Task
	lines := strings.Split(crontabContent, "\n")
	
	for i := 0; i < len(lines)-1; i++ {
		if strings.HasPrefix(lines[i], "# ") && strings.Contains(lines[i+1], "# ") {
			// 提取任务信息
			descLine := lines[i][2:] // 移除 # 前缀
			parts := strings.SplitN(descLine, ": ", 2)
			if len(parts) != 2 {
				continue
			}
			
			taskName := parts[0]
			description := parts[1]
			
			// 解析命令行
			cmdLine := lines[i+1]
			cmdParts := strings.SplitN(cmdLine, "# ", 2)
			if len(cmdParts) != 2 || cmdParts[1] != taskName {
				continue
			}
			
			// 解析调度和命令
			schedAndCmd := strings.TrimSpace(cmdParts[0])
			schedParts := strings.Fields(schedAndCmd)
			if len(schedParts) < 5 {
				continue
			}
			
			schedule := strings.Join(schedParts[:5], " ")
			command := strings.Join(schedParts[5:], " ")
			
			tasks = append(tasks, Task{
				Name:        taskName,
				Description: description,
				Command:     command,
				Schedule:    schedule,
			})
			
			// 跳过下一行(已处理)
			i++
		}

		if !strings.HasPrefix(lines[i], "#") {
			parts := strings.Fields(lines[i])
			if len(parts) >= 5 {
				// 生成默认任务名
				taskName := fmt.Sprintf("task_%d", len(tasks)+1)
				// 提取调度表达式和命令
				schedule := strings.Join(parts[:5], " ")
				command := strings.Join(parts[5:], " ")
				
				tasks = append(tasks, Task{
					Name:        taskName,
					Description: "",
					Command:     command,
					Schedule:    schedule,
				})
			}
		}
	}

	if len(tasks) == 0 {
		return TaskListResult{
			Total: 0,
			List: []Task{},
		}, nil
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(tasks) {
		return TaskListResult{
			Total: len(tasks),
			List: []Task{},
		}, nil
	}
	if end > len(tasks) {
		end = len(tasks)
	}
	return TaskListResult{
		Total: len(tasks),
		List:  tasks[start:end],
	}, nil
}

// readCrontab 读取当前用户的crontab
func (cm *CronManager) readCrontab() (string, error) {
	cmd := exec.Command("crontab", "-l")
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	
	err := cmd.Run()
	if err != nil {
		// 如果crontab为空，crontab -l会返回错误
		if exitError, ok := err.(*exec.ExitError); ok {
			if status, ok := exitError.Sys().(syscall.WaitStatus); ok {
				if status.ExitStatus() == 1 && strings.Contains(stderr.String(), "no crontab for") {
					return "", nil
				}
			}
		}
		return "", fmt.Errorf("读取crontab失败: %v, %s", err, stderr.String())
	}
	
	return out.String(), nil
}

// writeCrontab 写入新的crontab内容
func (cm *CronManager) writeCrontab(content string) error {
	// 创建临时文件
	tmpfile, err := os.CreateTemp("", "crontab")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpfile.Name()) // 函数结束时删除临时文件

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		return fmt.Errorf("写入临时文件失败: %v", err)
	}
	if err := tmpfile.Close(); err != nil {
		return fmt.Errorf("关闭临时文件失败: %v", err)
	}

	// 安装新的crontab
	cmd := exec.Command("crontab", tmpfile.Name())
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("安装crontab失败: %v, %s", err, stderr.String())
	}
	
	return nil
}

// replaceTaskInCrontab 替换crontab中的任务
func (cm *CronManager) replaceTaskInCrontab(content string, task Task) string {
	// 查找并替换任务
	marker := fmt.Sprintf("# %s", task.Name)
	if !strings.Contains(content, marker) {
		return content // 任务不存在，返回原内容
	}

	// 分割内容为行
	lines := strings.Split(content, "\n")
	newLines := make([]string, 0, len(lines))
	
	taskLine := fmt.Sprintf("# %s: %s\n%s %s # %s\n", 
		task.Name, task.Description, task.Schedule, task.Command, task.Name)
	
	for i := 0; i < len(lines); i++ {
		if strings.Contains(lines[i], marker) {
			// 添加新任务
			newLines = append(newLines, strings.Split(taskLine, "\n")...)
			// 跳过原任务的下一行
			if i+1 < len(lines) {
				i++
			}
		} else {
			newLines = append(newLines, lines[i])
		}
	}

	return strings.Join(newLines, "\n")
}

// Windows系统实现

// addTaskWindows 在Windows系统上添加任务
func (cm *CronManager) addTaskWindows(task Task) error {
	// 转义命令中的引号
	escapedCommand := strings.ReplaceAll(task.Command, `"`, `\"`)
	
	// 创建PowerShell命令
	psCommand := fmt.Sprintf(`
$action = New-ScheduledTaskAction -Execute "cmd.exe" -Argument "/c ""%s"""
$trigger = New-ScheduledTaskTrigger -Weekly -DaysOfWeek Monday,Tuesday,Wednesday,Thursday,Friday -At 9am
$settings = New-ScheduledTaskSettingsSet
$principal = New-ScheduledTaskPrincipal -UserId "$env:USERNAME" -LogonType Interactive
Register-ScheduledTask -TaskName "%s" -Action $action -Trigger $trigger -Settings $settings -Principal $principal -Force
`, escapedCommand, task.Name)

	// 执行PowerShell命令
	_, err := cm.executePowerShell(psCommand)
	return err
}

// removeTaskWindows 在Windows系统上移除任务
func (cm *CronManager) removeTaskWindows(taskName string) error {
	psCommand := fmt.Sprintf(`
if (Get-ScheduledTask -TaskName "%s" -ErrorAction SilentlyContinue) {
    Unregister-ScheduledTask -TaskName "%s" -Confirm:$false
}
`, taskName, taskName)

	_, err := cm.executePowerShell(psCommand)
	return err
}

// listTasksWindows 在Windows系统上列出任务
func (cm *CronManager) listTasksWindows(page, pageSize int) (TaskListResult, error) {
    // 使用双引号字符串结合多行拼接，避免反引号冲突
    psCommand := `
$tasks = Get-ScheduledTask | Where-Object { $_.State -ne "Disabled" }
$output = foreach ($task in $tasks) {
    [PSCustomObject]@{
        Name = $task.TaskName
        Description = $task.Description
        Command = "$($task.Actions.Execute) $($task.Actions.Arguments)"
        Schedule = "$(foreach ($t in $task.Triggers) { $t.Frequency })"
    }
}
$output | ConvertTo-Json -Compress
`

    output, err := cm.executePowerShell(psCommand)
    if err != nil {
        return TaskListResult{}, err
    }

    // 调试输出
    // log.Printf("PowerShell输出: %s", output)

    // 解析JSON
    var tasks []Task
    if err := json.Unmarshal([]byte(output), &tasks); err != nil {
        // 尝试移除BOM头
        output = strings.TrimPrefix(output, "\ufeff")
        if err := json.Unmarshal([]byte(output), &tasks); err != nil {
            return TaskListResult{}, fmt.Errorf("解析任务列表失败: %v，原始输出: %s", err, output)
        }
    }

    start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(tasks) {
		return TaskListResult{
			Total: len(tasks),
			List:  []Task{},
		}, nil
	}
	if end > len(tasks) {
		end = len(tasks)
	}
	return TaskListResult{
		Total: len(tasks),
		List:  tasks[start:end],
	}, nil
}

// executePowerShell 执行PowerShell命令
func (cm *CronManager) executePowerShell(command string) (string, error) {
	cmd := exec.Command("powershell", "-Command", command)
	
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("执行PowerShell命令失败: %v, %s", err, stderr.String())
	}
	
	return out.String(), nil
}  
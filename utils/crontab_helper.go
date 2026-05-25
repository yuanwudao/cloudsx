package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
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

var taskNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{1,64}$`)

// ValidateTaskName 校验任务名称：仅允许字母、数字、下划线，长度1-64
func ValidateTaskName(name string) error {
	if name == "" {
		return fmt.Errorf("任务名称不能为空")
	}
	if !taskNameRegex.MatchString(name) {
		return fmt.Errorf("任务名称仅支持英文字母、数字和下划线，且长度不超过64")
	}
	return nil
}

// validateCronField 校验单个cron字段的合法性
func validateCronField(field string, min, max int) bool {
	if field == "*" {
		return true
	}

	if strings.Contains(field, "/") {
		parts := strings.SplitN(field, "/", 2)
		base := parts[0]
		stepStr := parts[1]
		step, err := strconv.Atoi(stepStr)
		if err != nil || step <= 0 {
			return false
		}
		if base != "*" && !validateCronField(base, min, max) {
			return false
		}
		if base == "*" {
			return true
		}
		return true
	}

	if strings.Contains(field, ",") {
		for _, item := range strings.Split(field, ",") {
			if !validateCronField(item, min, max) {
				return false
			}
		}
		return true
	}

	if strings.Contains(field, "-") {
		parts := strings.SplitN(field, "-", 2)
		start, err1 := strconv.Atoi(parts[0])
		end, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return false
		}
		return start >= min && end <= max && start <= end
	}

	num, err := strconv.Atoi(field)
	if err != nil {
		return false
	}
	return num >= min && num <= max
}

// ValidateCronSchedule 校验cron表达式格式和范围
func ValidateCronSchedule(schedule string) error {
	if schedule == "" {
		return fmt.Errorf("执行计划不能为空")
	}
	if strings.ContainsAny(schedule, "\n\r\x00") {
		return fmt.Errorf("执行计划包含非法字符")
	}

	fields := strings.Fields(schedule)
	if len(fields) != 5 {
		return fmt.Errorf("Cron表达式应由5个字段组成，当前有%d个", len(fields))
	}

	validators := []struct {
		name string
		min  int
		max  int
	}{
		{"分钟", 0, 59},
		{"小时", 0, 23},
		{"日期", 1, 31},
		{"月份", 1, 12},
		{"星期", 0, 7},
	}

	for i, v := range validators {
		if !validateCronField(fields[i], v.min, v.max) {
			return fmt.Errorf("Cron表达式第%d段(%s)格式错误，范围应为%d-%d", i+1, v.name, v.min, v.max)
		}
	}

	return nil
}

// ValidateCommand 校验执行命令
func ValidateCommand(cmd string) error {
	if cmd == "" {
		return fmt.Errorf("执行命令不能为空")
	}
	if strings.ContainsAny(cmd, "\n\r\x00") {
		return fmt.Errorf("执行命令不能包含换行符或空字符")
	}
	return nil
}

// ValidateTask 聚合校验任务的所有字段
func ValidateTask(task Task) error {
	if err := ValidateTaskName(task.Name); err != nil {
		return err
	}
	if err := ValidateCronSchedule(task.Schedule); err != nil {
		return err
	}
	if err := ValidateCommand(task.Command); err != nil {
		return err
	}
	return nil
}

// escapeForPowerShell 在PowerShell双引号上下文中转义特殊字符
func escapeForPowerShell(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "`", "``")
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "$", "`$")
	return s
}

// cronToWindowsTrigger 将cron表达式转换为PowerShell ScheduledTaskTrigger参数
func cronToWindowsTrigger(schedule string) (string, error) {
	fields := strings.Fields(schedule)
	if len(fields) != 5 {
		return "", fmt.Errorf("无效的Cron表达式")
	}

	minute := fields[0]
	hour := fields[1]
	dayOfMonth := fields[2]
	month := fields[3]
	dayOfWeek := fields[4]

	// 不支持指定月份
	if month != "*" {
		return "", fmt.Errorf("Windows不支持指定月份的Cron调度，请简化为每日或每周模式")
	}
	// 不支持指定日期（月中的某天）与星期同时指定
	if dayOfMonth != "*" && dayOfWeek != "*" {
		return "", fmt.Errorf("Windows不支持同时指定日期和星期，请选择其一")
	}

	// 每N分钟执行
	if strings.HasPrefix(minute, "*/") && hour == "*" {
		stepStr := strings.TrimPrefix(minute, "*/")
		step, err := strconv.Atoi(stepStr)
		if err != nil || step <= 0 {
			return "", fmt.Errorf("无效的分钟间隔: %s", stepStr)
		}
		return fmt.Sprintf(`-Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Minutes %d)`, step), nil
	}

	// 解析具体的小时和分钟
	h, err1 := strconv.Atoi(hour)
	m, err2 := strconv.Atoi(minute)
	if err1 != nil || err2 != nil {
		return "", fmt.Errorf("Windows不支持此Cron表达式中的时间格式，请使用具体的小时和分钟")
	}
	timeStr := fmt.Sprintf("%02d:%02d", h, m)

	// 每天执行
	if dayOfMonth == "*" && dayOfWeek == "*" {
		return fmt.Sprintf(`-Daily -At %s`, timeStr), nil
	}

	// 每周特定天执行
	if dayOfWeek != "*" {
		dayNames := map[int]string{
			0: "Sunday", 1: "Monday", 2: "Tuesday", 3: "Wednesday",
			4: "Thursday", 5: "Friday", 6: "Saturday", 7: "Sunday",
		}
		var names []string
		for _, d := range strings.Split(dayOfWeek, ",") {
			num, err := strconv.Atoi(d)
			if err != nil {
				return "", fmt.Errorf("无效的星期值: %s", d)
			}
			name, ok := dayNames[num]
			if !ok {
				return "", fmt.Errorf("无效的星期值: %d", num)
			}
			names = append(names, name)
		}
		return fmt.Sprintf(`-Weekly -DaysOfWeek %s -At %s`, strings.Join(names, ","), timeStr), nil
	}

	// 指定了月中日期（不支持，因为Task Scheduler需要更复杂的配置）
	return "", fmt.Errorf("Windows不支持指定月中日期的Cron调度，请简化为每日或每周模式")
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
	if err := ValidateTaskName(taskName); err != nil {
		return err
	}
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

// UpdateTask 更新一个定时任务
func (cm *CronManager) UpdateTask(name string, task Task) error {
	if err := ValidateTaskName(name); err != nil {
		return err
	}
	if err := ValidateTask(task); err != nil {
		return err
	}
	if err := cm.RemoveTask(name); err != nil {
		return fmt.Errorf("更新任务失败: %v", err)
	}
	return cm.AddTask(task)
}

// addTaskUnix 在Unix系统上添加任务
func (cm *CronManager) addTaskUnix(task Task) error {
	if err := ValidateTask(task); err != nil {
		return err
	}

	// 读取当前crontab
	crontabContent, err := cm.readCrontab()
	if err != nil {
		return err
	}

	// 检查任务是否已存在（精确匹配注释行前缀）
	taskLine := fmt.Sprintf("# %s: %s\n%s %s # %s\n",
		task.Name, task.Description, task.Schedule, task.Command, task.Name)
	if strings.Contains(crontabContent, fmt.Sprintf("# %s:", task.Name)) {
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

	// 精确匹配注释行标记
	commentPrefix := fmt.Sprintf("# %s:", taskName)
	if !strings.Contains(crontabContent, commentPrefix) {
		return fmt.Errorf("任务不存在: %s", taskName)
	}

	// 分割内容为行
	lines := strings.Split(crontabContent, "\n")
	newLines := make([]string, 0, len(lines))

	commentSuffix := fmt.Sprintf("# %s", taskName)
	skipNext := false
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), commentPrefix) {
			skipNext = true
			continue
		}
		if skipNext {
			skipNext = false
			// 跳过对应的命令行（以 # taskName 结尾）
			trimmed := strings.TrimSpace(line)
			if strings.HasSuffix(trimmed, commentSuffix) {
				continue
			}
			// 如果下一行不是预期的命令行，仍然保留它
			newLines = append(newLines, line)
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
	
	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "# ") && i+1 < len(lines) && strings.Contains(lines[i+1], "# ") {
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
		} else if !strings.HasPrefix(lines[i], "#") && strings.TrimSpace(lines[i]) != "" {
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
		if exitError, ok := err.(*exec.ExitError); ok {
			if exitError.ExitCode() == 1 && strings.Contains(stderr.String(), "no crontab for") {
				return "", nil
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
	commentPrefix := fmt.Sprintf("# %s:", task.Name)
	if !strings.Contains(content, commentPrefix) {
		return content // 任务不存在，返回原内容
	}

	// 分割内容为行
	lines := strings.Split(content, "\n")
	newLines := make([]string, 0, len(lines))

	taskLine := fmt.Sprintf("# %s: %s\n%s %s # %s\n",
		task.Name, task.Description, task.Schedule, task.Command, task.Name)

	commentSuffix := fmt.Sprintf("# %s", task.Name)

	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), commentPrefix) {
			// 添加新任务
			newLines = append(newLines, strings.Split(taskLine, "\n")...)
			// 跳过原任务的命令行
			if i+1 < len(lines) && strings.HasSuffix(strings.TrimSpace(lines[i+1]), commentSuffix) {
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
	if err := ValidateTask(task); err != nil {
		return err
	}

	escapedCommand := escapeForPowerShell(task.Command)
	triggerArgs, err := cronToWindowsTrigger(task.Schedule)
	if err != nil {
		return fmt.Errorf("转换调度计划失败: %v", err)
	}

	// 创建PowerShell命令
	psCommand := fmt.Sprintf(`
$action = New-ScheduledTaskAction -Execute "cmd.exe" -Argument "/c \"%s\""
$trigger = New-ScheduledTaskTrigger %s
$settings = New-ScheduledTaskSettingsSet
$principal = New-ScheduledTaskPrincipal -UserId "$env:USERNAME" -LogonType Interactive
Register-ScheduledTask -TaskName "%s" -Action $action -Trigger $trigger -Settings $settings -Principal $principal -Force
`, escapedCommand, triggerArgs, task.Name)

	// 执行PowerShell命令
	_, err = cm.executePowerShell(psCommand)
	return err
}

// removeTaskWindows 在Windows系统上移除任务
func (cm *CronManager) removeTaskWindows(taskName string) error {
	if err := ValidateTaskName(taskName); err != nil {
		return err
	}

	psCommand := fmt.Sprintf(`
if (Get-ScheduledTask -TaskName "%s" -ErrorAction SilentlyContinue) {
    Unregister-ScheduledTask -TaskName "%s" -Confirm:$false
} else {
    Write-Error "任务不存在: %s"
}
`, taskName, taskName, taskName)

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
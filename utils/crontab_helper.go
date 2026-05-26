package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Task 表示一个定时任务
type Task struct {
	Name        string `json:"Name"`
	Description string `json:"Description"`
	Command     string `json:"Command"`
	Schedule    string `json:"Schedule"`
	Disabled    bool   `json:"Disabled"`
	Timeout     int    `json:"Timeout"`
	Env         string `json:"Env"`
}

// TaskRunResult 手动执行任务的结果
type TaskRunResult struct {
	Output   string `json:"output"`
	ExitCode int    `json:"exit_code"`
	Error    string `json:"error,omitempty"`
}

type TaskListResult struct {
	Total int    `json:"total"`
	List  []Task `json:"list"`
}

var taskNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{1,64}$`)
var envVarRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*=.+$`)

func ValidateTaskName(name string) error {
	if name == "" {
		return fmt.Errorf("任务名称不能为空")
	}
	if !taskNameRegex.MatchString(name) {
		return fmt.Errorf("任务名称仅支持英文字母、数字和下划线，且长度不超过64")
	}
	return nil
}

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

var cronShortcuts = map[string]bool{
	"@reboot": true, "@yearly": true, "@annually": true,
	"@monthly": true, "@weekly": true, "@daily": true, "@hourly": true,
}

func ValidateCronSchedule(schedule string) error {
	if schedule == "" {
		return fmt.Errorf("执行计划不能为空")
	}
	if strings.ContainsAny(schedule, "\n\r\x00") {
		return fmt.Errorf("执行计划包含非法字符")
	}
	if cronShortcuts[schedule] {
		return nil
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

func ValidateCommand(cmd string) error {
	if cmd == "" {
		return fmt.Errorf("执行命令不能为空")
	}
	if strings.ContainsAny(cmd, "\n\r\x00") {
		return fmt.Errorf("执行命令不能包含换行符或空字符")
	}
	return nil
}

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
	if task.Timeout < 0 {
		return fmt.Errorf("超时时间不能为负数")
	}
	if task.Env != "" && strings.ContainsAny(task.Env, "\n\r\x00") {
		return fmt.Errorf("环境变量不能包含换行符或空字符")
	}
	return nil
}

func escapeForPowerShell(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "`", "``")
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "$", "`$")
	return s
}

func cronToWindowsTrigger(schedule string) (string, error) {
	// 处理 @ 快捷语法
	switch schedule {
	case "@reboot":
		return "-AtStartup", nil
	case "@daily", "@midnight":
		return "-Daily -At 00:00", nil
	case "@hourly":
		return "-Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Hours 1)", nil
	case "@weekly":
		return "-Weekly -At 00:00", nil
	case "@monthly", "@yearly", "@annually":
		return "", fmt.Errorf("Windows 不支持 %s 快捷语法，请使用标准 Cron 表达式", schedule)
	}

	fields := strings.Fields(schedule)
	if len(fields) != 5 {
		return "", fmt.Errorf("无效的Cron表达式")
	}
	minute := fields[0]
	hour := fields[1]
	dayOfMonth := fields[2]
	month := fields[3]
	dayOfWeek := fields[4]
	if month != "*" {
		return "", fmt.Errorf("Windows不支持指定月份的Cron调度，请简化为每日或每周模式")
	}
	if dayOfMonth != "*" && dayOfWeek != "*" {
		return "", fmt.Errorf("Windows不支持同时指定日期和星期，请选择其一")
	}
	if strings.HasPrefix(minute, "*/") && hour == "*" {
		stepStr := strings.TrimPrefix(minute, "*/")
		step, err := strconv.Atoi(stepStr)
		if err != nil || step <= 0 {
			return "", fmt.Errorf("无效的分钟间隔: %s", stepStr)
		}
		return fmt.Sprintf(`-Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Minutes %d)`, step), nil
	}
	h, err1 := strconv.Atoi(hour)
	m, err2 := strconv.Atoi(minute)
	if err1 != nil || err2 != nil {
		return "", fmt.Errorf("Windows不支持此Cron表达式中的时间格式，请使用具体的小时和分钟")
	}
	timeStr := fmt.Sprintf("%02d:%02d", h, m)
	if dayOfMonth == "*" && dayOfWeek == "*" {
		return fmt.Sprintf(`-Daily -At %s`, timeStr), nil
	}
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
	return "", fmt.Errorf("Windows不支持指定月中日期的Cron调度，请简化为每日或每周模式")
}

// --- CronManager ---

type CronManager struct {
	osType string
}

func NewCronManager() *CronManager {
	return &CronManager{osType: runtime.GOOS}
}

func (cm *CronManager) buildCronCommand(task Task) string {
	cmd := task.Command
	if task.Env != "" {
		cmd = task.Env + " " + cmd
	}
	if task.Timeout > 0 && runtime.GOOS != "windows" {
		cmd = fmt.Sprintf("timeout %d %s", task.Timeout, cmd)
	}
	return cmd
}

func (cm *CronManager) buildCronLine(task Task) string {
	cmd := cm.buildCronCommand(task)
	line := fmt.Sprintf("%s %s # %s", task.Schedule, cmd, task.Name)
	if task.Disabled {
		line = "#" + line
	}
	return line
}

func (cm *CronManager) buildCommentLine(task Task) string {
	meta := task.Description
	if task.Timeout > 0 {
		meta += fmt.Sprintf(" | timeout:%ds", task.Timeout)
	}
	if task.Env != "" {
		meta += fmt.Sprintf(" | env:%s", task.Env)
	}
	if task.Disabled {
		meta += " | 已禁用"
	}
	return fmt.Sprintf("# %s: %s", task.Name, meta)
}

func (cm *CronManager) parseCommentLine(line string) (name, description string, disabled bool, timeout int, env string) {
	// line format: "# name: description | timeout:Ns | env:XX=YY | 已禁用"
	content := strings.TrimPrefix(line, "# ")
	parts := strings.SplitN(content, ": ", 2)
	if len(parts) != 2 {
		return "", "", false, 0, ""
	}
	name = parts[0]
	rest := parts[1]

	// 用 Index 定位关键字，避免描述含 " | " 时截断
	timeoutIdx := strings.Index(rest, " | timeout:")
	envIdx := strings.Index(rest, " | env:")
	disabledIdx := strings.Index(rest, " | 已禁用")

	firstMarker := len(rest)
	for _, idx := range []int{timeoutIdx, envIdx, disabledIdx} {
		if idx >= 0 && idx < firstMarker {
			firstMarker = idx
		}
	}
	description = rest[:firstMarker]

	if timeoutIdx >= 0 {
		s := rest[timeoutIdx+len(" | timeout:"):]
		if end := strings.Index(s, " | "); end >= 0 {
			s = s[:end]
		}
		timeout, _ = strconv.Atoi(strings.TrimSuffix(s, "s"))
	}
	if envIdx >= 0 {
		s := rest[envIdx+len(" | env:"):]
		if end := strings.Index(s, " | "); end >= 0 {
			s = s[:end]
		}
		env = s
	}
	disabled = disabledIdx >= 0
	return
}

// AddTask 添加任务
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

// RemoveTask 移除任务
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

// ListTasks 列出任务（支持搜索）
func (cm *CronManager) ListTasks(page, pageSize int, search string) (TaskListResult, error) {
	var result TaskListResult
	var err error
	switch cm.osType {
	case "linux", "darwin":
		result, err = cm.listTasksUnix()
	case "windows":
		result, err = cm.listTasksWindows()
	default:
		return TaskListResult{}, fmt.Errorf("不支持的操作系统: %s", cm.osType)
	}
	if err != nil {
		return TaskListResult{}, err
	}

	// 搜索过滤
	if search != "" {
		searchLower := strings.ToLower(search)
		var filtered []Task
		for _, t := range result.List {
			if strings.Contains(strings.ToLower(t.Name), searchLower) ||
				strings.Contains(strings.ToLower(t.Description), searchLower) ||
				strings.Contains(strings.ToLower(t.Command), searchLower) {
				filtered = append(filtered, t)
			}
		}
		result.List = filtered
		result.Total = len(filtered)
	}

	// 分页
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 30
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(result.List) {
		return TaskListResult{Total: result.Total, List: []Task{}}, nil
	}
	if end > len(result.List) {
		end = len(result.List)
	}
	result.List = result.List[start:end]
	return result, nil
}

// UpdateTask 更新任务
func (cm *CronManager) UpdateTask(name string, task Task) error {
	if err := ValidateTaskName(name); err != nil {
		return err
	}
	if err := ValidateTask(task); err != nil {
		return err
	}
	if name != task.Name {
		if err := cm.RemoveTask(name); err != nil {
			return fmt.Errorf("更新任务失败: %v", err)
		}
	}
	if err := cm.AddTask(task); err != nil {
		return fmt.Errorf("更新任务失败: %v", err)
	}
	return nil
}

// ToggleTask 启用/禁用任务
func (cm *CronManager) ToggleTask(taskName string) error {
	if err := ValidateTaskName(taskName); err != nil {
		return err
	}
	switch cm.osType {
	case "linux", "darwin":
		return cm.toggleTaskUnix(taskName)
	case "windows":
		return cm.toggleTaskWindows(taskName)
	default:
		return fmt.Errorf("不支持的操作系统: %s", cm.osType)
	}
}

// RunTask 立即执行任务并返回输出
func (cm *CronManager) RunTask(taskName string) (*TaskRunResult, error) {
	if err := ValidateTaskName(taskName); err != nil {
		return nil, err
	}

	// 查找任务
	result, err := cm.ListTasks(1, 1000, "")
	if err != nil {
		return nil, err
	}
	var task *Task
	for i := range result.List {
		if result.List[i].Name == taskName {
			task = &result.List[i]
			break
		}
	}
	if task == nil {
		return nil, fmt.Errorf("任务不存在: %s", taskName)
	}

	cmdStr := cm.buildCronCommand(*task)
	ctx := context.Background()
	if task.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(task.Timeout)*time.Second)
		defer cancel()
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", cmdStr)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", cmdStr)
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	cmd.Env = os.Environ()

	runErr := cmd.Run()
	exitCode := -1
	if cmd.ProcessState != nil {
		exitCode = cmd.ProcessState.ExitCode()
	}
	result2 := &TaskRunResult{
		Output:   out.String(),
		ExitCode: exitCode,
	}
	if errOut.Len() > 0 {
		result2.Output += "\n[stderr]\n" + errOut.String()
	}
	if runErr != nil {
		if ctx.Err() == context.DeadlineExceeded {
			result2.Error = "任务执行超时"
		} else {
			result2.Error = runErr.Error()
		}
	}
	return result2, nil
}

// --- Unix 实现 ---

func (cm *CronManager) addTaskUnix(task Task) error {
	if err := ValidateTask(task); err != nil {
		return err
	}
	crontabContent, err := cm.readCrontab()
	if err != nil {
		return err
	}

	commentLine := cm.buildCommentLine(task)
	cronLine := cm.buildCronLine(task)

	if cm.crontabHasTask(crontabContent, task.Name) {
		crontabContent = cm.replaceTaskInCrontab(crontabContent, task)
	} else {
		if crontabContent != "" && !strings.HasSuffix(crontabContent, "\n") {
			crontabContent += "\n"
		}
		crontabContent += commentLine + "\n" + cronLine + "\n"
	}
	return cm.writeCrontab(crontabContent)
}

func (cm *CronManager) removeTaskUnix(taskName string) error {
	crontabContent, err := cm.readCrontab()
	if err != nil {
		return err
	}
	commentPrefix := fmt.Sprintf("# %s:", taskName)
	commentSuffix := fmt.Sprintf("# %s", taskName)
	if !cm.crontabHasTask(crontabContent, taskName) {
		return fmt.Errorf("任务不存在: %s", taskName)
	}
	lines := strings.Split(crontabContent, "\n")
	newLines := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), commentPrefix) {
			if i+1 < len(lines) && strings.HasSuffix(strings.TrimSpace(lines[i+1]), commentSuffix) {
				i++ // 跳过注释行和对应的 cron 行
			}
			continue
		}
		newLines = append(newLines, lines[i])
	}
	return cm.writeCrontab(strings.Join(newLines, "\n"))
}

func (cm *CronManager) toggleTaskUnix(taskName string) error {
	crontabContent, err := cm.readCrontab()
	if err != nil {
		return err
	}
	commentPrefix := fmt.Sprintf("# %s:", taskName)
	commentSuffix := fmt.Sprintf("# %s", taskName)
	if !cm.crontabHasTask(crontabContent, taskName) {
		return fmt.Errorf("任务不存在: %s", taskName)
	}

	lines := strings.Split(crontabContent, "\n")
	newLines := make([]string, 0, len(lines))

	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), commentPrefix) {
			newLines = append(newLines, lines[i])
			if i+1 < len(lines) && strings.HasSuffix(strings.TrimSpace(lines[i+1]), commentSuffix) {
				cronLine := lines[i+1]
				trimmed := strings.TrimSpace(cronLine)
				if strings.HasPrefix(trimmed, "#") {
					cronLine = strings.TrimPrefix(trimmed, "#")
					newLines = append(newLines, strings.TrimSpace(cronLine))
				} else {
					newLines = append(newLines, "#"+cronLine)
				}
				i++
			}
		} else {
			newLines = append(newLines, lines[i])
		}
	}

	// 更新注释行中的 已禁用 标记
	for i, line := range newLines {
		if strings.HasPrefix(strings.TrimSpace(line), commentPrefix) {
			if strings.Contains(line, "| 已禁用") {
				newLines[i] = strings.Replace(line, " | 已禁用", "", 1)
			} else {
				newLines[i] = line + " | 已禁用"
			}
			break
		}
	}
	return cm.writeCrontab(strings.Join(newLines, "\n"))
}

func (cm *CronManager) listTasksUnix() (TaskListResult, error) {
	crontabContent, err := cm.readCrontab()
	if err != nil {
		return TaskListResult{}, err
	}
	var tasks []Task
	lines := strings.Split(crontabContent, "\n")

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, "# ") && !strings.HasPrefix(trimmed, "#DISABLED") {
			// 检查下一行是否是注释（可能是面板任务或 ENV 行）
			if i+1 >= len(lines) {
				continue
			}
			nextLine := strings.TrimSpace(lines[i+1])
			// 面板任务: 下一行是 cron 表达式（以数字或*开头），或者以 # 开头（禁用）
			isCronOrDisabled := false
			if len(nextLine) > 0 {
				firstChar := nextLine[0]
				isCronOrDisabled = (firstChar >= '0' && firstChar <= '9') || firstChar == '*' || firstChar == '#' || firstChar == '@'
			}
			if !isCronOrDisabled {
				continue
			}

			name, description, disabled, timeout, env := cm.parseCommentLine(strings.TrimSpace(lines[i]))
			if name == "" {
				continue
			}

			cmdLine := strings.TrimSpace(lines[i+1])
			disabledNow := strings.HasPrefix(cmdLine, "#")
			if disabledNow {
				cmdLine = strings.TrimPrefix(cmdLine, "#")
				cmdLine = strings.TrimSpace(cmdLine)
				disabled = true
			}

			lastHash := strings.LastIndex(cmdLine, "# ")
			if lastHash == -1 {
				continue
			}
			schedAndCmd := strings.TrimSpace(cmdLine[:lastHash])
			schedParts := strings.Fields(schedAndCmd)
			var schedule, command string
			if len(schedParts) >= 1 && cronShortcuts[schedParts[0]] {
				schedule = schedParts[0]
				command = strings.Join(schedParts[1:], " ")
			} else if len(schedParts) >= 5 {
				schedule = strings.Join(schedParts[:5], " ")
				command = strings.Join(schedParts[5:], " ")
			} else {
				continue
			}

			// 从命令中解析 timeout
			if timeout == 0 && strings.HasPrefix(command, "timeout ") {
				parts := strings.Fields(command)
				if len(parts) >= 2 {
					if t, err := strconv.Atoi(parts[1]); err == nil {
						timeout = t
						command = strings.Join(parts[2:], " ")
					}
				}
			}
			// 从命令中解析 env
			if env == "" && strings.Contains(command, "=") {
				cmdFields := strings.Fields(command)
				var envPairs []string
				var cmdStart int
				for j, f := range cmdFields {
					if envVarRegex.MatchString(f) {
						envPairs = append(envPairs, f)
					} else {
						cmdStart = j
						break
					}
				}
				if len(envPairs) > 0 {
					env = strings.Join(envPairs, " ")
					command = strings.Join(cmdFields[cmdStart:], " ")
				}
			}

			tasks = append(tasks, Task{
				Name:        name,
				Description: description,
				Command:     command,
				Schedule:    schedule,
				Disabled:    disabled,
				Timeout:     timeout,
				Env:         env,
			})
			i++
		} else if !strings.HasPrefix(trimmed, "#") && trimmed != "" {
			parts := strings.Fields(lines[i])
			if len(parts) >= 5 {
				taskName := fmt.Sprintf("task_%d", len(tasks)+1)
				schedule := strings.Join(parts[:5], " ")
				command := strings.Join(parts[5:], " ")
				tasks = append(tasks, Task{
					Name:     taskName,
					Command:  command,
					Schedule: schedule,
				})
			}
		}
	}

	if len(tasks) == 0 {
		return TaskListResult{Total: 0, List: []Task{}}, nil
	}
	return TaskListResult{Total: len(tasks), List: tasks}, nil
}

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
	return strings.ReplaceAll(out.String(), "\r\n", "\n"), nil
}

func (cm *CronManager) writeCrontab(content string) error {
	tmpfile, err := os.CreateTemp("", "crontab")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	if _, err := tmpfile.Write([]byte(content)); err != nil {
		return fmt.Errorf("写入临时文件失败: %v", err)
	}
	if err := tmpfile.Close(); err != nil {
		return fmt.Errorf("关闭临时文件失败: %v", err)
	}
	cmd := exec.Command("crontab", tmpfile.Name())
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("安装crontab失败: %v, %s", err, stderr.String())
	}
	return nil
}

func (cm *CronManager) crontabHasTask(content, name string) bool {
	prefix := fmt.Sprintf("# %s:", name)
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), prefix) {
			return true
		}
	}
	return false
}

func (cm *CronManager) replaceTaskInCrontab(content string, task Task) string {
	commentPrefix := fmt.Sprintf("# %s:", task.Name)
	if !strings.Contains(content, commentPrefix) {
		return content
	}
	lines := strings.Split(content, "\n")
	newLines := make([]string, 0, len(lines))
	commentLine := cm.buildCommentLine(task)
	cronLine := cm.buildCronLine(task)

	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), commentPrefix) {
			newLines = append(newLines, commentLine, cronLine)
			if i+1 < len(lines) {
				i++
			}
		} else {
			newLines = append(newLines, lines[i])
		}
	}
	return strings.Join(newLines, "\n")
}

// --- Windows 实现 ---

func (cm *CronManager) addTaskWindows(task Task) error {
	if err := ValidateTask(task); err != nil {
		return err
	}
	cmdStr := cm.buildCronCommand(task)
	escapedCommand := escapeForPowerShell(cmdStr)
	triggerArgs, err := cronToWindowsTrigger(task.Schedule)
	if err != nil {
		return fmt.Errorf("转换调度计划失败: %v", err)
	}
	psCommand := fmt.Sprintf(`
$action = New-ScheduledTaskAction -Execute "cmd.exe" -Argument "/c \"%s\""
$trigger = New-ScheduledTaskTrigger %s
$settings = New-ScheduledTaskSettingsSet
$principal = New-ScheduledTaskPrincipal -UserId "$env:USERNAME" -LogonType Interactive
Register-ScheduledTask -TaskName "%s" -Description "%s" -Action $action -Trigger $trigger -Settings $settings -Principal $principal -Force
`, escapedCommand, triggerArgs, task.Name, escapeForPowerShell(task.Description))
	_, err = cm.executePowerShell(psCommand)
	return err
}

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

func (cm *CronManager) toggleTaskWindows(taskName string) error {
	if err := ValidateTaskName(taskName); err != nil {
		return err
	}
	psCommand := fmt.Sprintf(`
$task = Get-ScheduledTask -TaskName "%s" -ErrorAction SilentlyContinue
if (-not $task) { Write-Error "任务不存在: %s"; exit 1 }
if ($task.State -eq "Disabled") {
    Enable-ScheduledTask -TaskName "%s"
} else {
    Disable-ScheduledTask -TaskName "%s"
}
`, taskName, taskName, taskName, taskName)
	_, err := cm.executePowerShell(psCommand)
	return err
}

func (cm *CronManager) listTasksWindows() (TaskListResult, error) {
	psCommand := `
$tasks = Get-ScheduledTask
$output = foreach ($task in $tasks) {
    [PSCustomObject]@{
        Name = $task.TaskName
        Description = $task.Description
        Command = "$($task.Actions.Execute) $($task.Actions.Arguments)"
        Schedule = "$(foreach ($t in $task.Triggers) { $t.Frequency })"
        Disabled = ($task.State -eq "Disabled")
        Timeout = 0
        Env = ""
    }
}
$output | ConvertTo-Json -Compress
`
	output, err := cm.executePowerShell(psCommand)
	if err != nil {
		return TaskListResult{}, err
	}
	jsonInput := strings.TrimSpace(output)
	if jsonInput != "" && !strings.HasPrefix(jsonInput, "[") {
		jsonInput = "[" + jsonInput + "]"
	}
	if jsonInput == "" {
		jsonInput = "[]"
	}
	var tasks []Task
	if err := json.Unmarshal([]byte(jsonInput), &tasks); err != nil {
		bomStripped := strings.TrimPrefix(output, "\xef\xbb\xbf")
		if err := json.Unmarshal([]byte(bomStripped), &tasks); err != nil {
			return TaskListResult{}, fmt.Errorf("解析任务列表失败: %v", err)
		}
	}
	return TaskListResult{Total: len(tasks), List: tasks}, nil
}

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

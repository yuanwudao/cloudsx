package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
	"bytes"

	"golang.org/x/text/transform"
	"golang.org/x/text/encoding/simplifiedchinese"
)

// SystemInfo 定义系统信息结构
type SystemInfo struct {
	Hostname      string `json:"hostname"`      // 主机名称
	OSRelease     string `json:"os_release"`    // 发行版本
	KernelVersion string `json:"kernel_version"` // 内核版本
	OSType        string `json:"os_type"`       // 系统类型
	Uptime        string `json:"uptime"`        // 运行时间
	BootTime      string `json:"boot_time"`     // 启动时间
}

// GetSystemInfo 获取并返回系统信息
func GetSystemInfo() (*SystemInfo, error) {
	info := &SystemInfo{}
	var err error

	// 获取主机名
	info.Hostname, err = os.Hostname()
	if err != nil {
		return nil, fmt.Errorf("获取主机名失败: %v", err)
	}

	// 获取系统类型
	info.OSType = runtime.GOOS

	// 根据不同操作系统获取内核版本
	kernelVersion, err := getKernelVersion()
	if err != nil {
		return nil, fmt.Errorf("获取内核版本失败: %v", err)
	}
	info.KernelVersion = kernelVersion

	// 根据不同操作系统获取发行版本
	osRelease, err := getOSRelease()
	if err != nil {
		return nil, fmt.Errorf("获取发行版本失败: %v", err)
	}
	info.OSRelease = osRelease

	// 根据不同操作系统获取启动时间和运行时间
	bootTime, uptime, err := getBootTimeAndUptime()
	if err != nil {
		return nil, fmt.Errorf("获取启动时间失败: %v", err)
	}
	info.BootTime = bootTime
	info.Uptime = uptime

	return info, nil
}

// 获取内核版本（跨平台）
func getKernelVersion() (string, error) {
	switch runtime.GOOS {
	case "linux", "darwin":
		cmd := exec.Command("uname", "-r")
		output, err := cmd.Output()
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(output)), nil
	case "windows":
		cmd := exec.Command("cmd", "/c", "ver")
		output, err := cmd.Output()
		if err != nil {
			return "", err
		}
		// 解析Windows版本信息
		return parseWindowsVersion(string(output)), nil
	default:
		return "Unknown", nil
	}
}

// 解析Windows版本信息
func parseWindowsVersion(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "Version") {
			return strings.TrimSpace(line)
		}
	}
	return "Windows Version"
}

// 获取发行版本（跨平台）
func getOSRelease() (string, error) {
	switch runtime.GOOS {
	case "linux":
		// 尝试读取 /etc/os-release 文件
		file, err := os.Open("/etc/os-release")
		if err != nil {
			return "Unknown", err
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			return "Unknown", err
		}

		// 解析文件内容
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				prettyName := strings.TrimPrefix(line, "PRETTY_NAME=")
				// 去除引号
				prettyName = strings.Trim(prettyName, "\"'")
				return prettyName, nil
			}
		}
		return "Unknown", nil
	case "darwin":
		cmd := exec.Command("sw_vers", "-productName")
		productName, err := cmd.Output()
		if err != nil {
			return "Unknown", err
		}

		cmd = exec.Command("sw_vers", "-productVersion")
		productVersion, err := cmd.Output()
		if err != nil {
			return "Unknown", err
		}

		return fmt.Sprintf("%s %s", strings.TrimSpace(string(productName)), strings.TrimSpace(string(productVersion))), nil
	case "windows":
		cmd := exec.Command("wmic", "os", "get", "Caption")
		output, err := cmd.Output()
		if err != nil {
			return "Unknown", err
		}

		utf8Output, err := gbkToUTF8(output)
		if err != nil {
			return "Unknown", err
		}

		// 解析输出
		lines := strings.Split(string(utf8Output), "\n")
		if len(lines) >= 2 {
			return strings.TrimSpace(lines[1]), nil
		}
		return "Windows", nil
	default:
		return fmt.Sprintf("Unknown OS (%s)", runtime.GOOS), nil
	}
}

// GBK转UTF-8
func gbkToUTF8(gbkData []byte) ([]byte, error) {
    reader := transform.NewReader(bytes.NewReader(gbkData), simplifiedchinese.GBK.NewDecoder())
    return io.ReadAll(reader)
}

// 获取启动时间和运行时间（跨平台）
func getBootTimeAndUptime() (string, string, error) {
	switch runtime.GOOS {
	case "linux":
		return getLinuxBootTimeAndUptime()
	case "darwin":
		return getDarwinBootTimeAndUptime()
	case "windows":
		return getWindowsBootTimeAndUptime()
	default:
		return "Unknown", "Unknown", nil
	}
}

// 获取Linux系统的启动时间和运行时间
func getLinuxBootTimeAndUptime() (string, string, error) {
	// 读取 /proc/stat 文件
	file, err := os.Open("/proc/stat")
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return "", "", err
	}

	// 查找btime行
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "btime ") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				btime, err := strconv.ParseInt(fields[1], 10, 64)
				if err != nil {
					return "", "", err
				}

				// 转换为可读的时间格式
				bootTime := time.Unix(btime, 0).Format("2006-01-02 15:04:05")

				// 计算运行时间
				uptimeSeconds := time.Now().Unix() - btime
				uptime := formatDuration(time.Duration(uptimeSeconds) * time.Second)

				return bootTime, uptime, nil
			}
		}
	}

	return "", "", fmt.Errorf("无法获取启动时间")
}

// 获取macOS系统的启动时间和运行时间
func getDarwinBootTimeAndUptime() (string, string, error) {
	cmd := exec.Command("sysctl", "-n", "kern.boottime")
	output, err := cmd.Output()
	if err != nil {
		return "", "", err
	}

	// 解析输出：例如 "kern.boottime: { sec = 1627298788, usec = 0 } Thu Jul 29 10:26:28 2021"
	line := strings.TrimSpace(string(output))
	if !strings.Contains(line, "sec =") {
		return "", "", fmt.Errorf("无法解析启动时间")
	}

	// 提取时间戳
	start := strings.Index(line, "sec =") + 6
	end := strings.Index(line, ",")
	if start < 0 || end < 0 || start >= end {
		return "", "", fmt.Errorf("无法解析启动时间")
	}

	secStr := strings.TrimSpace(line[start:end])
	sec, err := strconv.ParseInt(secStr, 10, 64)
	if err != nil {
		return "", "", err
	}

	// 转换为可读的时间格式
	bootTime := time.Unix(sec, 0).Format("2006-01-02 15:04:05")

	// 计算运行时间
	uptimeSeconds := time.Now().Unix() - sec
	uptime := formatDuration(time.Duration(uptimeSeconds) * time.Second)

	return bootTime, uptime, nil
}

// 获取Windows系统的启动时间和运行时间
func getWindowsBootTimeAndUptime() (string, string, error) {
	cmd := exec.Command("powershell", "-Command", "(Get-Date (Get-CimInstance Win32_OperatingSystem).LastBootUpTime).ToString('yyyy-MM-dd HH:mm:ss')")
	output, err := cmd.Output()
	if err != nil {
		return "", "", err
	}

	bootTime := strings.TrimSpace(string(output))

	// 获取系统运行时间
	cmd = exec.Command("powershell", "-Command", "$uptime = (Get-Date) - (Get-CimInstance Win32_OperatingSystem).LastBootUpTime; $uptime.ToString('d\\.hh\\:mm\\:ss')")
	uptimeOutput, err := cmd.Output()
	if err != nil {
		return bootTime, "Unknown", nil
	}

	uptimeStr := strings.TrimSpace(string(uptimeOutput))
	uptime := formatWindowsDuration(uptimeStr)

	return bootTime, uptime, nil
}

// 格式化Windows系统的运行时间
func formatWindowsDuration(durationStr string) string {
	// 输入格式可能是 "d.hh:mm:ss"
	parts := strings.Split(durationStr, ".")
	if len(parts) != 2 {
		return durationStr
	}

	days, err := strconv.Atoi(parts[0])
	if err != nil {
		return durationStr
	}

	timeParts := strings.Split(parts[1], ":")
	if len(timeParts) != 3 {
		return durationStr
	}

	hours, _ := strconv.Atoi(timeParts[0])
	minutes, _ := strconv.Atoi(timeParts[1])
	seconds, _ := strconv.Atoi(timeParts[2])

	var result string
	if days > 0 {
		result = fmt.Sprintf("%d天", days)
	}
	if hours > 0 {
		result += fmt.Sprintf("%d小时", hours)
	}
	if minutes > 0 {
		result += fmt.Sprintf("%d分", minutes)
	}
	if seconds > 0 {
		result += fmt.Sprintf("%d秒", seconds)
	}

	return result
}

// 格式化时间间隔为易读的字符串
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%d小时%d分%d秒", h, m, s)
	} else if m > 0 {
		return fmt.Sprintf("%d分%d秒", m, s)
	} else {
		return fmt.Sprintf("%d秒", s)
	}
}

// ToJSON 将系统信息转换为JSON格式
func (info *SystemInfo) ToJSON() (string, error) {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
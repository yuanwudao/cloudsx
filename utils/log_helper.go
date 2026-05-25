package utils

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

// LogEntry 表示一条日志记录
type LogEntry struct {
	Timestamp string `json:"timestamp"` // 格式化后的时间戳：2006-01-02 15:04:05
	Content   string `json:"content"`   // 日志内容
}

// LogResult 表示分页查询结果
type LogResult struct {
	Total int        `json:"total"` // 总记录数
	List  []LogEntry `json:"list"`  // 当前页的日志条目，始终返回切片（空时为[]）
}

// ReadSystemLogs 读取系统日志文件，支持分页和内容筛选
// maxScanLines 限制最大扫描行数，防止大文件导致内存暴涨
func ReadSystemLogs(logPath string, page, size int, contentFilter string) (LogResult, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}

	// 最大扫描行数：确保能覆盖到目标页的数据
	maxScanLines := page * size * 3
	if maxScanLines > 50000 {
		maxScanLines = 50000
	}

	file, err := os.Open(logPath)
	if err != nil {
		return LogResult{Total: 0, List: make([]LogEntry, 0)}, err
	}
	defer file.Close()

	entries := make([]LogEntry, 0, maxScanLines)
	scanner := bufio.NewScanner(file)
	scanned := 0
	for scanner.Scan() {
		scanned++
		if scanned > maxScanLines {
			break
		}

		line := scanner.Text()
		if contentFilter != "" && !strings.Contains(strings.ToLower(line), strings.ToLower(contentFilter)) {
			continue
		}

		timestamp, content, ok := parseLogLine(line)
		if !ok {
			continue
		}

		entries = append(entries, LogEntry{
			Timestamp: timestamp,
			Content:   content,
		})
	}

	if err := scanner.Err(); err != nil {
		return LogResult{Total: 0, List: make([]LogEntry, 0)}, err
	}

	total := len(entries)
	startIdx := (page - 1) * size
	endIdx := startIdx + size
	if startIdx > total {
		startIdx = total
		endIdx = total
	}
	if endIdx > total {
		endIdx = total
	}

	return LogResult{
		Total: total,
		List:  entries[startIdx:endIdx],
	}, nil
}

// parseLogLine 解析日志行，提取时间戳和内容
// 返回格式化后的时间戳、内容和解析是否成功
func parseLogLine(line string) (string, string, bool) {
	// 尝试常见的时间格式
	if len(line) < 19 {
		return "", "", false
	}

	// 格式1: 2023-01-01 10:00:00 ...
	if ts, content, ok := tryFormat(line, "2006-01-02 15:04:05"); ok {
		return ts, content, true
	}

	// 格式2: 2023-01-01T10:00:00Z ... (RFC3339)
	if ts, content, ok := tryFormat(line, time.RFC3339); ok {
		return ts, content, true
	}

	// 格式3: 2023-01-01T10:00:00+08:00 ... (RFC3339 with offset)
	if ts, content, ok := tryFormat(line, "2006-01-02T15:04:05-07:00"); ok {
		return ts, content, true
	}

	// 格式4: Jan  1 10:00:00 ... (syslog格式)
	if len(line) >= 15 {
		monthStr := line[0:3]
		dayStr := strings.TrimSpace(line[4:6])
		timeStr := line[7:15]

		months := map[string]time.Month{
			"Jan": time.January, "Feb": time.February, "Mar": time.March,
			"Apr": time.April, "May": time.May, "Jun": time.June,
			"Jul": time.July, "Aug": time.August, "Sep": time.September,
			"Oct": time.October, "Nov": time.November, "Dec": time.December,
		}

		if month, ok := months[monthStr]; ok {
			day, err := strconv.Atoi(dayStr)
			if err != nil {
				return "", "", false
			}

			currentTime := time.Now()
			year := currentTime.Year()

			// 防止未来日期：如果解析的月份大于当前月份，或者月份相同但日期大于当前日期，则认为是去年的日志
			if month > currentTime.Month() || (month == currentTime.Month() && day > currentTime.Day()) {
				year--
			}

			// 尝试解析时间
			t, err := time.Parse("15:04:05", timeStr)
			if err != nil {
				return "", "", false
			}

			parsedTime := time.Date(year, month, day,
				t.Hour(), t.Minute(), t.Second(), 0, time.Local)
			return parsedTime.Format("2006-01-02 15:04:05"), line[16:], true
		}
	}

	return "", "", false
}

// tryFormat 尝试按指定格式解析时间戳
func tryFormat(line, format string) (string, string, bool) {
	if len(line) < len(format) {
		return "", "", false
	}

	t, err := time.Parse(format, line[:len(format)])
	if err != nil {
		return "", "", false
	}

	return t.Format("2006-01-02 15:04:05"), line[len(format)+1:], true
}

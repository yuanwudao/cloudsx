package utils

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// SystemLogMaxScanLines 系统日志单次最大扫描行数
	SystemLogMaxScanLines = 50000
)

// LogEntry 表示一条日志记录
type LogEntry struct {
	Timestamp string `json:"timestamp"` // 格式化后的时间戳：2006-01-02 15:04:05
	Content   string `json:"content"`   // 日志内容
}

// LogResult 表示分页查询结果
type LogResult struct {
	Total   int        `json:"total"`    // 匹配到的总记录数
	List    []LogEntry `json:"list"`     // 当前页的日志条目（按时间倒序）
	HasMore bool       `json:"has_more"` // 是否还有更多记录未扫描
}

// ReadSystemLogs 读取系统日志文件，支持分页和内容筛选
// 结果按时间倒序排列（最新优先），maxScanLines 限制最大扫描行数
func ReadSystemLogs(logPath string, page, size int, contentFilter, startTime, endTime string) (LogResult, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}

	maxScanLines := page * size * 3
	if maxScanLines > SystemLogMaxScanLines {
		maxScanLines = SystemLogMaxScanLines
	}

	file, err := os.Open(logPath)
	if err != nil {
		return LogResult{Total: 0, List: make([]LogEntry, 0)}, err
	}
	defer file.Close()

	entries := make([]LogEntry, 0, maxScanLines)
	scanner := bufio.NewScanner(file)
	scanned := 0
	hasMore := false
	for scanner.Scan() {
		scanned++
		if scanned > maxScanLines {
			hasMore = true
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

		// 时间范围过滤
		if startTime != "" || endTime != "" {
			ts, _ := time.Parse("2006-01-02 15:04:05", timestamp)
			if !ts.IsZero() {
				if startTime != "" {
					if st, err := time.Parse("2006-01-02", startTime); err == nil && ts.Before(st) {
						continue
					}
				}
				if endTime != "" {
					if et, err := time.Parse("2006-01-02", endTime); err == nil && ts.After(et.Add(24*time.Hour)) {
						continue
					}
				}
			}
		}

		entries = append(entries, LogEntry{
			Timestamp: timestamp,
			Content:   content,
		})
	}

	if err := scanner.Err(); err != nil {
		return LogResult{Total: 0, List: make([]LogEntry, 0)}, err
	}

	// 倒序排列：最新日志在前
	reverseEntries(entries)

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
		Total:   total,
		List:    entries[startIdx:endIdx],
		HasMore: hasMore,
	}, nil
}

// reverseEntries 原地反转切片
func reverseEntries(e []LogEntry) {
	for i, j := 0, len(e)-1; i < j; i, j = i+1, j-1 {
		e[i], e[j] = e[j], e[i]
	}
}

// parseLogLine 解析日志行，提取时间戳和内容
func parseLogLine(line string) (string, string, bool) {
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

			if month > currentTime.Month() || (month == currentTime.Month() && day > currentTime.Day()) {
				year--
			}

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
	// For formats with a space (e.g. "2006-01-02 15:04:05"), use format length
	// For others (RFC3339), find first space after the timestamp
	var tsStr string
	var content string
	if strings.ContainsRune(format, ' ') {
		if len(line) < len(format) {
			return "", "", false
		}
		tsStr = line[:len(format)]
		content = line[len(format):]
	} else {
		spaceIdx := strings.IndexByte(line, ' ')
		if spaceIdx < 1 || spaceIdx > 40 {
			return "", "", false
		}
		tsStr = line[:spaceIdx]
		content = line[spaceIdx:]
	}

	t, err := time.Parse(format, tsStr)
	if err != nil {
		return "", "", false
	}

	if len(content) > 0 && content[0] == ' ' {
		content = content[1:]
	}
	return t.Format("2006-01-02 15:04:05"), content, true
}

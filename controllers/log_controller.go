package controllers

import (
	"bufio"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

// LogController 日志控制器
type LogController struct {
	db *gorm.DB
}

// NewLogController 创建日志控制器实例
func NewLogController(db *gorm.DB) *LogController {
	return &LogController{db: db}
}

// GetAdminLogs 获取管理员日志列表
func (uc *LogController) GetAdminLogs(c *gin.Context) {
	offsetStr := c.Query("offset")

	if offsetStr == "" {
		offsetStr = "0"
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的查询位置（必须为数字）"})
		return
	}

	limitStr := c.Query("limit")

	if limitStr == "" {
		limitStr = "30"
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的查询数量（必须为数字）"})
		return
	}

	uidStr := c.Query("uid")

	if uidStr == "" {
		uidStr = "0"
	}

	uid, err := strconv.Atoi(uidStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID（必须为数字）"})
		return
	}

	content := c.Query("content")
	result, err := models.GetLogAdminList(uc.db, offset, limit, uid, content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取日志列表失败：" + err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetSystemLogs 获取系统日志列表
func (uc *LogController) GetSystemLogs(c *gin.Context) {
	pageStr := c.Query("page")
	if pageStr == "" {
		pageStr = "1"
	}
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的页码（必须为数字）"})
		return
	}

	sizeStr := c.Query("size")
	if sizeStr == "" {
		sizeStr = "10"
	}
	size, err := strconv.Atoi(sizeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的查询数量（必须为数字）"})
		return
	}

	content := c.Query("content")
	filename := c.Query("filename")
	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要查询的日志文件"})
		return
	}
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法文件名"})
		return
	}

	if runtime.GOOS == "windows" {
		result, err := readWindowsEventLog(filename, page, size, content)
		if err != nil {
			c.JSON(http.StatusOK, utils.LogResult{Total: 0, List: []utils.LogEntry{}})
			return
		}
		c.JSON(http.StatusOK, result)
		return
	}

	result, err := utils.ReadSystemLogs("/var/log/"+filename, page, size, content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取日志列表失败"})
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetSystemFiles 获取系统日志文件
func (uc *LogController) GetSystemFiles(c *gin.Context) {
	if runtime.GOOS == "windows" {
		result, err := listWindowsEventLogs()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取系统日志列表失败: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
		return
	}

	result, err := utils.ListFiles("/var/log/")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取系统日志文件列表失败"})
		return
	}
	c.JSON(http.StatusOK, result)
}

func listWindowsEventLogs() ([]utils.FileInfo, error) {
	cmd := exec.Command("wevtutil", "el")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	// 只保留常见的可查询日志
	allowed := map[string]bool{
		"System": true, "Application": true,
		"Setup": true, "ForwardedEvents": true,
	}

	var result []utils.FileInfo
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}
		if !allowed[name] {
			continue
		}
		result = append(result, utils.FileInfo{
			Name:  name,
			IsDir: false,
		})
	}
	return result, nil
}

func readWindowsEventLog(logName string, page, size int, contentFilter string) (utils.LogResult, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}

	// 按页面动态调整拉取数量，避免拉取过多事件
	maxEvents := page * size * 2
	if maxEvents > 1000 {
		maxEvents = 1000
	}

	cmd := exec.Command("wevtutil", "qe", logName, "/format:text", "/rd:true", "/c:"+strconv.Itoa(maxEvents))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return utils.LogResult{Total: 0, List: []utils.LogEntry{}}, fmt.Errorf("%s: %s", err.Error(), string(output))
	}

	entries := make([]utils.LogEntry, 0)
	lines := strings.Split(string(output), "\n")
	var timestamp, msg strings.Builder
	parsingMsg := false

	for _, line := range lines {
		trimmed := strings.TrimRight(line, "\r")
		if strings.HasPrefix(trimmed, "Date: ") {
			if parsingMsg && timestamp.Len() > 0 {
				content := strings.TrimSpace(msg.String())
				if contentFilter == "" || strings.Contains(strings.ToLower(content), strings.ToLower(contentFilter)) {
					entries = append(entries, utils.LogEntry{
						Timestamp: strings.TrimSpace(timestamp.String()),
						Content:   content,
					})
				}
			}
			timestamp.Reset()
			msg.Reset()
			timestamp.WriteString(strings.TrimPrefix(trimmed, "Date: "))
			parsingMsg = true
			continue
		}
		if parsingMsg {
			if strings.HasPrefix(trimmed, "Message: ") {
				msg.WriteString(strings.TrimPrefix(trimmed, "Message: "))
			} else if trimmed != "" && !strings.HasPrefix(trimmed, "Level:") && !strings.HasPrefix(trimmed, "Opcode:") && !strings.HasPrefix(trimmed, "Task:") && !strings.HasPrefix(trimmed, "Keywords:") && !strings.HasPrefix(trimmed, "EventRecordID:") && !strings.HasPrefix(trimmed, "Channel:") && !strings.HasPrefix(trimmed, "Computer:") && !strings.HasPrefix(trimmed, "---") {
				msg.WriteString("\n" + trimmed)
			}
		}
	}
	if parsingMsg && timestamp.Len() > 0 {
		content := strings.TrimSpace(msg.String())
		if contentFilter == "" || strings.Contains(strings.ToLower(content), strings.ToLower(contentFilter)) {
			entries = append(entries, utils.LogEntry{
				Timestamp: strings.TrimSpace(timestamp.String()),
				Content:   content,
			})
		}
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

	return utils.LogResult{
		Total: total,
		List:  entries[startIdx:endIdx],
	}, nil
}

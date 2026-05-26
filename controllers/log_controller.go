package controllers

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

var allowedLogFileExts = map[string]bool{
	".log": true, ".log.1": true, ".log.2": true, ".log.3": true,
	".old": true,
}

var allowedLogFileNames = map[string]bool{
	"syslog": true, "messages": true, "auth.log": true, "kern.log": true,
	"daemon.log": true, "user.log": true, "dpkg.log": true, "boot.log": true,
	"cron": true, "mail.log": true, "mail.err": true, "debug": true,
	"dmesg": true, "wtmp": true, "btmp": true, "lastlog": true,
	"faillog": true, "tallylog": true,
}

// isAllowedLogFile 检查日志文件名是否在允许列表中
func isAllowedLogFile(filename string) bool {
	base := strings.ToLower(filepath.Base(filename))
	if allowedLogFileNames[base] {
		return true
	}
	ext := strings.ToLower(filepath.Ext(base))
	if allowedLogFileExts[ext] {
		return true
	}
	for suffix := range allowedLogFileExts {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	return false
}

// LogController 日志控制器
type LogController struct {
	db *gorm.DB
}

// NewLogController 创建日志控制器实例
func NewLogController(db *gorm.DB) *LogController {
	return &LogController{db: db}
}

// LogQueryParams 管理员日志查询参数
type LogQueryParams struct {
	Offset     int
	Limit      int
	Uid        int
	Content    string
	ActionType string
	StartTime  time.Time
	EndTime    time.Time
}

// parseLogQueryParams 解析管理员日志查询的公共参数
func parseLogQueryParams(c *gin.Context) LogQueryParams {
	var p LogQueryParams
	if offsetStr := c.Query("offset"); offsetStr != "" {
		p.Offset, _ = strconv.Atoi(offsetStr)
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		p.Limit, _ = strconv.Atoi(limitStr)
	}
	if uidStr := c.Query("uid"); uidStr != "" {
		p.Uid, _ = strconv.Atoi(uidStr)
	}
	p.Content = c.Query("content")
	p.ActionType = c.Query("action_type")
	if st := c.Query("start_time"); st != "" {
		if t, err := time.Parse("2006-01-02", st); err == nil {
			p.StartTime = t
		} else if t, err := time.Parse("2006-01-02 15:04:05", st); err == nil {
			p.StartTime = t
		}
	}
	if et := c.Query("end_time"); et != "" {
		if t, err := time.Parse("2006-01-02", et); err == nil {
			p.EndTime = t.Add(24 * time.Hour)
		} else if t, err := time.Parse("2006-01-02 15:04:05", et); err == nil {
			p.EndTime = t
		}
	}
	return p
}

// GetAdminLogs 获取管理员日志列表
func (lc *LogController) GetAdminLogs(c *gin.Context) {
	p := parseLogQueryParams(c)

	result, err := models.GetLogAdminList(lc.db, p.Offset, p.Limit, p.Uid, p.Content, p.ActionType, p.StartTime, p.EndTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取日志列表失败"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ExportAdminLogs 导出管理员日志为CSV
func (lc *LogController) ExportAdminLogs(c *gin.Context) {
	p := parseLogQueryParams(c)

	query := models.BuildAdminLogQuery(lc.db, p.Uid, p.Content, p.ActionType, p.StartTime, p.EndTime)
	var logs []models.LogAdmin
	if err := query.Order("created_at DESC").Limit(models.LogExportMaxRecords).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导出日志失败"})
		return
	}

	if len(logs) >= models.LogExportMaxRecords {
		c.Header("X-Truncated", "true")
	}

	userIDSet := make(map[uint]struct{})
	for _, l := range logs {
		userIDSet[l.Uid] = struct{}{}
	}
	userNameMap := make(map[uint]string)
	if len(userIDSet) > 0 {
		userIDs := make([]uint, 0, len(userIDSet))
		for uid := range userIDSet {
			userIDs = append(userIDs, uid)
		}
		var users []struct {
			ID   uint   `gorm:"column:id"`
			Name string `gorm:"column:name"`
		}
		if err := lc.db.Table("users").Select("id, name").Where("id IN ?", userIDs).Find(&users).Error; err == nil {
			for _, u := range users {
				userNameMap[u.ID] = u.Name
			}
		}
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=audit_logs.csv")
	c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	writer.Write([]string{"ID", "用户名", "操作类型", "IP", "内容", "时间"})
	for _, l := range logs {
		userName := userNameMap[l.Uid]
		if userName == "" {
			userName = "未知用户"
		}
		typeLabel := l.ActionType
		if label, ok := models.ActionTypeLabel[l.ActionType]; ok {
			typeLabel = label
		}
		writer.Write([]string{
			strconv.Itoa(int(l.ID)),
			userName,
			typeLabel,
			l.IP,
			l.Content,
			l.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Printf("[AUDIT] CSV导出写入失败: %v", err)
	}
}

// GetAdminLogStats 获取管理员日志统计
func (lc *LogController) GetAdminLogStats(c *gin.Context) {
	p := parseLogQueryParams(c)

	result, err := models.GetLogAdminStats(lc.db, p.StartTime, p.EndTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取统计数据失败"})
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetSystemLogs 获取系统日志列表
func (lc *LogController) GetSystemLogs(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的页码（必须为数字）"})
		return
	}

	sizeStr := c.DefaultQuery("size", "10")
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
	if !isAllowedLogFile(filename) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不允许读取该日志文件"})
		return
	}

	if runtime.GOOS == "windows" {
		result, err := readWindowsEventLog(filename, page, size, content)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("读取事件日志失败: %v", err)})
			return
		}
		c.JSON(http.StatusOK, result)
		return
	}

	// Linux: 构造路径并校验安全性
	cleanPath := filepath.Clean("/var/log/" + filename)
	// filepath.Clean 在 Linux 上使用 /，在 Windows 上使用 \，统一用 ToSlash 比较
	normalised := filepath.ToSlash(cleanPath)
	if !strings.HasPrefix(normalised, "/var/log/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法文件路径"})
		return
	}

	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	result, err := utils.ReadSystemLogs(cleanPath, page, size, content, startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取日志列表失败"})
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetSystemFiles 获取系统日志文件
func (lc *LogController) GetSystemFiles(c *gin.Context) {
	if runtime.GOOS == "windows" {
		result, err := listWindowsEventLogs()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取系统日志列表失败"})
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

	maxEvents := page * size * 2
	if maxEvents > 1000 {
		maxEvents = 1000
	}
	clamped := page*size*2 > maxEvents

	cmd := exec.Command("wevtutil", "qe", logName, "/format:text", "/rd:true", "/c:"+strconv.Itoa(maxEvents))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return utils.LogResult{Total: 0, List: []utils.LogEntry{}}, fmt.Errorf("读取事件日志失败: %v", err)
	}

	entries := make([]utils.LogEntry, 0)
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	var timestamp, msg strings.Builder
	parsingMsg := false

	for scanner.Scan() {
		trimmed := strings.TrimRight(scanner.Text(), "\r")
		if strings.HasPrefix(trimmed, "Date: ") {
			if parsingMsg && timestamp.Len() > 0 {
				mc := strings.TrimSpace(msg.String())
				if contentFilter == "" || strings.Contains(strings.ToLower(mc), strings.ToLower(contentFilter)) {
					entries = append(entries, utils.LogEntry{
						Timestamp: strings.TrimSpace(timestamp.String()),
						Content:   mc,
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
		mc := strings.TrimSpace(msg.String())
		if contentFilter == "" || strings.Contains(strings.ToLower(mc), strings.ToLower(contentFilter)) {
			entries = append(entries, utils.LogEntry{
				Timestamp: strings.TrimSpace(timestamp.String()),
				Content:   mc,
			})
		}
	}

	total := len(entries)
	hasMore := clamped || total > page*size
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
		Total:   total,
		List:    entries[startIdx:endIdx],
		HasMore: hasMore,
	}, nil
}

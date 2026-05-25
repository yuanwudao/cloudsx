package controllers

import (
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/models"
)

const maxQueryRangeDays = 31

// MonitorController 资源监控控制器
type MonitorController struct {
	monitorModel *models.MonitorModel
}

// NewMonitorController 创建资源监控控制器实例
func NewMonitorController(monitorModel *models.MonitorModel) *MonitorController {
	return &MonitorController{monitorModel: monitorModel}
}

// GetCurrentMonitor 获取最新一条监控数据
func (uc *MonitorController) GetCurrentMonitor(c *gin.Context) {
	result := uc.monitorModel.GetLatest()
	if result == nil {
		c.JSON(http.StatusOK, gin.H{})
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetTimeMonitor 获取指定时间段内的监控数据
func (uc *MonitorController) GetTimeMonitor(c *gin.Context) {
	startTime, endTime, ok := uc.parseTimeRange(c)
	if !ok {
		return
	}

	result, err := uc.monitorModel.Query(startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取监控数据失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetSystemInfo 获取系统基础信息
func (uc *MonitorController) GetSystemInfo(c *gin.Context) {
	info := uc.monitorModel.GetSystemInfo()
	c.JSON(http.StatusOK, info)
}

// GetTopProcesses 获取Top N进程
func (uc *MonitorController) GetTopProcesses(c *gin.Context) {
	n := 10
	if q := c.Query("n"); q != "" {
		if parsed, err := strconv.Atoi(q); err == nil && parsed > 0 && parsed <= 50 {
			n = parsed
		}
	}
	procs := uc.monitorModel.GetTopProcesses(n)
	c.JSON(http.StatusOK, procs)
}

// GetAlerts 获取告警历史
func (uc *MonitorController) GetAlerts(c *gin.Context) {
	alerts := uc.monitorModel.GetAlerts()
	c.JSON(http.StatusOK, alerts)
}

// GetAlertConfig 获取告警阈值配置
func (uc *MonitorController) GetAlertConfig(c *gin.Context) {
	cpu, mem, disk := uc.monitorModel.GetAlertThresholds()
	c.JSON(http.StatusOK, gin.H{
		"cpu_threshold":  cpu,
		"mem_threshold":  mem,
		"disk_threshold": disk,
	})
}

// SetAlertConfig 设置告警阈值
func (uc *MonitorController) SetAlertConfig(c *gin.Context) {
	var req struct {
		CPUThreshold  *float64 `json:"cpu_threshold"`
		MemThreshold  *float64 `json:"mem_threshold"`
		DiskThreshold *float64 `json:"disk_threshold"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误"})
		return
	}
	var invalidFields []string
	validate := func(name string, v *float64) float64 {
		if v == nil {
			return 0
		}
		if *v < 1 || *v > 100 {
			invalidFields = append(invalidFields, name)
			return 0
		}
		return *v
	}
	cpu := validate("cpu_threshold", req.CPUThreshold)
	mem := validate("mem_threshold", req.MemThreshold)
	disk := validate("disk_threshold", req.DiskThreshold)
	if len(invalidFields) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("以下字段超出范围(1-100): %s", strings.Join(invalidFields, ", "))})
		return
	}
	if cpu == 0 && mem == 0 && disk == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未提供有效阈值"})
		return
	}
	uc.monitorModel.SetAlertThresholds(cpu, mem, disk)
	c.JSON(http.StatusOK, gin.H{"message": "告警阈值已更新"})
}

// ExportMonitorCSV 导出监控数据CSV
func (uc *MonitorController) ExportMonitorCSV(c *gin.Context) {
	startTime, endTime, ok := uc.parseTimeRange(c)
	if !ok {
		return
	}

	result, err := uc.monitorModel.Query(startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导出失败: " + err.Error()})
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=monitor_export.csv")
	// BOM for Excel UTF-8 compatibility
	c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)

	headers := []string{
		"时间", "CPU使用率(%)", "内存使用率(%)", "内存使用(MB)",
		"磁盘使用率(%)", "磁盘使用(GB)", "Swap使用率(%)",
		"上行速率(KB/s)", "下行速率(KB/s)",
		"磁盘读取速率(KB/s)", "磁盘写入速率(KB/s)",
		"负载1min", "负载5min", "负载15min",
		"TCP_ESTABLISHED", "TCP_TIME_WAIT", "TCP_CLOSE_WAIT", "进程数", "FD数",
	}
	writer.Write(headers)

	for _, item := range result {
		row := []string{
			item.Timestamp.Format("2006-01-02 15:04:05"),
			fmt.Sprintf("%.1f", item.CPUUsagePercent),
			fmt.Sprintf("%.1f", item.MemoryUsedPercent),
			fmt.Sprintf("%.1f", float64(item.MemoryUsed)/1024/1024),
			fmt.Sprintf("%.1f", item.DiskUsedPercent),
			fmt.Sprintf("%.2f", float64(item.DiskUsed)/1024/1024/1024),
			fmt.Sprintf("%.1f", item.SwapUsedPercent),
			fmt.Sprintf("%.2f", float64(item.NetBytesSent)/1024/5),
			fmt.Sprintf("%.2f", float64(item.NetBytesRecv)/1024/5),
			fmt.Sprintf("%.2f", float64(item.IOReadBytes)/1024/5),
			fmt.Sprintf("%.2f", float64(item.IOWriteBytes)/1024/5),
			fmt.Sprintf("%.2f", item.LoadAvg1),
			fmt.Sprintf("%.2f", item.LoadAvg5),
			fmt.Sprintf("%.2f", item.LoadAvg15),
			strconv.Itoa(item.TCPConnsEstablished),
			strconv.Itoa(item.TCPConnsTimeWait),
			strconv.Itoa(item.TCPConnsCloseWait),
			strconv.Itoa(item.ProcessCount),
			strconv.Itoa(item.FDCount),
		}
		writer.Write(row)
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Printf("[Monitor] CSV导出写入失败: %v", err)
	}
}

// parseTimeRange 解析时间范围参数
func (uc *MonitorController) parseTimeRange(c *gin.Context) (time.Time, time.Time, bool) {
	start := c.Query("start_time")
	end := c.Query("end_time")

	var startTime time.Time
	if start == "" {
		startTime = time.Now().Add(-24 * time.Hour)
	} else {
		parsed, err := time.ParseInLocation("2006-01-02 15:04:05", start, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "start_time格式错误，应为2006-01-02 15:04:05"})
			return time.Time{}, time.Time{}, false
		}
		startTime = parsed
	}

	var endTime time.Time
	if end == "" {
		endTime = time.Now()
	} else {
		parsed, err := time.ParseInLocation("2006-01-02 15:04:05", end, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "end_time格式错误，应为2006-01-02 15:04:05"})
			return time.Time{}, time.Time{}, false
		}
		endTime = parsed
	}

	now := time.Now()
	if startTime.After(now) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_time不能是未来时间"})
		return time.Time{}, time.Time{}, false
	}
	if startTime.After(endTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_time不能晚于end_time"})
		return time.Time{}, time.Time{}, false
	}

	if endTime.Sub(startTime) > time.Duration(maxQueryRangeDays)*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("查询范围不能超过%d天", maxQueryRangeDays)})
		return time.Time{}, time.Time{}, false
	}

	return startTime, endTime, true
}

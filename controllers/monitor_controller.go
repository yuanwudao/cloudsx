package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/models"
)

var localLocation = time.Local

// MonitorController 资源监控控制器
type MonitorController struct {
	monitorModel *models.MonitorModel
}

// NewMonitorController 创建资源监控控制器实例
func NewMonitorController(monitorModel *models.MonitorModel) *MonitorController {
	return &MonitorController{monitorModel: monitorModel}
}

// GetCurrentMonitor 获取当前时间段内的监控数据
func (uc *MonitorController) GetCurrentMonitor(c *gin.Context) {
	now := time.Now()
	start := now.Add(-15 * time.Second)
	end := now
	result, err := uc.monitorModel.Query(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取监控数据失败"})
		return
	}

	if len(result) == 0 {
		c.JSON(http.StatusOK, gin.H{})
		return
	}

	c.JSON(http.StatusOK, result[0])
}

// GetTimeMonitor 获取指定时间段内的监控数据
func (uc *MonitorController) GetTimeMonitor(c *gin.Context) {
	start := c.Query("start_time")
	end := c.Query("end_time")

	var startTime time.Time
	if start == "" {
		startTime = time.Now().Add(-24 * time.Hour)
	} else {
		parsedStartTime, err := time.ParseInLocation("2006-01-02 15:04:05", start, localLocation)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "start_time格式错误，应为2006-01-02 15:04:05"})
			return
		}
		startTime = parsedStartTime
	}

	var endTime time.Time
	if end == "" {
		endTime = time.Now()
	} else {
		parsedEndTime, err := time.ParseInLocation("2006-01-02 15:04:05", end, localLocation)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "end_time格式错误，应为2006-01-02 15:04:05"})
			return
		}
		endTime = parsedEndTime
	}

	result, err := uc.monitorModel.Query(startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取监控数据失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

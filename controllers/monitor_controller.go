package controllers

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    "github.com/nabin13862715183/cloudsx/models"
)

// MonitorController 资源监控控制器
type MonitorController struct {
    db *gorm.DB
}

// NewMonitorController 创建资源监控控制器实例
func NewMonitorController(db *gorm.DB) *MonitorController {
    return &MonitorController{db: db}
}

// GetCurrentMonitor 获取当前时间段内的监控数据
func (uc *MonitorController) GetCurrentMonitor(c *gin.Context) {
	now := time.Now()
    start := now.Add(-15 * time.Second) // 15秒前
    end := now
	monitorModel := models.NewMonitorModel(uc.db)
    result, err := monitorModel.Query(start, end)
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
	type CreateMonitorRequest struct {
		StartTime string `json:"start_time"`
		EndTime   string `json:"end_time"`
	}
	
	var req CreateMonitorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if err.Error() != "EOF" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	var startTime time.Time
    if req.StartTime == "" {
        startTime = time.Now().Add(-24 * time.Hour)
    } else {
        parsedStartTime, err := time.Parse("2006-01-02 15:04:05", req.StartTime)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "start_time格式错误，应为2006-01-02 15:04:05"})
            return
        }
        startTime = parsedStartTime
    }

	var endTime time.Time
    if req.EndTime == "" {
        endTime = time.Now() // 默认当前时间
    } else {
        parsedEndTime, err := time.Parse("2006-01-02 15:04:05", req.EndTime)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "end_time格式错误，应为2006-01-02 15:04:05"})
            return
        }
        endTime = parsedEndTime
    }

	monitorModel := models.NewMonitorModel(uc.db)
    result, err := monitorModel.Query(startTime, endTime)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取监控数据失败"})
        return
    }

    c.JSON(http.StatusOK, result)
}
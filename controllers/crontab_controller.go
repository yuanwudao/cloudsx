package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

// CrontabController 定时任务控制器
type CrontabController struct {
	cron *utils.CronManager
	db   *gorm.DB
}

// NewCrontabController 创建定时任务控制器实例
func NewCrontabController(db *gorm.DB) *CrontabController {
	return &CrontabController{
		cron: utils.NewCronManager(),
		db:   db,
	}
}

func (fc *CrontabController) writeAuditLog(c *gin.Context, content string) {
	userID, err := utils.GetCurrentUID(c)
	if err != nil {
		return
	}
	_ = models.CreateLogAdmin(fc.db, userID, content)
}

// AddTask 添加一个新的定时任务
func (fc *CrontabController) AddTask(c *gin.Context) {
	type CreateTaskRequest struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"des" binding:"required"`
		Command     string `json:"command" binding:"required"`
		Schedule    string `json:"schedule" binding:"required"`
	}

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := utils.Task{
		Name:        req.Name,
		Description: req.Description,
		Command:     req.Command,
		Schedule:    req.Schedule,
	}
	if err := utils.ValidateTask(task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := fc.cron.AddTask(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "添加了定时任务: "+req.Name)

	c.JSON(http.StatusOK, gin.H{})
}

// RemoveTask 移除一个定时任务
func (fc *CrontabController) RemoveTask(c *gin.Context) {
	name := c.Param("name")

	if err := utils.ValidateTaskName(name); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := fc.cron.RemoveTask(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "删除了定时任务: "+name)

	c.JSON(http.StatusOK, gin.H{})
}

// UpdateTask 更新一个定时任务
func (fc *CrontabController) UpdateTask(c *gin.Context) {
	name := c.Param("name")

	if err := utils.ValidateTaskName(name); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	type UpdateTaskRequest struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"des" binding:"required"`
		Command     string `json:"command" binding:"required"`
		Schedule    string `json:"schedule" binding:"required"`
	}

	var req UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := utils.Task{
		Name:        req.Name,
		Description: req.Description,
		Command:     req.Command,
		Schedule:    req.Schedule,
	}
	if err := utils.ValidateTask(task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := fc.cron.UpdateTask(name, task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "更新了定时任务: "+name)

	c.JSON(http.StatusOK, gin.H{})
}

// ListTasks 列出所有的定时任务
func (fc *CrontabController) ListTasks(c *gin.Context) {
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
		sizeStr = "30"
	}
	size, err := strconv.Atoi(sizeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的长度（必须为数字）"})
		return
	}

	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 30
	}
	if size > 100 {
		size = 100
	}

	result, err := fc.cron.ListTasks(page, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

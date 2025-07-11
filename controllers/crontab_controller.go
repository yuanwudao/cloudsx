package controllers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
)

// CrontabController 定时任务控制器
type CrontabController struct {}

// NewCrontabController 创建定时任务控制器实例
func NewCrontabController() *CrontabController {
    return &CrontabController{}
}

// AddTask 添加一个新的定时任务
func (fc *CrontabController) AddTask(c *gin.Context) {
	type CreateTaskRequest struct {
		Name     	string `json:"name" binding:"required"`
		Description string `json:"des" binding:"required"`
		Command     string `json:"command" binding:"required"`
		Schedule    string `json:"schedule" binding:"required"`
	}

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	crontab := &utils.Task{
		Name: req.Name, 
		Description: req.Description, 
		Command: req.Command, 
		Schedule: req.Schedule,
	}

	var helper = utils.NewCronManager()
	if err := helper.AddTask(*crontab); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// RemoveTask 移除一个定时任务
func (fc *CrontabController) RemoveTask(c *gin.Context) {
	name := c.Param("name")

	var crontab = utils.NewCronManager()
	if err := crontab.RemoveTask(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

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

	var crontab = utils.NewCronManager()
	result, err := crontab.ListTasks(page, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

type FtpController struct {
	db *gorm.DB
}

func NewFtpController(db *gorm.DB) *FtpController {
	return &FtpController{db: db}
}

// CreateUser 创建FTP用户
func (fc *FtpController) CreateUser(c *gin.Context) {
	type Request struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		RootDir  string `json:"root" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	result, err := (&models.FTPUser{}).CreateUser(fc.db, req.Username, req.Password, req.RootDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "创建了FTP用户: "+req.Username)

	c.JSON(http.StatusOK, result)
}

// DeleteUser 删除FTP用户
func (fc *FtpController) DeleteUser(c *gin.Context) {
	name := c.Param("name")

	if err := (&models.FTPUser{}).DeleteUser(fc.db, name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除用户失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "删除了FTP用户: "+name)

	c.JSON(http.StatusOK, gin.H{})
}

// UpdateUser 更新用户信息
func (fc *FtpController) UpdateUser(c *gin.Context) {
	type Request struct {
		Username   string `json:"username" binding:"required"`
		RootDir    string `json:"root" binding:"required"`
		IsUpload   *bool  `json:"is_upload" binding:"required"`
		IsDownload *bool  `json:"is_download" binding:"required"`
		IsDelete   *bool  `json:"is_delete" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	user := &models.FTPUser{
		Username:     req.Username,
		RootDir:      req.RootDir,
		UploadPerm:   *req.IsUpload,
		DownloadPerm: *req.IsDownload,
		DeletePerm:   *req.IsDelete,
	}

	if err := (&models.FTPUser{}).UpdateUser(fc.db, user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "更新了FTP用户: "+req.Username)

	c.JSON(http.StatusOK, gin.H{})
}

// UpdatePassword 更新用户密码
func (fc *FtpController) UpdatePassword(c *gin.Context) {
	type Request struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if err := (&models.FTPUser{}).UpdatePassword(fc.db, req.Username, req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "修改密码失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "修改了FTP用户密码: "+req.Username)

	c.JSON(http.StatusOK, gin.H{})
}

// GetUser 获取用户信息
func (fc *FtpController) GetUser(c *gin.Context) {
	name := c.Param("name")

	result, err := (&models.FTPUser{}).GetUser(fc.db, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ListUsers 获取所有用户列表
func (fc *FtpController) ListUsers(c *gin.Context) {
	offsetStr := c.Query("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的offset（必须为数字）"})
		return
	}

	limitStr := c.Query("limit")
	if limitStr == "" {
		limitStr = "30"
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的limit（必须为数字）"})
		return
	}

	name := c.Query("name")

	result, err := (&models.FTPUser{}).ListUsers(fc.db, offset, limit, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Authenticate 验证用户密码
func (fc *FtpController) Authenticate(c *gin.Context) {
	type Request struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	result, err := (&models.FTPUser{}).Authenticate(fc.db, req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "验证失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": result,
	})
}

// DetectFTPServer 检测本机是否开启FTP服务
func (fc *FtpController) DetectFTPServer(c *gin.Context) {
	result, err := models.DetectFTPServer()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"available": false,
			"server":    "",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"available": true,
		"server":    result,
	})
}

// SyncFtpUsers 同步FTP用户
func (fc *FtpController) SyncFtpUsers(c *gin.Context) {
	if err := models.SyncFtpUsers(fc.db); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "同步失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "同步了FTP用户")

	c.JSON(http.StatusOK, gin.H{})
}

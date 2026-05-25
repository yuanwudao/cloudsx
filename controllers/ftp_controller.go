package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

// FtpController FTP用户控制器
type FtpController struct {
	db *gorm.DB
}

// NewFtpController 创建FTP用户控制器实例
func NewFtpController(db *gorm.DB) *FtpController {
	return &FtpController{db: db}
}

func (fc *FtpController) writeAuditLog(c *gin.Context, content string) {
	userID, err := utils.GetCurrentUID(c)
	if err != nil {
		return
	}
	_ = models.CreateLogAdmin(fc.db, userID, content)
}

// CreateUser 创建FTP用户
func (fc *FtpController) CreateUser(c *gin.Context) {
	type CreateUserRequest struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		RootDir  string `json:"root" binding:"required"`
	}

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var ftpUser *models.FTPUser
	result, err := ftpUser.CreateUser(fc.db, req.Username, req.Password, req.RootDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "创建了FTP用户: "+req.Username)

	c.JSON(http.StatusOK, result)
}

// DeleteUser 删除FTP用户
func (fc *FtpController) DeleteUser(c *gin.Context) {
	name := c.Param("name")

	ftpUser := &models.FTPUser{}
	if err := ftpUser.DeleteUser(fc.db, name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "删除了FTP用户: "+name)

	c.JSON(http.StatusOK, gin.H{})
}

// UpdateUser 更新用户信息
func (fc *FtpController) UpdateUser(c *gin.Context) {
	type CreateUserRequest struct {
		Username    string `json:"username" binding:"required"`
		RootDir     string `json:"root" binding:"required"`
		IsUpload    *bool  `json:"is_upload" binding:"required"`
		IsDownload  *bool  `json:"is_download" binding:"required"`
		IsDelete    *bool  `json:"is_delete" binding:"required"`
	}

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := &models.FTPUser{
		Username:     req.Username,
		RootDir:      req.RootDir,
		UploadPerm:   *req.IsUpload,
		DownloadPerm: *req.IsDownload,
		DeletePerm:   *req.IsDelete,
	}

	ftpUser := &models.FTPUser{}
	if err := ftpUser.UpdateUser(fc.db, user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "更新了FTP用户: "+req.Username)

	c.JSON(http.StatusOK, gin.H{})
}

// UpdatePassword 更新用户密码
func (fc *FtpController) UpdatePassword(c *gin.Context) {
	type CreateUserRequest struct {
		Name     string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ftpUser := &models.FTPUser{}
	if err := ftpUser.UpdatePassword(fc.db, req.Name, req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "修改了FTP用户密码: "+req.Name)

	c.JSON(http.StatusOK, gin.H{})
}

// GetUser 获取用户信息
func (fc *FtpController) GetUser(c *gin.Context) {
	name := c.Param("name")

	var ftpUser *models.FTPUser
	result, err := ftpUser.GetUser(fc.db, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if err.Error() != "EOF" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	var ftpUser *models.FTPUser
	result, err := ftpUser.ListUsers(fc.db, offset, limit, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Authenticate 验证用户密码
func (fc *FtpController) Authenticate(c *gin.Context) {
	type CreateUserRequest struct {
		Name     string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var ftpUser *models.FTPUser
	result, err := ftpUser.Authenticate(fc.db, req.Name, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "同步失败: " + err.Error()})
		return
	}

	fc.writeAuditLog(c, "同步了FTP用户")

	c.JSON(http.StatusOK, gin.H{})
}

package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

// validatePasswordStrength 校验密码强度
func validatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("密码长度不能少于8个字符")
	}

	var hasLetter, hasDigit bool
	for _, c := range password {
		switch {
		case (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'):
			hasLetter = true
		case c >= '0' && c <= '9':
			hasDigit = true
		}
	}

	if !hasLetter {
		return errors.New("密码必须包含至少一个字母")
	}
	if !hasDigit {
		return errors.New("密码必须包含至少一个数字")
	}

	return nil
}

// validateRootDir 校验FTP根目录路径
func validateRootDir(rootDir string) error {
	cleaned := filepath.Clean(rootDir)
	if !filepath.IsAbs(cleaned) {
		return errors.New("根目录必须为绝对路径")
	}
	if cleaned == "/" {
		return errors.New("根目录不能为系统根目录 /")
	}
	return nil
}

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

	if err := utils.ValidateCreate(req.Username); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误: " + err.Error()})
		return
	}

	if err := validatePasswordStrength(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validateRootDir(req.RootDir); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := (&models.FTPUser{}).CreateUser(fc.db, req.Username, req.Password, filepath.Clean(req.RootDir))
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusConflict, gin.H{"error": "用户名已存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "创建了FTP用户: "+req.Username)

	c.JSON(http.StatusOK, result)
}

// DeleteUser 删除FTP用户
func (fc *FtpController) DeleteUser(c *gin.Context) {
	name := c.Param("name")
	if err := utils.ValidateCreate(name); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误"})
		return
	}

	if err := (&models.FTPUser{}).DeleteUser(fc.db, name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除用户失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "删除了FTP用户: "+name)

	c.JSON(http.StatusOK, gin.H{})
}

// BatchDeleteUsers 批量删除FTP用户
func (fc *FtpController) BatchDeleteUsers(c *gin.Context) {
	type Request struct {
		Usernames []string `json:"usernames" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if len(req.Usernames) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "单次批量操作不能超过100个用户"})
		return
	}

	for _, name := range req.Usernames {
		if err := utils.ValidateCreate(name); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误: " + name})
			return
		}
	}

	count, err := (&models.FTPUser{}).DeleteUsers(fc.db, req.Usernames)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量删除失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "批量删除了FTP用户: "+strconv.FormatInt(count, 10)+"个")

	c.JSON(http.StatusOK, gin.H{"deleted": count})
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

	if err := utils.ValidateCreate(req.Username); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误"})
		return
	}

	if err := validateRootDir(req.RootDir); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := &models.FTPUser{
		Username:     req.Username,
		RootDir:      filepath.Clean(req.RootDir),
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

	if err := utils.ValidateCreate(req.Username); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误"})
		return
	}

	if err := validatePasswordStrength(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := (&models.FTPUser{}).UpdatePassword(fc.db, req.Username, req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "修改密码失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "修改了FTP用户密码: "+req.Username)

	c.JSON(http.StatusOK, gin.H{})
}

// SetEnabled 启用/禁用FTP用户
func (fc *FtpController) SetEnabled(c *gin.Context) {
	type Request struct {
		Username string `json:"username" binding:"required"`
		Enabled  *bool  `json:"enabled" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if err := utils.ValidateCreate(req.Username); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误"})
		return
	}

	if err := (&models.FTPUser{}).SetEnabled(fc.db, req.Username, *req.Enabled); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "设置用户状态失败"})
		return
	}

	status := "禁用"
	if *req.Enabled {
		status = "启用"
	}
	utils.WriteAuditLog(fc.db, c, status+"了FTP用户: "+req.Username)

	c.JSON(http.StatusOK, gin.H{})
}

// SetMaxRate 设置用户带宽限制
func (fc *FtpController) SetMaxRate(c *gin.Context) {
	type Request struct {
		Username string `json:"username" binding:"required"`
		MaxRate  *int64 `json:"max_rate" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if err := utils.ValidateCreate(req.Username); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误"})
		return
	}

	if *req.MaxRate < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "带宽限制不能为负数"})
		return
	}
	if *req.MaxRate > 10*1024*1024 { // 上限 10 GB/s
		c.JSON(http.StatusBadRequest, gin.H{"error": "带宽限制不能超过10 GB/s"})
		return
	}

	if err := (&models.FTPUser{}).SetMaxRate(fc.db, req.Username, *req.MaxRate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "设置带宽限制失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "设置了FTP用户 "+req.Username+" 带宽限制为 "+strconv.FormatInt(*req.MaxRate, 10)+" KB/s")

	c.JSON(http.StatusOK, gin.H{})
}

// BatchSetEnabled 批量设置启用/禁用
func (fc *FtpController) BatchSetEnabled(c *gin.Context) {
	type Request struct {
		Usernames []string `json:"usernames" binding:"required"`
		Enabled   *bool    `json:"enabled" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if len(req.Usernames) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "单次批量操作不能超过100个用户"})
		return
	}

	for _, name := range req.Usernames {
		if err := utils.ValidateCreate(name); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误: " + name})
			return
		}
	}

	count, err := (&models.FTPUser{}).BatchSetEnabled(fc.db, req.Usernames, *req.Enabled)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量设置状态失败"})
		return
	}

	status := "禁用"
	if *req.Enabled {
		status = "启用"
	}
	utils.WriteAuditLog(fc.db, c, "批量"+status+"了 "+strconv.FormatInt(count, 10)+" 个FTP用户")

	c.JSON(http.StatusOK, gin.H{"updated": count})
}

// BatchSetPermissions 批量设置权限
func (fc *FtpController) BatchSetPermissions(c *gin.Context) {
	type Request struct {
		Usernames  []string `json:"usernames" binding:"required"`
		Upload     *bool    `json:"upload" binding:"required"`
		Download   *bool    `json:"download" binding:"required"`
		Delete     *bool    `json:"delete" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if len(req.Usernames) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "单次批量操作不能超过100个用户"})
		return
	}

	for _, name := range req.Usernames {
		if err := utils.ValidateCreate(name); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误: " + name})
			return
		}
	}

	count, err := (&models.FTPUser{}).BatchSetPermissions(fc.db, req.Usernames, *req.Upload, *req.Download, *req.Delete)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量设置权限失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "批量设置了 "+strconv.FormatInt(count, 10)+" 个FTP用户的权限")

	c.JSON(http.StatusOK, gin.H{"updated": count})
}

// GetUser 获取用户信息
func (fc *FtpController) GetUser(c *gin.Context) {
	name := c.Param("name")
	if err := utils.ValidateCreate(name); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式错误"})
		return
	}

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
	if offset < 0 {
		offset = 0
	}

	limitStr := c.Query("limit")
	if limitStr == "" {
		limitStr = "100"
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的limit（必须为数字）"})
		return
	}
	if limit < 1 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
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
		// 不区分用户不存在和系统错误，防止用户枚举
		utils.WriteAuditLog(fc.db, c, fmt.Sprintf("FTP用户认证失败: %s", req.Username))
		c.JSON(http.StatusOK, gin.H{"result": false})
		return
	}

	if result {
		utils.WriteAuditLog(fc.db, c, "FTP用户认证成功: "+req.Username)
	} else {
		utils.WriteAuditLog(fc.db, c, "FTP用户认证失败: "+req.Username+" (密码错误或已禁用)")
	}

	c.JSON(http.StatusOK, gin.H{"result": result})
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

// GetActiveConnections 获取FTP活跃连接
func (fc *FtpController) GetActiveConnections(c *gin.Context) {
	connections, err := models.GetActiveConnections()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取活跃连接失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"connections": connections,
		"count":       len(connections),
	})
}

// GetTransferLogs 获取FTP传输日志
func (fc *FtpController) GetTransferLogs(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "100")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的limit（必须为数字）"})
		return
	}
	if limit < 1 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}

	offsetStr := c.DefaultQuery("offset", "0")
	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的offset（必须为数字）"})
		return
	}
	if offset < 0 {
		offset = 0
	}

	username := c.Query("username")

	logs, err := models.GetTransferLogs(limit, offset, username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取传输日志失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":  logs,
		"count": len(logs),
	})
}

// GetTransferLogStats 获取传输日志统计
func (fc *FtpController) GetTransferLogStats(c *gin.Context) {
	stats, err := models.GetTransferLogStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取传输统计失败"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// ReadVsftpdConfig 读取vsftpd配置
func (fc *FtpController) ReadVsftpdConfig(c *gin.Context) {
	content, err := models.ReadVsftpdConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取配置失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"content": content})
}

// WriteVsftpdConfig 写入vsftpd配置
func (fc *FtpController) WriteVsftpdConfig(c *gin.Context) {
	type Request struct {
		Content string `json:"content" binding:"required"`
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if err := models.WriteVsftpdConfig(req.Content); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存配置失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "修改了vsftpd配置文件")

	c.JSON(http.StatusOK, gin.H{})
}

// RestartVsftpd 重启vsftpd服务
func (fc *FtpController) RestartVsftpd(c *gin.Context) {
	if err := models.RestartVsftpd(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重启服务失败"})
		return
	}

	utils.WriteAuditLog(fc.db, c, "重启了vsftpd服务")

	c.JSON(http.StatusOK, gin.H{})
}

// GetUserDiskUsage 获取用户磁盘使用情况
func (fc *FtpController) GetUserDiskUsage(c *gin.Context) {
	usages, err := models.GetUserDiskUsage(fc.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取磁盘使用情况失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"usages": usages,
	})
}

package controllers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

const maxLimit = 100

// DatabaseController 数据库控制器
type DatabaseController struct {
	db          *gorm.DB
	backupLocks sync.Map
}

// NewDatabaseController 创建数据库控制器实例
func NewDatabaseController(db *gorm.DB) *DatabaseController {
	return &DatabaseController{db: db}
}

// parseIDParam 从URL路径参数中解析正整数ID
func parseIDParam(c *gin.Context, param string) (uint, bool) {
	idStr := c.Param(param)
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID（必须为数字）"})
		return 0, false
	}
	if idInt <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return 0, false
	}
	return uint(idInt), true
}

// GetDatabaseList 获取数据库凭证列表
func (uc *DatabaseController) GetDatabaseList(c *gin.Context) {
	offsetStr := c.DefaultQuery("offset", "0")
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的offset（必须为非负整数）"})
		return
	}

	limitStr := c.DefaultQuery("limit", "15")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的limit（必须为非负整数）"})
		return
	}

	if limit > maxLimit {
		limit = maxLimit
	}

	nameFilter := c.Query("name")
	typeFilter := c.Query("type")

	credentialModel := models.NewDBCredentialModel(uc.db)
	result, err := credentialModel.List(offset, limit, nameFilter, typeFilter)
	if err != nil {
		log.Printf("获取数据库凭证列表失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取数据库凭证列表失败"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetDatabaseByID 根据ID获取数据库凭证
func (uc *DatabaseController) GetDatabaseByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	credentialModel := models.NewDBCredentialModel(uc.db)
	credential, err := credentialModel.GetByID(id)
	if err != nil {
		if errors.Is(err, models.ErrCredentialNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "数据库凭证不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询凭证失败"})
		return
	}

	c.JSON(http.StatusOK, models.ConvertToView(credential))
}

// Create 创建数据库凭证
func (uc *DatabaseController) Create(c *gin.Context) {
	type CreateDatabaseRequest struct {
		Name     string `json:"name" binding:"required,max=100"`
		Type     string `json:"type" binding:"required"`
		Host     string `json:"host" binding:"max=255"`
		Port     int    `json:"port"`
		Username string `json:"username" binding:"max=128"`
		Password string `json:"password" binding:"max=1024"`
		DBName   string `json:"dbname" binding:"max=255"`
		SSLMode  string `json:"sslmode" binding:"max=32"`
		Charset  string `json:"charset" binding:"max=32"`
		Remark   string `json:"remark" binding:"max=500"`
	}

	var req CreateDatabaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数校验失败"})
		return
	}

	dbType := models.DatabaseType(req.Type)
	if err := dbType.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if dbType != models.SQLite && dbType != models.Redis {
		if req.Host == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Host不能为空"})
			return
		}
		if req.DBName == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "数据库名称不能为空"})
			return
		}
	}

	port := req.Port
	if port == 0 {
		port = dbType.DefaultPort()
	}
	if port < 0 || port > 65535 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "端口号必须在0-65535之间"})
		return
	}

	if dbType == models.MySQL {
		if err := models.ValidateMySQLCharset(req.Charset); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	if dbType == models.PostgreSQL {
		if err := models.ValidatePostgresSSLMode(req.SSLMode); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	config := models.DBConfig{
		Host:     req.Host,
		Port:     port,
		Username: req.Username,
		Password: req.Password,
		DBName:   req.DBName,
		SSLMode:  req.SSLMode,
		Charset:  req.Charset,
	}

	credential := &models.DBCredential{
		Name:   req.Name,
		Type:   dbType,
		Config: config,
		Remark: req.Remark,
	}

	credentialModel := models.NewDBCredentialModel(uc.db)
	if err := credentialModel.Create(credential); err != nil {
		log.Printf("创建数据库凭证失败: %v", err)
		status := http.StatusInternalServerError
		if errors.Is(err, models.ErrCredentialNameExists) {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, fmt.Sprintf("创建数据库凭证: %s (类型: %s, 地址: %s:%d)", req.Name, dbType, req.Host, port))

	c.JSON(http.StatusOK, models.ConvertToView(credential))
}

// Update 更新数据库凭证
func (uc *DatabaseController) Update(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	type UpdateDatabaseRequest struct {
		Name     *string `json:"name" binding:"max=100"`
		Type     *string `json:"type"`
		Host     *string `json:"host" binding:"max=255"`
		Port     *int    `json:"port"`
		Username *string `json:"username" binding:"max=128"`
		Password *string `json:"password" binding:"max=1024"`
		DBName   *string `json:"dbname" binding:"max=255"`
		SSLMode  *string `json:"sslmode" binding:"max=32"`
		Charset  *string `json:"charset" binding:"max=32"`
		Remark   *string `json:"remark" binding:"max=500"`
	}

	var req UpdateDatabaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误"})
		return
	}

	credentialModel := models.NewDBCredentialModel(uc.db)
	credential, err := credentialModel.GetByID(id)
	if err != nil {
		if errors.Is(err, models.ErrCredentialNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "凭证不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询凭证失败"})
		return
	}

	if req.Name != nil {
		credential.Name = *req.Name
	}
	if req.Type != nil {
		newType := models.DatabaseType(*req.Type)
		if err := newType.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的数据库类型"})
			return
		}
		credential.Type = newType
		if newType != models.SQLite && newType != models.Redis && credential.Config.Host == "" && req.Host == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "切换到该类型后Host不能为空"})
			return
		}
		if newType != models.SQLite && newType != models.Redis && credential.Config.DBName == "" && req.DBName == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "切换到该类型后数据库名称不能为空"})
			return
		}
	}
	if req.Host != nil {
		credential.Config.Host = *req.Host
	}
	if req.Port != nil {
		if *req.Port < 0 || *req.Port > 65535 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "端口号必须在0-65535之间"})
			return
		}
		credential.Config.Port = *req.Port
	}
	if req.Username != nil {
		credential.Config.Username = *req.Username
	}
	if req.Password != nil && *req.Password != "" && *req.Password != "***" {
		credential.Config.Password = *req.Password
	}
	if req.DBName != nil {
		credential.Config.DBName = *req.DBName
	}
	if req.SSLMode != nil {
		if credential.Type == models.PostgreSQL {
			if err := models.ValidatePostgresSSLMode(*req.SSLMode); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
		}
		credential.Config.SSLMode = *req.SSLMode
	}
	if req.Charset != nil {
		if credential.Type == models.MySQL {
			if err := models.ValidateMySQLCharset(*req.Charset); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
		}
		credential.Config.Charset = *req.Charset
	}
	if req.Remark != nil {
		credential.Remark = *req.Remark
	}

	if err := credentialModel.Update(credential); err != nil {
		log.Printf("更新数据库凭证失败: %v", err)
		status := http.StatusInternalServerError
		if errors.Is(err, models.ErrCredentialNameExists) {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, fmt.Sprintf("更新数据库凭证: %s (ID: %d)", credential.Name, id))

	c.JSON(http.StatusOK, models.ConvertToView(credential))
}

// Delete 删除数据库凭证
func (uc *DatabaseController) Delete(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	credentialModel := models.NewDBCredentialModel(uc.db)
	credential, err := credentialModel.GetByID(id)
	if err != nil {
		if errors.Is(err, models.ErrCredentialNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "数据库凭证不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询凭证失败"})
		return
	}

	credName := credential.Name
	if err := credentialModel.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库凭证删除失败"})
		return
	}

	utils.WriteAuditLog(uc.db, c, fmt.Sprintf("删除数据库凭证: %s (ID: %d)", credName, id))

	c.JSON(http.StatusOK, gin.H{"message": "删除成功", "id": id})
}

// TestConnection 测试已保存的数据库连接
func (uc *DatabaseController) TestConnection(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	credentialModel := models.NewDBCredentialModel(uc.db)
	credential, err := credentialModel.GetByID(id)
	if err != nil {
		if errors.Is(err, models.ErrCredentialNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "数据库凭证不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询凭证失败"})
		return
	}

	now := time.Now()
	credential.LastTestAt = &now

	if _, err := credential.TestConnection(); err != nil {
		credential.LastTestStatus = "failed"
		if updateErr := credentialModel.Update(credential); updateErr != nil {
			log.Printf("警告: 保存连接测试失败状态失败 (id=%d): %v", id, updateErr)
		}
		log.Printf("连接测试失败 (id=%d, type=%s): %v", id, credential.Type, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败，请检查配置"})
		return
	}

	credential.LastTestStatus = "success"
	if err := credentialModel.Update(credential); err != nil {
		log.Printf("警告: 保存连接测试状态失败 (id=%d): %v", id, err)
	}

	utils.WriteAuditLog(uc.db, c, fmt.Sprintf("测试数据库连接: %s (ID: %d, 类型: %s)", credential.Name, id, credential.Type))

	c.JSON(http.StatusOK, gin.H{"message": "连接成功", "status": credential.LastTestStatus})
}

// TestConnectionParams 测试数据库连接参数（无需保存凭证）
func (uc *DatabaseController) TestConnectionParams(c *gin.Context) {
	type TestConnectionRequest struct {
		Type     string `json:"type" binding:"required"`
		Host     string `json:"host" binding:"max=255"`
		Port     int    `json:"port"`
		Username string `json:"username" binding:"max=128"`
		Password string `json:"password" binding:"max=1024"`
		DBName   string `json:"dbname" binding:"max=255"`
		SSLMode  string `json:"sslmode" binding:"max=32"`
		Charset  string `json:"charset" binding:"max=32"`
	}

	var req TestConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数校验失败"})
		return
	}

	dbType := models.DatabaseType(req.Type)
	if err := dbType.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if dbType != models.SQLite && dbType != models.Redis {
		if req.Host == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Host不能为空"})
			return
		}
		if req.DBName == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "数据库名称不能为空"})
			return
		}
	}

	port := req.Port
	if port == 0 {
		port = dbType.DefaultPort()
	}
	if port < 0 || port > 65535 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "端口号必须在0-65535之间"})
		return
	}

	tempCredential := &models.DBCredential{
		Type: dbType,
		Config: models.DBConfig{
			Host:     req.Host,
			Port:     port,
			Username: req.Username,
			Password: req.Password,
			DBName:   req.DBName,
			SSLMode:  req.SSLMode,
			Charset:  req.Charset,
		},
	}

	if _, err := tempCredential.TestConnection(); err != nil {
		log.Printf("连接测试失败 (type=%s): %v", dbType, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败，请检查配置"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "连接成功"})
}

// BatchOperation 批量操作数据库凭证
func (uc *DatabaseController) BatchOperation(c *gin.Context) {
	type batchDBRequest struct {
		Action string `json:"action" binding:"required"`
		IDs    []uint `json:"ids" binding:"required"`
	}

	var req batchDBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要操作的凭证"})
		return
	}

	if len(req.IDs) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "单次最多操作100个凭证"})
		return
	}

	if req.Action != "delete" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的操作"})
		return
	}

	var failed []string
	var processed []string

	err := uc.db.Transaction(func(tx *gorm.DB) error {
		txModel := models.NewDBCredentialModel(tx)
		for _, id := range req.IDs {
			credential, err := txModel.GetByID(id)
			if err != nil {
				failed = append(failed, fmt.Sprintf("ID:%d(不存在)", id))
				return err // 触发回滚
			}
			if err := txModel.Delete(id); err != nil {
				failed = append(failed, credential.Name)
				return err // 触发回滚
			}
			processed = append(processed, credential.Name)
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量删除失败，已回滚", "failed": failed})
		return
	}

	utils.WriteAuditLog(uc.db, c, "批量删除数据库凭证: "+strings.Join(processed, ", "))

	c.JSON(http.StatusOK, gin.H{"message": "操作成功", "processed": processed})
}

// Backup 备份数据库
func (uc *DatabaseController) Backup(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	key := strconv.FormatUint(uint64(id), 10)
	mu, loaded := uc.backupLocks.Load(key)
	if !loaded {
		mu, _ = uc.backupLocks.LoadOrStore(key, &sync.Mutex{})
	}
	lock, ok := mu.(*sync.Mutex)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "内部错误"})
		return
	}
	if !lock.TryLock() {
		c.JSON(http.StatusConflict, gin.H{"error": "该凭证正在备份中，请稍后再试"})
		return
	}
	defer func() {
		lock.Unlock()
	}()

	credentialModel := models.NewDBCredentialModel(uc.db)
	credential, err := credentialModel.GetByID(id)
	if err != nil {
		if errors.Is(err, models.ErrCredentialNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "数据库凭证不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询凭证失败"})
		return
	}

	filePath, fileName, err := credential.Backup(os.TempDir())
	if err != nil {
		log.Printf("备份失败 (id=%d, name=%s): %v", id, credential.Name, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "备份失败"})
		return
	}
	defer os.Remove(filePath)

	utils.WriteAuditLog(uc.db, c, fmt.Sprintf("备份数据库: %s (ID: %d, 类型: %s)", credential.Name, id, credential.Type))

	safeName := strings.Map(func(r rune) rune {
		if r >= 32 && r < 127 && r != '"' && r != '\\' && r != ';' {
			return r
		}
		return -1
	}, fileName)
	if safeName == "" {
		safeName = "backup"
	}
	encodedName := url.PathEscape(safeName)
	c.Header("Content-Disposition", "attachment; filename=\""+safeName+"\"; filename*=UTF-8''"+encodedName)
	c.File(filePath)
}

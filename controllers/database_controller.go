package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

const maxLimit = 100

// DatabaseController 数据库控制器
type DatabaseController struct {
	db *gorm.DB
}

// NewDatabaseController 创建数据库控制器实例
func NewDatabaseController(db *gorm.DB) *DatabaseController {
	return &DatabaseController{db: db}
}

func (uc *DatabaseController) writeAuditLog(c *gin.Context, content string) {
	userID, err := utils.GetCurrentUID(c)
	if err != nil {
		return
	}
	_ = models.CreateLogAdmin(uc.db, userID, content)
}

// GetDatabaseList 获取数据库凭证列表
func (uc *DatabaseController) GetDatabaseList(c *gin.Context) {
	offsetStr := c.DefaultQuery("offset", "0")
	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的offset（必须为数字）"})
		return
	}

	limitStr := c.DefaultQuery("limit", "30")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的limit（必须为数字）"})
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取数据库凭证列表失败"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetDatabaseByID 根据ID获取数据库凭证
func (uc *DatabaseController) GetDatabaseByID(c *gin.Context) {
	idStr := c.Param("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的数据库凭证ID（必须为数字）"})
		return
	}

	id := uint(idInt)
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

	c.JSON(http.StatusOK, gin.H{
		"id":     credential.ID,
		"name":   credential.Name,
		"type":   credential.Type,
		"config": credential.Config,
	})
}

// Create 创建数据库凭证
func (uc *DatabaseController) Create(c *gin.Context) {
	type CreateDatabaseRequest struct {
		Name     string `json:"name" binding:"required"`
		Type     string `json:"type" binding:"required"`
		Host     string `json:"host"`
		Port     int    `json:"port"`
		Username string `json:"username"`
		Password string `json:"password"`
		DBName   string `json:"dbname" binding:"required"`
		SSLMode  string `json:"sslmode"`
		Charset  string `json:"charset"`
	}

	var req CreateDatabaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数校验失败：" + err.Error()})
		return
	}

	dbType := models.DatabaseType(req.Type)
	if err := dbType.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 按数据库类型做条件校验
	if dbType != models.SQLite && req.Host == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Host不能为空"})
		return
	}

	port := req.Port
	if port == 0 {
		port = dbType.DefaultPort()
	}
	if port < 0 || port > 65535 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "端口号必须在0-65535之间"})
		return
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
	}

	credentialModel := models.NewDBCredentialModel(uc.db)
	if err := credentialModel.Create(credential); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建数据库凭证失败：" + err.Error()})
		return
	}

	uc.writeAuditLog(c, "创建了数据库凭证: "+req.Name)

	c.JSON(http.StatusOK, gin.H{
		"id":     credential.ID,
		"name":   credential.Name,
		"type":   credential.Type,
		"config": credential.Config,
	})
}

// Update 更新数据库凭证
func (uc *DatabaseController) Update(c *gin.Context) {
	idStr := c.Param("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的凭证ID（必须为数字）"})
		return
	}

	id := uint(idInt)

	type UpdateDatabaseRequest struct {
		Name     *string `json:"name"`
		Type     *string `json:"type"`
		Host     *string `json:"host"`
		Port     *int    `json:"port"`
		Username *string `json:"username"`
		Password *string `json:"password"`
		DBName   *string `json:"dbname"`
		SSLMode  *string `json:"sslmode"`
		Charset  *string `json:"charset"`
	}

	var req UpdateDatabaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误：" + err.Error()})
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
		credential.Type = models.DatabaseType(*req.Type)
		if err := credential.Type.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的数据库类型"})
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
	if req.Password != nil {
		credential.Config.Password = *req.Password
	}
	if req.DBName != nil {
		credential.Config.DBName = *req.DBName
	}
	if req.SSLMode != nil {
		credential.Config.SSLMode = *req.SSLMode
	}
	if req.Charset != nil {
		credential.Config.Charset = *req.Charset
	}

	if err := credentialModel.Update(credential); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败：" + err.Error()})
		return
	}

	uc.writeAuditLog(c, "更新了数据库凭证: "+strconv.Itoa(int(id)))

	c.JSON(http.StatusOK, gin.H{})
}

// Delete 删除数据库凭证
func (uc *DatabaseController) Delete(c *gin.Context) {
	idStr := c.Param("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的数据库凭证ID（必须为数字）"})
		return
	}

	id := uint(idInt)
	credentialModel := models.NewDBCredentialModel(uc.db)

	if _, err := credentialModel.GetByID(id); err != nil {
		if errors.Is(err, models.ErrCredentialNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "数据库凭证不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询凭证失败"})
		return
	}

	if err := credentialModel.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库凭证删除失败"})
		return
	}

	uc.writeAuditLog(c, "删除了数据库凭证: "+strconv.Itoa(int(id)))

	c.JSON(http.StatusOK, gin.H{})
}

// TestConnection 测试数据库连接
func (uc *DatabaseController) TestConnection(c *gin.Context) {
	idStr := c.Param("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的数据库凭证ID（必须为数字）"})
		return
	}

	id := uint(idInt)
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

	if _, err := credential.TestConnection(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}

	uc.writeAuditLog(c, "测试了数据库连接: "+strconv.Itoa(int(id)))

	c.JSON(http.StatusOK, gin.H{})
}

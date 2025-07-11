package controllers

import (
    "net/http"
    "strconv"
    "errors"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    "github.com/nabin13862715183/cloudsx/models"
)

// DatabaseController 数据库控制器
type DatabaseController struct {
    db *gorm.DB
}

// NewDatabaseController 创建数据库控制器实例
func NewDatabaseController(db *gorm.DB) *DatabaseController {
    return &DatabaseController{db: db}
}

// GetDatabaseList 获取数据库凭证列表
func (uc *DatabaseController) GetDatabaseList(c *gin.Context) {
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

	credentialModel := models.NewDBCredentialModel(uc.db)
	result, err := credentialModel.List(offset, limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取数据库凭证列表失败"})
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
	queryDatabase, err := credentialModel.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "对应数据库凭证不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":	queryDatabase.ID,
		"name":	queryDatabase.Name,
		"type": queryDatabase.Type,
		"config": queryDatabase.Config,
	})
}

// Create 创建数据库凭证
func (uc *DatabaseController) Create(c *gin.Context) {
	type CreateDatabaseRequest struct {
		Name     string `json:"name" binding:"required"` // 凭证名称（必填）
		Type     string `json:"type" binding:"required"` // 数据库类型（必填）
		Host     string `json:"host" binding:"required"` // 主机地址（必填）
		Port     int    `json:"port"` // 端口
		Username string `json:"username"` // 用户名
		Password string `json:"password"`                  // 密码
		DBName   string `json:"dbname" binding:"required"` // 数据库名（必填）
		SSLMode  string `json:"sslmode"`                   // PostgreSQL专用（可选）
		Charset  string `json:"charset"`                   // MySQL专用（可选）
	}

	var req CreateDatabaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数校验失败：" + err.Error()})
		return
	}

	dbType := models.DatabaseType(req.Type)
	if err := dbType.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}) // 检查数据库类型
		return
	}

	config := models.DBConfig{
		Host:     req.Host,
		Port:     req.Port,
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

	c.JSON(http.StatusOK, gin.H{
		"id": credential.ID,
		"name": credential.Name,
		"type": credential.Type,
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
		c.JSON(http.StatusNotFound, gin.H{"error": "凭证不存在"})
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
        if errors.Is(err, gorm.ErrRecordNotFound) {
            c.JSON(http.StatusNotFound, gin.H{"error": "数据库凭证不存在"})
            return
        }
        
        c.JSON(http.StatusInternalServerError, gin.H{"error": "查询凭证失败"})
        return
    }

	if err := credentialModel.Delete(id); err != nil {
        // log.Printf("删除数据库凭证失败 (ID=%d): %v", id, err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库凭证删除失败"})
        return
    }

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

	if _, err := credentialModel.GetByID(id); err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            c.JSON(http.StatusNotFound, gin.H{"error": "数据库凭证不存在"})
            return
        }
        
        c.JSON(http.StatusInternalServerError, gin.H{"error": "查询凭证失败"})
        return
    }

	_, err = credentialModel.TestConnectionByID(id)
	if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
        return
    }

	c.JSON(http.StatusOK, gin.H{})
}
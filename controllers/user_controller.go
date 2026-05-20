package controllers

import (
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    "github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

// UserController 用户控制器
type UserController struct {
    db *gorm.DB
}

// NewUserController 创建用户控制器实例
func NewUserController(db *gorm.DB) *UserController {
    return &UserController{db: db}
}

// CreateUserRequest 创建用户请求结构
type CreateUserRequest struct {
    Name     string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required,min=6"`
}

// CreateUser 创建用户
func (uc *UserController) CreateUser(c *gin.Context) {
    var req CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 检查用户名是否已存在
    var existingUser models.User
    if err := uc.db.Where("name = ?", req.Name).First(&existingUser).Error; err == nil {
        c.JSON(http.StatusConflict, gin.H{"error": "此用户名已存在"})
        return
    } else if err != gorm.ErrRecordNotFound {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库错误"})
        return
    }

	var user models.User
	createdUser, err := user.CreateOrUpdateUser(uc.db, 0, req.Name, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败：" + err.Error()})
		return
	}

	var log models.LogAdmin
	userID, err := utils.GetCurrentUID(c)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

	if err := log.CreateLogAdmin(uc.db, userID, "创建了用户：" + createdUser.Name); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "创建日志失败: " + err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
		"id":	createdUser.ID,
		"name":	createdUser.Name,
	})
}

// UpdateUserRequest 更新用户请求结构
type UpdateUserRequest struct {
    Password string `json:"password" binding:"required,min=6"`
}

// UpdateUser 更新用户
func (uc *UserController) UpdateUser(c *gin.Context) {
    idStr := c.Param("id")
	idInt, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID（必须为数字）"})
        return
    }

	id := uint(idInt)

    var user models.User
	queryUser, err := user.GetUserByID(uc.db, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "对应用户不存在"})
		return
	}
    
    var req UpdateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

	createdUser, err := user.CreateOrUpdateUser(uc.db, id, queryUser.Name, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户失败：" + err.Error()})
		return
	}

	var log models.LogAdmin
	userID, err := utils.GetCurrentUID(c)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }
	
	if err := log.CreateLogAdmin(uc.db, userID, "更新了用户：" + createdUser.Name + "的密码"); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "创建日志失败: " + err.Error()})
        return
    }

	c.JSON(http.StatusOK, gin.H{
		"id":	createdUser.ID,
		"name":	createdUser.Name,
	})
}

// DeleteUser 删除用户
func (uc *UserController) DeleteUser(c *gin.Context) {
    idStr := c.Param("id")
	idInt, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID（必须为数字）"})
        return
    }

	id := uint(idInt)

    var user models.User
	queryUser, err := user.GetUserByID(uc.db, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "对应用户不存在"})
		return
	}

	if err := user.DeleteUserByID(uc.db, id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "删除用户失败: " + err.Error()})
        return
    }

	var log models.LogAdmin
	userID, err := utils.GetCurrentUID(c)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

	if err := log.CreateLogAdmin(uc.db, userID, "删除了用户：" + queryUser.Name); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "创建日志失败: " + err.Error()})
        return
    }

	c.JSON(http.StatusOK, gin.H{})
}    

// LogoutUser 用户登出
func (uc *UserController) LogoutUser(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供认证 Token"})
		c.Abort()
		return
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if !(len(parts) == 2 && parts[0] == "Bearer") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token 格式错误"})
		c.Abort()
		return
	}
	tokenString := parts[1]

	if err := models.LogoutUser(tokenString); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "退出登录失败: " + err.Error()})
        return
    }

	var log models.LogAdmin
	userID, err := utils.GetCurrentUID(c)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

	if err := log.CreateLogAdmin(uc.db, userID, "退出了登录"); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "创建日志失败: " + err.Error()})
        return
    }

	c.JSON(http.StatusOK, gin.H{})
}

// GetUser 获取单个用户
func (uc *UserController) GetUser(c *gin.Context) {
    idStr := c.Param("id")
	idInt, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID（必须为数字）"})
        return
    }

	id := uint(idInt)

	var user models.User
	queryUser, err := user.GetUserByID(uc.db, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "对应用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":	queryUser.ID,
		"name":	queryUser.Name,
	})
}

// GetCurrent 获取当前用户
func (uc *UserController) GetCurrent(c *gin.Context) {
    userID, err := utils.GetCurrentUID(c)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

	var user models.User
	queryUser, err := user.GetUserByID(uc.db, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "对应用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":	queryUser.ID,
		"name":	queryUser.Name,
	})
}

// ListUsers 获取用户列表
func (uc *UserController) ListUsers(c *gin.Context) {
	offsetStr := c.Query("offset")
	limitStr := c.Query("limit")
	name := c.Query("name")

	if offsetStr == "" {
		offsetStr = "0"
	}

	if limitStr == "" {
		limitStr = "30"
	}

	offset, err := strconv.Atoi(offsetStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的查询位置（必须为数字）"})
        return
    }

	limit, err := strconv.Atoi(limitStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的查询数量（必须为数字）"})
        return
    }

    result, err := models.GetUserList(uc.db, offset, limit, name)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
        return
    }

    formattedResult := struct {
        Total int           `json:"total"`
        List  []interface{} `json:"list"`
    }{
        Total: result.Total,
        List:  make([]interface{}, 0, len(result.List)),
    }

    for _, user := range result.List {
        formattedUser := map[string]interface{}{
            "id":         user.ID,
            "name":       user.Name,
            "created_at": user.CreatedAt.Format("2006-01-02 15:04:05"),
            "updated_at": user.UpdatedAt.Format("2006-01-02 15:04:05"),
        }
        formattedResult.List = append(formattedResult.List, formattedUser)
    }

    c.JSON(http.StatusOK, formattedResult)
}

// LoginUserByAccount 用户登录
func (uc *UserController) LoginUserByAccount(c *gin.Context) { 
	var req CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

	loginResp, err := models.LoginUserByAccount(uc.db, req.Name, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var log models.LogAdmin
	if err := log.CreateLogAdmin(uc.db, loginResp.UserID, "登录了系统"); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "创建日志失败: " + err.Error()})
        return
    }

	c.JSON(http.StatusOK, loginResp)
}






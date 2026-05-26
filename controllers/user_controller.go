package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

type UserController struct {
	db *gorm.DB
}

func NewUserController(db *gorm.DB) *UserController {
	return &UserController{db: db}
}

type CreateUserRequest struct {
	Name     string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
	Name     string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (uc *UserController) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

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
		c.JSON(http.StatusBadRequest, gin.H{"error": "创建用户失败：" + err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "创建了用户: "+createdUser.Name)

	c.JSON(http.StatusOK, gin.H{
		"id":   createdUser.ID,
		"name": createdUser.Name,
	})
}

type UpdateUserRequest struct {
	Name     string `json:"username"`
	Password string `json:"password" binding:"omitempty,min=8"`
	Unlock   bool   `json:"unlock"`
}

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
		c.JSON(http.StatusNotFound, gin.H{"error": "对应用户不存在"})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := queryUser.Name
	if req.Name != "" {
		if req.Name != queryUser.Name {
			var dupCount int64
			if err := uc.db.Model(&models.User{}).Where("name = ? AND id != ?", req.Name, id).Count(&dupCount).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "检查用户名失败"})
				return
			}
			if dupCount > 0 {
				c.JSON(http.StatusConflict, gin.H{"error": "此用户名已存在"})
				return
			}
		}
		name = req.Name
	}

	// 手动解锁
	if req.Unlock {
		uc.db.Model(&models.User{}).Where("id = ?", id).Updates(map[string]interface{}{
			"locked_until":    nil,
			"failed_attempts": 0,
		})
		utils.WriteAuditLog(uc.db, c, "解锁了管理员: "+queryUser.Name)
		if req.Password == "" && (req.Name == "" || req.Name == queryUser.Name) {
			c.JSON(http.StatusOK, gin.H{"id": queryUser.ID, "name": queryUser.Name})
			return
		}
	}

	if req.Password != "" {
		createdUser, err := user.CreateOrUpdateUser(uc.db, id, name, req.Password)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "更新用户失败：" + err.Error()})
			return
		}
		utils.WriteAuditLog(uc.db, c, "更新了用户: "+createdUser.Name)
		c.JSON(http.StatusOK, gin.H{
			"id":   createdUser.ID,
			"name": createdUser.Name,
		})
		return
	}

	if req.Name != "" && req.Name != queryUser.Name {
		uc.db.Model(&models.User{}).Where("id = ?", id).Updates(map[string]interface{}{
			"name":       name,
			"updated_at": time.Now(),
		})
		utils.WriteAuditLog(uc.db, c, "更新了用户名: "+queryUser.Name+" → "+name)
	}
	c.JSON(http.StatusOK, gin.H{
		"id":   queryUser.ID,
		"name": name,
	})
}

func (uc *UserController) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID（必须为数字）"})
		return
	}

	id := uint(idInt)

	currentUID, err := utils.GetCurrentUID(c)
	if err == nil && currentUID == id {
		c.JSON(http.StatusForbidden, gin.H{"error": "不允许删除自己的账户"})
		return
	}

	var user models.User
	queryUser, err := user.GetUserByID(uc.db, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "对应用户不存在"})
		return
	}

	// 防止删除最后一个管理员
	adminCount, err := models.GetActiveAdminCount(uc.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无法验证管理员数量"})
		return
	}
	if adminCount <= 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "不允许删除最后一个管理员账户"})
		return
	}

	if err := user.DeleteUserByID(uc.db, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除用户失败: " + err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "删除了用户: "+queryUser.Name)

	c.JSON(http.StatusOK, gin.H{})
}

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

	utils.WriteAuditLog(uc.db, c, "退出了登录")

	c.JSON(http.StatusOK, gin.H{})
}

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
		c.JSON(http.StatusNotFound, gin.H{"error": "对应用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":   queryUser.ID,
		"name": queryUser.Name,
	})
}

func (uc *UserController) GetCurrent(c *gin.Context) {
	userID, err := utils.GetCurrentUID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	queryUser, err := user.GetUserByID(uc.db, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "对应用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":   queryUser.ID,
		"name": queryUser.Name,
	})
}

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
			"locked":     user.LockedUntil != nil && time.Now().Before(*user.LockedUntil),
		}
		if user.LastLoginAt != nil {
			formattedUser["last_login_at"] = user.LastLoginAt.Format("2006-01-02 15:04:05")
		}
		if user.LastLoginIP != "" {
			formattedUser["last_login_ip"] = user.LastLoginIP
		}
		formattedResult.List = append(formattedResult.List, formattedUser)
	}

	c.JSON(http.StatusOK, formattedResult)
}

func (uc *UserController) LoginUserByAccount(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	loginResp, err := models.LoginUserByAccount(uc.db, req.Name, req.Password, c.ClientIP())
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "登录了系统")

	c.JSON(http.StatusOK, loginResp)
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

func (uc *UserController) ChangePassword(c *gin.Context) {
	userID, err := utils.GetCurrentUID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := models.ChangePassword(uc.db, userID, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "修改了自己的密码")
	c.JSON(http.StatusOK, gin.H{"message": "密码修改成功"})
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (uc *UserController) RefreshToken(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := models.RefreshAccessToken(uc.db, req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

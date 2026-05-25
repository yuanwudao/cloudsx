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

// protectedAccounts 受保护的系统账户，禁止通过 API 删除
var protectedAccounts = map[string]bool{
	"root": true, "admin": true, "administrator": true,
	"daemon": true, "bin": true, "sys": true,
	"nobody": true, "www": true, "nginx": true,
	"cloudsx": true,
}

// AccountController 系统账户控制器
type AccountController struct {
	db *gorm.DB
}

// NewAccountController 创建系统账户控制器实例
func NewAccountController(db *gorm.DB) *AccountController {
	return &AccountController{db: db}
}

// writeAuditLog 记录操作审计日志
func (ac *AccountController) writeAuditLog(c *gin.Context, content string) {
	userID, err := utils.GetCurrentUID(c)
	if err != nil {
		return
	}
	_ = models.CreateLogAdmin(ac.db, userID, content)
}

// CreateAccountRequest 创建系统用户请求
type CreateAccountRequest struct {
	Username    string `json:"username" binding:"required"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

// UpdateAccountRequest 修改系统用户请求
type UpdateAccountRequest struct {
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
	Locked      *bool  `json:"locked"` // 指针区分未传和传 false
}

// GetAccountList 获取系统用户列表（支持分页和搜索）
func (ac *AccountController) GetAccountList(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	search := c.Query("search")

	result, err := utils.GetAllUsers(offset, limit, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetCurrentAccount 获取当前运行进程的系统用户信息
func (ac *AccountController) GetCurrentAccount(c *gin.Context) {
	user, err := utils.GetCurrentSystemUser()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取当前系统用户信息失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// GetAccountByUsername 通过用户名获取用户详细信息
func (ac *AccountController) GetAccountByUsername(c *gin.Context) {
	username := c.Param("name")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名不能为空"})
		return
	}

	user, err := utils.GetUserByUsername(username)
	if err != nil {
		if strings.Contains(err.Error(), "不存在") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Create 创建新系统用户
func (ac *AccountController) Create(c *gin.Context) {
	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := utils.ValidateCreate(req.Username); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exists, err := utils.UserExists(req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查用户失败"})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "用户 " + req.Username + " 已存在"})
		return
	}

	password, err := utils.CreateUser(req.Username, req.DisplayName, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ac.writeAuditLog(c, "创建了系统用户: "+req.Username)

	resp := gin.H{"username": req.Username}
	if password != "" {
		resp["password"] = password
	}
	c.JSON(http.StatusOK, resp)
}

// Update 修改系统用户属性（全名、密码、锁定状态）
func (ac *AccountController) Update(c *gin.Context) {
	username := c.Param("name")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名不能为空"})
		return
	}

	exists, err := utils.UserExists(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查用户失败"})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户 " + username + " 不存在"})
		return
	}

	var req UpdateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	logParts := []string{"更新了系统用户: " + username}

	if req.DisplayName != "" {
		if err := utils.UpdateUserFullName(username, req.DisplayName); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		logParts = append(logParts, "全名→"+req.DisplayName)
	}

	if req.Password != "" {
		if err := utils.SetUserPassword(username, req.Password); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		logParts = append(logParts, "修改了密码")
	}

	if req.Locked != nil {
		if *req.Locked {
			if err := utils.LockUser(username); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			logParts = append(logParts, "已锁定")
		} else {
			if err := utils.UnlockUser(username); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			logParts = append(logParts, "已解锁")
		}
	}

	ac.writeAuditLog(c, strings.Join(logParts, ", "))
	c.JSON(http.StatusOK, gin.H{})
}

// Delete 删除系统用户
func (ac *AccountController) Delete(c *gin.Context) {
	username := c.Param("name")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名不能为空"})
		return
	}

	if protectedAccounts[strings.ToLower(username)] {
		c.JSON(http.StatusForbidden, gin.H{"error": "不允许删除系统保护账户: " + username})
		return
	}

	// 防止删除当前运行进程的系统用户
	processUser := utils.GetProcessUsername()
	if processUser != "" && strings.ToLower(username) == strings.ToLower(processUser) {
		c.JSON(http.StatusForbidden, gin.H{"error": "不允许删除当前运行服务的系统用户: " + username})
		return
	}

	exists, err := utils.UserExists(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查用户失败"})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户 " + username + " 不存在"})
		return
	}

	if err := utils.DeleteUser(username); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ac.writeAuditLog(c, "删除了系统用户: "+username)
	c.JSON(http.StatusOK, gin.H{})
}

package controllers

import (
	"net/http"
	"strings"
	"regexp"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
)

// AccountController 系统账户控制器
type AccountController struct{}

// NewAccountController 创建系统账户控制器实例
func NewAccountController() *AccountController {
	return &AccountController{}
}

// GetAccountList 获取账户列表
func (uc *AccountController) GetAccountList(c *gin.Context) {
	users, err := utils.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

// GetCurrentAccount 获取当前系统用户信息
func (uc *AccountController) GetCurrentAccount(c *gin.Context) {
	user, err := utils.GetCurrentSystemUser()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取当前系统用户信息失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// GetAccountByUsername 通过用户名获取用户信息
func (uc *AccountController) GetAccountByUsername(c *gin.Context) {
	username := c.Param("name")
	user, err := utils.GetUserByUsername(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Create 创建新用户
func (uc *AccountController) Create(c *gin.Context) {
	username := c.Param("name")
	re := regexp.MustCompile(`[^a-zA-Z\s-]`)
	cleaned := re.ReplaceAllString(username, "")
	parts := regexp.MustCompile(`[-\s]+`).Split(cleaned, -1)
	
	var usernameParts []string
	for i, part := range parts {
		if i >= 2 {
			break
		}
		usernameParts = append(usernameParts, strings.ToLower(part))
	}
	
	fullname := strings.Join(usernameParts, ".")
	err := utils.CreateUser(fullname,username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// Delete 删除用户
func (uc *AccountController) Delete(c *gin.Context) {
	username := c.Param("name")
	err := utils.DeleteUser(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}
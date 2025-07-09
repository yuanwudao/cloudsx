package utils

import (
    "errors"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "github.com/nabin13862715183/cloudsx/models"
)

// GetCurrentUser 通过上下文获取当前用户信息
func GetCurrentUser(c *gin.Context, db *gorm.DB) (*models.User, error) {
    userID, exists := c.Get("user_id")
    if !exists {
        return nil, errors.New("未找到用户ID，请确保已通过认证中间件")
    }

    uid, ok := userID.(uint)
    if !ok {
        return nil, errors.New("用户ID类型错误")
    }

    var user models.User
	result, err := user.GetUserByID(db, uid)
    if err != nil {
        return nil, errors.New("获取用户信息失败：" + err.Error())
    }

    return result, nil
}

// GetCurrentUID 通过上下文获取当前用户ID
func GetCurrentUID(c *gin.Context) (uint, error) {
    userID, exists := c.Get("user_id")
    if !exists {
        return 0, errors.New("未找到用户ID，请确保已通过认证中间件")
    }

    uid, ok := userID.(uint)
    if !ok {
        return 0, errors.New("用户ID类型错误")
    }

    return uid, nil
}
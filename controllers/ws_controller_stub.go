//go:build !linux

package controllers

import (
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WSController struct{}

func NewWSController(_ *gorm.DB) *WSController {
	return &WSController{}
}

func (c *WSController) Status(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"available":       false,
		"os":              runtime.GOOS,
		"active_sessions": 0,
		"max_sessions":    0,
	})
}

func (c *WSController) HandleTerminalWS(ctx *gin.Context) {
	ctx.JSON(http.StatusBadRequest, gin.H{"error": "终端功能仅支持 Linux 系统"})
}

package controllers

import (
    "net/http"
    "path/filepath"
    "fmt"
    "net/url"

    "github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
)

// FileController 文件控制器
type FileController struct {}

// NewFileController 创建数据库控制器实例
func NewFileController() *FileController {
    return &FileController{}
}

type CreateFilePathRequest struct {
	Path string `json:"path" binding:"required"`
}

//列出目录中所有文件
func (uc *FileController) GetDirFiles(c *gin.Context){
	queryPath := c.Query("path")
	result, err := utils.ListFiles(queryPath)
	if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

	c.JSON(http.StatusOK, result)
}

//文件上传
func (uc *FileController) Upload(c *gin.Context){
	uploadDir := c.PostForm("path")
	if uploadDir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定上传目录"})
		return
	}

	file, err := c.FormFile("file")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "获取上传文件失败: " + err.Error()})
        return
    }
	
	if err := c.SaveUploadedFile(file, uploadDir + "/" + file.Filename); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "上传文件失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

//文件下载
func (uc *FileController) Download(c *gin.Context){
	downloadPath := c.Query("path")

	if downloadPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供文件路径"})
		return
	}

	if exists, err := utils.PathExists(downloadPath); !exists || err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件不存在"})
		return
	}

	fileName := filepath.Base(downloadPath)
	encodedFileName := url.PathEscape(fileName)

	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s",fileName, encodedFileName))
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache")
	c.File(downloadPath)
}

//文件删除
func (uc *FileController) Delete(c *gin.Context){
	var req CreateFilePathRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	if err := utils.DeleteFile(req.Path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "删除文件失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

type CreateRenamePathRequest struct {
	Path string `json:"path" binding:"required"`
	Name string `json:"name" binding:"required"`
}

//重命名文件或目录
func (uc *FileController) Rename(c *gin.Context){
	var req CreateRenamePathRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	dir := filepath.Dir(req.Path)
	dst := filepath.Join(dir, req.Name)

	if err := utils.RenameFile(req.Path, dst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

type CreateModeRequest struct {
	Path string `json:"path" binding:"required"`
	Mode string `json:"mode" binding:"required"`
}

//修改文件权限
func (uc *FileController) ChangeMode(c *gin.Context){
	var req CreateModeRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	mode, err := utils.ParseFileMode(req.Mode)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的权限格式: " + err.Error()})
        return
    }

	if err := utils.ChangeFileMode(req.Path, mode); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "修改文件权限失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

//获取文件大小
func (uc *FileController) GetSize(c *gin.Context){
	var req CreateFilePathRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	result, err := utils.GetFileSize(req.Path)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件信息失败: " + err.Error()})
        return
    }

	c.JSON(http.StatusOK, result)
}

//创建目录
func (uc *FileController) Create(c *gin.Context){
	var req CreateModeRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	mode, err := utils.ParseFileMode(req.Mode)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的权限格式: " + err.Error()})
        return
    }

	if err := utils.CreateDir(req.Path, mode); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "修改目录失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

type CreateCopyRequest struct {
	SrcPath string `json:"src" binding:"required"`
	DstPath string `json:"dst" binding:"required"`
}

//复制文件
func (uc *FileController) Copy(c *gin.Context){
	var req CreateCopyRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	if err := utils.CopyFile(req.SrcPath, req.DstPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

//GetRootDirectory 获取当前系统的根目录
func (uc *FileController) GetRootDirectory(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"root": utils.GetRootDirectory(),
	})
}

// Move 移动文件或目录
func (uc *FileController) Move(c *gin.Context){
	var req CreateCopyRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	if err := utils.RenameFile(req.SrcPath, req.DstPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// Zip 将目录压缩成ZIP文件
func (uc *FileController) Zip(c *gin.Context) {
	var req CreateCopyRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	if err := utils.ZipDirectory(req.SrcPath, req.DstPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// UnZip 将ZIP文件解压到指定目录
func (uc *FileController) UnZip(c *gin.Context) {
	var req CreateCopyRequest
    if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
    }

	if err := utils.UnzipDirectory(req.SrcPath, req.DstPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}
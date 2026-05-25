package controllers

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/utils"
)

const maxUploadSize = 100 << 20 // 100MB
const maxReadSize = 10 << 20   // 10MB

// FileController 文件控制器
type FileController struct{}

// NewFileController 创建文件控制器实例
func NewFileController() *FileController {
	return &FileController{}
}

type FilePathRequest struct {
	Path string `json:"path" binding:"required"`
}

type RenameRequest struct {
	Path string `json:"path" binding:"required"`
	Name string `json:"name" binding:"required"`
}

type ModeRequest struct {
	Path string `json:"path" binding:"required"`
	Mode string `json:"mode" binding:"required"`
}

type CreateDirRequest struct {
	Path string `json:"path" binding:"required"`
	Mode string `json:"mode"` // 可选，默认 0755
}

type CopyRequest struct {
	SrcPath string `json:"src" binding:"required"`
	DstPath string `json:"dst" binding:"required"`
}

type FileContentRequest struct {
	Path    string `json:"path" binding:"required"`
	Content string `json:"content"`
}

type BatchDeleteRequest struct {
	Paths []string `json:"paths" binding:"required,min=1"`
}

// isCriticalAppPath 检查是否为应用关键路径
func isCriticalAppPath(cleanPath string) bool {
	// 保护 config.json
	if absConfig, err := filepath.Abs("config.json"); err == nil && cleanPath == filepath.Clean(absConfig) {
		return true
	}

	cfg := config.Get()

	// 保护数据库文件
	if cfg.Database != "" {
		if absDB, err := filepath.Abs(filepath.Clean(cfg.Database)); err == nil {
			if cleanPath == filepath.Clean(absDB) {
				return true
			}
		}
	}

	// 保护 web 目录
	if absWeb, err := filepath.Abs("web"); err == nil {
		webPath := filepath.Clean(absWeb)
		if cleanPath == webPath || utils.IsPathInside(webPath, cleanPath) {
			return true
		}
	}

	// 保护数据目录
	if cfg.Data != "" {
		if absData, err := filepath.Abs(filepath.Clean(cfg.Data)); err == nil {
			dataPath := filepath.Clean(absData)
			if cleanPath == dataPath || utils.IsPathInside(dataPath, cleanPath) {
				return true
			}
		}
	}

	// 保护运行中的二进制文件
	if exePath, err := os.Executable(); err == nil {
		if cleanPath == filepath.Clean(exePath) {
			return true
		}
	}

	return false
}

// GetDirFiles 列出目录中所有文件
func (fc *FileController) GetDirFiles(c *gin.Context) {
	queryPath := c.Query("path")
	cleanPath, err := utils.ValidateAndCleanPath(queryPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := utils.ListFiles(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Upload 文件上传
func (fc *FileController) Upload(c *gin.Context) {
	uploadDir := c.PostForm("path")
	if uploadDir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定上传目录"})
		return
	}

	cleanDir, err := utils.ValidateAndCleanPath(uploadDir)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取上传文件失败: " + err.Error()})
		return
	}

	if file.Size > maxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件大小超过限制（最大 %d MB）", maxUploadSize/(1024*1024))})
		return
	}

	safeFilename := utils.SanitizeUploadFilename(file.Filename)
	if safeFilename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文件名"})
		return
	}

	dstPath := filepath.Join(cleanDir, safeFilename)
	if !strings.HasPrefix(filepath.Clean(filepath.Dir(dstPath)), cleanDir) &&
		filepath.Clean(filepath.Dir(dstPath)) != cleanDir {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的上传路径"})
		return
	}

	if err := c.SaveUploadedFile(file, dstPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "上传文件失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "上传成功", "path": dstPath})
}

// Download 文件下载
func (fc *FileController) Download(c *gin.Context) {
	downloadPath := c.Query("path")
	if downloadPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供文件路径"})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(downloadPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if exists, err := utils.PathExists(cleanPath); !exists || err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件不存在"})
		return
	}

	fileInfo, err := os.Stat(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件信息失败"})
		return
	}

	if fileInfo.IsDir() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能下载目录，请使用压缩功能"})
		return
	}

	fileName := filepath.Base(cleanPath)
	encodedFileName := url.PathEscape(fileName)

	c.Header("Content-Length", fmt.Sprintf("%d", fileInfo.Size()))
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s", fileName, encodedFileName))
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(cleanPath)
}

// Delete 文件或目录删除（保护应用关键路径）
func (fc *FileController) Delete(c *gin.Context) {
	var req FilePathRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(req.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止删除"})
		return
	}

	if err := utils.DeleteFile(cleanPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "删除失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// BatchDelete 批量删除
func (fc *FileController) BatchDelete(c *gin.Context) {
	var req BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var failed []string
	for _, p := range req.Paths {
		cleanPath, err := utils.ValidateAndCleanPath(p)
		if err != nil {
			failed = append(failed, p+": "+err.Error())
			continue
		}
		if isCriticalAppPath(cleanPath) {
			failed = append(failed, p+": 应用关键路径，禁止删除")
			continue
		}
		if err := utils.DeleteFile(cleanPath); err != nil {
			failed = append(failed, p+": "+err.Error())
		}
	}

	if len(failed) > 0 {
		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("已删除 %d 项，%d 项失败", len(req.Paths)-len(failed), len(failed)),
			"failed":  failed,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "全部删除成功"})
}

// Rename 重命名文件或目录
func (fc *FileController) Rename(c *gin.Context) {
	var req RenameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检测新名称是否包含路径分隔符
	if strings.ContainsAny(req.Name, "/\\") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "名称不能包含路径分隔符"})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(req.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dir := filepath.Dir(cleanPath)
	dst := filepath.Join(dir, utils.SanitizeUploadFilename(req.Name))

	if exists, _ := utils.PathExists(dst); exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标名称已存在"})
		return
	}

	if err := utils.RenameFile(cleanPath, dst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "重命名成功"})
}

// ChangeMode 修改文件权限
func (fc *FileController) ChangeMode(c *gin.Context) {
	var req ModeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(req.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mode, err := utils.ParseFileMode(req.Mode)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的权限格式: " + err.Error()})
		return
	}

	if err := utils.ChangeFileMode(cleanPath, mode); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "修改文件权限失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "权限修改成功"})
}

// GetSize 获取文件或目录大小
func (fc *FileController) GetSize(c *gin.Context) {
	queryPath := c.Query("path")
	if queryPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供文件路径"})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(queryPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isDir, _ := utils.IsDir(cleanPath)
	var size int64
	if isDir {
		size, err = utils.GetDirectorySize(cleanPath)
	} else {
		size, err = utils.GetFileSize(cleanPath)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取大小失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"size": size, "isDir": isDir})
}

// Create 创建目录（mode 可选，默认 0755）
func (fc *FileController) Create(c *gin.Context) {
	var req CreateDirRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(req.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mode := os.FileMode(0755)
	if req.Mode != "" {
		parsedMode, err := utils.ParseFileMode(req.Mode)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的权限格式: " + err.Error()})
			return
		}
		mode = parsedMode
	}

	if err := utils.CreateDir(cleanPath, mode); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "创建目录失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "创建成功"})
}

// Copy 复制文件或目录（目标为目录时自动拼接文件名）
func (fc *FileController) Copy(c *gin.Context) {
	var req CopyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cleanSrc, err := utils.ValidateAndCleanPath(req.SrcPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径" + err.Error()})
		return
	}

	cleanDst, err := utils.ValidateAndCleanPath(req.DstPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径" + err.Error()})
		return
	}

	// 目标是已存在的目录时，自动拼接源文件名
	if isDir, _ := utils.IsDir(cleanDst); isDir {
		cleanDst = filepath.Join(cleanDst, filepath.Base(cleanSrc))
	}

	if err := utils.CopyFile(cleanSrc, cleanDst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "复制成功", "path": cleanDst})
}

// GetRootDirectory 获取当前系统的根目录
func (fc *FileController) GetRootDirectory(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"root": utils.GetRootDirectory(),
	})
}

// Move 移动文件或目录（目标为目录时自动拼接文件名）
func (fc *FileController) Move(c *gin.Context) {
	var req CopyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cleanSrc, err := utils.ValidateAndCleanPath(req.SrcPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径" + err.Error()})
		return
	}

	cleanDst, err := utils.ValidateAndCleanPath(req.DstPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径" + err.Error()})
		return
	}

	// 目标是已存在的目录时，自动拼接源文件名
	if isDir, _ := utils.IsDir(cleanDst); isDir {
		cleanDst = filepath.Join(cleanDst, filepath.Base(cleanSrc))
	}

	if exists, _ := utils.PathExists(cleanDst); exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径已存在"})
		return
	}

	if err := utils.SafeMove(cleanSrc, cleanDst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "移动成功", "path": cleanDst})
}

// Zip 将目录压缩成ZIP文件
func (fc *FileController) Zip(c *gin.Context) {
	var req CopyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cleanSrc, err := utils.ValidateAndCleanPath(req.SrcPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径" + err.Error()})
		return
	}

	cleanDst, err := utils.ValidateAndCleanPath(req.DstPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径" + err.Error()})
		return
	}

	if err := utils.ZipDirectory(cleanSrc, cleanDst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "压缩成功"})
}

// UnZip 将ZIP文件解压到指定目录
func (fc *FileController) UnZip(c *gin.Context) {
	var req CopyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cleanSrc, err := utils.ValidateAndCleanPath(req.SrcPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径" + err.Error()})
		return
	}

	cleanDst, err := utils.ValidateAndCleanPath(req.DstPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径" + err.Error()})
		return
	}

	if err := utils.UnzipDirectory(cleanSrc, cleanDst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "解压成功"})
}

// GetFileContent 读取文件内容
func (fc *FileController) GetFileContent(c *gin.Context) {
	queryPath := c.Query("path")
	if queryPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供文件路径"})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(queryPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if isDir, _ := utils.IsDir(cleanPath); isDir {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能读取目录内容"})
		return
	}

	fileInfo, err := os.Stat(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件信息失败"})
		return
	}

	if fileInfo.Size() > maxReadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件过大（最大 %d MB），请使用下载功能", maxReadSize/(1024*1024))})
		return
	}

	content, err := utils.ReadFileToString(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取文件失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"path":    cleanPath,
		"content": content,
	})
}

// SaveFileContent 保存文件内容
func (fc *FileController) SaveFileContent(c *gin.Context) {
	var req FileContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(req.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if isDir, _ := utils.IsDir(cleanPath); isDir {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能保存到目录"})
		return
	}

	if err := utils.WriteStringToFile(cleanPath, req.Content, 0644); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "保存文件失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "保存成功"})
}

// SearchFiles 搜索文件
func (fc *FileController) SearchFiles(c *gin.Context) {
	searchPath := c.Query("path")
	pattern := c.Query("pattern")
	if searchPath == "" || pattern == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供搜索路径和文件名模式"})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(searchPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := utils.FindFiles(cleanPath, pattern)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if results == nil {
		results = []string{}
	}

	c.JSON(http.StatusOK, gin.H{"files": results})
}

// GetDiskInfo 获取磁盘使用信息
func (fc *FileController) GetDiskInfo(c *gin.Context) {
	queryPath := c.Query("path")
	if queryPath == "" {
		queryPath = utils.GetRootDirectory()
	}

	cleanPath, err := utils.ValidateAndCleanPath(queryPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	info, err := utils.GetDiskUsage(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, info)
}

// GetDrives 获取可用磁盘/分区列表
func (fc *FileController) GetDrives(c *gin.Context) {
	drives, err := utils.GetAvailableDrives()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if drives == nil {
		drives = []utils.DriveInfo{}
	}

	c.JSON(http.StatusOK, gin.H{"drives": drives})
}

package controllers

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/utils"
)

const maxUploadSize = 100 << 20  // 100MB
const maxDownloadSize = 500 << 20 // 500MB
const maxReadSize = 10 << 20     // 10MB
const maxStreamSize = 100 << 20  // 100MB 预览上限
const maxStreamZipSize = 2 << 30 // 2GB 流式ZIP下载上限
const maxSearchResults = 10000   // 搜索结果上限
const maxBatchDelete = 100       // 批量删除上限

// FileController 文件控制器
type FileController struct {
	db *gorm.DB
}

// NewFileController 创建文件控制器实例
func NewFileController(db *gorm.DB) *FileController {
	return &FileController{db: db}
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
	SrcPath   string `json:"src" binding:"required"`
	DstPath   string `json:"dst" binding:"required"`
	Overwrite bool   `json:"overwrite"`
}

type FileContentRequest struct {
	Path    string `json:"path" binding:"required"`
	Content string `json:"content"`
}

type BatchDeleteRequest struct {
	Paths []string `json:"paths" binding:"required,min=1"`
}

// isCriticalAppPath 检查路径是否为应用关键路径（路径本身或其父级是关键资源）
func isCriticalAppPath(cleanPath string) bool {
	if absConfig, err := filepath.Abs("config.json"); err == nil && cleanPath == filepath.Clean(absConfig) {
		return true
	}

	cfg := config.Get()

	if cfg.Database != "" {
		if absDB, err := filepath.Abs(filepath.Clean(cfg.Database)); err == nil {
			if cleanPath == filepath.Clean(absDB) {
				return true
			}
		}
	}

	if absWeb, err := filepath.Abs("web"); err == nil {
		webPath := filepath.Clean(absWeb)
		if cleanPath == webPath || utils.IsPathInside(webPath, cleanPath) {
			return true
		}
	}

	if cfg.Data != "" {
		if absData, err := filepath.Abs(filepath.Clean(cfg.Data)); err == nil {
			dataPath := filepath.Clean(absData)
			if cleanPath == dataPath || utils.IsPathInside(dataPath, cleanPath) {
				return true
			}
		}
	}

	if exePath, err := os.Executable(); err == nil {
		if cleanPath == filepath.Clean(exePath) {
			return true
		}
	}

	return false
}

// isInsideCriticalPath 检查路径是否在关键路径内部（用于保护目标写入路径）
func isInsideCriticalPath(cleanPath string) bool {
	if isCriticalAppPath(cleanPath) {
		return true
	}

	cfg := config.Get()

	if absWeb, err := filepath.Abs("web"); err == nil {
		webPath := filepath.Clean(absWeb)
		if utils.IsPathInside(cleanPath, webPath) {
			return true
		}
	}

	if cfg.Data != "" {
		if absData, err := filepath.Abs(filepath.Clean(cfg.Data)); err == nil {
			dataPath := filepath.Clean(absData)
			if utils.IsPathInside(cleanPath, dataPath) {
				return true
			}
		}
	}

	return false
}

// sanitizeHeaderString 清理HTTP头部值中的特殊字符
func sanitizeHeaderString(s string) string {
	s = strings.ReplaceAll(s, "\"", "'")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	return s
}

// GetDirFiles 列出目录中所有文件
func (fc *FileController) GetDirFiles(c *gin.Context) {
	queryPath := c.Query("path")
	cleanPath, err := utils.ValidateAndCleanPath(queryPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if isDir, err := utils.IsDir(cleanPath); !isDir || err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "路径不是目录或不存在"})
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
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize+32<<20)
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

	if isInsideCriticalPath(cleanDir) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径受保护，禁止上传"})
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

	var dstPath string
	if strings.ContainsAny(file.Filename, "/\\") {
		relPath, ok := utils.SanitizeUploadRelPath(file.Filename)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "文件路径包含非法字符"})
			return
		}
		dstPath = filepath.Join(cleanDir, relPath)
		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "创建目录失败"})
			return
		}
	} else {
		safeFilename := utils.SanitizeUploadFilename(file.Filename)
		if safeFilename == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文件名"})
			return
		}
		dstPath = filepath.Join(cleanDir, safeFilename)
	}

	dirOfDst := filepath.Clean(filepath.Dir(dstPath))
	if dirOfDst != cleanDir && !utils.PathHasPrefix(dirOfDst, cleanDir) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的上传路径"})
		return
	}

	if err := c.SaveUploadedFile(file, dstPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "上传文件失败: " + err.Error()})
		return
	}

	utils.WriteAuditLog(fc.db, c, "上传了文件: "+dstPath)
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

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止下载"})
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

	if fileInfo.Size() > maxDownloadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件过大（最大 %d MB）", maxDownloadSize/(1024*1024))})
		return
	}

	fileName := sanitizeHeaderString(filepath.Base(cleanPath))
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

	utils.WriteAuditLog(fc.db, c, "删除了文件: "+cleanPath)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// BatchDelete 批量删除
func (fc *FileController) BatchDelete(c *gin.Context) {
	var req BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.Paths) > maxBatchDelete {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("单次最多删除 %d 项", maxBatchDelete)})
		return
	}

	seen := make(map[string]bool)
	var failed []string
	var attempted int
	for _, p := range req.Paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		attempted++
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

		utils.WriteAuditLog(fc.db, c, fmt.Sprintf("批量删除了 %d 个文件", attempted))
	if len(failed) > 0 {
		c.JSON(http.StatusMultiStatus, gin.H{
			"message": fmt.Sprintf("已删除 %d 项，%d 项失败", attempted-len(failed), len(failed)),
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

	if strings.ContainsAny(req.Name, "/\\") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "名称不能包含路径分隔符"})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(req.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止操作"})
		return
	}

	dir := filepath.Dir(cleanPath)
	dst := filepath.Join(dir, utils.SanitizeUploadFilename(req.Name))

	if cleanPath == dst {
		c.JSON(http.StatusOK, gin.H{"message": "重命名成功"})
		return
	}

	if isInsideCriticalPath(dst) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径受保护，禁止操作"})
		return
	}

	if exists, _ := utils.PathExists(dst); exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标名称已存在"})
		return
	}

	if err := utils.RenameFile(cleanPath, dst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
		utils.WriteAuditLog(fc.db, c, "重命名了文件: " + cleanPath + " -> " + dst)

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

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止操作"})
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
		utils.WriteAuditLog(fc.db, c, "修改了文件权限: " + cleanPath + " -> " + req.Mode)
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

	if isInsideCriticalPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径受保护，禁止操作"})
		return
	}

	if exists, _ := utils.PathExists(cleanPath); exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "路径已存在"})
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径: " + err.Error()})
		return
	}

	cleanDst, err := utils.ValidateAndCleanPath(req.DstPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径: " + err.Error()})
		return
	}

	// 目标是已存在的目录时，先拼接再检查
	if isDir, _ := utils.IsDir(cleanDst); isDir {
		cleanDst = filepath.Join(cleanDst, filepath.Base(cleanSrc))
	}

	if utils.IsPathInside(cleanSrc, cleanDst) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能复制到自身内部"})
		return
	}

	if cleanSrc == cleanDst {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径和目标路径不能相同"})
		return
	}

	if isCriticalAppPath(cleanSrc) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径受保护，禁止操作"})
		return
	}

	if isInsideCriticalPath(cleanDst) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径受保护，禁止操作"})
		return
	}

	if exists, _ := utils.PathExists(cleanDst); exists {
		if !req.Overwrite {
			c.JSON(http.StatusConflict, gin.H{"error": "目标路径已存在", "code": "EXISTS"})
			return
		}
		if err := os.RemoveAll(cleanDst); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "删除已存在目标失败: " + err.Error()})
			return
		}
	}

	if err := utils.CopyFile(cleanSrc, cleanDst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		utils.WriteAuditLog(fc.db, c, "复制了文件: " + cleanSrc + " -> " + cleanDst)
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径: " + err.Error()})
		return
	}

	cleanDst, err := utils.ValidateAndCleanPath(req.DstPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径: " + err.Error()})
		return
	}

	// 目标是已存在的目录时，先拼接再检查
	if isDir, _ := utils.IsDir(cleanDst); isDir {
		cleanDst = filepath.Join(cleanDst, filepath.Base(cleanSrc))
	}

	if utils.IsPathInside(cleanSrc, cleanDst) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能移动到自身内部"})
		return
	}

	if cleanSrc == cleanDst {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径和目标路径不能相同"})
		return
	}

	if isCriticalAppPath(cleanSrc) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径受保护，禁止操作"})
		return
	}

	if isInsideCriticalPath(cleanDst) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径受保护，禁止操作"})
		return
	}

	if exists, _ := utils.PathExists(cleanDst); exists {
		if !req.Overwrite {
			c.JSON(http.StatusConflict, gin.H{"error": "目标路径已存在", "code": "EXISTS"})
			return
		}
		if err := os.RemoveAll(cleanDst); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "删除已存在目标失败: " + err.Error()})
			return
		}
	}

	if err := utils.SafeMove(cleanSrc, cleanDst); err != nil {
		utils.WriteAuditLog(fc.db, c, "移动了文件: " + cleanSrc + " -> " + cleanDst)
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径: " + err.Error()})
		return
	}

	cleanDst, err := utils.ValidateAndCleanPath(req.DstPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径: " + err.Error()})
		return
	}

	if utils.IsPathInside(cleanSrc, cleanDst) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能压缩到自身内部"})
		return
	}

	if cleanSrc == cleanDst {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径和目标路径不能相同"})
		return
	}

	if isCriticalAppPath(cleanSrc) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径受保护，禁止压缩"})
		return
	}

	if isInsideCriticalPath(cleanDst) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径受保护，禁止操作"})
		return
	}

		utils.WriteAuditLog(fc.db, c, "压缩了文件: " + cleanSrc + " -> " + cleanDst)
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径: " + err.Error()})
		return
	}

	cleanDst, err := utils.ValidateAndCleanPath(req.DstPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径: " + err.Error()})
		return
	}

	if isInsideCriticalPath(cleanDst) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径受保护，禁止操作"})
		return
	}
		utils.WriteAuditLog(fc.db, c, "解压了文件: " + cleanSrc + " -> " + cleanDst)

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

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止读取"})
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

	content, isText, err := utils.ReadFileContent(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取文件失败: " + err.Error()})
		return
	}

	if !isText {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持预览二进制文件，请使用下载功能"})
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

	if exists, _ := utils.PathExists(cleanPath); !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件不存在，只能保存到已有文件"})
		return
	}

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止修改"})
		return
	}

	originalMode := os.FileMode(0644)
	if info, err := os.Stat(cleanPath); err == nil {
		originalMode = info.Mode().Perm()
	}

	tmpPath := cleanPath + ".tmp."
	tmpFile, err := os.CreateTemp(filepath.Dir(cleanPath), filepath.Base(tmpPath))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "创建临时文件失败"})
		return
	}
	if _, err := tmpFile.WriteString(req.Content); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		c.JSON(http.StatusBadRequest, gin.H{"error": "保存文件失败: " + err.Error()})
		return
	}
	tmpFile.Close()
	os.Chmod(tmpFile.Name(), originalMode)
	// 重命名前检查目标是否被替换为符号链接
	if fi, err := os.Lstat(cleanPath); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		os.Remove(tmpFile.Name())
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径已被替换为符号链接"})
		utils.WriteAuditLog(fc.db, c, "编辑了文件内容: " + cleanPath)
		return
	}
	if err := os.Rename(tmpFile.Name(), cleanPath); err != nil {
		os.Remove(tmpFile.Name())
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

	maxDepth := 10
	if depthStr := c.Query("depth"); depthStr != "" {
		if d, err := strconv.Atoi(depthStr); err == nil && d > 0 {
			if d > 30 {
				d = 30
			}
			maxDepth = d
		}
	}

	results, err := utils.FindFiles(cleanPath, pattern, maxSearchResults, maxDepth)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if results == nil {
		results = []utils.SearchItem{}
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

// CreateFile 创建空文件
func (fc *FileController) CreateFile(c *gin.Context) {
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

	if isInsideCriticalPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径受保护，禁止操作"})
		return
	}

	if exists, _ := utils.PathExists(cleanPath); exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件已存在"})
		return
	}

	if err := utils.TouchFile(cleanPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "创建成功"})
}

// GetFileHash 获取文件哈希值
func (fc *FileController) GetFileHash(c *gin.Context) {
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

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止操作"})
		return
	}

	algo := c.Query("algo")
	if algo == "" {
		algo = "sha256"
	}

	hash, err := utils.ComputeFileHash(cleanPath, algo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"hash": hash, "algorithm": algo})
}

// CheckExists 检查路径是否存在
func (fc *FileController) CheckExists(c *gin.Context) {
	queryPath := c.Query("path")
	if queryPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供路径"})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(queryPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exists, _ := utils.PathExists(cleanPath)
	c.JSON(http.StatusOK, gin.H{"exists": exists})
}

// DownloadFolder 流式下载单个文件或目录
func (fc *FileController) DownloadFolder(c *gin.Context) {
	queryPath := c.Query("path")
	if queryPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供路径"})
		return
	}

	cleanPath, err := utils.ValidateAndCleanPath(queryPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止下载"})
		return
	}

	if exists, _ := utils.PathExists(cleanPath); !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "路径不存在"})
		return
	}

	fileInfo, err := os.Stat(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件信息失败"})
		return
	}

	if !fileInfo.IsDir() {
		// 单文件直接下载
		if fileInfo.Size() > maxDownloadSize {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件过大（最大 %d MB）", maxDownloadSize/(1024*1024))})
			return
		}
		fileName := sanitizeHeaderString(filepath.Base(cleanPath))
		encodedFileName := url.PathEscape(fileName)
		c.Header("Content-Length", fmt.Sprintf("%d", fileInfo.Size()))
		c.Header("Content-Type", "application/octet-stream")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s", fileName, encodedFileName))
		c.Header("Cache-Control", "no-cache")
		c.Header("X-Content-Type-Options", "nosniff")
		c.File(cleanPath)
		return
	}

	// 目录大小预检
	dirSize, err := utils.GetDirectorySize(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取目录大小失败"})
		return
	}
	if dirSize > maxStreamZipSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("目录过大（最大 %d GB）", maxStreamZipSize/(1<<30))})
		return
	}

	// 预检目录可读性
	if _, readErr := os.ReadDir(cleanPath); readErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目录不可读: " + readErr.Error()})
		return
	}
	// 目录：流式 ZIP 下载
	fileName := sanitizeHeaderString(filepath.Base(cleanPath)) + ".zip"
	encodedFileName := url.PathEscape(fileName)
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s", fileName, encodedFileName))
	c.Header("Transfer-Encoding", "chunked")
	c.Header("Cache-Control", "no-cache")

	if err := utils.StreamZipDirectory(cleanPath, c.Writer); err != nil {
		fmt.Fprintf(os.Stderr, "stream zip failed for %s: %v\n", cleanPath, err)
		return
	}
}

// StreamFile 流式文件下载（支持大文件 Range 请求）
func (fc *FileController) StreamFile(c *gin.Context) {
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

	if isCriticalAppPath(cleanPath) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "应用关键路径，禁止下载"})
		return
	}

	if exists, _ := utils.PathExists(cleanPath); !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件不存在"})
		return
	}

	fileInfo, err := os.Stat(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件信息失败"})
		return
	}

	if fileInfo.IsDir() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能预览目录"})
		return
	}

	if fileInfo.Size() > maxStreamSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件过大无法预览（最大 %d MB），请使用下载功能", maxStreamSize/(1024*1024))})
		return
	}

	mimeType := utils.GetFileMimeType(cleanPath)
	fileName := sanitizeHeaderString(filepath.Base(cleanPath))

	c.Header("Content-Type", mimeType)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", fileName))
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Content-Type-Options", "nosniff")

	f, err := os.Open(cleanPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "打开文件失败"})
		return
	}
	defer f.Close()

	http.ServeContent(c.Writer, c.Request, fileName, fileInfo.ModTime(), f)
}

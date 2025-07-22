package utils

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"strconv"
	"runtime"
	"github.com/mholt/archiver/v3"
)

type FileInfo struct {
	Name    string  `json:"name"`    // 文件名
	IsDir   bool    `json:"isDir"`   // 是否为目录
	Size    int64   `json:"size"`    // 文件大小（字节）
	ModTime string 	`json:"modTime"` // 修改时间
	Mode    string 	`json:"mode"`  // 文件权限
}

// ListFiles 列出目录中的所有文件
func ListFiles(dirPath string) ([]FileInfo, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %w", err)
	}

	var result []FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("获取文件信息失败: %w", err)
		}

		result = append(result, FileInfo{
			Name:    entry.Name(),
			IsDir:   entry.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().Format("2006-01-02 15:04:05"),
			Mode:    info.Mode().String(),
		})
	}

	return result, nil
}

// UploadFile 处理文件上传
func UploadFile(r *http.Request, dstFilePath string) error {
	// 解析multipart表单数据
	if err := r.ParseMultipartForm(32 << 20); // 32MB
	err != nil {
		return fmt.Errorf("解析表单数据失败: %w", err)
	}

	// 获取上传的文件
	file, _, err := r.FormFile("file")
	if err != nil {
		return fmt.Errorf("获取上传文件失败: %w", err)
	}
	defer file.Close()

	// 创建目标文件
	dstFile, err := os.Create(dstFilePath)
	if err != nil {
		return fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dstFile.Close()

	// 复制文件内容
	if _, err := io.Copy(dstFile, file); err != nil {
		return fmt.Errorf("复制文件内容失败: %w", err)
	}

	// 设置默认文件权限
	if err := os.Chmod(dstFilePath, 0644); err != nil {
		return fmt.Errorf("设置文件权限失败: %w", err)
	}

	return nil
}

// DownloadFile 处理文件下载
func DownloadFile(w http.ResponseWriter, r *http.Request, filePath string) error {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("文件不存在: %w", err)
	}

	// 获取文件名
	fileName := filepath.Base(filePath)

	// 设置响应头
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	w.Header().Set("Content-Type", "application/octet-stream")

	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	// 复制文件内容到响应
	if _, err := io.Copy(w, file); err != nil {
		return fmt.Errorf("复制文件内容失败: %w", err)
	}

	return nil
}

// DeleteFile 删除文件
func DeleteFile(filePath string) error {
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("删除文件失败: %w", err)
	}
	return nil
}

// RenameFile 重命名文件
func RenameFile(oldPath, newPath string) error {
	if err := os.Rename(oldPath, newPath); err != nil {
		return fmt.Errorf("重命名文件失败: %w", err)
	}
	return nil
}

// 将字符串形式的权限转换为os.FileMode类型
func ParseFileMode(modeStr string) (os.FileMode, error) {
    // 确保权限字符串是3或4位数字
    if len(modeStr) != 3 && len(modeStr) != 4 {
        return 0, fmt.Errorf("权限格式应为3或4位数字")
    }
    
    // 解析八进制数
    mode, err := strconv.ParseUint(modeStr, 8, 32)
    if err != nil {
        return 0, fmt.Errorf("解析权限失败: %w", err)
    }
    
    return os.FileMode(mode), nil
}

// ChangeFileMode 修改文件权限
func ChangeFileMode(filePath string, mode os.FileMode) error {
	if err := os.Chmod(filePath, mode); err != nil {
		return fmt.Errorf("修改文件权限失败: %w", err)
	}
	return nil
}

// GetFileSize 获取文件大小
func GetFileSize(filePath string) (int64, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return 0, fmt.Errorf("获取文件信息失败: %w", err)
	}
	return fileInfo.Size(), nil
}

// IsFile 检查路径是否为文件
func IsFile(filePath string) (bool, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return false, fmt.Errorf("获取文件信息失败: %w", err)
	}
	return !fileInfo.IsDir(), nil
}

// IsDir 检查路径是否为目录
func IsDir(dirPath string) (bool, error) {
	fileInfo, err := os.Stat(dirPath)
	if err != nil {
		return false, fmt.Errorf("获取目录信息失败: %w", err)
	}
	return fileInfo.IsDir(), nil
}

// CreateDir 创建目录
func CreateDir(dirPath string, mode os.FileMode) error {
	if err := os.MkdirAll(dirPath, mode); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	return nil
}

// PathExists 检查路径是否存在
func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("检查路径存在性失败: %w", err)
}

// CopyFile 复制文件
func CopyFile(srcPath, dstPath string) error {
	// 打开源文件
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("打开源文件失败: %w", err)
	}
	defer srcFile.Close()

	// 创建目标文件
	dstFile, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dstFile.Close()

	// 复制文件内容
	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return fmt.Errorf("复制文件内容失败: %w", err)
	}

	// 获取源文件权限
	srcFileInfo, err := srcFile.Stat()
	if err != nil {
		return fmt.Errorf("获取源文件信息失败: %w", err)
	}

	// 设置目标文件权限
	if err := os.Chmod(dstPath, srcFileInfo.Mode()); err != nil {
		return fmt.Errorf("设置目标文件权限失败: %w", err)
	}

	return nil
}

// GetFileMode 获取文件权限
func GetFileMode(filePath string) (os.FileMode, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return 0, fmt.Errorf("获取文件信息失败: %w", err)
	}
	return fileInfo.Mode().Perm(), nil
}

// ReadFileToString 读取文件内容到字符串
func ReadFileToString(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}
	return string(data), nil
}

// WriteStringToFile 将字符串写入文件
func WriteStringToFile(filePath, content string, mode os.FileMode) error {
	if err := os.WriteFile(filePath, []byte(content), mode); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}
	return nil
}

// AppendStringToFile 追加字符串到文件
func AppendStringToFile(filePath, content string) error {
	// 以追加模式打开文件
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	// 写入内容
	if _, err := file.WriteString(content); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// FindFiles 在目录中查找匹配的文件
func FindFiles(root, pattern string) ([]string, error) {
	var matches []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if matched, err := filepath.Match(pattern, d.Name()); err != nil {
			return err
		} else if matched {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("查找文件失败: %w", err)
	}
	return matches, nil
}

// GetFileExt 获取文件扩展名
func GetFileExt(filePath string) string {
	return filepath.Ext(filePath)[1:]
}

// GetFileName 获取文件名（不含扩展名）
func GetFileName(filePath string) string {
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}    

// GetRootDirectory 获取当前系统的根目录
func GetRootDirectory() string {
	switch runtime.GOOS {
		case "windows":
			return filepath.VolumeName(os.Getenv("SystemDrive")) + string(os.PathSeparator)
		default:
			return string(os.PathSeparator)
	}
}

// ZipDirectory 将目录压缩成 ZIP 文件
func ZipDirectory(sourceDir, destZip string) error {
	return archiver.Archive([]string{sourceDir}, destZip)
}

// UnzipDirectory 将 ZIP 文件解压到指定目录
func UnzipDirectory(zipFile, destDir string) error {
	return archiver.Unarchive(zipFile, destDir)
}
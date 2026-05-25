package utils

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/mholt/archiver/v3"
	"github.com/shirou/gopsutil/v3/disk"
)

// blockedSystemPaths 定义禁止访问的系统路径
var blockedSystemPaths []string

func init() {
	switch runtime.GOOS {
	case "windows":
		systemRoot := os.Getenv("SystemRoot")
		if systemRoot == "" {
			systemRoot = `C:\Windows`
		}
		blockedSystemPaths = []string{
			filepath.Clean(systemRoot + `\System32`),
			filepath.Clean(systemRoot + `\SysWOW64`),
		}
	default:
		blockedSystemPaths = []string{
			"/proc",
			"/sys",
			"/dev",
		}
	}
}

// ValidateAndCleanPath 规范化并校验路径安全性
func ValidateAndCleanPath(rawPath string) (string, error) {
	if rawPath == "" {
		return "", fmt.Errorf("路径不能为空")
	}

	cleaned := filepath.Clean(rawPath)

	absPath, err := filepath.Abs(cleaned)
	if err != nil {
		return "", fmt.Errorf("无效的路径: %w", err)
	}

	// 防止空字节注入
	if strings.ContainsRune(absPath, '\x00') {
		return "", fmt.Errorf("路径包含非法字符")
	}

	// 检查是否在禁止的系统路径内
	for _, blocked := range blockedSystemPaths {
		if strings.HasPrefix(absPath, blocked+string(os.PathSeparator)) || absPath == blocked {
			return "", fmt.Errorf("禁止访问系统路径: %s", absPath)
		}
	}

	return absPath, nil
}

// IsPathInside 检查 child 路径是否在 parent 路径内部（防止复制/移动到自身内部）
func IsPathInside(parent, child string) bool {
	cleanParent := filepath.Clean(parent)
	cleanChild := filepath.Clean(child)
	return strings.HasPrefix(cleanChild, cleanParent+string(os.PathSeparator))
}

// SanitizeUploadFilename 清理上传文件名，去除目录组件和危险字符
func SanitizeUploadFilename(filename string) string {
	base := filepath.Base(filename)
	base = strings.ReplaceAll(base, "\x00", "")

	if base == "" || base == "." || base == ".." {
		return "unnamed"
	}

	return base
}

type FileInfo struct {
	Name    string `json:"name"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
	Mode    string `json:"mode"`
}

// ListFiles 列出目录中的所有文件
func ListFiles(dirPath string) ([]FileInfo, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %w", err)
	}

	result := make([]FileInfo, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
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

// DeleteFile 删除文件或目录（支持非空目录）
func DeleteFile(filePath string) error {
	if err := os.RemoveAll(filePath); err != nil {
		return fmt.Errorf("删除失败: %w", err)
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

// SafeMove 安全移动文件，支持跨文件系统（跨分区）
func SafeMove(srcPath, dstPath string) error {
	if IsPathInside(srcPath, dstPath) {
		return fmt.Errorf("不能移动到自身内部")
	}

	if err := os.Rename(srcPath, dstPath); err == nil {
		return nil
	}

	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		return fmt.Errorf("获取源文件信息失败: %w", err)
	}

	if srcInfo.IsDir() {
		if err := copyDirRecursive(srcPath, dstPath); err != nil {
			return fmt.Errorf("复制目录失败: %w", err)
		}
	} else {
		if err := CopyFile(srcPath, dstPath); err != nil {
			return fmt.Errorf("复制文件失败: %w", err)
		}
	}

	if err := os.RemoveAll(srcPath); err != nil {
		return fmt.Errorf("删除源文件失败: %w", err)
	}

	return nil
}

// copyDirRecursive 递归复制目录
func copyDirRecursive(srcDir, dstDir string) error {
	srcInfo, err := os.Stat(srcDir)
	if err != nil {
		return fmt.Errorf("获取源目录信息失败: %w", err)
	}

	if err := os.MkdirAll(dstDir, srcInfo.Mode()); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return fmt.Errorf("读取源目录失败: %w", err)
	}

	for _, entry := range entries {
		srcPath := filepath.Join(srcDir, entry.Name())
		dstPath := filepath.Join(dstDir, entry.Name())

		if entry.IsDir() {
			if err := copyDirRecursive(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := CopyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// ParseFileMode 将字符串形式的权限转换为 os.FileMode 类型
func ParseFileMode(modeStr string) (os.FileMode, error) {
	if len(modeStr) != 3 && len(modeStr) != 4 {
		return 0, fmt.Errorf("权限格式应为3或4位数字")
	}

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

// CopyFile 复制文件或目录
func CopyFile(srcPath, dstPath string) error {
	if filepath.Clean(srcPath) == filepath.Clean(dstPath) {
		return fmt.Errorf("源路径和目标路径不能相同")
	}

	if IsPathInside(srcPath, dstPath) {
		return fmt.Errorf("不能复制到自身内部")
	}

	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		return fmt.Errorf("获取源文件信息失败: %w", err)
	}

	if srcInfo.IsDir() {
		return copyDirRecursive(srcPath, dstPath)
	}

	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("打开源文件失败: %w", err)
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return fmt.Errorf("复制文件内容失败: %w", err)
	}

	if err := os.Chmod(dstPath, srcInfo.Mode()); err != nil {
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
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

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
	ext := filepath.Ext(filePath)
	if len(ext) > 0 {
		return ext[1:]
	}
	return ""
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

// UnzipDirectory 将 ZIP 文件解压到指定目录（带 Zip Slip 防护）
func UnzipDirectory(zipFile, destDir string) error {
	tmpDir := destDir + ".tmp_extract"
	defer os.RemoveAll(tmpDir)

	if err := archiver.Unarchive(zipFile, tmpDir); err != nil {
		return fmt.Errorf("解压失败: %w", err)
	}

	// 校验解压后的文件路径安全性（防止 Zip Slip）
	cleanDest := filepath.Clean(destDir)
	err := filepath.Walk(tmpDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, err := filepath.Rel(tmpDir, path)
		if err != nil {
			return err
		}
		targetPath := filepath.Join(destDir, relPath)
		cleanTarget := filepath.Clean(targetPath)
		if !strings.HasPrefix(cleanTarget, cleanDest+string(os.PathSeparator)) && cleanTarget != cleanDest {
			return fmt.Errorf("检测到不安全的文件路径: %s", relPath)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("解压校验失败: %w", err)
	}

	// 校验通过，移动到目标目录
	return filepath.Walk(tmpDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, err := filepath.Rel(tmpDir, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}
		targetPath := filepath.Join(destDir, relPath)
		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}
		return CopyFile(path, targetPath)
	})
}

// ExtractTarGz 解压 tar.gz 文件到指定目录
func ExtractTarGz(tarGzPath, destDir string) error {
	file, err := os.Open(tarGzPath)
	if err != nil {
		return fmt.Errorf("无法打开文件: %w", err)
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("创建 gzip 读取器失败: %w", err)
	}
	defer gzReader.Close()

	tarReader := tar.NewReader(gzReader)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取 tar 内容失败: %w", err)
		}

		targetPath := filepath.Join(destDir, header.Name)

		// 防止路径遍历攻击
		if !strings.HasPrefix(filepath.Clean(targetPath), filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("不安全的文件路径: %s", header.Name)
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, os.FileMode(header.Mode)); err != nil {
				return fmt.Errorf("创建目录失败 %s: %w", targetPath, err)
			}

		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return fmt.Errorf("创建父目录失败 %s: %w", filepath.Dir(targetPath), err)
			}

			outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY, os.FileMode(header.Mode))
			if err != nil {
				return fmt.Errorf("创建文件失败 %s: %w", targetPath, err)
			}

			if _, err := io.Copy(outFile, tarReader); err != nil {
				outFile.Close()
				return fmt.Errorf("写入文件内容失败 %s: %w", targetPath, err)
			}
			outFile.Close()

		case tar.TypeSymlink:
			if err := os.Symlink(header.Linkname, targetPath); err != nil {
				return fmt.Errorf("创建符号链接失败 %s: %w", targetPath, err)
			}
		}
	}

	return nil
}

// MoveFiles 移动源目录中的文件到目标目录
func MoveFiles(srcDir, destDir string, recursive, flatten bool) error {
	if _, err := os.Stat(srcDir); os.IsNotExist(err) {
		return fmt.Errorf("源目录不存在: %s", srcDir)
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf("访问路径失败 %s: %w", path, err)
		}

		if path == srcDir {
			return nil
		}

		if info.IsDir() && !recursive {
			return filepath.SkipDir
		}

		var destPath string
		if flatten {
			destPath = filepath.Join(destDir, info.Name())
		} else {
			relPath, err := filepath.Rel(srcDir, path)
			if err != nil {
				return fmt.Errorf("计算相对路径失败: %w", err)
			}
			destPath = filepath.Join(destDir, relPath)
		}

		if info.IsDir() {
			if err := os.MkdirAll(destPath, info.Mode()); err != nil {
				return fmt.Errorf("创建目录失败 %s: %w", destPath, err)
			}
			return nil
		}

		if _, err := os.Stat(destPath); err == nil {
			if err := os.Remove(destPath); err != nil {
				return fmt.Errorf("删除已存在文件失败 %s: %w", destPath, err)
			}
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("创建父目录失败 %s: %w", filepath.Dir(destPath), err)
		}

		if err := SafeMove(path, destPath); err != nil {
			return fmt.Errorf("移动文件失败 %s -> %s: %w", path, destPath, err)
		}

		return nil
	})
}

// RemoveExtension 去除文件路径中的后缀名
func RemoveExtension(path string) string {
	filename := filepath.Base(path)
	ext := filepath.Ext(filename)

	if ext == "" {
		return path
	}

	filenameWithoutExt := filename[:len(filename)-len(ext)]
	return filepath.Join(filepath.Dir(path), filenameWithoutExt)
}

// GetDirectorySize 递归计算目录总大小
func GetDirectorySize(dirPath string) (int64, error) {
	var totalSize int64
	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// 跳过不可访问的条目，继续计算
			return nil
		}
		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return nil
			}
			totalSize += info.Size()
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("计算目录大小失败: %w", err)
	}
	return totalSize, nil
}

// DiskUsageInfo 磁盘使用信息
type DiskUsageInfo struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"usedPercent"`
}

// GetDiskUsage 获取指定路径所在磁盘的使用信息
func GetDiskUsage(path string) (*DiskUsageInfo, error) {
	usage, err := disk.Usage(path)
	if err != nil {
		return nil, fmt.Errorf("获取磁盘使用信息失败: %w", err)
	}
	return &DiskUsageInfo{
		Total:       usage.Total,
		Used:        usage.Used,
		Free:        usage.Free,
		UsedPercent: usage.UsedPercent,
	}, nil
}

// DriveInfo 磁盘/分区信息
type DriveInfo struct {
	Path  string `json:"path"`
	Total uint64 `json:"total"`
	Free  uint64 `json:"free"`
}

// GetAvailableDrives 获取系统可用的磁盘/分区列表
func GetAvailableDrives() ([]DriveInfo, error) {
	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, fmt.Errorf("获取磁盘分区信息失败: %w", err)
	}

	var drives []DriveInfo
	seen := make(map[string]bool)
	for _, p := range partitions {
		if seen[p.Mountpoint] {
			continue
		}
		seen[p.Mountpoint] = true

		usage, err := disk.Usage(p.Mountpoint)
		if err != nil {
			continue
		}

		drives = append(drives, DriveInfo{
			Path:  p.Mountpoint,
			Total: usage.Total,
			Free:  usage.Free,
		})
	}

	return drives, nil
}

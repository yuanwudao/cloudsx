package utils

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v3/disk"
)

const maxUnzipSize int64 = 4 << 30    // 4GB 解压总大小上限
const maxPerFileSize int64 = 1 << 30 // 1GB 单文件大小上限

var errMaxResults = errors.New("已达到最大搜索结果数")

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

	if strings.ContainsRune(absPath, '\x00') {
		return "", fmt.Errorf("路径包含非法字符")
	}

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
	prefix := cleanParent + string(os.PathSeparator)
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(strings.ToLower(cleanChild), strings.ToLower(prefix))
	}
	return strings.HasPrefix(cleanChild, prefix)
}
// PathHasPrefix 检查 path 是否以 prefix 开头，Windows 上大小写不敏感
func PathHasPrefix(path, prefix string) bool {
	prefixWithSep := prefix + string(os.PathSeparator)
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(strings.ToLower(path), strings.ToLower(prefixWithSep)) || path == prefix
	}
	return strings.HasPrefix(path, prefixWithSep) || path == prefix
}



// SanitizeUploadFilename 清理上传文件名，去除目录组件和危险字符
func SanitizeUploadFilename(filename string) string {
	base := filepath.Base(filename)
	base = strings.ReplaceAll(base, "\x00", "")
	base = strings.TrimRight(base, " .")

	if base == "" || base == "." || base == ".." {
		return "unnamed"
	}

	if runtime.GOOS == "windows" {
		upper := strings.ToUpper(strings.TrimSuffix(base, filepath.Ext(base)))
		switch upper {
		case "CON", "PRN", "AUX", "NUL":
			return "unnamed"
		}
		if (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) && len(upper) >= 4 {
			if n, err := strconv.Atoi(upper[3:]); err == nil && n >= 1 && n <= 9 {
				return "unnamed"
			}
		}
	}

	return base
}

// SanitizeUploadRelPath 清理上传文件的相对路径，保留目录结构但验证安全性
func SanitizeUploadRelPath(filename string) (string, bool) {
	filename = strings.ReplaceAll(filename, "\x00", "")
	filename = strings.ReplaceAll(filename, "\\", "/")
	parts := strings.Split(filename, "/")
	var clean []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || p == "." {
			continue
		}
		if p == ".." {
			return "", false
		}
		clean = append(clean, p)
	}
	if len(clean) == 0 {
		return "unnamed", true
	}
	return filepath.Join(clean...), true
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
	if filepath.Clean(srcPath) == filepath.Clean(dstPath) {
		return fmt.Errorf("源路径和目标路径不能相同")
	}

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
			_ = os.RemoveAll(dstPath)
			return fmt.Errorf("复制目录失败: %w", err)
		}
	} else {
		if err := CopyFile(srcPath, dstPath); err != nil {
			_ = os.Remove(dstPath)
			return fmt.Errorf("复制文件失败: %w", err)
		}
	}

	if err := os.RemoveAll(srcPath); err != nil {
		return fmt.Errorf("移动完成但删除源文件失败，请手动清理: %w", err)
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

	// 检查目标不是符号链接，防止跟随链接覆写
	if fi, err := os.Lstat(dstPath); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("目标路径是符号链接，禁止覆写")
	}
	dstFile, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		os.Remove(dstPath)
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

// isBinaryContent 检测数据是否为二进制内容
func isBinaryContent(data []byte) bool {
	checkLen := len(data)
	if checkLen > 512 {
		checkLen = 512
	}
	return bytes.ContainsRune(data[:checkLen], '\x00')
}

// ReadFileContent 读取文件内容，同时检测是否为文本文件
func ReadFileContent(filePath string) (string, bool, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", false, fmt.Errorf("读取文件失败: %w", err)
	}

	isText := !isBinaryContent(data)
	return string(data), isText, nil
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

// FindFiles 在目录中查找匹配的文件，支持最大结果数限制
// SearchItem 搜索结果条目
type SearchItem struct {
	Path    string `json:"fullPath"`
	Name    string `json:"name"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
	Mode    string `json:"mode"`
}

func FindFiles(root, pattern string, maxResults, maxDepth int) ([]SearchItem, error) {
	if maxDepth <= 0 {
		maxDepth = 10
	}

	var matches []SearchItem
	rootDepth := strings.Count(filepath.Clean(root), string(os.PathSeparator))

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}

		// 深度限制
		currentDepth := strings.Count(filepath.Clean(path), string(os.PathSeparator))
		if currentDepth-rootDepth > maxDepth {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if strings.Contains(d.Name(), pattern) {
			info, infoErr := d.Info()
			if infoErr != nil {
				return nil
			}
			matches = append(matches, SearchItem{
				Path:    path,
				Name:    d.Name(),
				IsDir:   d.IsDir(),
				Size:    info.Size(),
				ModTime: info.ModTime().Format("2006-01-02 15:04:05"),
				Mode:    info.Mode().String(),
			})
			if len(matches) >= maxResults {
				return errMaxResults
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errMaxResults) {
			return matches, nil
		}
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
	f, err := os.Create(destZip)
	if err != nil {
		return fmt.Errorf("创建ZIP文件失败: %w", err)
	}
	if err := StreamZipDirectory(sourceDir, f); err != nil {
		f.Close()
		os.Remove(destZip)
		return err
	}
	return f.Close()
}

// extractZipToDir 手动解压 ZIP 文件到指定目录，带路径校验和单文件大小限制
func extractZipToDir(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("打开ZIP文件失败: %w", err)
	}
	defer r.Close()

	cleanDest := filepath.Clean(destDir)

	for _, f := range r.File {
		if strings.Contains(f.Name, "..") {
			return fmt.Errorf("不安全的文件路径: %s", f.Name)
		}
		fpath := filepath.Join(destDir, f.Name)
		cleanTarget := filepath.Clean(fpath)
		if !PathHasPrefix(cleanTarget, cleanDest) {
			return fmt.Errorf("不安全的文件路径: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(fpath, f.Mode()); err != nil {
				return fmt.Errorf("创建目录失败 %s: %w", fpath, err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return fmt.Errorf("创建父目录失败: %w", err)
		}

		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("打开压缩文件失败 %s: %w", f.Name, err)
		}

		outFile, err := os.OpenFile(fpath, os.O_CREATE|os.O_WRONLY, f.Mode())
		if err != nil {
			rc.Close()
			return fmt.Errorf("创建文件失败 %s: %w", fpath, err)
		}

		limited := io.LimitReader(rc, maxPerFileSize+1)
		written, err := io.Copy(outFile, limited)
		rc.Close()
		outFile.Close()

		if err != nil {
			return fmt.Errorf("写入文件失败 %s: %w", fpath, err)
		}
		if written > maxPerFileSize {
			os.Remove(fpath)
			return fmt.Errorf("单体文件大小超过限制 (%d GB)", maxPerFileSize/(1<<30))
		}
	}

	return nil
}

// UnzipDirectory 将 ZIP 文件解压到指定目录（带 Zip Slip 防护和大小限制）
// 两阶段处理：先校验再写入，避免部分写入导致目标目录数据丢失
func UnzipDirectory(zipFile, destDir string) error {
	tmpDir, err := os.MkdirTemp(filepath.Dir(destDir), "unzip-*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := extractZipToDir(zipFile, tmpDir); err != nil {
		return fmt.Errorf("解压失败: %w", err)
	}

	cleanDest := filepath.Clean(destDir)
	var totalSize int64

	// 阶段一：校验路径安全 + 统计大小（不写入目标目录）
	err = filepath.WalkDir(tmpDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relPath, err := filepath.Rel(tmpDir, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}

		info, errInfo := d.Info()
		if errInfo != nil {
			return nil
		}
		targetPath := filepath.Join(destDir, relPath)
		cleanTarget := filepath.Clean(targetPath)
		if !PathHasPrefix(cleanTarget, cleanDest) {
			return fmt.Errorf("检测到不安全的文件路径: %s", relPath)
		}

		if !info.IsDir() {
			totalSize += info.Size()
			if totalSize > maxUnzipSize {
				return fmt.Errorf("解压后文件总大小超过限制 (%d GB)", maxUnzipSize/(1<<30))
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	// 阶段二：校验通过，移动文件到目标目录
	return filepath.WalkDir(tmpDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relPath, err := filepath.Rel(tmpDir, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}

		info, errInfo := d.Info()
		if errInfo != nil {
			return nil
		}
		targetPath := filepath.Join(destDir, relPath)
		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}
		if _, err := os.Stat(targetPath); err == nil {
			return nil
		}
		return CopyFile(path, targetPath)
	})
}

// ExtractTarGz 解压 tar.gz 文件到指定目录（两阶段：先解压到临时目录，校验后再移动到目标）
func ExtractTarGz(tarGzPath, destDir string) error {
	tmpDir, err := os.MkdirTemp(filepath.Dir(destDir), "tar-*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tmpDir)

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
	cleanTmp := filepath.Clean(tmpDir)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取 tar 内容失败: %w", err)
		}

		targetPath := filepath.Join(tmpDir, header.Name)
		cleanTarget := filepath.Clean(targetPath)
		if !PathHasPrefix(cleanTarget, cleanTmp) {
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
			limited := io.LimitReader(tarReader, maxPerFileSize+1)
			written, err := io.Copy(outFile, limited)
			if written > maxPerFileSize {
				outFile.Close()
				os.Remove(targetPath)
				return fmt.Errorf("单个文件大小超过限制 (%d GB)", maxPerFileSize/(1<<30))
			}
			if err != nil {
				outFile.Close()
				return fmt.Errorf("写入文件内容失败 %s: %w", targetPath, err)
			}
			outFile.Close()
		case tar.TypeSymlink:
			if runtime.GOOS == "windows" {
				continue
			}
			linkDest := filepath.Join(filepath.Dir(targetPath), header.Linkname)
			if !PathHasPrefix(filepath.Clean(linkDest), cleanTmp) {
				return fmt.Errorf("不安全的符号链接目标: %s -> %s", header.Name, header.Linkname)
			}
			if err := os.Symlink(header.Linkname, targetPath); err != nil {
				return fmt.Errorf("创建符号链接失败 %s: %w", targetPath, err)
			}
		}
	}

	// 阶段一：校验路径安全 + 统计大小
	cleanDest := filepath.Clean(destDir)
	var totalSize int64
	err = filepath.WalkDir(tmpDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relPath, err := filepath.Rel(tmpDir, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}
		info, errInfo := d.Info()
		if errInfo != nil {
			return nil
		}
		targetPath := filepath.Join(destDir, relPath)
		cleanTarget := filepath.Clean(targetPath)
		if !PathHasPrefix(cleanTarget, cleanDest) {
			return fmt.Errorf("检测到不安全的文件路径: %s", relPath)
		}
		if !info.IsDir() {
			totalSize += info.Size()
			if totalSize > maxUnzipSize {
				return fmt.Errorf("解压后文件总大小超过限制 (%d GB)", maxUnzipSize/(1<<30))
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	// 阶段二：校验通过，移动文件到目标目录
	return filepath.WalkDir(tmpDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relPath, err := filepath.Rel(tmpDir, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}
		info, errInfo := d.Info()
		if errInfo != nil {
			return nil
		}
		targetPath := filepath.Join(destDir, relPath)
		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}
		// handle symlinks: validate and recreate in destination
		if info.Mode()&os.ModeSymlink != 0 {
			resolved, err := filepath.EvalSymlinks(path)
			if err != nil || (!strings.HasPrefix(resolved, cleanTmp+string(os.PathSeparator)) && resolved != cleanTmp) {
				return nil
			}
			if _, err := os.Stat(targetPath); err == nil {
				return nil
			}
			linkTarget, err := os.Readlink(path)
			if err != nil {
				return nil
			}
			return os.Symlink(linkTarget, targetPath)
		}
		if _, err := os.Stat(targetPath); err == nil {
			return nil
		}
		return CopyFile(path, targetPath)
	})
}

// MoveFiles 移动源目录中的文件到目标目录
func MoveFiles(srcDir, destDir string, recursive, flatten bool) error {
	if _, err := os.Stat(srcDir); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("源目录不存在: %s", srcDir)
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("访问路径失败 %s: %w", path, err)
		}

		if path == srcDir {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("获取文件信息失败 %s: %w", path, err)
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

// TouchFile 创建空文件（如已存在则不修改内容）
func TouchFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	f.Close()
	return nil
}

// ComputeFileHash 计算文件哈希值，支持 sha256 和 md5
func ComputeFileHash(path, algorithm string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	switch strings.ToLower(algorithm) {
	case "md5":
		h := md5.New()
		if _, err := io.Copy(h, f); err != nil {
			return "", fmt.Errorf("计算MD5失败: %w", err)
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	case "sha256", "":
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return "", fmt.Errorf("计算SHA256失败: %w", err)
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	default:
		return "", fmt.Errorf("不支持的算法: %s，仅支持 sha256 和 md5", algorithm)
	}
}

// GetFileMimeType 检测文件的 MIME 类型
func GetFileMimeType(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return "application/octet-stream"
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil {
		return "application/octet-stream"
	}

	mimeType := http.DetectContentType(buf[:n])
	if mimeType == "application/octet-stream" {
		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".json":
			return "application/json"
		case ".xml":
			return "application/xml"
		case ".html", ".htm":
			return "text/html"
		case ".css":
			return "text/css"
		case ".js":
			return "application/javascript"
		case ".txt", ".log", ".cfg", ".conf", ".ini":
			return "text/plain"
		case ".md":
			return "text/markdown"
		case ".yaml", ".yml":
			return "application/x-yaml"
		case ".pdf":
			return "application/pdf"
		case ".zip":
			return "application/zip"
		}
	}

	return mimeType
}

// StreamZipDirectory 流式压缩目录到 writer，不产生临时文件
func StreamZipDirectory(sourceDir string, w io.Writer) error {
	zw := zip.NewWriter(w)
	
	baseName := filepath.Base(sourceDir)

	err := filepath.WalkDir(sourceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return fmt.Errorf("计算相对路径失败 %s: %w", path, err)
		}
		if relPath == "." {
			return nil
		}

		zipName := filepath.Join(baseName, relPath)
		zipName = strings.ReplaceAll(zipName, `\`, "/")

		if d.IsDir() {
			_, err := zw.Create(zipName + "/")
			return err
		}

		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("获取文件信息失败 %s: %w", path, err)
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = zipName
		header.Method = zip.Deflate

		writer, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}

		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("打开文件失败 %s: %w", path, err)
		}
		_, err = io.Copy(writer, f)
		f.Close()
		return err
	})

	if err != nil {
		zw.Close()
		return err
	}
	return zw.Close()
}

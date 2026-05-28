package utils

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

//go:embed builtins/ftp-installer/*
var ftpPluginFS embed.FS

func EnsureBuiltinFtpPlugin() error {
	destDir := filepath.Join(pluginBaseDir(), "ftp-installer")

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("create plugin dir failed: %w", err)
	}

	err := fs.WalkDir(ftpPluginFS, "builtins/ftp-installer", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		data, err := ftpPluginFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read embedded file %s failed: %w", path, err)
		}

		filename := filepath.Base(path)
		destPath := filepath.Join(destDir, filename)

		perm := os.FileMode(0644)
		if filepath.Ext(filename) == ".sh" {
			perm = 0755
		}

		if err := os.WriteFile(destPath, data, perm); err != nil {
			return fmt.Errorf("write %s failed: %w", filename, err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("extract plugin files failed: %w", err)
	}

	configPath := filepath.Join(destDir, "config.json")
	if _, err := os.Stat(configPath); err != nil {
		var m PluginManifest
		manifestData, _ := ftpPluginFS.ReadFile("builtins/ftp-installer/manifest.json")
		if json.Unmarshal(manifestData, &m) == nil {
			initPluginConfig("ftp-installer", m.Config)
		}
	}

	status := &PluginStatus{Status: "stopped"}
	if isFtpRunning() {
		status.Status = "running"
	}
	statusData, _ := json.MarshalIndent(status, "", "  ")
	os.WriteFile(filepath.Join(destDir, "status.json"), statusData, 0644)

	return nil
}

func isFtpRunning() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "systemctl", "is-active", "--quiet", "vsftpd")
	return cmd.Run() == nil
}

// CheckFtpStatus 检测 FTP 实际运行状态并更新插件状态
func CheckFtpStatus() {
	id := "ftp-installer"
	dir := pluginDir(id)
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		return
	}
	status := &PluginStatus{Status: "stopped"}
	if isFtpRunning() {
		status.Status = "running"
	}
	writeStatus(id, status)
}

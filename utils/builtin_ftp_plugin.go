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
		manifestData, err := ftpPluginFS.ReadFile("builtins/ftp-installer/manifest.json")
		if err != nil {
			return fmt.Errorf("read manifest.json failed: %w", err)
		}
		if json.Unmarshal(manifestData, &m) == nil {
			initPluginConfig("ftp-installer", m.Config)
		}
	}

	status := &PluginStatus{Status: "stopped"}
	if isFtpRunning() {
		status.Status = "running"
	}
	statusData, _ := json.MarshalIndent(status, "", "  ")
	if err := os.WriteFile(filepath.Join(destDir, "status.json"), statusData, 0644); err != nil {
		return fmt.Errorf("write status.json failed: %w", err)
	}

	return nil
}

func isFtpRunning() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	services := []string{"vsftpd", "proftpd", "pure-ftpd"}
	for _, svc := range services {
		cmd := exec.CommandContext(ctx, "systemctl", "is-active", "--quiet", svc)
		if cmd.Run() == nil {
			return true
		}
	}
	return false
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

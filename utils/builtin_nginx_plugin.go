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

//go:embed builtins/nginx-installer/*
var nginxPluginFS embed.FS

func EnsureBuiltinNginxPlugin() error {
	destDir := filepath.Join(pluginBaseDir(), "nginx-installer")
	manifestPath := filepath.Join(destDir, "manifest.json")

	if _, err := os.Stat(manifestPath); err == nil {
		return nil
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("create plugin dir failed: %w", err)
	}

	err := fs.WalkDir(nginxPluginFS, "builtins/nginx-installer", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		data, err := nginxPluginFS.ReadFile(path)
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

	status := &PluginStatus{Status: "stopped"}
	if isNginxRunning() {
		status.Status = "running"
	}
	statusData, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal plugin status failed: %w", err)
	}
	if err := os.WriteFile(filepath.Join(destDir, "status.json"), statusData, 0644); err != nil {
		return fmt.Errorf("write plugin status failed: %w", err)
	}

	return nil
}

func isNginxRunning() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "systemctl", "is-active", "--quiet", "nginx")
	return cmd.Run() == nil
}

func CheckNginxStatus() {
	id := "nginx-installer"
	dir := pluginDir(id)
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		return
	}
	status := &PluginStatus{Status: "stopped"}
	if isNginxRunning() {
		status.Status = "running"
	}
	if err := writeStatus(id, status); err != nil {
		fmt.Printf("writeStatus failed: %v\n", err)
	}
}

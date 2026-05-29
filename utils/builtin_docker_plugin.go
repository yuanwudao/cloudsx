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

	"github.com/nabin13862715183/cloudsx/config"
)

//go:embed builtins/docker-installer/*
var dockerPluginFS embed.FS

func EnsureBuiltinDockerPlugin() error {
	destDir := filepath.Join(pluginBaseDir(), "docker-installer")

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("create plugin dir failed: %w", err)
	}

	err := fs.WalkDir(dockerPluginFS, "builtins/docker-installer", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		data, err := dockerPluginFS.ReadFile(path)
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
	if isDockerRunning() {
		status.Status = "running"
	}
	statusData, _ := json.MarshalIndent(status, "", "  ")
	os.WriteFile(filepath.Join(destDir, "status.json"), statusData, 0644)

	_ = config.Get()

	return nil
}

var builtinPluginIDs = map[string]bool{
	"docker-installer":       true,
	"nginx-installer":        true,
	"iptables-installer":     true,
	"ftp-installer":          true,
	"posteio-installer":      true,
	"mysql-installer":        true,
	"php-installer":          true,
	"python-installer":       true,
	"minio-installer":        true,
	"ldap-installer":         true,
	"redis-installer":        true,
	"elasticsearch-installer": true,
	"consul-installer":       true,
	"rabbitmq-installer":     true,
	"phpmyadmin-installer":   true,
	"wordpress-installer":    true,
	"frps-installer":         true,
	"frpc-installer":         true,
	"postgresql-installer":   true,
	"kibana-installer":       true,
	"memcached-installer":    true,
	"mongodb-installer":      true,
	"qdrant-installer":       true,
	"milvus-installer":       true,
	"mariadb-installer":      true,
	"tidb-installer":         true,
	"openclaw-installer":     true,
	"hermes-installer":       true,
	"homeassistant-installer": true,
	"apache-installer":       true,
}

func IsBuiltinPlugin(id string) bool {
	return builtinPluginIDs[id]
}

func isDockerRunning() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "info")
	return cmd.Run() == nil
}

// CheckDockerStatus 检测 Docker 实际运行状态并更新插件状态
func CheckDockerStatus() {
	id := "docker-installer"
	dir := pluginDir(id)
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		return
	}
	status := &PluginStatus{Status: "stopped"}
	if isDockerRunning() {
		status.Status = "running"
	}
	writeStatus(id, status)
}

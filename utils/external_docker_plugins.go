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
	"strings"
	"sync"
	"time"
)

//go:embed builtins/mysql-installer builtins/php-installer builtins/python-installer builtins/minio-installer builtins/ldap-installer builtins/redis-installer builtins/elasticsearch-installer builtins/consul-installer builtins/rabbitmq-installer builtins/phpmyadmin-installer builtins/wordpress-installer builtins/frps-installer builtins/frpc-installer builtins/postgresql-installer builtins/kibana-installer builtins/memcached-installer builtins/mongodb-installer builtins/qdrant-installer builtins/milvus-installer builtins/mariadb-installer builtins/tidb-installer builtins/openclaw-installer builtins/hermes-installer builtins/homeassistant-installer builtins/apache-installer builtins/posteio-installer
var externalPluginsFS embed.FS

var dockerPluginRegistry = map[string]string{
	"posteio-installer":       "cloudsx-posteio",
	"mysql-installer":         "cloudsx-mysql",
	"php-installer":           "cloudsx-php",
	"python-installer":        "cloudsx-python",
	"minio-installer":         "cloudsx-minio",
	"ldap-installer":          "cloudsx-ldap",
	"redis-installer":         "cloudsx-redis",
	"elasticsearch-installer": "cloudsx-elasticsearch",
	"consul-installer":        "cloudsx-consul",
	"rabbitmq-installer":      "cloudsx-rabbitmq",
	"phpmyadmin-installer":    "cloudsx-phpmyadmin",
	"wordpress-installer":     "cloudsx-wordpress",
	"frps-installer":          "cloudsx-frps",
	"frpc-installer":          "cloudsx-frpc",
	"postgresql-installer":    "cloudsx-postgresql",
	"kibana-installer":        "cloudsx-kibana",
	"memcached-installer":     "cloudsx-memcached",
	"mongodb-installer":       "cloudsx-mongodb",
	"qdrant-installer":        "cloudsx-qdrant",
	"milvus-installer":        "cloudsx-milvus",
	"mariadb-installer":       "cloudsx-mariadb",
	"tidb-installer":          "cloudsx-tidb",
	"openclaw-installer":      "cloudsx-openclaw",
	"hermes-installer":        "cloudsx-hermes",
	"homeassistant-installer": "cloudsx-homeassistant",
	"apache-installer":        "cloudsx-apache",
}

func IsDockerPlugin(id string) bool {
	_, ok := dockerPluginRegistry[id]
	return ok
}

func isDockerContainerRunning(containerName string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "ps", "--format", "{{.Names}}")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return stringsContainsLine(string(out), containerName)
}

func checkAndWriteDockerStatus(id, containerName string) {
	dir := pluginDir(id)
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		return
	}
	status := &PluginStatus{Status: "stopped"}
	if isDockerContainerRunning(containerName) {
		status.Status = "running"
	}
	writeStatus(id, status)
}

func EnsureDockerPlugin(pluginID string) error {
	containerName, ok := dockerPluginRegistry[pluginID]
	if !ok {
		return fmt.Errorf("unknown docker plugin: %s", pluginID)
	}

	srcDir := "builtins/" + pluginID
	destDir := filepath.Join(pluginBaseDir(), pluginID)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("create plugin dir failed: %w", err)
	}

	err := fs.WalkDir(externalPluginsFS, srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		data, err := externalPluginsFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read embedded file %s failed: %w", path, err)
		}

		filename := filepath.Base(path)
		destPath := filepath.Join(destDir, filename)

		perm := os.FileMode(0644)
		if strings.HasSuffix(filename, ".sh") {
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
		manifestData, readErr := externalPluginsFS.ReadFile(srcDir + "/manifest.json")
		if readErr == nil {
			var m PluginManifest
			if json.Unmarshal(manifestData, &m) == nil {
				initPluginConfig(pluginID, m.Config)
			}
		}
	}

	status := &PluginStatus{Status: "stopped"}
	if isDockerContainerRunning(containerName) {
		status.Status = "running"
	}
	statusData, _ := json.MarshalIndent(status, "", "  ")
	_ = os.WriteFile(filepath.Join(destDir, "status.json"), statusData, 0644)

	return nil
}

func EnsureAllExternalDockerPlugins() {
	var wg sync.WaitGroup
	for pluginID := range dockerPluginRegistry {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if err := EnsureDockerPlugin(id); err != nil {
				PrintRed("注册外部插件 %s 失败: %v", id, err)
			}
		}(pluginID)
	}
	wg.Wait()
}

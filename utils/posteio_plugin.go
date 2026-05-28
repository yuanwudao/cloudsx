package utils

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed builtins/posteio-installer/*
var posteioPluginFS embed.FS

func EnsurePosteioPlugin() error {
	destDir := filepath.Join(pluginBaseDir(), "posteio-installer")

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("create plugin dir failed: %w", err)
	}

	err := fs.WalkDir(posteioPluginFS, "builtins/posteio-installer", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		data, err := posteioPluginFS.ReadFile(path)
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
		manifestData, _ := posteioPluginFS.ReadFile("builtins/posteio-installer/manifest.json")
		if json.Unmarshal(manifestData, &m) == nil {
			initPluginConfig("posteio-installer", m.Config)
		}
	}

	// Write initial status
	status := &PluginStatus{Status: "stopped"}
	if isPosteioRunning() {
		status.Status = "running"
	}
	statusData, _ := json.MarshalIndent(status, "", "  ")
	os.WriteFile(filepath.Join(destDir, "status.json"), statusData, 0644)

	return nil
}

func isPosteioRunning() bool {
	cmd := exec.Command("docker", "ps", "--format", "{{.Names}}")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return stringsContainsLine(string(out), "posteio")
}

func stringsContainsLine(s, line string) bool {
	lines := splitLines(s)
	for _, l := range lines {
		if l == line {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	var result []string
	current := ""
	for _, ch := range s {
		if ch == '\n' {
			result = append(result, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func CheckPosteioStatus() {
	id := "posteio-installer"
	dir := pluginDir(id)
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		return
	}
	status := &PluginStatus{Status: "stopped"}
	if isPosteioRunning() {
		status.Status = "running"
	}
	writeStatus(id, status)
}

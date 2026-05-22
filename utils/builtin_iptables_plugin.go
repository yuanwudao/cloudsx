package utils

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/nabin13862715183/cloudsx/config"
)

//go:embed builtins/iptables-installer/*
var iptablesPluginFS embed.FS

func EnsureBuiltinIptablesPlugin() error {
	destDir := filepath.Join(pluginBaseDir(), "iptables-installer")
	manifestPath := filepath.Join(destDir, "manifest.json")

	if _, err := os.Stat(manifestPath); err == nil {
		return nil
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("create plugin dir failed: %w", err)
	}

	err := fs.WalkDir(iptablesPluginFS, "builtins/iptables-installer", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		data, err := iptablesPluginFS.ReadFile(path)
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
	if IsFirewallRunning() {
		status.Status = "running"
	}
	statusData, _ := json.MarshalIndent(status, "", "  ")
	os.WriteFile(filepath.Join(destDir, "status.json"), statusData, 0644)

	_ = config.Get()

	return nil
}

func isIptablesRunning() bool {
	// Check systemd services first
	if exec.Command("systemctl", "is-active", "--quiet", "iptables").Run() == nil {
		return true
	}
	if exec.Command("systemctl", "is-active", "--quiet", "netfilter-persistent").Run() == nil {
		return true
	}
	// Fallback for non-systemd: check if there are actual filter rules beyond defaults
	out, err := exec.Command("iptables", "-S").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "-P ") && !strings.HasPrefix(line, "-N ") {
			return true
		}
	}
	return false
}

func CheckIptablesStatus() {
	id := "iptables-installer"
	dir := pluginDir(id)
	if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
		return
	}
	status := &PluginStatus{Status: "stopped"}
	if IsFirewallRunning() {
		status.Status = "running"
	}
	writeStatus(id, status)
}

func CleanupOldIptablesPlugin() {
	dir := pluginDir("iptables-installer")
	if _, err := os.Stat(dir); err == nil {
		os.RemoveAll(dir)
	}
}

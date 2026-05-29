package tests

import (
	"testing"

	"github.com/nabin13862715183/cloudsx/utils"
)

// ========== validatePluginID (tested indirectly through exported functions) ==========

// Since validatePluginID is private, we test it indirectly through StartPlugin, StopPlugin, etc.
// Those functions call validatePluginID internally and return the error message.

func TestValidatePluginID_Valid(t *testing.T) {
	// We can test validatePluginID indirectly via GetPluginConfig which is exported and calls it.
	// Or we can use StartPlugin/StopPlugin/UninstallPlugin which all call validatePluginID.
	// Since these require filesystem operations, we test via the exported functions that validate first.

	// Test through GetPluginLogs which calls validatePluginID
	validIDs := []string{
		"my-plugin",
		"my_plugin",
		"myplugin123",
		"MyPlugin",
		"a",
		"plugin-with-many-parts",
		"plugin_with_underscores",
	}
	for _, id := range validIDs {
		// GetPluginLogs validates the ID before checking filesystem
		_, err := utils.GetPluginLogs(id, "test.log")
		// The error should NOT be about invalid ID (it may be about missing directory)
		if err != nil && containsInvalidIDError(err.Error()) {
			t.Errorf("Expected ID %q to be valid, got invalid ID error", id)
		}
	}
}

func TestValidatePluginID_Invalid(t *testing.T) {
	invalidIDs := []string{
		"plugin with space",
		"plugin.with.dots",
		"plugin/slash",
		"plugin\backslash",
		"",
		"plugin@symbol",
		"plugin!bang",
		"plugin#hash",
		"plugin$dollar",
	}
	for _, id := range invalidIDs {
		_, err := utils.GetPluginLogs(id, "test.log")
		if err == nil {
			t.Errorf("Expected error for invalid ID %q, got nil", id)
		}
		if !containsInvalidIDError(err.Error()) {
			t.Errorf("Expected invalid ID error for %q, got: %v", id, err)
		}
	}
}

// ========== PluginManifest struct ==========

func TestPluginManifest_Category(t *testing.T) {
	manifest := utils.PluginManifest{
		ID:          "test-plugin",
		Name:        "Test Plugin",
		Version:     "1.0.0",
		Description: "A test plugin",
		Author:      "test",
		Category:    "network",
	}
	if manifest.Category != "network" {
		t.Fatalf("Expected Category 'network', got '%s'", manifest.Category)
	}
	if manifest.ID != "test-plugin" {
		t.Fatalf("Expected ID 'test-plugin', got '%s'", manifest.ID)
	}
}

// ========== PluginInfo struct ==========

func TestPluginInfo_Category(t *testing.T) {
	info := utils.PluginInfo{
		ID:          "test-plugin",
		Name:        "Test Plugin",
		Version:     "1.0.0",
		Description: "A test plugin",
		Author:      "test",
		Category:    "security",
		Status:      "stopped",
		Installed:   false,
	}
	if info.Category != "security" {
		t.Fatalf("Expected Category 'security', got '%s'", info.Category)
	}
	if info.Installed {
		t.Fatal("Expected Installed to be false")
	}
}

// ========== PluginConfigField ==========

func TestPluginConfigField_Default(t *testing.T) {
	field := utils.PluginConfigField{
		Key:     "port",
		Label:   "Port Number",
		Type:    "number",
		Default: 8080,
		Options: nil,
	}
	if field.Key != "port" {
		t.Fatalf("Expected Key 'port', got '%s'", field.Key)
	}
	if field.Default != 8080 {
		t.Fatalf("Expected Default 8080, got %v", field.Default)
	}
}

// ========== PluginStatus ==========

func TestPluginStatus(t *testing.T) {
	status := utils.PluginStatus{
		Status:    "running",
		PID:       12345,
		StartedAt: "2025-01-01T00:00:00Z",
		LastError: "",
	}
	if status.Status != "running" {
		t.Fatalf("Expected Status 'running', got '%s'", status.Status)
	}
	if status.PID != 12345 {
		t.Fatalf("Expected PID 12345, got %d", status.PID)
	}
}

// ========== PluginRequirements ==========

func TestPluginRequirements(t *testing.T) {
	req := utils.PluginRequirements{
		OS:       []string{"linux", "darwin"},
		Commands: []string{"docker", "nginx"},
	}
	if len(req.OS) != 2 {
		t.Fatalf("Expected 2 OS entries, got %d", len(req.OS))
	}
	if len(req.Commands) != 2 {
		t.Fatalf("Expected 2 commands, got %d", len(req.Commands))
	}
}

// ========== Helper ==========

func containsInvalidIDError(errMsg string) bool {
	return len(errMsg) > 0 && (contains(errMsg, "无效的插件ID") || contains(errMsg, "仅允许字母"))
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstring(s, substr)
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

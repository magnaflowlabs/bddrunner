package version

import (
	"testing"
)

func TestGetVersion(t *testing.T) {
	// Set test values
	Version = "1.0.0"
	Commit = "abc123"
	BuildTags = "test"
	AppName = "bddrunner"

	version := GetVersion()
	if version == "" {
		t.Error("GetVersion() returned empty string")
	}

	// Check if version contains expected components
	if !contains(version, "bddrunner") {
		t.Error("Version should contain app name")
	}
	if !contains(version, "1.0.0") {
		t.Error("Version should contain version number")
	}
	if !contains(version, "abc123") {
		t.Error("Version should contain commit hash")
	}
}

func TestGetShortVersion(t *testing.T) {
	// Set test values
	Version = "1.0.0"
	AppName = "bddrunner"

	shortVersion := GetShortVersion()
	expected := "bddrunner 1.0.0"
	if shortVersion != expected {
		t.Errorf("GetShortVersion() = %s, want %s", shortVersion, expected)
	}
}

func TestGetVersionWithDefaults(t *testing.T) {
	// Reset to defaults
	Version = ""
	Commit = ""
	BuildTags = ""
	AppName = ""

	version := GetVersion()
	if version == "" {
		t.Error("GetVersion() should return default values")
	}

	// Check if version contains default values
	if !contains(version, "bddrunner") {
		t.Error("Version should contain default app name")
	}
	if !contains(version, "dev") {
		t.Error("Version should contain default version")
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr ||
		len(s) > len(substr) && contains(s[1:], substr)
}

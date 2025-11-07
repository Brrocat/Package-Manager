package config

import (
	"path/filepath"
	"runtime"
	"testing"
)

func getRootDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..")
}

func TestPacketConfigParsing(t *testing.T) {
	rootDir := getRootDir()
	configPath := filepath.Join(rootDir, "examples", "packet.json")

	config, err := ReadPacketConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to parse packet config: %v", err)
	}

	if config.Name != "test-packet" {
		t.Errorf("Expected name 'test-packet', got '%s'", config.Name)
	}

	if len(config.Targets) != 2 {
		t.Errorf("Expected 2 targets, got %d", len(config.Targets))
	}

}

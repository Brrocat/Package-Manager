package archive

import (
	"Package-Manager/pkg/types"
	"path/filepath"
	"runtime"
	"testing"
)

// Функция для получения корневой директории проекта
func getRootDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..")
}

func TestFileCollection(t *testing.T) {
	collector := NewFileCollector()
	rootDir := getRootDir()

	targets := []types.Target{
		{
			Path: filepath.Join(rootDir, "examples", "test-files", "archive_this1", "*.txt"),
		},
		{
			Path:    filepath.Join(rootDir, "examples", "test-files", "archive_this2", "*"),
			Exclude: "*.tmp",
		},
	}

	files, err := collector.CollectFiles(targets)
	if err != nil {
		t.Fatalf("Failed to collect files: %v", err)
	}

	expectedCount := 4 // file1.txt, file2.txt, config.cfg (exclude temp.tmp)
	if len(files) != expectedCount {
		t.Errorf("Expected %d files, got %d", expectedCount, len(files))

		// Отладочный вывод
		t.Logf("Root directory: %s", rootDir)
		t.Logf("Found files:")
		for i, file := range files {
			t.Logf("  %d: %s", i+1, file)
		}
	}
}

package manager

import (
	"Package-Manager/pkg/archive"
	"Package-Manager/pkg/types"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Функция для получения корневой директории проекта
func getRootDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..")
}

func TestFullWorkflow(t *testing.T) {
	rootDir := getRootDir()

	// 1. Подготовка тестовых данных
	testDir := filepath.Join(rootDir, "test-workflow")
	os.MkdirAll(testDir, 0755)
	defer os.RemoveAll(testDir)

	// 2. Создание тестового пакета
	packetConfig := &types.PacketConfig{
		Name: "workflow-test",
		Ver:  "1.0.0",
		Targets: []types.Target{
			{
				Path: filepath.Join(rootDir, "examples", "test-files", "archive_this1", "*.txt"),
			},
		},
	}

	// 3. Сбор файлов
	collector := archive.NewFileCollector()
	files, err := collector.CollectFiles(packetConfig.Targets)
	if err != nil {
		t.Fatalf("File collection failed: %v", err)
	}

	t.Logf("Collected files: %v", files)

	// 4. Создание архива
	creator := archive.NewArchiveCreator()
	archivePath := filepath.Join(testDir, "test.tar.gz")

	// Передаем абсолютные пути файлов
	err = creator.CreateArchive(files, packetConfig, archivePath)
	if err != nil {
		t.Fatalf("Archive creation failed: %v", err)
	}

	// 5. Проверка существования архива
	if _, err := os.Stat(archivePath); os.IsNotExist(err) {
		t.Fatalf("Archive was not created")
	}
	t.Logf("Archive created: %s", archivePath)

	// 6. Распаковка
	extractor := archive.NewArchiveExtractor()
	extractPath := filepath.Join(testDir, "extracted")
	err = extractor.ExtractArchive(archivePath, extractPath)
	if err != nil {
		t.Fatalf("Archive extraction failed: %v", err)
	}

	// 7. Проверка распакованных файлов
	extractedFiles, err := os.ReadDir(extractPath)
	if err != nil {
		t.Fatalf("Failed to read extract directory: %v", err)
	}

	t.Logf("Extracted files (%d):", len(extractedFiles))
	for _, file := range extractedFiles {
		t.Logf("  - %s", file.Name())
	}

	// Проверяем что файлы были извлечены
	if len(extractedFiles) == 0 {
		t.Error("No files were extracted from archive")
	}
}
